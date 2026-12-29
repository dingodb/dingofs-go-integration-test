package cases

import (
	"cmp"
	"context"
	"dingofs-test/internal/cachegroup"
	"dingofs-test/internal/cachepath"
	"dingofs-test/internal/check"
	"dingofs-test/internal/control"
	"dingofs-test/internal/executor"
	"dingofs-test/internal/report"
	"os"
	"slices"
	"time"
)

type Client interface {
	WriteFile(context.Context, string, []byte) (executor.OpResult, error)
	ReadFile(context.Context, string) ([]byte, executor.OpResult, error)
	Remove(context.Context, string) (executor.OpResult, error)
	Exists(context.Context, string) (bool, executor.OpResult, error)
}
type Checks interface {
	Content(string, []byte, []byte) error
	Digest(string, string, string, int64, int64) error
	Length(string, int64, int64) error
	Errno(string, int, int) error
	Bool(string, bool, bool) error
	Duration(string, time.Duration, time.Duration) error
}
type ExpectedFile struct {
	Name   string
	Size   int64
	SHA256 string
}
type CTOReader interface {
	DigestFirstOpen(context.Context, string) (string, int64, executor.OpResult, error)
}

type CTOMutationClient interface {
	PublishMutation(context.Context, string, executor.FileMutation) (executor.OpResult, error)
}

type BoundaryClient interface {
	WriteAtSync(context.Context, string, int64, []byte) (executor.OpResult, error)
	TruncateSync(context.Context, string, int64) (executor.OpResult, error)
	DigestFile(context.Context, string) (string, int64, executor.OpResult, error)
	ReadAt(context.Context, string, int64, int) ([]byte, executor.OpResult, error)
}
type IOPatternClient interface {
	WriteIOPattern(context.Context, string, int64, uint64, string) (string, int64, executor.OpResult, error)
}

