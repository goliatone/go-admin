package site

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
)

const manifestName = "manifest.json"
const archiveName = "inputs.zip"

func (p *Publisher) Build(ctx context.Context, in BuildInput) (Candidate, error) {
	raw, err := p.inputs(ctx, in)
	if err != nil {
		return Candidate{}, err
	}
	return p.buildArchive(ctx, raw, "")
}

// Rebuild uses the frozen inventory. The expected ID must come from a separate review.
func (p *Publisher) Rebuild(ctx context.Context, archive []byte, expected string) (Candidate, error) {
	if !validID(expected) {
		return Candidate{}, errors.New("missing reviewed candidate ID")
	}
	return p.buildArchive(ctx, archive, expected)
}

func (p *Publisher) buildArchive(ctx context.Context, raw []byte, expected string) (candidate Candidate, result error) {
	var empty Candidate
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	dir, _, m, err := p.stage(ctx, raw)
	if err != nil {
		return empty, err
	}
	defer func() {
		if removeErr := os.RemoveAll(dir); removeErr != nil {
			result = errors.Join(result, removeErr)
		}
	}()
	b, err := canonical(m)
	if err != nil {
		return empty, err
	}
	id := Digest(b)
	if expected != "" && expected != id {
		return empty, errors.New("candidate does not match reviewed ID")
	}
	if err = os.WriteFile(filepath.Join(dir, archiveName), raw, 0600); err != nil {
		return empty, err
	}
	if err = os.WriteFile(filepath.Join(dir, manifestName), b, 0600); err != nil {
		return empty, err
	}
	c, _, err := p.verify(ctx, dir, id)
	if err != nil {
		return empty, err
	}
	return p.seal(ctx, dir, id, c)
}

func (p *Publisher) seal(ctx context.Context, dir, id string, c Candidate) (Candidate, error) {
	var empty Candidate
	target := p.directory(id)
	if err := ctx.Err(); err != nil {
		return empty, err
	}
	_, err := os.Lstat(target)
	if err == nil {
		return p.verifiedSeal(ctx, id)
	}
	if !os.IsNotExist(err) {
		return empty, err
	}
	if err = p.syncTree(ctx, dir); err != nil {
		return empty, err
	}
	if err = os.Rename(dir, target); err != nil {
		// A concurrent builder may already have sealed these bytes.
		if _, statErr := os.Lstat(target); statErr != nil {
			return empty, err
		}
		return p.verifiedSeal(ctx, id)
	}
	if err = p.syncParents(ctx, target); err != nil {
		return empty, err
	}
	c.Directory = filepath.Join(target, "public")
	return c, nil
}

func (p *Publisher) syncLocalPath(name string) error {
	root := p.root
	// Initial setup also flushes the configured parent directory itself.
	if name == filepath.Dir(root) {
		root = name
	}
	rel, err := filepath.Rel(root, name)
	if err != nil {
		return err
	}
	f, err := os.OpenInRoot(root, rel)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}

// Flush the verified files before their directories, from leaves to root.
func (p *Publisher) syncTree(ctx context.Context, root string) error {
	var dirs []string
	err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.IsDir() {
			dirs = append(dirs, name)
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("unexpected entry %q", name)
		}
		return p.syncPath(name)
	})
	if err != nil {
		return err
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := p.syncPath(dirs[i]); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (p *Publisher) syncParents(ctx context.Context, target string) error {
	// The rename crosses from the scope directory into candidates. Both
	// directories and the scope itself may have been created on first use.
	for _, name := range []string{filepath.Dir(target), p.root, filepath.Dir(p.root)} {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := p.syncPath(name); err != nil {
			return err
		}
	}
	return ctx.Err()
}

// A previous builder may have stopped after rename but before directory sync.
// Re-establish durability before reuse or activation, even across restarts.
func (p *Publisher) verifiedSeal(ctx context.Context, id string) (Candidate, error) {
	c, err := p.Verify(ctx, id)
	if err != nil {
		return Candidate{}, err
	}
	dir := p.directory(id)
	if err = p.syncTree(ctx, dir); err != nil {
		return Candidate{}, err
	}
	if err = p.syncParents(ctx, dir); err != nil {
		return Candidate{}, err
	}
	return c, nil
}

func (p *Publisher) directory(id string) string { return filepath.Join(p.root, "candidates", id) }

func regular(dir, name string, limit int64) ([]byte, error) {
	if !fs.ValidPath(name) || name == "." {
		return nil, fs.ErrInvalid
	}
	for part := path.Dir(name); ; part = path.Dir(part) {
		info, err := os.Lstat(filepath.Join(dir, part))
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("invalid directory for %q", name)
		}
		if part == "." {
			break
		}
	}
	info, err := os.Lstat(filepath.Join(dir, name))
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("unexpected file %q", name)
	}
	f, err := os.OpenInRoot(dir, name)
	if err != nil {
		return nil, err
	}
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, errors.Join(fmt.Errorf("changed file %q", name), err, f.Close())
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err = errors.Join(err, f.Close()); err != nil {
		return nil, err
	}
	if int64(len(data)) != info.Size() {
		return nil, fmt.Errorf("failed reading %q", name)
	}
	return data, nil
}

