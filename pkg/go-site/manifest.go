package site

import (
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type File struct {
	Route, Path, MediaType, SHA256 string
	Size                           int64
	Page, Indexable, Immutable     bool
}

type Inventory struct {
	Scope     Scope
	SourceID  string
	Files     []File
	Redirects map[string]string
}

type Manifest struct {
	Version                                  int
	Scope                                    Scope
	InputDigest, ThemeDigest, BaselineDigest string
	ExpiresAt                                time.Time
	Files                                    []File
	Redirects                                map[string]string
}

type Diff struct{ Added, Changed, Removed []string }
type Candidate struct {
	ID, Directory string
	// PredecessorID identifies the frozen comparison inventory's source.
	// It is empty only for a first publication, independent of current state.
	PredecessorID    string
	Manifest         Manifest
	Diff             Diff
	Pages, FileCount int
	Diagnostics      []string
}

func (c Candidate) Inventory() Inventory {
	m := c.Manifest
	return Inventory{m.Scope, c.ID, m.Files, m.Redirects}
}

func ordered(files []File) []File {
	out := append([]File{}, files...)
	slices.SortFunc(out, func(a, b File) int { return strings.Compare(a.Route, b.Route) })
	return out
}

func normalize(inv Inventory) Inventory {
	inv.Files = ordered(inv.Files)
	if inv.Redirects == nil {
		inv.Redirects = map[string]string{}
	}
	return inv
}

// InventoryDigest is calculated by the trusted release owner before building.
func InventoryDigest(inv Inventory) (string, error) {
	data, err := canonical(normalize(inv))
	if err != nil {
		return "", err
	}
	return Digest(data), nil
}

func routeOK(r string) bool {
	if r == "/" {
		return true
	}
	if !strings.HasPrefix(r, "/") || r == "/." || !fs.ValidPath(r[1:]) || !utf8.ValidString(r) || strings.ContainsAny(r, "\\:%?#") {
		return false
	}
	return strings.IndexFunc(r, func(c rune) bool { return unicode.IsSpace(c) || unicode.IsControl(c) }) < 0
}

func (p *Publisher) allowed(r string) bool {
	if !routeOK(r) {
		return false
	}
	full := p.mount + r
	for _, prefix := range p.cfg.Reserved {
		if full == prefix || strings.HasPrefix(full, prefix+"/") {
			return false
		}
	}
	_, host := p.cfg.HostRoutes[full]
	return !host
}

func fileShape(f File) error {
	if !routeOK(f.Route) || !routeOK("/"+f.Path) || f.Path == "" || f.Size < 0 || !validID(f.SHA256) {
		return errors.New("invalid file identity")
	}
	mt, _, err := mime.ParseMediaType(f.MediaType)
	if err != nil || strings.ContainsAny(f.MediaType, "\r\n") {
		return errors.New("invalid media type")
	}
	return checkFileType(f, mt)
}
func checkFileType(f File, mt string) error {
	if f.Page {
		if f.Path != pagePath(f.Route) || mt != "text/html" || f.Immutable {
			return errors.New("invalid page")
		}
	} else if f.Route != "/"+f.Path || f.Indexable || mt == "text/html" || mt == "application/xhtml+xml" || strings.EqualFold(path.Ext(f.Path), ".html") || strings.EqualFold(path.Ext(f.Path), ".htm") {
		return errors.New("invalid resource")
	}
	if f.Immutable && !strings.Contains(path.Base(f.Path), f.SHA256[:12]) {
		return errors.New("immutable asset requires a fingerprint")
	}
	return nil
}

func pagePath(route string) string { return path.Join(strings.TrimPrefix(route, "/"), "index.html") }

func checkNames(files []File, redirects map[string]string) error {
	names := map[string]bool{}
	routes := map[string]bool{}
	for _, f := range files {
		if err := fileShape(f); err != nil {
			return fmt.Errorf("%q: %w", f.Route, err)
		}
		name := strings.ToLower(f.Path)
		if names[name] || routes[f.Route] {
			return fmt.Errorf("duplicate output %q", f.Route)
		}
		names[name] = true
		routes[f.Route] = true
	}
	for name := range names {
		for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
			if names[parent] {
				return fmt.Errorf("output overlaps directory %q", parent)
			}
		}
	}
	if err := checkRedirects(routes, redirects); err != nil {
		return err
	}
	for _, f := range files {
		if f.Page && routes["/"+f.Path] {
			return errors.New("storage alias collision")
		}
	}
	return nil
}

func (p *Publisher) preflight(d descriptor) ([]File, error) {
	in := d.Input
	if d.Scope != p.cfg.Scope || !slices.Equal(d.Locales, p.cfg.Locales) || d.Versions != p.cfg.Versions || d.PolicyDigest != p.policy || in.Cutoff.IsZero() || (!in.ExpiresAt.IsZero() && !in.ExpiresAt.After(in.Cutoff)) {
		return nil, errors.New("incompatible settings or publication window")
	}
	if err := checkBaseline(d); err != nil {
		return nil, err
	}
	if len(in.Targets) == 0 && !p.cfg.AllowEmpty {
		return nil, errors.New("empty publication not authorized")
	}
	files, pages, err := publicationFiles(d)
	if err != nil {
		return nil, err
	}
	if err = p.checkRoutes(files, in); err != nil {
		return nil, err
	}
	if err = p.checkRetirements(d.Baseline, in, pages); err != nil {
		return nil, err
	}
	return ordered(files), nil
}

