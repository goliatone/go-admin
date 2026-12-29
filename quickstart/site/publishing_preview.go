package site

import (
	"bytes"
	"context"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	pub "github.com/goliatone/go-admin/pkg/go-site"
	"github.com/goliatone/go-cms/generator"
	"github.com/google/uuid"
	"golang.org/x/net/html"
)

type previewWriter map[string][]byte

func (m previewWriter) WriteFile(ctx context.Context, key string, data []byte) (int, error) {
	m[key] = bytes.Clone(data)
	return len(data), ctx.Err()
}

type websiteFile struct {
	route, kind, name string
	data              []byte
}
type displayFiles struct {
	byKey map[string]websiteFile
	links map[string]string
}
type previewFiles struct {
	identity string
	expires  time.Time
	files    displayFiles
}

func newDisplay() displayFiles { return displayFiles{map[string]websiteFile{}, map[string]string{}} }
func (m displayFiles) add(f websiteFile, prefix string) string {
	key := prefix + pub.Digest([]byte(f.route))
	m.byKey[key] = f
	m.links[f.route] = key
	return key
}
func (m displayFiles) aliases(redirects map[string]string) {
	for from, to := range redirects {
		for n := 0; n <= len(redirects); n++ {
			if key := m.links[to]; key != "" {
				m.links[from] = key
				break
			}
			if to = redirects[to]; to == "" {
				break
			}
		}
	}
}

func privateHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Cache-Control", "private, no-store")
	h.Set("X-Robots-Tag", "noindex, nofollow")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	// Match the frame sandbox so Lax session cookies reach protected assets
	// and links. Never grant script execution in a same-origin preview.
	h.Set("Content-Security-Policy", "sandbox allow-same-origin; default-src 'none'; img-src 'self'; style-src 'self'; font-src 'self'; frame-ancestors 'self'; form-action 'none'; base-uri 'none'")
}

func (p *Publishing) preview(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	id, err := uuid.Parse(r.PathValue("entry"))
	n, e := strconv.Atoi(r.PathValue("revision"))
	locale := r.PathValue("locale")
	actor, ok := p.cfg.Principal(ctx)
	if err != nil || e != nil || n <= 0 || !ok || actor.Session == "" || !p.allowed(ctx, WebsitePreview, id) || !p.allowed(ctx, EntryRead, id) || !slices.Contains(p.cfg.Site.Locales, locale) {
		return ErrWebsiteDenied
	}
	prefix := fmt.Sprintf("%s%s/%s/%d/%s/files/", p.cfg.AdminRoot, PreviewPath, id, n, url.PathEscape(locale))
	identity := pub.Digest([]byte(p.scope + "|" + actor.ID.String() + "|" + actor.Session + "|" + prefix))
	key := r.PathValue("key")
	now := time.Now()
	p.mu.Lock()
	for token, f := range p.previews {
		if !now.Before(f.expires) {
			delete(p.previews, token)
		}
	}
	token, _, _ := strings.Cut(key, ".")
	cached, exists := p.previews[token]
	p.mu.Unlock()
	if key != "" {
		if !exists || cached.identity != identity {
			return ErrWebsiteDenied
		}
		return p.display(w, cached.files, key, prefix)
	}
	rev, _, err := p.revision(ctx, id)
	if err != nil {
		return err
	}
	if p.cfg.Types[rev.Type].Supporting || p.draftOnly(rev) {
		return ErrWebsiteDenied
	}
	if rev.Revision != n {
		return ErrWebsiteStale
	}
	in, err := p.plan(ctx, &rev, locale)
	if err != nil {
		return err
	}
	files := previewWriter{}
	plan := generator.Plan{BaseURL: p.cfg.Site.Scope.BaseURL, GeneratedAt: in.Cutoff, Targets: in.Targets, Workers: p.cfg.Site.Workers, RenderTimeout: p.cfg.Site.RenderTimeout}
	if _, err = generator.BuildPlan(ctx, plan, p.cfg.Site.Render, files); err != nil {
		return ErrWebsiteFailed
	}
	m := newDisplay()
	token = uuid.NewString()
	for _, target := range in.Targets {
		data := files[path.Join(strings.TrimPrefix(target.Path, "/"), "index.html")]
		k := m.add(websiteFile{route: target.Path, kind: "text/html; charset=utf-8", data: data}, token+".")
		if target.Key == id.String()+"/"+locale {
			key = k
		}
	}
	if key == "" {
		return ErrWebsiteInvalid
	}
	for _, a := range slices.Concat(in.Assets, in.HostFiles) {
		if m.links["/"+a.Path] != "" {
			return ErrWebsiteInvalid
		}
		m.add(websiteFile{route: "/" + a.Path, kind: a.MediaType, data: a.Data}, token+".")
	}
	m.aliases(in.Redirects)
	expires := now.Add(p.cfg.PreviewTTL)
	if !in.ExpiresAt.IsZero() && in.ExpiresAt.Before(expires) {
		expires = in.ExpiresAt
	}
	if !time.Now().Before(expires) {
		return ErrWebsiteStale
	}
	p.mu.Lock()
	if len(p.previews) >= 64 {
		p.mu.Unlock()
		return ErrWebsiteFailed
	}
	p.previews[token] = previewFiles{identity, expires, m}
	p.mu.Unlock()
	return p.display(w, m, key, prefix)
}

