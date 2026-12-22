package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"dingofs-test/internal/filesystem"
)

type minioV3 struct {
	S3 struct {
		Endpoint        string `yaml:"s3_endpoint"`
		Bucket          string `yaml:"s3_bucketname"`
		AccessKey       string `yaml:"s3_ak"`
		SecretKey       string `yaml:"s3_sk"`
		CredentialsFile string `yaml:"credentials_file"`
	} `yaml:"s3"`
}

func (f *environmentFileDocument) registerMinIO(m *minioV3, path string) error {
	if m == nil {
		return nil
	}
	s := &m.S3
	u, err := url.Parse(s.Endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return f.problem("minio.s3.s3_endpoint", "expected an HTTP(S) endpoint without credentials, query or fragment")
	}
	if strings.TrimSpace(s.Bucket) == "" {
		return f.problem("minio.s3.s3_bucketname", "requires a bucket name")
	}
	if s.CredentialsFile == "" {
		if strings.TrimSpace(s.AccessKey) == "" || strings.TrimSpace(s.SecretKey) == "" {
			return f.problem("minio.s3", "requires credentials_file or both s3_ak and s3_sk")
		}
	} else {
		if s.AccessKey != "" || s.SecretKey != "" {
			return f.problem("minio.s3", "credentials_file conflicts with inline s3_ak or s3_sk")
		}
		if !filepath.IsAbs(s.CredentialsFile) {
			s.CredentialsFile = filepath.Join(filepath.Dir(path), s.CredentialsFile)
		}
	}
	f.minio = m
	return nil
}

// Resolve credentials only after selection has removed unused filesystem
// policies. An explicit filesystem.s3 always supplies the entire configuration.
func (f *environmentFileDocument) bindMinIO() error {
	fs := f.Environment.Filesystem
	if f.minio == nil || fs == nil || fs.Mode != "create" || fs.S3 != nil {
		return nil
	}
	s := f.minio.S3
	if s.CredentialsFile != "" {
		const key = "minio.s3.credentials_file"
		if s.CredentialsFile == "/run/secrets/minio.yaml" {
			path, err := credentialPath("minio.yaml")
			if err != nil {
				return err
			}
			// Resolve private credentials only for a selected create. Never
			// consult a cluster directory when an explicit override is set.
			if id := f.Environment.ID; os.Getenv("DINGOFS_CREDENTIALS_DIR") == "" && filepath.IsLocal(id) && filepath.Base(id) == id && id != "." {
				if root, e := os.UserConfigDir(); e == nil && filepath.IsAbs(root) {
					local := filepath.Join(root, "dingofs-test", "credentials", id, "minio.yaml")
					if _, e := os.Lstat(local); id == "16-tikv" && os.IsNotExist(e) {
						local = filepath.Join(root, "dingofs-test", "credentials", "cluster16", "minio.yaml")
					}
					if _, e := os.Lstat(local); !os.IsNotExist(e) {
						path = local
					}
				}
			}
			s.CredentialsFile = path
		}
		in, err := os.OpenFile(s.CredentialsFile, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err != nil {
			return f.problem(key, "cannot open MinIO credentials")
		}
		defer in.Close()
		info, err := in.Stat()
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
			return f.problem(key, "expected an owner-only regular file owned by the runner user")
		}
		if stat, ok := info.Sys().(*syscall.Stat_t); !ok || stat.Uid != uint32(os.Geteuid()) {
			return f.problem(key, "expected a file owned by the runner user")
		}
		var keys struct {
			AccessKey string `yaml:"s3_ak"`
			SecretKey string `yaml:"s3_sk"`
		}
		// YAML decoder errors can contain private values.
		if _, err := decodeDocument(in, &keys); err != nil || strings.TrimSpace(keys.AccessKey) == "" || strings.TrimSpace(keys.SecretKey) == "" {
			return f.problem(key, "expected a YAML mapping with s3_ak and s3_sk")
		}
		s.AccessKey, s.SecretKey = keys.AccessKey, keys.SecretKey
	}
	fs.S3 = &filesystem.S3{Endpoint: s.Endpoint, Bucket: s.Bucket, AccessKey: s.AccessKey, SecretKey: s.SecretKey}
	return nil
}

// StorageFilename is reserved for the shared S3 catalog next to v4 inventories.
const StorageFilename = "storage.yaml"

func readStorage(inventory, name string) (*minioV3, error) {
	path := filepath.Join(filepath.Dir(inventory), StorageFilename)
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("integration.storage: %w", err)
	}
	defer file.Close()
	var stores map[string]minioV3
	if _, err := decodeDocumentAt(file, &stores, path); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	selected, ok := stores[name]
	if !ok {
		return nil, fmt.Errorf("integration.storage %q not found in %s", name, path)
	}
	return &selected, nil
}