func compare(old, next Inventory) Diff {
	type entry struct {
		file     File
		redirect string
	}
	inventory := func(inv Inventory) map[string]entry {
		entries := map[string]entry{}
		for _, f := range inv.Files {
			entries[f.Route] = entry{file: f}
		}
		for from, to := range inv.Redirects {
			entries[from] = entry{redirect: to}
		}
		return entries
	}
	a, b := inventory(old), inventory(next)
	var d Diff
	for r, id := range b {
		if prev, ok := a[r]; !ok {
			d.Added = append(d.Added, r)
		} else if prev != id {
			d.Changed = append(d.Changed, r)
		}
	}
	for r := range a {
		if _, ok := b[r]; !ok {
			d.Removed = append(d.Removed, r)
		}
	}
	slices.Sort(d.Added)
	slices.Sort(d.Changed)
	slices.Sort(d.Removed)
	return d
}

func baseURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || strings.ContainsAny(raw, "?#%") || (u.Path != "" && (!routeOK(u.Path) || u.Path == "/")) || u.String() != raw {
		return nil, errors.New("invalid canonical base URL")
	}
	return u, nil
}

func checkRedirects(routes map[string]bool, redirects map[string]string) error {
	for from, to := range redirects {
		if !routeOK(from) || !routeOK(to) || routes[from] {
			return errors.New("invalid redirect")
		}
		routes[from] = true
	}
	for from := range redirects {
		dest := from
		for n := 0; ; n++ {
			if n > len(redirects) || !routes[dest] {
				return fmt.Errorf("unresolved redirect %q", from)
			}
			next, ok := redirects[dest]
			if !ok {
				break
			}
			dest = next
		}
	}
	return nil
}

func checkBaseline(d descriptor) error {
	prior := d.Baseline
	sum, err := InventoryDigest(prior)
	if err != nil || sum != d.BaselineDigest || prior.Scope != d.Scope || (prior.SourceID == "" && (len(prior.Files)+len(prior.Redirects) != 0)) || (prior.SourceID != "" && !validID(prior.SourceID)) {
		return errors.New("invalid baseline")
	}
	if err = checkNames(prior.Files, prior.Redirects); err != nil {
		return fmt.Errorf("baseline: %w", err)
	}
	return nil
}

func publicationFiles(d descriptor) ([]File, map[string]bool, error) {
	in := d.Input
	var files []File
	pages := map[string]bool{}
	for _, t := range in.Targets {
		if !slices.Contains(d.Locales, t.Locale) {
			return nil, nil, errors.New("unknown locale")
		}
		files = append(files, File{Route: t.Path, Path: pagePath(t.Path), MediaType: "text/html; charset=utf-8", Page: true, Indexable: t.Indexable, SHA256: Digest(nil)})
		pages[t.Path] = true
	}
	for _, group := range [][]Asset{in.Assets, in.HostFiles} {
		for _, a := range group {
			files = append(files, File{Route: "/" + a.Path, Path: a.Path, MediaType: a.MediaType, SHA256: a.SHA256, Size: int64(len(a.Data)), Immutable: a.Immutable})
		}
	}
	if in.Sitemap {
		files = append(files, File{Route: "/sitemap.xml", Path: "sitemap.xml", MediaType: "application/xml", SHA256: Digest(nil)})
	}
	if in.Robots {
		files = append(files, File{Route: "/robots.txt", Path: "robots.txt", MediaType: "text/plain; charset=utf-8", SHA256: Digest(nil)})
	}
	return files, pages, nil
}

func (p *Publisher) checkRoutes(files []File, in BuildInput) error {
	for _, f := range files {
		if !p.allowed(f.Route) {
			return fmt.Errorf("disallowed path %q", f.Route)
		}
	}
	for from, to := range in.Redirects {
		if !p.allowed(from) || to == "" || p.cfg.ApprovedRedirects[from] != to {
			return fmt.Errorf("unapproved redirect %q", from)
		}
	}
	return checkNames(files, in.Redirects)
}

func (p *Publisher) checkRetirements(prior Inventory, in BuildInput, pages map[string]bool) error {
	removed := map[string]bool{}
	for _, f := range prior.Files {
		if f.Page && !pages[f.Route] && in.Redirects[f.Route] == "" {
			removed[f.Route] = true
		}
	}
	for route := range prior.Redirects {
		if !pages[route] && in.Redirects[route] == "" {
			removed[route] = true
		}
	}
	for _, r := range in.Retirements {
		if !removed[r] || !slices.Contains(p.cfg.ApprovedRetirements, r) {
			return fmt.Errorf("unapproved retirement %q", r)
		}
		delete(removed, r)
	}
	if len(removed) != 0 {
		return errors.New("removed route needs redirect or retirement")
	}
	return nil
}