func checked(dir string, f File) ([]byte, error) {
	if err := fileShape(f); err != nil {
		return nil, err
	}
	data, err := regular(dir, "public/"+f.Path, maxArchive)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != f.Size || Digest(data) != f.SHA256 {
		return nil, fmt.Errorf("changed file %q", f.Path)
	}
	return data, nil
}

func (p *Publisher) manifest(dir, id string) (Manifest, error) {
	var m Manifest
	if !validID(id) {
		return m, errors.New("invalid candidate ID")
	}
	if st, e := os.Lstat(filepath.Dir(dir)); e != nil || !st.IsDir() {
		return m, errors.New("unsafe candidate parent")
	}
	b, err := regular(dir, manifestName, maxDescriptor)
	if err != nil {
		return m, err
	}
	if Digest(b) != id || json.Unmarshal(b, &m) != nil || m.Scope != p.cfg.Scope || m.Version != format {
		return m, errors.New("invalid or foreign manifest")
	}
	canon, err := canonical(m)
	if err != nil || !bytes.Equal(canon, b) {
		return m, errors.New("noncanonical manifest")
	}
	return m, nil
}

func (p *Publisher) Verify(ctx context.Context, id string) (Candidate, error) {
	c, _, err := p.verify(ctx, p.directory(id), id)
	return c, err
}

func (p *Publisher) Archive(ctx context.Context, id string) ([]byte, error) {
	_, raw, err := p.verify(ctx, p.directory(id), id)
	return raw, err
}

func (p *Publisher) ReadFile(ctx context.Context, id, name string) ([]byte, error) {
	c, err := p.Verify(ctx, id)
	if err != nil {
		return nil, err
	}
	for _, f := range c.Manifest.Files {
		if f.Path == name {
			return checked(p.directory(id), f)
		}
	}
	return nil, fs.ErrNotExist
}

func (p *Publisher) verify(ctx context.Context, dir, id string) (Candidate, []byte, error) {
	var empty Candidate
	if err := ctx.Err(); err != nil {
		return empty, nil, err
	}
	m, err := p.manifest(dir, id)
	if err != nil {
		return empty, nil, err
	}
	raw, err := regular(dir, archiveName, maxArchive)
	if err != nil || Digest(raw) != m.InputDigest {
		return empty, nil, errors.New("invalid input archive digest")
	}
	d, err := decode(raw)
	if err != nil {
		return empty, nil, err
	}
	expected, err := p.preflight(d)
	if err != nil {
		return empty, nil, err
	}
	if err = verifyOutputs(d, m, expected); err != nil {
		return empty, nil, err
	}
	if err = immutableURLs(d.Baseline.Files, d.Baseline.Redirects, m); err != nil {
		return empty, nil, err
	}
	if err = verifyTree(ctx, dir, m); err != nil {
		return empty, nil, err
	}
	if err = p.references(ctx, dir, m, d.Input); err != nil {
		return empty, nil, err
	}
	c := Candidate{
		ID: id, Directory: filepath.Join(dir, "public"), Manifest: m,
		PredecessorID: d.Baseline.SourceID,
		Pages:         len(d.Input.Targets), FileCount: len(m.Files),
	}
	c.Diff = compare(d.Baseline, c.Inventory())
	if err = ctx.Err(); err != nil {
		return empty, nil, err
	}
	return c, raw, nil
}

// Only exact declared files, their parent directories and the two controls belong here.
func verifyTree(ctx context.Context, dir string, m Manifest) error {
	want := map[string]bool{".": true, "public": true, archiveName: false, manifestName: false}
	for _, f := range m.Files {
		name := "public/" + f.Path
		want[name] = false
		for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
			want[parent] = true
		}
	}
	err := filepath.WalkDir(dir, func(file string, de fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, file)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(rel)
		isDir, ok := want[name]
		if !ok || isDir != de.IsDir() || (!isDir && !de.Type().IsRegular()) {
			return fmt.Errorf("unexpected entry %q", name)
		}
		delete(want, name)
		return nil
	})
	if err != nil {
		return err
	}
	if len(want) != 0 {
		return errors.New("incomplete candidate")
	}
	return nil
}

func verifyOutputs(d descriptor, m Manifest, expected []File) error {
	if m.ThemeDigest != d.Versions.Theme || m.BaselineDigest != d.BaselineDigest || !m.ExpiresAt.Equal(d.Input.ExpiresAt) || !maps.Equal(m.Redirects, d.Input.Redirects) || len(expected) != len(m.Files) {
		return errors.New("manifest disagrees with inputs")
	}
	if err := checkNames(m.Files, m.Redirects); err != nil {
		return err
	}
	for i, f := range expected {
		if f.Page || f.Path == "sitemap.xml" && d.Input.Sitemap || f.Path == "robots.txt" && d.Input.Robots {
			f.Size = m.Files[i].Size
			f.SHA256 = m.Files[i].SHA256
		}
		if f != m.Files[i] {
			return fmt.Errorf("unexpected output %q", f.Path)
		}
	}
	return nil
}
