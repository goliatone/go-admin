package site

import (
	"bytes"
	"context"
	"errors"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/goliatone/go-admin/admin"
	pub "github.com/goliatone/go-admin/pkg/go-site"
	"github.com/goliatone/go-admin/quickstart"
	cms "github.com/goliatone/go-cms"
	command "github.com/goliatone/go-command"
	router "github.com/goliatone/go-router"
	"github.com/google/uuid"
)

func websiteCLI(t *testing.T, p *Publishing) WebsiteCLI {
	t.Helper()
	b := admin.NewCommandBus(true)
	h, e := p.RegisterCommands(b)
	webcheck(t, e)
	t.Cleanup(func() { webcheck(t, h.Close()) })
	return WebsiteCLI{p, b}
}
func TestWebsiteCommands(t *testing.T) {
	f := newPublicationFixture(t)
	ctx := f.ac.Context
	f.publish(t, "other")
	row := f.publish(t, "guide")
	id := websiteField[string](t, row, "id")
	p := f.p
	cli := websiteCLI(t, p)
	v, e := p.Builds(ctx, "", "")
	webcheck(t, e)
	if v.LiveState != "unknown" || v.CanPromote {
		t.Fatal("unconfirmed live state")
	}
	webcheck(t, p.Initialize(ctx))
	handler := p.Handler(cli.Bus, nil)
	request := func(ctx context.Context, method, route, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequestWithContext(ctx, method, route, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", "https://example.org")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	page := request(ctx, "GET", "/ops/website/builds", "")
	loc, e := url.Parse(page.Header().Get("Location"))
	webcheck(t, e)
	attempt := loc.Query().Get("attempt")
	if attempt == "" {
		t.Fatal(page.Code, page.Body.String())
	}
	before, e := os.ReadDir(p.attemptDir())
	webcheck(t, e)
	for range 3 {
		next := request(ctx, "GET", "/ops/website/builds", "")
		if next.Header().Get("Location") != loc.String() {
			t.Fatal("unused attempt replaced")
		}
	}
	after, e := os.ReadDir(p.attemptDir())
	webcheck(t, e)
	if len(before) != len(after) {
		t.Fatal("navigation created more files")
	}
	if request(ctx, "POST", "/ops/api/website/build", "attempt="+attempt).Code != 403 {
		t.Fatal("CSRF")
	}
	post := request(ctx, "POST", "/ops/api/website/build", "attempt="+attempt+"&csrf=ok")
	if post.Code != 303 {
		t.Fatal(post.Code, post.Body.String())
	}
	fresh := request(ctx, "GET", "/ops/website/builds", "")
	if fresh.Code != 303 || fresh.Header().Get("Location") == loc.String() {
		t.Fatal("claimed attempt reused")
	}
	a, e := cli.Run(ctx, "attempt", attempt)
	webcheck(t, e)
	if a.Status != "ready" {
		t.Fatal(a)
	}
	v, e = p.Builds(ctx, attempt, "")
	webcheck(t, e)
	if v.LiveState != "first" || !v.CanPromote || len(v.Files) != 2 {
		t.Fatal(v)
	}
	archive, e := p.Export(ctx, a.Candidate)
	webcheck(t, e)
	w := request(ctx, "GET", v.Files[0].URL, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), a.Candidate+"/files/") || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatal(w.Code, w.Body.String())
	}
	download := "/ops/api/website/builds/" + a.Candidate + "/inputs"
	downloadResponse := request(ctx, "GET", download, "")
	if downloadResponse.Header().Get("Content-Type") != "application/zip" || downloadResponse.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.HasPrefix(downloadResponse.Header().Get("Content-Disposition"), "attachment;") {
		t.Fatal("unsafe archive response headers", downloadResponse.Header())
	}
	if !bytes.Equal(archive, downloadResponse.Body.Bytes()) {
		t.Fatal("bad export")
	}
	for _, perm := range []string{WebsiteInspect, WebsiteExport} {
		who := context.WithValue(ctx, pubSession{}, pubActor{WebsitePrincipal{uuid.New(), "different"}, perm})
		if (request(who, "GET", download, "").Code == 200) != (perm == WebsiteInspect) || (request(who, "GET", v.Files[0].URL, "").Code == 200) != (perm == WebsiteExport) {
			t.Fatal("permissions conflated", perm)
		}
		if _, e = p.Attempt(who, attempt); e == nil {
			t.Fatal("foreign recovery")
		}
	}
	active, e := cli.Run(ctx, "promote", a.Candidate, "")
	webcheck(t, e)
	changed, e := f.panel.Update(f.ac, id, draftPayload("Edited", "guide", row))
	webcheck(t, e)
	_, e = f.panel.RunAction(f.ac, "submit", changed, []string{id})
	webcheck(t, e)
	_, e = f.panel.RunAction(f.ac, "publish", changed, []string{id})
	webcheck(t, e)
	reopened, e := OpenPublishing(ctx, f.cfg)
	webcheck(t, e)
	next := websiteCLI(t, reopened)
	again, e := next.Run(ctx, "build", attempt)
	webcheck(t, e)
	if again != a {
		t.Fatal("duplicate rebuilt", again)
	}
	replay, e := next.Run(ctx, "replay", a.Candidate)
	webcheck(t, e)
	if replay.Candidate != a.Candidate {
		t.Fatal("CLI replay changed candidate")
	}
	frozen, e := p.Export(ctx, a.Candidate)
	webcheck(t, e)
	if !bytes.Equal(archive, frozen) {
		t.Fatal("sealed bytes changed")
	}
	issue, e := next.Run(ctx, "issue")
	webcheck(t, e)
	b, e := next.Run(ctx, "build", issue.Attempt)
	webcheck(t, e)
	if b.Status != "ready" || b.Candidate == a.Candidate {
		t.Fatal(b)
	}
	v, e = next.Service.Builds(ctx, issue.Attempt, "")
	webcheck(t, e)
	if v.CanRollback || !v.CanPromote {
		t.Fatal("never-active rollback offered", v)
	}
	if _, e = next.Run(ctx, "promote", b.Candidate, ""); !errors.Is(e, ErrWebsiteStale) {
		t.Fatal("stale activation", e)
	}
	live, e := next.Run(ctx, "promote", b.Candidate, active.Activation)
	webcheck(t, e)
	v, e = next.Service.Builds(ctx, "", a.Candidate)
	webcheck(t, e)
	if !v.CanRollback || v.CanPromote {
		t.Fatal("previous activation unavailable", v)
	}
	back, e := next.Run(ctx, "rollback", a.Candidate, live.Activation)
	webcheck(t, e)
	retry, e := cli.Run(ctx, "rollback", a.Candidate, live.Activation)
	webcheck(t, e)
	if retry != back || back.Activation == active.Activation {
		t.Fatal("rollback replay")
	}
	c, e := p.Inspect(ctx, a.Candidate)
	webcheck(t, e)
	inv := c.Inventory()
	external := f.cfg
	external.Site.Mode = pub.ExportOnly
	external.Site.Baseline = &inv
	external.Site.BaselineDigest, e = pub.InventoryDigest(inv)
	webcheck(t, e)
	q, e := OpenPublishing(ctx, external)
	webcheck(t, e)
	ext := websiteCLI(t, q)
	token, e := ext.Run(ctx, "issue")
	webcheck(t, e)
	exported, e := ext.Run(ctx, "build", token.Attempt)
	webcheck(t, e)
	if exported.Status != "ready" {
		t.Fatal(exported)
	}
	for _, op := range []string{WebsitePromote, WebsiteRollback} {
		_, e = ext.Bus.DispatchByNameWithOutcome(ctx, op, map[string]any{"candidate": a.Candidate, "expected": back.Activation}, nil, command.DispatchOptions{})
		if e == nil {
			t.Fatal("external switch")
		}
		last := (*f.audits)[len(*f.audits)-1]
		if last.Operation != op || last.Outcome != "unsupported" || last.Actor == uuid.Nil {
			t.Fatal(last)
		}
	}
}

