// Package staging keeps uploaded bundles on the local file system until they are imported.
//
// Each upload is two files in one directory: <id>.bundle, the bytes so far, and <id>.json, the
// manifest. Running several replicas needs a shared volume or requests that stick to one pod.
package staging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

// Compile-time assertion.
var _ outbound.ImportStaging = (*Store)(nil)

// Store is an outbound.ImportStaging on a directory.
type Store struct{ dir string }

// New returns a Store that keeps its files in dir, creating it if needed.
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("staging: create %s: %w", dir, err)
	}

	return &Store{dir: dir}, nil
}

func (s *Store) bundlePath(id uuid.UUID) string { return filepath.Join(s.dir, id.String()+".bundle") }

func (s *Store) manifestPath(id uuid.UUID) string { return filepath.Join(s.dir, id.String()+".json") }

// Create implements outbound.ImportStaging.
func (s *Store) Create(_ context.Context, m outbound.ImportManifest) error {
	f, err := os.OpenFile(s.bundlePath(m.ID), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("staging: create bundle: %w", err)
	}

	if err := f.Close(); err != nil {
		return fmt.Errorf("staging: create bundle: %w", err)
	}

	return s.writeManifest(m)
}

// Append implements outbound.ImportStaging.
func (s *Store) Append(
	_ context.Context, id uuid.UUID, offset int64, r io.Reader, limit int64,
) (int64, error) {
	f, err := os.OpenFile(s.bundlePath(id), os.O_WRONLY|os.O_APPEND, 0o600)
	if errors.Is(err, os.ErrNotExist) {
		return 0, shared.ErrNotFound
	}

	if err != nil {
		return 0, fmt.Errorf("staging: open bundle: %w", err)
	}

	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil {
		return 0, fmt.Errorf("staging: stat bundle: %w", err)
	}

	if info.Size() != offset {
		return 0, outbound.StagingOffsetError{Size: info.Size()}
	}

	room := limit - info.Size()
	if limit <= 0 {
		room = 1 << 62
	}

	n, err := io.Copy(f, io.LimitReader(r, room+1))
	if err != nil {
		return 0, fmt.Errorf("staging: write bundle: %w", err)
	}

	if n > room {
		// Drop what was written beyond the limit so the file stays within it.
		if terr := os.Truncate(s.bundlePath(id), info.Size()); terr != nil {
			return 0, fmt.Errorf("staging: truncate bundle: %w", terr)
		}

		return 0, outbound.ErrStagingTooLarge
	}

	return info.Size() + n, nil
}

// Open implements outbound.ImportStaging.
func (s *Store) Open(_ context.Context, id uuid.UUID) (io.ReadCloser, error) {
	f, err := os.Open(s.bundlePath(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil, shared.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("staging: open bundle: %w", err)
	}

	return f, nil
}

// Load implements outbound.ImportStaging.
func (s *Store) Load(_ context.Context, id uuid.UUID) (outbound.ImportManifest, error) {
	data, err := os.ReadFile(s.manifestPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return outbound.ImportManifest{}, shared.ErrNotFound
	}

	if err != nil {
		return outbound.ImportManifest{}, fmt.Errorf("staging: read manifest: %w", err)
	}

	var m outbound.ImportManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return outbound.ImportManifest{}, fmt.Errorf("staging: decode manifest: %w", err)
	}

	return m, nil
}

// Save implements outbound.ImportStaging.
func (s *Store) Save(_ context.Context, m outbound.ImportManifest) error { return s.writeManifest(m) }

// writeManifest replaces the manifest atomically, so a crash never leaves half a file.
func (s *Store) writeManifest(m outbound.ImportManifest) error {
	data, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("staging: encode manifest: %w", err)
	}

	tmp := s.manifestPath(m.ID) + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("staging: write manifest: %w", err)
	}

	if err := os.Rename(tmp, s.manifestPath(m.ID)); err != nil {
		return fmt.Errorf("staging: write manifest: %w", err)
	}

	return nil
}

// RemoveFile implements outbound.ImportStaging.
func (s *Store) RemoveFile(_ context.Context, id uuid.UUID) error {
	if err := os.Remove(s.bundlePath(id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("staging: remove bundle: %w", err)
	}

	return nil
}

// Delete implements outbound.ImportStaging.
func (s *Store) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.RemoveFile(ctx, id); err != nil {
		return err
	}

	if err := os.Remove(s.manifestPath(id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("staging: remove manifest: %w", err)
	}

	return nil
}

// List implements outbound.ImportStaging.
func (s *Store) List(ctx context.Context) ([]outbound.ImportManifest, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, fmt.Errorf("staging: list: %w", err)
	}

	var out []outbound.ImportManifest

	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok {
			continue
		}

		id, err := uuid.Parse(name)
		if err != nil {
			continue
		}

		m, err := s.Load(ctx, id)
		if err != nil {
			continue
		}

		out = append(out, m)
	}

	return out, nil
}