// HeldFileClient operates on one session-scoped file description. Calls after
// OpenHeld address the descriptor, never a namespace path.
type HeldFileClient interface {
	OpenHeld(context.Context, string, bool) (executor.OpResult, error)
	ReadHeldAt(context.Context, int64, int) ([]byte, executor.OpResult, error)
	WriteHeldAt(context.Context, int64, []byte) (executor.OpResult, error)
	StatHeld(context.Context) (executor.FileMetadata, executor.OpResult, error)
	CloseHeld(context.Context) (executor.OpResult, error)
}
type CacheClient interface {
	ReadFileDirect(context.Context, string) ([]byte, executor.OpResult, error)
	CacheStats(context.Context) ([]byte, executor.OpResult, error)
	Identity() executor.Identity
}
type MetadataClient interface {
	Stat(context.Context, string) (executor.FileMetadata, executor.OpResult, error)
	ReadDir(context.Context) ([]string, executor.OpResult, error)
	Rename(context.Context, string, string) (executor.OpResult, error)
}
type ModeClient interface {
	Chmod(context.Context, string, os.FileMode) (executor.OpResult, error)
}
type LinkClient interface {
	Link(context.Context, string, string) (executor.OpResult, error)
}
type SymlinkClient interface {
	Symlink(context.Context, string, string) (executor.OpResult, error)
	Readlink(context.Context, string) (string, executor.OpResult, error)
	Lstat(context.Context, string) (executor.FileMetadata, executor.OpResult, error)
	StatFollow(context.Context, string) (executor.FileMetadata, executor.OpResult, error)
}
type XattrClient interface {
	SetXattr(context.Context, string, string, []byte, int) (executor.OpResult, error)
	GetXattr(context.Context, string, string) ([]byte, executor.OpResult, error)
	ListXattr(context.Context, string) ([]string, executor.OpResult, error)
	RemoveXattr(context.Context, string, string) (executor.OpResult, error)
}
type ManifestClient interface {
	BuildManifest(context.Context, string) (executor.ManifestSummary, executor.OpResult, error)
}
type QuotaController interface {
	GetQuota(context.Context, string) (control.Quota, error)
	SetFilesystemQuota(context.Context, int64, int64) (control.Quota, error)
	SetDirectoryQuota(context.Context, string, int64, int64) (control.Quota, error)
	ClearQuota(context.Context, string) (control.Quota, error)
}
type DirStatController interface {
	DirInfo(context.Context, string) (control.DirStat, error)
	DirInfoRecursive(context.Context, string) (control.DirStat, error)
	DirSync(context.Context, string) (control.DirStat, error)
}
type WarmupController interface {
	WarmupDirectory(context.Context, string) (control.WarmupResult, error)
	WarmupFileList(context.Context, []string) (control.WarmupResult, error)
}
type TrashController interface {
	TrashList(context.Context, string) ([]control.TrashEntry, error)
	TrashRestore(context.Context, control.TrashEntry) (control.TrashEntry, error)
}
type RenameReplaceClient interface {
	RenameReplace(context.Context, string, string) (executor.OpResult, error)
}
type MutationClient interface {
	Truncate(context.Context, string, int64) (executor.OpResult, error)
}
type AppendClient interface {
	AppendFile(context.Context, string, []byte) (executor.OpResult, error)
}
type SyncClient interface {
	WriteFileSyncOpen(context.Context, string, []byte) (executor.OpResult, error)
	ReleaseFile(context.Context) (executor.OpResult, error)
}
type DataSyncClient interface {
	WriteFileDataSyncOpen(context.Context, string, []byte) (executor.OpResult, error)
}
type UnsyncedClient interface {
	WriteFileOpen(context.Context, string, []byte) (executor.OpResult, error)
}
type DirectoryClient interface {
	Mkdir(context.Context, string) (executor.OpResult, error)
	ReadDirAt(context.Context, string) ([]string, executor.OpResult, error)
	Rmdir(context.Context, string) (executor.OpResult, error)
}
type CaseContext struct {
	FreshHistoryRead      func(context.Context, string, int) (executor.HistoryRead, error)
	SameMountCTO          bool
	recoveryBegin         func(int) (context.Context, error)
	workflowCleanup       []func() error
	workflowLast          bool
	FsyncExecution        string
	RecordPhase           func(report.PhaseRecord) error
	CleanupTimeout        time.Duration
	JointPhases           *[]cachepath.JointPhaseEvidence
	NodeReads             *[]cachegroup.NodeReadEvidence
	CacheBindings         *[]report.CacheBindingEvidence
	CacheUsage            *[]cachegroup.DiskUsageSnapshot
	ServerFlush           *cachegroup.FlushEvidence
	SingleRemount         func(context.Context, string, []byte) (Client, CacheClient, error)
	parameters            map[string]string
	CacheControl          cachegroup.Controller
	Clients               map[string]Client
	Client                Client
	Reader                Client
	Quota                 QuotaController
	DirStat               DirStatController
	Warmup                WarmupController
	Trash                 TrashController
	WriterMetadata        MetadataClient
	WriterRenameReplace   RenameReplaceClient
	ReaderMetadata        MetadataClient
	WriterMutation        MutationClient
	WriterMode            ModeClient
	WriterAppend          AppendClient
	WriterSync            SyncClient
	WriterDataSync        DataSyncClient
	WriterUnsynced        UnsyncedClient
	Diagnostic            *report.CrashDiagnostic
	Remount               func(context.Context, []byte) (Client, bool, error)
	PrepareRecovery       func(context.Context) error
	StopClient            func(context.Context, string) error
	StageFileCheckpoint   func(context.Context, string) (uint64, error)
	PrepareOwnerTransfer  func(context.Context, string, []byte) error
	TransferOwner         func(context.Context, string, string, string, []byte) (Client, error)
	RestartClient         func(context.Context, string) (Client, error)
	RemountFiles          func(context.Context, []ExpectedFile) (Client, bool, error)
	ReaderCTO             CTOReader
	WriterCTOMutation     CTOMutationClient
	WriterBoundary        BoundaryClient
	ReaderBoundary        BoundaryClient
	WriterDirectory       DirectoryClient
	ReaderDirectory       DirectoryClient
	Cache                 CacheClient
	Checks                Checks
	Seed                  uint64
	disjoint              disjointBatch
	ConsistencyWindow     time.Duration
	CTOPolicy             *report.CTOPolicy
	CTOExpiryControls     *[]report.CTOExpiryControl
	CacheBoundaries       []report.CacheBoundary
	caseID, rule          string
	ConsistencyContract   string
	Observations          *[]report.VisibilityObservation
	CacheQuietPeriod      time.Duration
	CacheEvidence         *cachepath.Evidence
	BaselineCacheEvidence *cachepath.Evidence
	LocalEvidence         *cachepath.LocalEvidence
	BaselineLocalEvidence *cachepath.LocalEvidence
	LocalWriteEvidence    *cachepath.LocalWriteEvidence
	ObjectWriteEvidence   *cachepath.ObjectEvidence
	ObjectReadEvidence    *cachepath.ObjectEvidence
	ClearLocalCache       func(context.Context) (cachepath.CacheClearEvidence, error)
	ClearEvidence         *cachepath.CacheClearEvidence
}
type Case struct {
	ID               string
	Execution        ExecutionRequirements
	Spec             check.Spec
	Run              Handler
	Definition       CaseDefinition
	DefinitionDigest string
	ContractDigest   string
}

func cloneCase(testCase Case) Case {
	testCase.Spec.Required = slices.Clone(testCase.Spec.Required)
	testCase.Execution = testCase.Execution.Clone()
	testCase.Definition = cloneDefinition(testCase.Definition)
	return testCase
}

func Catalog() []Case {
	catalog := embeddedCatalog()
	out := make([]Case, len(catalog))
	for i, testCase := range catalog {
		out[i] = cloneCase(testCase)
	}
	return out
}

// The registry sorts its immutable catalog by ID during initialization.
func lookupRegistered(id string) (Case, bool) {
	catalog := embeddedCatalog()
	i, ok := slices.BinarySearchFunc(catalog, id, func(c Case, id string) int {
		return cmp.Compare(c.ID, id)
	})
	if !ok {
		return Case{}, false
	}
	return catalog[i], true
}

// Draft is an immutable, invocation-local extension of the embedded catalog.
// It never participates in catalog filters, module discovery or release plans.
type Draft struct{ item Case }

func (d *Draft) Lookup(id string) (Case, bool) {
	if d != nil && d.item.ID == id {
		return cloneCase(d.item), true
	}
	return Lookup(id)
}

func (d *Draft) ID() string { return d.item.ID }

func RequiresFreshClientSession(id string) bool {
	c, ok := lookupRegistered(id)
	return ok && c.Definition.FreshClientSession
}

func Lookup(id string) (Case, bool) {
	c, ok := lookupRegistered(id)
	if !ok {
		return Case{}, false
	}
	return cloneCase(c), true
}

func Definitions() []CaseDefinition {
	catalog := embeddedCatalog()
	definitions := make([]CaseDefinition, len(catalog))
	for i, testCase := range catalog {
		definitions[i] = cloneDefinition(testCase.Definition)
	}
	return definitions
}
