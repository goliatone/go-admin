package site_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/goliatone/go-admin/pkg/go-site"
)

func TestTransitions(t *testing.T) {
	ctx := t.Context()
	cfg := settings(t.TempDir(), "manual", "https://example.org/help", sheet+`<h1>{{.View.title}}</h1>`)
	cfg.ApprovedRedirects = map[string]string{"/fr/docs": "/fr/new"}
	p, err := site.Open(ctx, cfg)
	check(err)
	check(p.Initialize(ctx))
	first := input("First", "body{color:blue}")
	a, err := p.Build(ctx, first)
	check(err)
	start, err := p.Promote(ctx, a.ID, "")
	check(err)
	q, err := site.Open(ctx, cfg)
	check(err)
	replay, err := q.Promote(ctx, a.ID, "")
	check(err)
	if replay != start {
		t.Fatal("retry changed activation")
	}
	if _, err = q.Promote(ctx, a.ID, start.ID); !errors.Is(err, site.ErrConflict) {
		t.Fatal("accepted obsolete baseline")
	}
	for _, url := range []string{"/help/fr/docs/index.html", "/help/inputs.zip", "/help/active.json", "/help/manifest.json", "/help/../active.json", "/fr/docs", "/help/%66r/docs"} {
		res := get(p, "GET", url, "")
		if res.Code != 404 || res.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("exposed alias", url)
		}
	}
	if res := get(p, "HEAD", "/help/fr/docs", ""); res.Code != 200 || res.Body.Len() != 0 {
		t.Fatal("HEAD")
	}
	second := input("Second", "body{color:red}")
	second.Targets[0].Path = "/fr/new"
	second.Redirects = cfg.ApprovedRedirects
	b, err := p.Build(ctx, second)
	check(err)
	never := input("Unreleased", "unused")
	unactivated, err := p.Build(ctx, never)
	check(err)
	if _, err = q.Rollback(ctx, unactivated.ID, start.ID); err == nil {
		t.Fatal("never-active rollback")
	}
	expired := input("Expired", "old")
	expired.ExpiresAt = expired.Cutoff.Add(time.Hour)
	stale, err := p.Build(ctx, expired)
	check(err)
	if _, err = q.Promote(ctx, stale.ID, start.ID); !errors.Is(err, site.ErrConflict) {
		t.Fatalf("expired promotion should conflict, got %v", err)
	}
	assetA := "/help/" + first.Assets[0].Path
	assetB := "/help/" + second.Assets[0].Path
	changed := input("Changed", "other")
	changed.Assets[0].Path = first.Assets[0].Path
	changed.Assets[0].Immutable = false
	changed.Targets[0].View = first.Targets[0].View
	if _, err = p.Build(ctx, changed); err == nil {
		t.Fatal("immutable address reused in candidate")
	}
	if a.PredecessorID != "" || b.PredecessorID != a.ID {
		t.Fatal("build lost baseline identity")
	}
	checkHistory := func() {
		t.Helper()
		reopened, verifyErr := site.Open(ctx, cfg)
		check(verifyErr)
		first, verifyErr := reopened.Verify(ctx, a.ID)
		check(verifyErr)
		second, verifyErr := reopened.Verify(ctx, b.ID)
		check(verifyErr)
		if first.PredecessorID != "" || second.PredecessorID != a.ID {
			t.Fatal("inspection used live state instead of the original comparison")
		}
	}
	active, err := p.Promote(ctx, b.ID, start.ID)
	check(err)
	checkHistory()
	if get(p, "GET", assetA, "").Code != 200 || get(q, "GET", "/help/fr/docs", "").Header().Get("Location") != "/help/fr/new" {
		t.Fatal("redirect or asset retention failed")
	}
	if _, err = p.Promote(ctx, unactivated.ID, start.ID); !errors.Is(err, site.ErrConflict) {
		t.Fatal("stale activation accepted")
	}
	restored, err := q.Rollback(ctx, a.ID, active.ID)
	check(err)
	if restored.ID == start.ID || restored.ID == active.ID {
		t.Fatal("reused activation")
	}
	retry, err := p.Rollback(ctx, a.ID, active.ID)
	check(err)
	if retry != restored {
		t.Fatal("rollback replay")
	}
	if get(p, "GET", assetB, "").Code != 200 || get(p, "GET", "/help/fr/new", "").Code != 404 || get(p, "GET", "/help/"+never.Assets[0].Path, "").Code != 404 {
		t.Fatal("invalid historical access")
	}
	checkHistory()
	// B is only in history after rollback. A baseline check alone cannot catch this.
	changed.Assets[0].Path = second.Assets[0].Path
	changed.Targets[0].View = second.Targets[0].View
	conflict, err := p.Build(ctx, changed)
	check(err)
	if _, err = p.Promote(ctx, conflict.ID, restored.ID); err == nil {
		t.Fatal("historical immutable address reused")
	}
	cfg.Reserved = []string{"/help/assets"}
	restricted, err := site.Open(ctx, cfg)
	check(err)
	if get(restricted, "GET", assetB, "").Code != 404 {
		t.Fatal("reserved asset returned")
	}
	cfg.Mode = site.ExportOnly
	external, err := site.Open(ctx, cfg)
	check(err)
	if _, err = external.Promote(ctx, a.ID, ""); !errors.Is(err, site.ErrExternal) {
		t.Fatal(err)
	}
	if _, err = external.Rollback(ctx, a.ID, ""); !errors.Is(err, site.ErrExternal) {
		t.Fatal(err)
	}
}

func TestCompetingPromotions(t *testing.T) {
	ctx := t.Context()
	cfg := settings(t.TempDir(), "race", "https://example.org/help", `<h1>{{.View.title}}</h1>`)
	p, err := site.Open(ctx, cfg)
	check(err)
	check(p.Initialize(ctx))
	q, err := site.Open(ctx, cfg)
	check(err)
	base, err := p.Build(ctx, input("base", "base"))
	check(err)
	a, err := p.Promote(ctx, base.ID, "")
	check(err)
	ready := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for i, pub := range []*site.Publisher{p, q} {
		title := fmt.Sprint(i)
		c, err := pub.Build(ctx, input(title, title))
		check(err)
		wg.Go(func() { <-ready; _, err := pub.Promote(ctx, c.ID, a.ID); results <- err })
	}
	close(ready)
	for range 10 {
		res := get(p, "GET", "/help/fr/docs", "")
		body := res.Body.String()
		if res.Code != 200 || body != "<h1>base</h1>" && body != "<h1>0</h1>" && body != "<h1>1</h1>" || res.Header().Get("ETag") != "W/\""+site.Digest(res.Body.Bytes())+"\"" {
			t.Fatal("inconsistent response", res.Code, body)
		}
	}
	wg.Wait()
	first, second := <-results, <-results
	if (first == nil) == (second == nil) || !errors.Is(errors.Join(first, second), site.ErrConflict) {
		t.Fatal(first, second)
	}
}
