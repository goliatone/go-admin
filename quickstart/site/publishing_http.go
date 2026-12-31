package site

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/goliatone/go-admin/admin"
	pub "github.com/goliatone/go-admin/pkg/go-site"
	router "github.com/goliatone/go-router"
	"github.com/google/uuid"
)

type websiteRoute struct{ method, pattern string }

func (p *Publishing) routes() []websiteRoute {
	return []websiteRoute{
		{"GET", PreviewPath + "/{entry}/{revision}/{locale}"},
		{"GET", PreviewPath + "/{entry}/{revision}/{locale}/files/{key}"},
		{"GET", BuildsPath}, {"GET", BuildsPath + "/{id}"}, {"GET", BuildsPath + "/{id}/files/{key}"},
		{"GET", WebsiteAPI + "/builds/{id}/inputs"},
		{"POST", WebsiteAPI + "/build"}, {"POST", WebsiteAPI + "/promote"}, {"POST", WebsiteAPI + "/rollback"},
	}
}

func (p *Publishing) live(ctx context.Context, v *WebsiteView) {
	if p.cfg.Site.Mode == pub.ExportOnly {
		v.LiveState = "export-only"
		return
	}
	active, e := p.publisher.VerifiedActive(ctx)
	if e != nil {
		v.LiveState = "unknown"
		return
	}
	v.LiveState = "first"
	if active.ID != "" {
		v.LiveState = "active"
		v.LiveCandidate = active.CandidateID
		v.Activation = active.ID
	}
	if v.ReadyCandidate == "" || v.ReadyCandidate == v.LiveCandidate {
		return
	}
	v.CanPromote = p.allowed(ctx, WebsitePromote, uuid.Nil) && v.Predecessor == v.LiveCandidate
	if v.Activation != "" && p.allowed(ctx, WebsiteRollback, uuid.Nil) {
		wasActive, err := p.publisher.WasActive(ctx, v.ReadyCandidate)
		v.CanRollback = err == nil && wasActive
	}
}
func (p *Publishing) Builds(ctx context.Context, attempt, id string) (WebsiteView, error) {
	v := WebsiteView{Root: p.cfg.AdminRoot, Attempt: attempt}
	if !p.allowed(ctx, WebsiteInspect, uuid.Nil) {
		return v, ErrWebsiteDenied
	}
	v.CanInspect = true
	var expires time.Time
	v.CanBuild = p.allowed(ctx, WebsiteBuild, uuid.Nil)
	if attempt != "" {
		a, e := p.attempt(ctx, attempt, false)
		if e != nil {
			return v, e
		}
		v.Status = a.Status
		v.Diagnostic = a.Diagnostic
		if a.Candidate != "" {
			id = a.Candidate
			v.Inventory = a.Inventory
		}
	}
	if id != "" {
		c, e := p.Inspect(ctx, id)
		if e != nil {
			return v, e
		}
		v.ReadyCandidate = c.ID
		v.Predecessor = c.PredecessorID
		expires = c.Manifest.ExpiresAt
		if !expires.IsZero() {
			v.Expires = c.Manifest.ExpiresAt.UTC().Format(time.RFC3339)
		}
		v.Added = c.Diff.Added
		v.Changed = c.Diff.Changed
		v.Removed = c.Diff.Removed
		v.CanExport = p.allowed(ctx, WebsiteExport, uuid.Nil)
		for _, f := range c.Manifest.Files {
			if f.Page {
				v.Files = append(v.Files, WebsiteFile{f.Route, v.Root + BuildsPath + "/" + c.ID + "/files/" + pub.Digest([]byte(f.Route))})
			}
		}
	}
	p.live(ctx, &v)
	if !expires.IsZero() && !time.Now().Before(expires) {
		v.CanPromote = false
		v.CanRollback = false
	}
	return v, nil
}

type WebsitePage func(http.ResponseWriter, *http.Request, WebsiteView) error

