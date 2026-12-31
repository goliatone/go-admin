package site

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/goliatone/go-cms/generator"
)

func testConfig(t *testing.T) Config {
	h := Digest([]byte("test"))
	return Config{Root: t.TempDir(), Scope: Scope{"example", "live", "https://example.org/help"}, Versions: Versions{h, h, h, h}, Locales: []string{"fr"}, Mode: ExportOnly, FirstPublication: true, Render: func(ctx context.Context, page generator.PlanPage) ([]byte, error) {
		value, ok := page.View["html"].(string)
		if !ok {
			return nil, errors.New("missing html")
		}
		return []byte(value), nil
	}}
}

func fixture() BuildInput {
	asset := func(name string) Asset {
		b := []byte(name)
		return Asset{Path: name, MediaType: "text/plain", SHA256: Digest(b), Data: b}
	}
	return BuildInput{Cutoff: time.Unix(100, 0), Targets: []generator.PlanTarget{{Key: "guide", Path: "/fr/docs", Locale: "fr", Template: "page", View: []byte(`{"html":"<p id='top'>Guide</p>"}`), Indexable: true}}, Assets: []Asset{asset("a.txt"), asset("b.txt")}, Sitemap: true, Robots: true}
}

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

func TestPortableInputs(t *testing.T) {
	ctx := t.Context()
	cfg := testConfig(t)
	p, e := Open(ctx, cfg)
	must(t, e)
	in := fixture()
	a, e := p.inputs(ctx, in)
	must(t, e)
	slices.Reverse(in.Assets)
	b, e := p.inputs(ctx, in)
	must(t, e)
	if !bytes.Equal(a, b) {
		t.Fatal("order affected archive")
	}
	dir, d, m, e := p.stage(ctx, a)
	must(t, e)
	other, _, n, e := p.stage(ctx, b)
	must(t, e)
	if dir == other || len(m.Files) != 5 || !slices.Equal(m.Files, n.Files) {
		t.Fatal("staged files differ")
	}
	for _, f := range m.Files {
		for _, root := range []string{dir, other} {
			data, err := os.ReadFile(filepath.Join(root, "public", f.Path))
			must(t, err)
			if Digest(data) != f.SHA256 {
				t.Fatal(f.Path)
			}
		}
	}
	reject := func(raw []byte) {
		t.Helper()
		if _, _, _, stageErr := p.stage(ctx, raw); stageErr == nil {
			t.Fatal("invalid archive staged")
		}
	}
	reject(append(a, 0))
	d.Version++
	bad, e := encode(d)
	must(t, e)
	reject(bad)
	d.Version--
	d.Scope.BaseURL = "https://other.test"
	bad, e = encode(d)
	must(t, e)
	reject(bad)
	in.Assets[0].Data = nil
	if _, e = p.inputs(ctx, in); e == nil {
		t.Fatal("missing bytes accepted")
	}
	in = fixture()
	in.Targets = nil
	bad, e = p.inputs(ctx, in)
	must(t, e)
	reject(bad)
	inv := Inventory{Scope: cfg.Scope, SourceID: Digest(a), Files: m.Files}
	cfg.Baseline = &inv
	cfg.BaselineDigest, e = InventoryDigest(inv)
	must(t, e)
	q, e := Open(ctx, cfg)
	must(t, e)
	if _, e = q.inputs(ctx, fixture()); e == nil {
		t.Fatal("false first publication")
	}
	cfg.FirstPublication = false
	q, e = Open(ctx, cfg)
	must(t, e)
	_, e = q.inputs(ctx, fixture())
	must(t, e)
	inv.Files = inv.Files[1:]
	if _, e = q.inputs(ctx, fixture()); e == nil {
		t.Fatal("truncated baseline accepted")
	}
}

func TestInterruptedCommit(t *testing.T) {
	ctx := t.Context()
	cfg := testConfig(t)
	cfg.Mode, cfg.FirstPublication = Local, false
	p, err := Open(ctx, cfg)
	must(t, err)
	must(t, p.Initialize(ctx))
	in := fixture()
	in.Targets[0].Path = "/fr/café"
	c, err := p.Build(ctx, in)
	must(t, err)
	active, err := p.Promote(ctx, c.ID, "")
	must(t, err)

	// commit checks cancellation after syncing the temporary file, before rename.
	stopped, cancel := context.WithCancel(ctx)
	cancel()
	if err = p.commit(stopped, state{Version: format, Scope: cfg.Scope}); !errors.Is(err, context.Canceled) {
		t.Fatal("unexpected commit result", err)
	}
	q, err := Open(ctx, cfg)
	must(t, err)
	got, err := q.Active(ctx)
	must(t, err)
	if got != active {
		t.Fatal("interrupted write changed activation")
	}
	_, err = q.Read(ctx, "/help/fr/caf%C3%A9")
	must(t, err)
	must(t, os.WriteFile(filepath.Join(c.Directory, "a.txt"), []byte("corrupt"), 0600))
	if _, err = q.Promote(ctx, c.ID, ""); err == nil {
		t.Fatal("retry skipped verification")
	}
	must(t, os.Remove(filepath.Join(p.root, stateName)))
	if _, err = q.Active(ctx); err == nil || q.Initialize(ctx) == nil {
		t.Fatal("lost state treated as first publication")
	}
}

func TestRetryInitialization(t *testing.T) {
	ctx := t.Context()
	for _, phase := range []string{"before rename", "after rename"} {
		t.Run(phase, func(t *testing.T) {
			cfg := testConfig(t)
			cfg.Mode, cfg.FirstPublication = Local, false
			p, err := Open(ctx, cfg)
			must(t, err)
			stopped, cancel := context.WithCancel(ctx)
			defer cancel()
			p.syncPath = func(name string) error {
				if phase == "before rename" {
					cancel()
				} else if name == p.root {
					return context.Canceled
				}
				return p.syncLocalPath(name)
			}
			if err = p.Initialize(stopped); !errors.Is(err, context.Canceled) {
				t.Fatal("setup not interrupted", err)
			}
			_, err = os.Stat(filepath.Join(p.root, stateName))
			if phase == "before rename" && !os.IsNotExist(err) || phase == "after rename" && err != nil {
				t.Fatal("unexpected state", err)
			}
			q, err := Open(ctx, cfg)
			must(t, err)
			if _, err = q.Active(ctx); err == nil {
				t.Fatal("incomplete setup treated as initialized")
			}
			must(t, q.Initialize(ctx))
			a, err := q.Active(ctx)
			must(t, err)
			if a != (Activation{}) || q.Initialize(ctx) == nil {
				t.Fatal("invalid initial activation")
			}
			must(t, os.Remove(filepath.Join(q.root, stateName)))
			if q.Initialize(ctx) == nil {
				t.Fatal("reinitialized after state loss")
			}
		})
	}
}
