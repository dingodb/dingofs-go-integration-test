package posix

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"slices"
)

type FileClaim struct {
	Name   string
	Size   int64
	SHA256 string
}

// OpenReclaimedManifestAt claims an isolated retained instance only after
// checking the complete directory, marker, and every file's identity/content.
func OpenReclaimedManifestAt(mount, subdir, run, instance, token string, files []FileClaim) (*Root, error) {
	return openReclaimedManifestAt(mount, subdir, run, instance, token, files, false, 0700, 0600)
}

func OpenReclaimedCrossHostManifestAt(mount, subdir, run, instance, token string, files []FileClaim, dirMode, fileMode os.FileMode) (*Root, error) {
	return openReclaimedManifestAt(mount, subdir, run, instance, token, files, true, dirMode, fileMode)
}

func openReclaimedManifestAt(mount, subdir, run, instance, token string, files []FileClaim, crossHost bool, dirMode, fileMode os.FileMode) (*Root, error) {
	if token == "" || len(token) > 128 || len(files) == 0 || len(files) > 16 {
		return nil, fmt.Errorf("invalid reclaim manifest")
	}
	want := []string{".owner"}
	seen := map[string]bool{".owner": true}
	for _, claim := range files {
		if !SafeName(claim.Name) || seen[claim.Name] || claim.Size < 0 || claim.Size > maxBoundaryFile || len(claim.SHA256) != 64 {
			return nil, fmt.Errorf("invalid file claim")
		}
		if _, err := hex.DecodeString(claim.SHA256); err != nil {
			return nil, fmt.Errorf("invalid file digest: %w", err)
		}
		seen[claim.Name] = true
		want = append(want, claim.Name)
	}
	slices.Sort(want)
	var r *Root
	var err error
	if crossHost {
		r, err = OpenSharedCrossHostAtWithPermissions(mount, subdir, run, instance, dirMode, fileMode)
	} else {
		r, err = OpenSharedAt(mount, subdir, run, instance)
	}
	if err != nil {
		return nil, err
	}
	reject := func(e error) (*Root, error) { _ = r.Close(false); return nil, e }
	names, err := r.ReadDir()
	if err != nil || !slices.Equal(names, want) {
		return reject(fmt.Errorf("retained instance entries mismatch: %v: %v", names, err))
	}
	marker, err := r.OpenFile(".owner", false)
	if err != nil {
		return reject(err)
	}
	markerInfo, err := marker.Stat()
	if err != nil {
		marker.Close()
		return reject(err)
	}
	markerBytes, err := io.ReadAll(io.LimitReader(marker, int64(len(token))+1))
	closeErr := marker.Close()
	if err != nil || closeErr != nil || string(markerBytes) != token {
		return reject(fmt.Errorf("owner marker mismatch: %v %v", err, closeErr))
	}
	owned := map[string]os.FileInfo{".owner": markerInfo}
	for _, claim := range files {
		f, e := r.OpenFile(claim.Name, false)
		if e != nil {
			return reject(e)
		}
		initial, e := f.Stat()
		if e != nil {
			f.Close()
			return reject(e)
		}
		h := sha256.New()
		n, e := io.Copy(h, io.LimitReader(f, claim.Size+1))
		closeErr = f.Close()
		if e != nil || closeErr != nil || n != claim.Size || hex.EncodeToString(h.Sum(nil)) != claim.SHA256 {
			return reject(fmt.Errorf("retained %s content mismatch: %v %v", claim.Name, e, closeErr))
		}
		current, e := r.Stat(claim.Name)
		if e != nil || !current.Mode().IsRegular() || !os.SameFile(initial, current) {
			return reject(fmt.Errorf("retained %s identity changed: %v", claim.Name, e))
		}
		owned[claim.Name] = current
	}
	markerCurrent, err := r.Stat(".owner")
	if err != nil || !markerCurrent.Mode().IsRegular() || !os.SameFile(markerInfo, markerCurrent) {
		return reject(fmt.Errorf("owner marker identity changed: %v", err))
	}
	if finalNames, e := r.ReadDir(); e != nil || !slices.Equal(finalNames, want) {
		return reject(fmt.Errorf("retained entries changed: %v %v", finalNames, e))
	}
	r.readOnly, r.ownInstance = false, true
	r.owned = owned
	r.fileMode, r.dirMode = fileMode, dirMode
	r.ownedDirs = map[string]os.FileInfo{}
	return r, nil
}