func (p *Publishing) Handler(bus *admin.CommandBus, render WebsitePage) http.Handler {
	mux := http.NewServeMux()
	p.previewRoutes(mux)
	root := p.cfg.AdminRoot
	index := root + BuildsPath
	page := protectedHandler(p.buildPage(index, render))
	mux.HandleFunc("GET "+index, page)
	mux.HandleFunc("GET "+index+"/{id}", page)
	mux.HandleFunc("GET "+index+"/{id}/files/{key}", protectedHandler(p.candidateFile))
	mux.HandleFunc("GET "+root+WebsiteAPI+"/builds/{id}/inputs", protectedHandler(p.downloadInputs))
	for _, op := range []string{"build", "promote", "rollback"} {
		mux.HandleFunc("POST "+root+WebsiteAPI+"/"+op, protectedHandler(p.submitBuild(bus, index, op)))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		privateHeaders(w)
		a, ok := p.cfg.Principal(r.Context())
		if !ok || a.ID == uuid.Nil || a.Session == "" {
			http.Error(w, "denied", http.StatusForbidden)
			return
		}
		if r.URL.Path != path.Clean(r.URL.Path) || r.URL.EscapedPath() != r.URL.Path || strings.Contains(r.URL.Path, "\\") {
			http.NotFound(w, r)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

type websiteResponse struct {
	bytes.Buffer
	headers http.Header
	status  int
}

func (w *websiteResponse) Header() http.Header { return w.headers }
func (w *websiteResponse) WriteHeader(n int)   { w.status = n }

// RegisterPublishing owns one command set per host bus. Register on the
// authenticated admin router, and close the returned handle after draining.
func (p *Publishing) RegisterPublishing(adm *admin.Admin, r admin.AdminRouter, shell func(router.Context, WebsiteView) error) (admin.CommandRegistrationHandle, error) {
	if adm == nil || r == nil || shell == nil {
		return nil, ErrWebsiteInvalid
	}
	handle, e := p.RegisterCommands(adm.Commands())
	if e != nil {
		return nil, e
	}
	if e = p.BindPanels(); e != nil {
		return nil, errors.Join(e, handle.Close())
	}
	adm.Menu().AddItem(admin.NavigationItem{ID: "website.builds", Label: "Builds", GroupTitle: "Website", Permissions: []string{WebsiteInspect}, Target: map[string]any{"url": p.cfg.AdminRoot + BuildsPath}})
	for _, route := range p.routes() {
		pattern := strings.NewReplacer("{", ":", "}", "").Replace(p.cfg.AdminRoot + route.pattern)
		r.Handle(router.HTTPMethod(route.method), pattern, func(c router.Context) error {
			req, e := websiteRequest(c)
			if e != nil {
				return e
			}
			w := &websiteResponse{headers: http.Header{}, status: 200}
			var view *WebsiteView
			p.Handler(adm.Commands(), func(_ http.ResponseWriter, _ *http.Request, v WebsiteView) error { view = &v; return nil }).ServeHTTP(w, req)
			for k := range w.headers {
				c.SetHeader(k, w.headers.Get(k))
			}
			if view != nil {
				return shell(c, *view)
			}
			return c.Status(w.status).Send(w.Bytes())
		})
	}
	return handle, nil
}

func websiteRequest(c router.Context) (*http.Request, error) {
	req, e := http.NewRequestWithContext(c.Context(), c.Method(), c.OriginalURL(), bytes.NewReader(c.Body()))
	if e != nil {
		return nil, ErrWebsiteInvalid
	}
	req.Host = c.Header("Host")
	for _, name := range []string{"Content-Type", "Origin", "Referer", "Cookie", "X-CSRF-Token", "Sec-Fetch-Site"} {
		req.Header.Set(name, c.Header(name))
	}

	return req, nil
}

func (b websitePanel) AllowWrite(c router.Context) bool {
	req, e := websiteRequest(c)
	if e != nil {
		return false
	}
	principal, ok := b.p.cfg.Principal(req.Context())
	return ok && principal.ID != uuid.Nil && principal.Session != "" && b.p.cfg.CheckWrite(req)
}

func (p *Publishing) buildPage(index string, render WebsitePage) websiteHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		attempt := r.URL.Query().Get("attempt")
		id := r.PathValue("id")
		if id == "" {
			id = r.URL.Query().Get("last")
		}
		if attempt == "" && r.PathValue("id") == "" && p.allowed(r.Context(), WebsiteBuild, uuid.Nil) {
			next, e := p.issueAttempt(r.Context(), true)
			if e != nil {
				return e
			}
			values := url.Values{"attempt": {next}}
			if id != "" {
				values.Set("last", id)
			}
			http.Redirect(w, r, index+"?"+values.Encode(), http.StatusSeeOther)
			return nil
		}
		v, e := p.Builds(r.Context(), attempt, id)
		if e != nil {
			return e
		}
		if render == nil {
			return ErrWebsiteUnsupported
		}
		w.Header().Del("Content-Security-Policy")
		return render(w, r, v)
	}
}

func (p *Publishing) submitBuild(bus *admin.CommandBus, index, op string) websiteHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		r.Body = http.MaxBytesReader(w, r.Body, 16384)
		if bus == nil {
			return ErrWebsiteUnsupported
		}
		if r.ParseForm() != nil || !p.cfg.CheckWrite(r) {
			return ErrWebsiteDenied
		}
		m := map[string]any{}
		switch op {
		case "build":
			m["attempt"] = r.PostForm.Get("attempt")
		default:
			if !r.PostForm.Has("expected") {
				return ErrWebsiteInvalid
			}
			m["candidate"] = r.PostForm.Get("candidate")
			m["expected"] = r.PostForm.Get("expected")
		}
		result, e := dispatchWebsite(r.Context(), bus, "website."+op, m)
		if e != nil {
			return e
		}
		dest := index + "/" + result.Candidate
		if op == "build" {
			values := url.Values{"attempt": {result.Attempt}}
			if last := r.PostForm.Get("last"); last != "" {
				values.Set("last", last)
			}
			dest = index + "?" + values.Encode()
		}
		http.Redirect(w, r, dest, http.StatusSeeOther)
		return nil
	}
}

func (p *Publishing) downloadInputs(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	data, e := p.Export(r.Context(), id)
	if e != nil {
		return e
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", id+".zip"))
	w.Header().Set("Content-Type", "application/zip")

	// The verified archive is a binary attachment. Never let a browser sniff it as HTML.
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, e = io.Copy(w, bytes.NewReader(data))
	return e
}
