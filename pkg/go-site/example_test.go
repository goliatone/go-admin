package site_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/goliatone/go-admin/pkg/go-site"
	"github.com/goliatone/go-cms/generator"
)

// The host checks origin and mounts this adapter only on the public site.
func public(p *site.Publisher) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		resource, err := p.Read(r.Context(), r.URL.EscapedPath())
		if errors.Is(err, fs.ErrNotExist) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if resource.Location != "" {
			w.Header().Set("Location", resource.Location)
			w.WriteHeader(http.StatusFound)
			return
		}
		w.Header().Set("ETag", resource.ETag)
		w.Header().Set("Cache-Control", resource.CacheControl)
		w.Header().Set("Content-Type", resource.MediaType)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(resource.Data))
	})
}

func get(p *site.Publisher, method, path, etag string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, path, nil)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	res := httptest.NewRecorder()
	public(p).ServeHTTP(res, req)
	return res
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func settings(root, name, base, theme string) site.Config {
	t := template.Must(template.New("guide").Parse(theme))
	return site.Config{
		Root: root, Mode: site.Local, Scope: site.Scope{Site: name, Channel: "live", BaseURL: base}, Locales: []string{"fr"},
		Versions: site.Versions{Theme: site.Digest([]byte(theme)), Renderer: site.Digest([]byte("html/template")), Configuration: site.Digest([]byte(base)), Schema: site.Digest([]byte("guide"))},
		Render: func(ctx context.Context, page generator.PlanPage) ([]byte, error) {
			var buf bytes.Buffer
			err := t.ExecuteTemplate(&buf, page.Template, page)
			return buf.Bytes(), errors.Join(ctx.Err(), err)
		},
	}
}

func input(title, css string) site.BuildInput {
	sum := site.Digest([]byte(css))
	name := "assets/style-" + sum + ".css"
	data, err := json.Marshal(map[string]string{"title": title, "style": name})
	check(err)
	return site.BuildInput{
		Cutoff: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Sitemap: true, Robots: true,
		Targets: []generator.PlanTarget{{Key: "guide", Locale: "fr", Template: "guide", Path: "/fr/docs", Indexable: true, View: data}},
		Assets:  []site.Asset{{Path: name, MediaType: "text/css", Data: []byte(css), SHA256: sum, Immutable: true}},
	}
}

const sheet = `<link rel="stylesheet" href="{{.BaseURL}}/{{.View.style}}">`

func Example() {
	ctx := context.Background()
	root, err := os.MkdirTemp("", "publisher-")
	check(err)
	defer func() { check(os.RemoveAll(root)) }()
	cfg := settings(root, "books", "https://example.org/help", sheet+`<h1>{{.View.title}}</h1>`)
	p, err := site.Open(ctx, cfg)
	check(err)
	check(p.Initialize(ctx))
	c, err := p.Build(ctx, input("Livres", "h1{color:navy}"))
	check(err)
	reviewed := c.ID
	p, err = site.Open(ctx, cfg)
	check(err)
	c, err = p.Verify(ctx, reviewed)
	check(err)
	xml, err := p.ReadFile(ctx, reviewed, "sitemap.xml")
	check(err)
	fmt.Println(c.FileCount, slices.Contains(c.Diff.Added, "/fr/docs"), strings.Contains(string(xml), "https://example.org/help/fr/docs"))
	archive, err := p.Archive(ctx, reviewed)
	check(err)
	offline := cfg
	offline.Root, err = os.MkdirTemp(root, "offline-")
	check(err)
	q, err := site.Open(ctx, offline)
	check(err)
	rebuilt, err := q.Rebuild(ctx, archive, reviewed)
	check(err)
	fmt.Println(rebuilt.ID == reviewed, slices.Equal(c.Manifest.Files, rebuilt.Manifest.Files))
	_, err = p.Promote(ctx, reviewed, "")
	check(err)
	res := get(p, "GET", "/help/fr/docs", "")
	fmt.Println(res.Code, get(p, "HEAD", "/help/fr/docs", "").Code, get(p, "GET", "/help/fr/docs", res.Header().Get("ETag")).Code)
	other, err := site.Open(ctx, settings(root, "coffee", "https://example.net/learn", sheet+`<strong>{{.View.title}}</strong>`))
	check(err)
	check(other.Initialize(ctx))
	cafe, err := other.Build(ctx, input("Café", "strong{color:brown}"))
	check(err)
	_, err = other.Promote(ctx, cafe.ID, "")
	check(err)
	_, foreign := other.Verify(ctx, reviewed)
	_, reverse := p.Verify(ctx, cafe.ID)
	fmt.Println(foreign != nil, reverse != nil, strings.Contains(get(other, "GET", "/learn/fr/docs", "").Body.String(), "<strong>Café</strong>"))
	// Output:
	// 4 true true
	// true true
	// 200 200 304
	// true true true
}
