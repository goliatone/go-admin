// Package site builds reproducible static sites from projected public data.
package site

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/goliatone/go-cms/generator"
)

const (
	format        = 1
	maxEntries    = 4096
	maxArchive    = 128 << 20
	maxDescriptor = 8 << 20
)

type Scope struct{ Site, Channel, BaseURL string }
type Versions struct{ Schema, Configuration, Theme, Renderer string }

// Asset.Path is relative to the public output directory. SHA256 pins its bytes.
type Asset struct {
	Path, MediaType, SHA256 string
	Immutable               bool
	Data                    []byte `json:"-"`
}

type BuildInput struct {
	Cutoff, ExpiresAt       time.Time
	Targets                 []generator.PlanTarget
	Assets, HostFiles       []Asset
	Redirects               map[string]string
	Retirements, SearchURLs []string
	Sitemap, Robots         bool
}

type descriptor struct {
	Version        int
	Scope          Scope
	Locales        []string
	Versions       Versions
	PolicyDigest   string
	Baseline       Inventory
	BaselineDigest string
	Input          BuildInput
}

func Digest(b []byte) string { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) }

func validID(id string) bool {
	if len(id) != 64 || strings.ToLower(id) != id {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

func canonical(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var value any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err = dec.Decode(&value); err != nil {
		return nil, err
	}
	return json.Marshal(value)
}

func sorted(values []string) []string {
	out := append([]string{}, values...)
	slices.Sort(out)
	return out
}

func encode(d descriptor) ([]byte, error) {
	in := &d.Input
	if len(in.Targets)+len(in.Assets)+len(in.HostFiles) > maxEntries {
		return nil, errors.New("too many inputs")
	}
	in.Cutoff = in.Cutoff.UTC()
	in.ExpiresAt = in.ExpiresAt.UTC()
	d.Locales = sorted(d.Locales)
	d.Baseline = normalize(d.Baseline)
	in.Targets = append([]generator.PlanTarget{}, in.Targets...)
	for _, t := range in.Targets {
		if !utf8.Valid(t.View) {
			return nil, errors.New("invalid target encoding")
		}
	}
	slices.SortFunc(in.Targets, func(a, b generator.PlanTarget) int { return strings.Compare(a.Path, b.Path) })
	in.Retirements = sorted(in.Retirements)
	in.SearchURLs = sorted(in.SearchURLs)
	if in.Redirects == nil {
		in.Redirects = map[string]string{}
	}
	parts := map[string][]byte{}
	total := 0
	for _, files := range []*[]Asset{&in.Assets, &in.HostFiles} {
		*files = append([]Asset{}, (*files)...)
		slices.SortFunc(*files, func(a, b Asset) int { return strings.Compare(a.Path, b.Path) })
		for _, a := range *files {
			total += len(a.Data)
			if total > maxArchive || a.Data == nil || Digest(a.Data) != a.SHA256 {
				return nil, fmt.Errorf("missing, oversized or changed asset %q", a.Path)
			}
			parts["blobs/"+a.SHA256] = a.Data
		}
	}
	raw, err := canonical(d)
	if err != nil || len(raw) > maxDescriptor {
		return nil, errors.New("invalid or oversized descriptor")
	}
	parts["input.json"] = raw
	return writeZip(parts)
}

func writeZip(parts map[string][]byte) ([]byte, error) {
	names := make([]string, 0, len(parts))
	for name := range parts {
		names = append(names, name)
	}
	slices.Sort(names)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range names {
		data := parts[name]
		size := uint64(len(data))
		h := &zip.FileHeader{Name: name, Method: zip.Store, CRC32: crc32.ChecksumIEEE(data), CompressedSize64: size, UncompressedSize64: size, ReaderVersion: 20, CreatorVersion: 20, ModifiedDate: 33} //nolint:staticcheck // CreateRaw writes DOS fields directly. Keep the canonical 1980-01-01 bytes for replay.
		w, err := zw.CreateRaw(h)
		if err != nil {
			return nil, err
		}
		if _, err = w.Write(data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	if buf.Len() > maxArchive {
		return nil, errors.New("archive too large")
	}
	return buf.Bytes(), nil
}

func decode(raw []byte) (descriptor, error) {
	var d descriptor
	if len(raw) > maxArchive {
		return d, errors.New("archive too large")
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil || len(zr.File) > maxEntries+1 {
		return d, errors.New("invalid input archive")
	}
	parts, err := readParts(zr)
	if err != nil {
		return d, err
	}
	if json.Unmarshal(parts["input.json"], &d) != nil || d.Version != format {
		return d, errors.New("unsupported input descriptor")
	}
	for _, files := range [][]Asset{d.Input.Assets, d.Input.HostFiles} {
		for i := range files {
			files[i].Data = parts["blobs/"+files[i].SHA256]
		}
	}
	normalized, err := encode(d)
	if err != nil || !bytes.Equal(raw, normalized) {
		return d, errors.New("noncanonical or incomplete archive")
	}
	return d, nil
}

func readParts(zr *zip.Reader) (map[string][]byte, error) {
	parts := map[string][]byte{}
	remaining := int64(maxArchive)
	for _, f := range zr.File {
		size := f.UncompressedSize64
		if size > maxArchive {
			return nil, errors.New("archive member too large")
		}
		remaining -= int64(size)
		id, blob := strings.CutPrefix(f.Name, "blobs/")

		if parts[f.Name] != nil || remaining < 0 || !validMember(f, id, blob) {
			return nil, errors.New("invalid archive member")
		}
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(r, int64(size)+1))
		closeErr := r.Close()
		if err != nil || closeErr != nil || uint64(len(data)) != size || (blob && Digest(data) != id) {
			return nil, errors.New("invalid archive data")
		}
		parts[f.Name] = data
	}
	return parts, nil
}

func validMember(f *zip.File, id string, blob bool) bool {
	if !f.Mode().IsRegular() || f.Method != zip.Store || f.CompressedSize64 != f.UncompressedSize64 {
		return false
	}
	if blob {
		return validID(id)
	}
	return f.Name == "input.json" && f.UncompressedSize64 <= maxDescriptor
}
