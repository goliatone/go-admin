package site

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/goliatone/go-cms/generator"
)

func TestVerifyAndReplay(t *testing.T) {
	ctx := t.Context()
	cfg := testConfig(t)
	cfg.HostRoutes = map[string][]string{"/support": {"faq"}}
	p, err := Open(ctx, cfg)
	must(t, err)
	in := fixture()
	in.Targets[0].View = []byte(`{"html":"<p id='top'><a href='#top'>hi</a><a href='../a.txt'>Download</a><a href='/support#faq'>Help</a></p>"}`)
	in.SearchURLs = []string{"/help/fr/docs#top"}
	in.Targets = append(in.Targets, generator.PlanTarget{Key: "other", Locale: "fr", Path: "/fr/no-index", Template: "page", View: []byte(`{"html":"Other"}`)})
	c, err := p.Build(ctx, in)
	must(t, err)
	if !slices.Contains(c.Diff.Added, "/fr/docs") || c.Pages != 2 {
		t.Fatal(c.Diff)
	}
	p, err = Open(ctx, cfg)
	must(t, err)
	archive, err := p.Archive(ctx, c.ID)
	must(t, err)
	b, err := p.ReadFile(ctx, c.ID, "sitemap.xml")
	must(t, err)
	if bytes.Contains(b, []byte("no-index")) || !bytes.Contains(b, []byte(cfg.Scope.BaseURL+"/fr/docs")) {
		t.Fatal("indexability")
	}
	if _, err = p.ReadFile(ctx, c.ID, "../inputs.zip"); err == nil {
		t.Fatal("exposed archive")
	}
	other, err := p.Build(ctx, fixture())
	must(t, err)
	alt, err := p.Archive(ctx, other.ID)
	must(t, err)
	for range 2 {
		restart := cfg
		restart.Root = t.TempDir()
		q, replayErr := Open(ctx, restart)
		must(t, replayErr)
		if _, replayErr = q.Rebuild(ctx, alt, c.ID); replayErr == nil {
			t.Fatal("accepted substituted archive")
		}
		if _, replayErr = os.Stat(q.directory(other.ID)); !os.IsNotExist(replayErr) {
			t.Fatal("sealed before ID comparison")
		}
		rebuilt, replayErr := q.Rebuild(ctx, archive, c.ID)
		must(t, replayErr)
		copy, replayErr := q.Archive(ctx, c.ID)
		must(t, replayErr)
		if rebuilt.ID != c.ID || !bytes.Equal(archive, copy) || !slices.Equal(c.Manifest.Files, rebuilt.Manifest.Files) {
			t.Fatal("replay mismatch")
		}
	}
	corrupt := func() {
		t.Helper()
		if _, err = p.Verify(ctx, c.ID); err == nil {
			t.Fatal("accepted corrupt tree")
		}
	}
	extra := filepath.Join(c.Directory, "extra")
	must(t, os.WriteFile(extra, nil, 0600))
	corrupt()
	must(t, os.Remove(extra))
	file := filepath.Join(c.Directory, "a.txt")
	must(t, os.Remove(file))
	corrupt()
	must(t, os.Symlink(filepath.Join(c.Directory, "b.txt"), file))
	corrupt()
	must(t, os.Remove(file))
	must(t, os.WriteFile(file, []byte("wrong"), 0600))
	corrupt()
	if _, err = p.Build(ctx, in); err == nil {
		t.Fatal("reused damaged candidate")
	}
	must(t, os.WriteFile(file, []byte("a.txt"), 0600))
	must(t, os.WriteFile(filepath.Join(p.directory(c.ID), archiveName), alt, 0600))
	corrupt()
}