func candidateFiles(c pub.Candidate) displayFiles {
	m := newDisplay()
	for _, f := range c.Manifest.Files {
		if f.Page || safeWebsiteMedia(f.MediaType) {
			m.add(websiteFile{route: f.Route, kind: f.MediaType, name: f.Path}, "")
		}
	}
	m.aliases(c.Manifest.Redirects)
	return m
}
func (p *Publishing) candidateFile(w http.ResponseWriter, r *http.Request) error {
	if !p.allowed(r.Context(), WebsiteInspect, uuid.Nil) {
		return ErrWebsiteDenied
	}
	id, key := r.PathValue("id"), r.PathValue("key")
	c, err := p.publisher.Verify(r.Context(), id)
	if err != nil {
		return ErrWebsiteInvalid
	}
	m := candidateFiles(c)
	f, ok := m.byKey[key]
	if !ok {
		return ErrWebsiteInvalid
	}
	f.data, err = p.publisher.ReadFile(r.Context(), id, f.name)
	if err != nil {
		return ErrWebsiteFailed
	}
	m.byKey[key] = f
	return p.display(w, m, key, p.cfg.AdminRoot+BuildsPath+"/"+id+"/files/")
}
func (p *Publishing) display(w http.ResponseWriter, m displayFiles, key, prefix string) error {
	f, ok := m.byKey[key]
	if !ok {
		return ErrWebsiteInvalid
	}
	base, _ := url.Parse(p.cfg.Site.Scope.BaseURL)
	mount := base.Path
	base.Path += f.route
	rewrite := func(raw string) string {
		u, err := url.Parse(strings.TrimSpace(raw))
		if err != nil || u.User != nil || u.Opaque != "" || strings.ContainsAny(u.Path, "\\%") || u.RawPath != "" && u.RawPath != u.Path {
			return ""
		}
		dest := base.ResolveReference(u)
		route, ok := strings.CutPrefix(dest.Path, mount)
		if !ok || dest.Scheme != base.Scheme || dest.Host != base.Host || m.links[route] == "" {
			return ""
		}
		result := prefix + m.links[route]
		if dest.Fragment != "" {
			result += "#" + dest.EscapedFragment()
		}
		return result
	}
	data := f.data
	mt, _, _ := mime.ParseMediaType(f.kind)
	if mt == "text/html" {
		doc, err := html.Parse(bytes.NewReader(data))
		if err != nil {
			return ErrWebsiteInvalid
		}
		var drop []*html.Node
		for node := range doc.Descendants() {
			if node.Type != html.ElementNode {
				continue
			}
			switch node.Data {
			case "script", "iframe", "object", "embed", "base", "meta", "form", "style", "svg", "math":
				drop = append(drop, node)
				continue
			}
			attrs := node.Attr[:0]
			for _, a := range node.Attr {
				switch a.Key {
				case "href", "src", "poster":
					a.Val = rewrite(a.Val)
					if a.Val == "" {
						continue
					}
				case "srcset", "imagesrcset":
					var set []string
					for _, candidate := range strings.Split(a.Val, ",") {
						fields := strings.Fields(candidate)
						if len(fields) == 0 {
							continue
						}
						fields[0] = rewrite(fields[0])
						if fields[0] != "" {
							set = append(set, strings.Join(fields, " "))
						}
					}
					a.Val = strings.Join(set, ", ")
					if a.Val == "" {
						continue
					}
				case "hidden", "id", "class", "alt", "title", "width", "height", "rel", "lang", "dir", "role", "aria-label", "sizes", "media", "type":
				default:
					continue
				}
				attrs = append(attrs, a)
			}
			node.Attr = attrs
		}
		for _, node := range drop {
			node.Parent.RemoveChild(node)
		}
		var buf bytes.Buffer
		if html.Render(&buf, doc) != nil {
			return ErrWebsiteFailed
		}
		data = buf.Bytes()
	} else if mt == "text/css" {
		// Reject imports and complex CSS references rather than requesting public URLs.
		data = protectedCSS(data, rewrite)
	}
	w.Header().Set("Content-Type", f.kind)
	_, err := w.Write(data)
	return err
}