func TestWebsiteOverlap(t *testing.T) {
	f := newPublicationFixture(t)
	ctx := f.ac.Context
	f.publish(t, "other")
	webcheck(t, f.p.Initialize(ctx))
	cfg := f.cfg
	entered, release := make(chan struct{}, 2), make(chan struct{})
	cfg.Prepare = func(ctx context.Context, _ *cms.PublishedSnapshot, _ *pub.BuildInput) error {
		entered <- struct{}{}
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	p, e := OpenPublishing(ctx, cfg)
	webcheck(t, e)
	cli := websiteCLI(t, p)
	var wg sync.WaitGroup
	results := make(chan WebsiteResult, 2)
	ids := []string{}
	for range 2 {
		issue, runErr := cli.Run(ctx, "issue")
		webcheck(t, runErr)
		ids = append(ids, issue.Attempt)
		wg.Go(func() {
			r, err := cli.Run(ctx, "build", issue.Attempt)
			if err != nil {
				t.Error(err)
			}
			results <- r
		})
		select {
		case <-entered:
		case <-time.After(4 * time.Second):
			close(release)
			t.Fatal("build did not enter preparation")
		}
	}
	dup, e := cli.Run(ctx, "build", ids[0])
	webcheck(t, e)
	if dup.Status != "running" {
		t.Fatal(dup)
	}
	close(release)
	wg.Wait()
	for range 2 {
		r := <-results
		got, runErr := f.p.Attempt(ctx, r.Attempt)
		webcheck(t, runErr)
		if r != got || got.Status != "ready" {
			t.Fatal(got)
		}
	}
	token, e := p.IssueAttempt(ctx)
	webcheck(t, e)
	actor, _ := cfg.Principal(ctx)
	dir, openErr := p.attemptRoot(false)
	webcheck(t, openErr)
	defer func() { webcheck(t, dir.Close()) }()
	lock, e := attemptLock(dir, token+".lock", false)
	webcheck(t, e)
	webcheck(t, writeAttemptFile(dir, token, websiteReceipt{Actor: actor.ID, Scope: p.scope, WebsiteResult: WebsiteResult{Attempt: token, Status: "running"}}))
	webcheck(t, lock.Close())
	lost, e := f.p.Attempt(ctx, token)
	webcheck(t, e)
	if lost.Status != "interrupted" {
		t.Fatal(lost)
	}
	cfg.Prepare = func(context.Context, *cms.PublishedSnapshot, *pub.BuildInput) error { return context.Canceled }
	q, e := OpenPublishing(ctx, cfg)
	webcheck(t, e)
	cancelled := websiteCLI(t, q)
	attempt, e := q.IssueAttempt(ctx)
	webcheck(t, e)
	stopped, e := cancelled.Run(ctx, "build", attempt)
	webcheck(t, e)
	if stopped.Status != "cancelled" || stopped.Candidate != "" {
		t.Fatal(stopped)
	}
}

// Exercise host registration independently from the editor shell.
func TestWebsiteHostRegistration(t *testing.T) {
	f := newPublicationFixture(t)
	cfg := f.p.cfg
	for id, def := range cfg.Types {
		def.Panel = &admin.Panel{}
		cfg.Types[id] = def
	}
	p, e := OpenPublishing(f.ac.Context, cfg)
	webcheck(t, e)
	host := admin.Config{BasePath: cfg.AdminRoot, Title: "Guide", DefaultLocale: "en"}
	adm, e := admin.New(host, admin.Dependencies{CommandBus: admin.NewCommandBus(true)})
	webcheck(t, e)
	_, routes := quickstart.NewFiberV3Server(nil, host, adm, false, quickstart.WithFiberV3Logger(false))
	handle, e := p.RegisterPublishing(adm, routes, func(c router.Context, v WebsiteView) error {
		return c.Render("resources/website/builds", router.ViewContext{"website": v})
	})
	webcheck(t, e)
	defer func() { webcheck(t, handle.Close()) }()
	cli := WebsiteCLI{Service: p, Bus: adm.Commands()}
	token, e := cli.Run(f.ac.Context, "issue")
	webcheck(t, e)
	_, e = cli.Run(f.ac.Context, "build", token.Attempt)
	webcheck(t, e)
}

func TestWebsiteThemeChange(t *testing.T) {
	f := newPublicationFixture(t)
	ctx := f.ac.Context
	f.publish(t, "other")
	webcheck(t, f.p.Initialize(ctx))
	build := func(p *Publishing) WebsiteResult {
		cli := websiteCLI(t, p)
		token, e := cli.Run(ctx, "issue")
		webcheck(t, e)
		b, e := cli.Run(ctx, "build", token.Attempt)
		webcheck(t, e)
		if b.Status != "ready" {
			t.Fatal(b)
		}
		return b
	}
	a := build(f.p)
	active, e := f.p.publisher.Promote(ctx, a.Candidate, "")
	webcheck(t, e)
	cfg := f.cfg
	cfg.Site.Versions.Theme = pub.Digest([]byte("new theme"))
	q, e := OpenPublishing(ctx, cfg)
	webcheck(t, e)
	b := build(q)
	v, e := q.Builds(ctx, b.Attempt, "")
	webcheck(t, e)
	if v.Predecessor != a.Candidate || v.LiveState != "active" || v.Activation != active.ID || !v.CanPromote {
		t.Fatal(v)
	}
	_, e = q.publisher.Promote(ctx, b.Candidate, active.ID)
	webcheck(t, e)
	sealed, e := q.publisher.Verify(ctx, b.Candidate)
	webcheck(t, e)
	webcheck(t, os.WriteFile(filepath.Join(sealed.Directory, sealed.Manifest.Files[0].Path), []byte("damaged"), 0600))
	v, e = q.Builds(ctx, "", "")
	webcheck(t, e)
	if v.LiveState != "unknown" || v.CanPromote || v.CanRollback {
		t.Fatal("damaged activation trusted", v)
	}
}

func TestWebsiteAttemptFilesStayLocal(t *testing.T) {
	f := newPublicationFixture(t)
	p, ctx := f.p, f.ac.Context
	webcheck(t, p.Initialize(ctx))
	token, err := p.IssueAttempt(ctx)
	webcheck(t, err)
	for _, suffix := range []string{".json", ".lock"} {
		name := filepath.Join(p.attemptDir(), token+suffix)
		outside := filepath.Join(t.TempDir(), token+suffix)
		webcheck(t, os.Rename(name, outside))
		webcheck(t, os.Symlink(outside, name))
		if _, attemptErr := p.attempt(ctx, token, true); attemptErr == nil {
			t.Fatalf("accepted external %s", suffix)
		}
		webcheck(t, os.Remove(name))
		webcheck(t, os.Rename(outside, name))
	}
}