func TestRejectBrokenSite(t *testing.T) {
	ctx := t.Context()
	cfg := testConfig(t)
	cfg.ApprovedRedirects = map[string]string{"/a": "/b", "/b": "/a"}
	cfg.Reserved = []string{"/help/api"}
	p, err := Open(ctx, cfg)
	must(t, err)
	reject := func(in BuildInput) {
		t.Helper()
		if _, buildErr := p.Build(ctx, in); buildErr == nil {
			t.Fatal("invalid candidate built")
		}
	}
	for _, r := range []string{"/api", "/api/x", "/../x", "//x", "/%61", "/a/", "/a/./b"} {
		in := fixture()
		in.Targets[0].Path = r
		reject(in)
	}
	for _, view := range []string{`{"html":"<a href='https://example.org:443/missing'>dead link</a>"}`, `{"html":"<a href='#gone'>x</a>"}`, `{"html":"<img src='/missing'>"}`, `{"html":"<a href='javascript:void(0)'>x</a>"}`, `{"html":"<link rel='stylesheet' href='missing.css'>"}`} {
		in := fixture()
		in.Targets[0].View = []byte(view)
		reject(in)
	}
	in := fixture()
	in.Redirects = cfg.ApprovedRedirects
	reject(in)
	in = fixture()
	in.SearchURLs = []string{"/help/fr/docs#gone"}
	reject(in)
	in = fixture()
	in.Assets[0].Path = "fr/docs/index.html"
	reject(in)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = p.Build(cancelled, fixture()); err == nil {
		t.Fatal("cancelled build succeeded")
	}
	c, err := p.Build(ctx, fixture())
	must(t, err)
	baseline := c.Inventory()
	cfg.FirstPublication = false
	cfg.AllowEmpty = true
	cfg.Baseline = &baseline
	cfg.BaselineDigest, err = InventoryDigest(baseline)
	must(t, err)
	cfg.ApprovedRetirements = []string{"/fr/docs"}
	p, err = Open(ctx, cfg)
	must(t, err)
	in = fixture()
	in.Targets = nil
	reject(in)
	in.Retirements = []string{"/fr/docs"}
	next, err := p.Build(ctx, in)
	must(t, err)
	if next.PredecessorID != baseline.SourceID {
		t.Fatal("missing export predecessor")
	}
	if !slices.Contains(next.Diff.Removed, "/fr/docs") || !slices.Contains(next.Diff.Changed, "/sitemap.xml") {
		t.Fatal(next.Diff)
	}
}

func TestExportBaseline(t *testing.T) {
	ctx := t.Context()
	cfg := testConfig(t)
	cfg.ApprovedRedirects = map[string]string{"/old": "/fr/docs"}
	p, err := Open(ctx, cfg)
	must(t, err)
	in := fixture()
	in.Redirects = cfg.ApprovedRedirects
	a := &in.Assets[0]
	a.Path, a.Immutable = a.SHA256+".txt", true
	first, err := p.Build(ctx, in)
	must(t, err)

	inv := first.Inventory()
	cfg.FirstPublication, cfg.Baseline = false, &inv
	cfg.BaselineDigest, err = InventoryDigest(inv)
	must(t, err)
	cfg.ApprovedRedirects = map[string]string{"/old": "/fr/docs", "/" + a.Path: "/fr/docs"}
	cfg.ApprovedRetirements = []string{"/old"}
	p, err = Open(ctx, cfg)
	must(t, err)
	next := fixture()
	if _, err = p.Build(ctx, next); err == nil {
		t.Fatal("dropped redirect without retirement")
	}
	next.Retirements = []string{"/old"}
	_, err = p.Build(ctx, next)
	must(t, err)
	next.Retirements = nil
	next.Redirects = in.Redirects
	_, err = p.Build(ctx, next)
	must(t, err)
	next.Redirects = cfg.ApprovedRedirects
	if _, err = p.Build(ctx, next); err == nil {
		t.Fatal("redirect replaced immutable asset")
	}
	next.Redirects = in.Redirects
	next.Assets[1].Path = a.Path
	if _, err = p.Build(ctx, next); err == nil {
		t.Fatal("changed formerly immutable bytes")
	}
}

