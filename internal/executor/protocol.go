package executor

import (
	"bytes"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/drivers/posix"
	"dingofs-test/internal/steptrace"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

// Shared mappings require held descriptors and explicit msync evidence.
// Reject older helpers at handshake, before dispatching any file mutation.
const Protocol = 36
const Build = "dingofs-test-runner-r34"
const maxFrame = 1 << 20
const chunkSize = 64 << 10
const maxSeededFileSize = 16 << 20

// ErrMutationUnknown means a dispatched mutation may have applied and its
// result could not be confirmed. The operation must not be replayed.
var ErrMutationUnknown = errors.New("mutation outcome unknown")

type FileMutation = posix.FileMutation
type ManifestEntry = posix.ManifestEntry
type ManifestSummary = posix.ManifestSummary

type Identity = posix.Identity
type OpResult struct {
	Bytes int64
	Errno int
}
type FileMetadata struct {
	UID, GID        uint32
	Size            int64
	Inode           uint64
	Nlink           uint64
	Mode            uint32
	IsDir           bool
	IsSymlink       bool
	SetGID          bool `json:",omitempty"`
	ModTimeUnixNano int64
	CTimeUnixNano   int64
}
type ProcessIdentity struct {
	User         string `json:"user"`
	PrimaryGroup string `json:"primary_group,omitempty"`
	UID          int    `json:"uid"`
	GID          int    `json:"gid"`
	Groups       []int  `json:"groups,omitempty"`
}
type StartSpec struct {
	MetadataCase                                                        string `json:",omitempty"`
	RequireWritable                                                     bool   `json:",omitempty"`
	WaitForMountRoot                                                    bool   `json:",omitempty"`
	ExpectedMountID                                                     uint64
	ExpectedIdentity                                                    *Identity
	RunID, SessionID, InstanceID, ActorID, Mount, OutputDir, TestSubdir string
	RequestTimeout                                                      time.Duration
	CacheAPIPort                                                        int
	CrossHostDirectoryMode, CrossHostFileMode                           os.FileMode
	ProbeOnly, JoinExisting, CrossHost, OperationViewRoot               bool
	AllowWriterHandoff                                                  bool `json:",omitempty"`
	AllowSharedMutation                                                 bool `json:",omitempty"`
	Reclaim                                                             bool
	ReclaimToken, ReclaimSHA256                                         string
	ReclaimSize                                                         int64
	ReclaimFiles                                                        []posix.FileClaim
}
type header struct {
	Version                                      int
	Build, RunID, SessionID, InstanceID, ActorID string
	Seq                                          uint64
	Op                                           string
}
type frame struct {
	HelperPID         int                      `json:",omitempty"`
	History           *posix.HistoryMutation   `json:",omitempty"`
	Commit            *posix.HistoryCommit     `json:",omitempty"`
	ClientIO          *posix.ClientIORequest   `json:",omitempty"`
	ClientIOResult    *posix.ClientIOEvidence  `json:",omitempty"`
	BasicIO           *posix.BasicIOEvidence   `json:",omitempty"`
	OffsetProbe       *posix.OffsetProbe       `json:",omitempty"`
	PublicationChange *posix.PublicationChange `json:",omitempty"`
	Calls             []steptrace.FileCall     `json:"file_calls,omitempty"`
	header
	Mutation            *FileMutation    `json:"mutation,omitempty"`
	Manifest            *ManifestSummary `json:"manifest,omitempty"`
	HelperTiming        *HelperTiming    `json:"operation_timing,omitempty"`
	Spec                *StartSpec       `json:",omitempty"`
	Path                string           `json:",omitempty"`
	NewPath             string           `json:",omitempty"`
	Target              string           `json:",omitempty"`
	XattrKey            string           `json:"xattr_key,omitempty"`
	XattrFlags          int              `json:"xattr_flags,omitempty"`
	Size                int64
	Seed                uint64 `json:"seed,omitempty"`
	Permissions         uint32 `json:"permissions,omitempty"`
	Offset              int64
	Digest              string     `json:",omitempty"`
	Pattern             string     `json:"pattern,omitempty"`
	Data                []byte     `json:",omitempty"`
	IntegrityInodes     *[3]uint64 `json:"integrity_inodes,omitempty"`
	Metadata            FileMetadata
	Names               []string   `json:",omitempty"`
	Pages               [][]string `json:",omitempty"`
	Final, Keep, Exists bool
	Identity            Identity
	ProcessIdentity     ProcessIdentity
	Result              OpResult
	CacheClear          cachepath.CacheClearEvidence `json:",omitempty"`
	Error               string                       `json:",omitempty"`
}
type PublicationEvidence struct {
	Kind         string
	Offset, Size int64
	DataLength   int
	Sync         bool
}

type Event struct {
	StepID      string               `json:"step_id,omitempty"`
	Final       *bool                `json:"final,omitempty"`
	Publication *PublicationEvidence `json:"publication,omitempty"`
	Path        string               `json:"path,omitempty"`
	NewPath     string               `json:"new_path,omitempty"`
	Phase       string               `json:"phase,omitempty"`
	Attempt     int                  `json:"attempt,omitempty"`
	Timing      *OperationTiming     `json:"timing,omitempty"`
	Metadata    *FileMetadata        `json:"metadata,omitempty"`
	Names       []string             `json:"names,omitempty"`
	Exists      *bool                `json:"exists,omitempty"`
	Seq         uint64
	Op          string
	Result      OpResult
	Unknown     bool
	Error       string
}

func decode(b []byte) (frame, error) {
	var f frame
	if len(b) > maxFrame {
		return f, fmt.Errorf("oversized protocol frame")
	}
	var identity header
	if err := json.Unmarshal(b, &identity); err != nil {
		return f, err
	}
	if identity.Version != 0 && (identity.Version != Protocol || identity.Build != Build) {
		return f, fmt.Errorf("helper protocol mismatch: expected version %d build %s, received version %d build %s", Protocol, Build, identity.Version, identity.Build)
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&f); err != nil {
		return f, err
	}
	var rest any
	if err := d.Decode(&rest); err != io.EOF {
		return f, fmt.Errorf("trailing protocol data")
	}
	return f, nil
}
func encode(w io.Writer, f frame) error {
	_, err := writeFrame(w, f)
	return err
}

func writeFrame(w io.Writer, f frame) (int64, error) {
	b, err := json.Marshal(f)
	if err != nil {
		return 0, err
	}
	if len(b) > maxFrame {
		return 0, fmt.Errorf("oversized frame")
	}
	return posix.FullWrite(w, append(b, '\n'))
}

func (s StartSpec) validSeededSize(path string, size int64) bool {
	if size <= maxSeededFileSize {
		return size > 0
	}
	return s.MetadataCase == "fault.partial_upload" && s.InstanceID == "fault" && s.CrossHost && !s.JoinExisting && s.ActorID == "client1" && path == "probe" && size == 80<<20
}