var cssURL = regexp.MustCompile(`(?i)url\(\s*['"]?([^'"()\s]+)['"]?\s*\)`)

func protectedCSS(data []byte, rewrite func(string) string) []byte {
	text := string(data)
	lower := strings.ToLower(text)
	if strings.ContainsAny(text, "@\\") || strings.Contains(lower, "/*") || strings.Contains(lower, "image-set") || strings.Contains(strings.ToLower(cssURL.ReplaceAllString(text, "")), "url") {
		return nil
	}
	return []byte(cssURL.ReplaceAllStringFunc(text, func(raw string) string {
		v := rewrite(cssURL.FindStringSubmatch(raw)[1])
		if v == "" {
			return "none"
		}
		return "url(" + strconv.Quote(v) + ")"
	}))
}

func checkedRenderer(render generator.PlanRenderer) generator.PlanRenderer {
	return func(ctx context.Context, page generator.PlanPage) ([]byte, error) {
		data, err := render(ctx, page)
		if err != nil {
			return nil, err
		}
		doc, err := html.Parse(bytes.NewReader(data))
		if err != nil {
			return nil, ErrWebsiteInvalid
		}
		base, err := url.Parse(page.URL)
		if err != nil {
			return nil, ErrWebsiteInvalid
		}
		for n := range doc.Descendants() {
			if n.Type != html.ElementNode {
				continue
			}
			for _, a := range n.Attr {
				switch a.Key {
				case "src", "poster", "srcset", "imagesrcset":
					for _, part := range strings.Split(a.Val, ",") {
						fields := strings.Fields(part)
						if len(fields) == 0 {
							return nil, ErrWebsiteInvalid
						}
						u, e := url.Parse(fields[0])
						if e != nil || u.User != nil || u.Opaque != "" || strings.Contains(fields[0], "\\") {
							return nil, ErrWebsiteInvalid
						}
						dest := base.ResolveReference(u)
						if dest.Scheme != base.Scheme || dest.Host != base.Host {
							return nil, ErrWebsiteInvalid
						}
					}
				}
			}
		}
		return data, nil
	}
}

type websiteHandler func(http.ResponseWriter, *http.Request) error

func protectedHandler(fn websiteHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		privateHeaders(w)
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			http.Error(w, "unsupported", 405)
			return
		}
		if err := fn(w, r); err != nil {
			e := websiteError(err)
			code := http.StatusBadRequest
			switch e {
			case ErrWebsiteDenied:
				code = 403
			case ErrWebsiteStale:
				code = 409
			case ErrWebsiteFailed:
				code = 500
			}
			http.Error(w, e.Error(), code)
		}
	}
}
func (p *Publishing) previewRoutes(mux *http.ServeMux) {
	route := "GET " + p.cfg.AdminRoot + PreviewPath + "/{entry}/{revision}/{locale}"
	mux.HandleFunc(route, protectedHandler(p.preview))
	mux.HandleFunc(route+"/files/{key}", protectedHandler(p.preview))
}