func TestSealDurability(t *testing.T) {
	ctx := t.Context()
	cfg := testConfig(t)
	cfg.Mode, cfg.FirstPublication = Local, false
	p, err := Open(ctx, cfg)
	must(t, err)
	must(t, p.Initialize(ctx))
	a, err := p.Build(ctx, fixture())
	must(t, err)
	active, err := p.Promote(ctx, a.ID, "")
	must(t, err)
	in := fixture()
	in.Targets[0].View = []byte(`{"html":"new"}`)
	fail := errors.New("sync failed")
	parent := filepath.Join(p.root, "candidates")
	var synced []string
	stop := "index.html"
	p.syncPath = func(name string) error {
		synced = append(synced, name)
		if filepath.Base(name) == stop {
			return fail
		}
		return p.syncLocalPath(name)
	}
	reject := func() {
		t.Helper()
		c, buildErr := p.Build(ctx, in)
		if !errors.Is(buildErr, fail) || c.ID != "" {
			t.Fatal("seal acknowledged despite failed sync", buildErr)
		}
	}
	reject()
	entries, err := os.ReadDir(parent)
	must(t, err)
	if len(entries) != 1 {
		t.Fatal("renamed before file sync")
	}
	stop = "candidates"
	synced = nil
	reject()
	stage := synced[len(synced)-2]
	pos := func(name string) int {
		i := slices.Index(synced, name)
		if i < 0 {
			t.Fatal("missing sync", name)
		}
		return i
	}
	doc := filepath.Join(stage, "public", "fr", "docs")
	if pos(filepath.Join(doc, "index.html")) >= pos(doc) || pos(doc) >= pos(filepath.Dir(doc)) ||
		pos(filepath.Join(stage, manifestName)) >= pos(stage) || pos(filepath.Join(stage, archiveName)) >= pos(stage) || pos(stage) >= pos(parent) {
		t.Fatal("wrong sync order", synced)
	}
	// Retry must sync the existing target, not just the fresh staging copy.
	synced = nil
	reject()
	target := synced[len(synced)-2]
	if filepath.Dir(target) != parent {
		t.Fatal("skipped existing seal", synced)
	}
	stop = archiveName
	if _, err = p.Promote(ctx, filepath.Base(target), active.ID); !errors.Is(err, fail) {
		t.Fatal("activation skipped sync", err)
	}
	got, err := p.Active(ctx)
	must(t, err)
	page, err := p.Read(ctx, "/help/fr/docs")
	must(t, err)
	if got != active || !bytes.Contains(page.Data, []byte("Guide")) {
		t.Fatal("prior release lost")
	}
	p.syncPath = p.syncLocalPath
	b, err := p.Build(ctx, in)
	must(t, err)
	_, err = p.Promote(ctx, b.ID, active.ID)
	must(t, err)
}

func TestLocalizedAssetLinks(t *testing.T) {
	ctx := t.Context()
	cfg := testConfig(t)
	cfg.ApprovedRedirects = map[string]string{"/page": "/fr/café", "/logo": "/logo.svg", "/theme": "/theme.css"}
	p, err := Open(ctx, cfg)
	must(t, err)
	in := fixture()
	in.Redirects = cfg.ApprovedRedirects
	in.Targets[0].Path = "/fr/café"
	in.Assets[0].Path, in.Assets[0].MediaType = "logo.svg", "image/svg+xml"
	in.Assets[1].Path, in.Assets[1].MediaType = "theme.css", "text/css; charset=utf-8"
	in.Targets[0].View = []byte(`{"html":"<link href='/help/theme' rel='alternate StyleSheet'><img src='/help/logo'><a href='/help/fr/café'>literal</a><a href='/help/fr/caf%C3%A9'>escaped</a>"}`)
	c, err := p.Build(ctx, in)
	must(t, err)
	_, err = p.Verify(ctx, c.ID)
	must(t, err)
	for _, tag := range []string{
		"<img src='/help/fr/café'>", "<img srcset='/help/logo 1x, /help/page 2x'>",
		"<link rel='stylesheet' href='/help/page'>", "<link href='/help/logo' rel='alternate STYLESHEET'>",
		"<a href='/help/%66r/café'>", "<a href='/help/fr%2Fcafé'>", "<a href='/help/%2e/fr/café'>",
		"<a href='/help/%66r/caf%C3%A9'>", "<a href='/help/fr%2Fcaf%C3%A9'>", "<a href='/help/%2e/fr/caf%C3%A9'>",
	} {
		in.Targets[0].View = []byte(`{"html":"` + tag + `"}`)
		if _, err = p.Build(ctx, in); err == nil {
			t.Fatal("accepted", tag)
		}
	}
}

func TestPublisherSyncBoundary(t *testing.T) {
	cfg := testConfig(t)
	p, err := Open(t.Context(), cfg)
	must(t, err)
	// The parent directory needs a durability flush, but its other files
	// are outside this publisher's scope.
	must(t, p.syncPath(filepath.Dir(p.root)))
	outside := filepath.Join(cfg.Root, "sibling")
	must(t, os.WriteFile(outside, []byte("private"), 0600))
	link := filepath.Join(p.root, "link")
	must(t, os.Symlink(outside, link))
	for _, name := range []string{outside, link} {
		if err := p.syncPath(name); err == nil {
			t.Fatalf("synced out-of-scope path %q", name)
		}
	}
	if _, err := regular(p.root, "link", maxArchive); err == nil {
		t.Fatal("read through an out-of-scope symlink")
	}
}
