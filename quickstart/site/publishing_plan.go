package site

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/goliatone/go-admin/admin"
	pub "github.com/goliatone/go-admin/pkg/go-site"
	cms "github.com/goliatone/go-cms"
	"github.com/goliatone/go-cms/generator"
	"github.com/google/uuid"
)

func openScopedPublisher(ctx context.Context, c PublishingConfig, key string) (*pub.Publisher, error) {
	cfg := c.Site
	if !filepath.IsAbs(cfg.Root) {
		return nil, ErrWebsiteInvalid
	}
	cfg.Root = filepath.Join(cfg.Root, key)
	if err := os.Mkdir(cfg.Root, 0700); err != nil && !os.IsExist(err) {
		return nil, err
	}
	return pub.Open(ctx, cfg)
}

// Initialize is only for trusted host bootstrap on a new local site.
func (p *Publishing) Initialize(ctx context.Context) error { return p.publisher.Initialize(ctx) }
func (p *Publishing) ReadPublic(ctx context.Context, escapedPath string) (pub.Resource, error) {
	return p.publisher.Read(ctx, escapedPath)
}

func validWebsiteRoute(s string) bool {
	return s == "/" || s != "" && s != "." && s != "/." && fs.ValidPath(strings.TrimPrefix(s, "/")) && !strings.ContainsAny(s, "?#%:\\") && strings.IndexFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) < 0
}
func safeWebsiteMedia(mt string) bool {
	kind, _, e := mime.ParseMediaType(mt)
	if e != nil {
		return false
	}
	switch kind {
	case "image/png", "image/jpeg", "image/webp", "image/gif", "image/avif", "text/css", "application/json", "font/woff", "font/woff2", "text/plain":
		return true
	}
	return false
}

func (p *Publishing) plan(ctx context.Context, draft *WebsiteRevision, locale string) (pub.BuildInput, error) {
	return p.planForAttempt(ctx, draft, locale, nil)
}
func (p *Publishing) planForAttempt(ctx context.Context, draft *WebsiteRevision, locale string, receipt *websiteReceipt) (pub.BuildInput, error) {
	var in pub.BuildInput
	req := p.cfg.Publication
	req.Cutoff = time.Now().UTC()
	snap, err := p.cfg.CMS.ExportPublished(ctx, req)
	if err != nil {
		return in, ErrWebsiteFailed
	}
	sc := req.Scope
	if snap == nil || snap.EnvironmentID != sc.EnvironmentID || snap.Site != sc.Site || snap.Channel != sc.Channel || !snap.Cutoff.Equal(req.Cutoff) {
		return in, ErrWebsiteInvalid
	}
	if draft != nil {
		if err := overlayDraft(ctx, req, snap, *draft, locale); err != nil {
			return in, err
		}
	}
	in = pub.BuildInput{Cutoff: snap.Cutoff, ExpiresAt: snap.ExpiresAt, Sitemap: true, Robots: true, Assets: slices.Clone(p.cfg.Assets), Redirects: p.cfg.Redirects, Retirements: p.cfg.Retirements}
	for id, data := range snap.Media {
		a, ok := p.cfg.Media[id]
		if !ok || a.SHA256 != pub.Digest(data) {
			return in, ErrWebsiteInvalid
		}
		a.Data = data
		in.Assets = append(in.Assets, a)
	}
	paths := map[string]bool{}
	for _, v := range snap.Entries {
		if !slices.Contains(sc.ContentTypes, v.TypeID) || v.Revision < 1 || !slices.Contains(req.Locales, v.Locale) || v.ResolvedLocale != v.Locale && !slices.Contains(req.Fallbacks[v.Locale], v.ResolvedLocale) {
			return in, ErrWebsiteInvalid
		}
		typ := p.cfg.Types[v.TypeID]
		if typ.Supporting {
			continue
		}
		var data map[string]any
		if json.Unmarshal(v.Data, &data) != nil || data == nil {
			return in, ErrWebsiteInvalid
		}
		raw, _ := data["path"].(string)
		slug, _ := data["slug"].(string)
		if raw != "" && (!strings.HasPrefix(raw, "/") || !validWebsiteRoute(raw)) || raw == "" && (!validWebsiteRoute(slug) || strings.Contains(slug, "/")) {
			return in, ErrWebsiteInvalid
		}
		if raw == "/" && !typ.Home {
			return in, ErrWebsiteInvalid
		}
		record := admin.CMSContent{ID: v.ID.String(), Slug: slug, Locale: v.Locale, ResolvedLocale: v.ResolvedLocale, ContentTypeSlug: typ.Delivery.Slug, Data: map[string]any{"path": raw}}
		result, e := ResolveContentDeliveryPath(ctx, ContentDeliveryPathInput{SiteConfig: p.cfg.Delivery, Content: record, ContentType: typ.Delivery, Locale: v.Locale, ContentChannel: sc.Channel, IncludeLocale: true})
		route := result.PublicPath
		if e != nil || !result.PublicRoutable || !validWebsiteRoute(route) || !strings.HasPrefix(route, "/") || result.CanonicalPath == "/" && !typ.Home || paths[route] {
			return in, ErrWebsiteInvalid
		}
		base, _ := url.Parse(p.cfg.Site.Scope.BaseURL)
		full := base.Path + route
		if _, found := p.cfg.Site.HostRoutes[full]; found {
			return in, ErrWebsiteInvalid
		}
		for _, prefix := range p.cfg.Site.Reserved {
			if full == prefix || strings.HasPrefix(full, prefix+"/") {
				return in, ErrWebsiteInvalid
			}
		}
		paths[route] = true
		data["resolved_locale"] = v.ResolvedLocale
		view, e := json.Marshal(data)
		if e != nil {
			return in, ErrWebsiteInvalid
		}
		in.Targets = append(in.Targets, generator.PlanTarget{Key: fmt.Sprintf("%s/%s", v.ID, v.Locale), Path: route, Locale: v.Locale, Template: typ.Template, Indexable: true, View: view})
	}
	if draft != nil && p.cfg.PreparePreview != nil {
		if err := p.cfg.PreparePreview(ctx, snap, &in, *draft); err != nil {
			return in, websiteError(err)
		}
	} else {
		if p.cfg.PrepareWithReport != nil {
			var report map[string]string
			report, err = p.cfg.PrepareWithReport(ctx, snap, &in)
			if err == nil && receipt != nil {
				receipt.Inventory = report
			}
		} else if p.cfg.Prepare != nil {
			err = p.cfg.Prepare(ctx, snap, &in)
		}
		if e := err; e != nil {
			if errors.Is(e, context.Canceled) || errors.Is(e, context.DeadlineExceeded) {
				return in, e
			}
			return in, ErrWebsiteInvalid
		}
	}
	if draft != nil {
		in.Assets = slices.DeleteFunc(in.Assets, func(a pub.Asset) bool { return a.MediaType == "text/javascript" })
	}
	for _, a := range slices.Concat(in.Assets, in.HostFiles) {
		// Only allow immutable, host-pinned scripts in public builds.
		script := draft == nil && a.MediaType == "text/javascript" && a.Immutable && strings.HasSuffix(a.Path, ".js") && slices.ContainsFunc(p.cfg.Assets, func(pin pub.Asset) bool {
			return pin.Path == a.Path && pin.SHA256 == a.SHA256 && pin.MediaType == a.MediaType
		})
		if (!script && !safeWebsiteMedia(a.MediaType)) || !validWebsiteRoute(a.Path) || a.SHA256 != pub.Digest(a.Data) || strings.HasPrefix(a.Path, "/") {
			return in, ErrWebsiteInvalid
		}
	}
	return in, nil
}

// ExportPublished loads only media referenced by published values. Resolve
// additional references against the same pins in the private preview copy.
func previewMedia(ctx context.Context, req cms.PublicationRequest, s *cms.PublishedSnapshot, ref cms.PublicationRef) (bool, error) {
	pin, ok := req.Scope.Media[ref.ID]
	if !ok || ref.ID == uuid.Nil || pin.Load == nil || (!pin.ExpiresAt.IsZero() && !req.Cutoff.Before(pin.ExpiresAt)) {
		return false, nil
	}
	if _, loaded := s.Media[ref.ID]; loaded {
		return true, nil
	}
	data, err := pin.Load(ctx)
	if ref.Optional && errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, ErrWebsiteFailed
	}
	if pub.Digest(data) != pin.SHA256 {
		return false, ErrWebsiteInvalid
	}
	if s.Media == nil {
		s.Media = make(map[uuid.UUID][]byte)
	}
	s.Media[ref.ID] = slices.Clone(data)
	if !pin.ExpiresAt.IsZero() && (s.ExpiresAt.IsZero() || pin.ExpiresAt.Before(s.ExpiresAt)) {
		s.ExpiresAt = pin.ExpiresAt.UTC()
	}
	return true, nil
}

func overlayDraft(ctx context.Context, req cms.PublicationRequest, s *cms.PublishedSnapshot, r WebsiteRevision, locale string) error {
	for _, code := range append([]string{locale}, req.Fallbacks[locale]...) {
		for _, t := range r.Snapshot.Translations {
			if t.Locale != code {
				continue
			}
			view, ok, e := req.Scope.Project(cms.PublicationSource{Kind: "content", ID: r.Entry, TypeID: r.Type, Locale: locale, ResolvedLocale: code, Title: t.Title, Fields: t.Content, Metadata: r.Snapshot.Metadata, Configuration: r.Snapshot.Fields})
			if e != nil || !ok {
				return ErrWebsiteInvalid
			}
			for name, ref := range view.Links {
				found := false
				for _, value := range slices.Concat(s.Entries, s.Dependencies) {
					if ref.Kind == value.Kind && ref.ID == value.ID && value.Locale == locale {
						found = true
						break
					}
				}
				if ref.Kind == "media" {
					found, e = previewMedia(ctx, req, s, ref)
					if e != nil {
						return e
					}
				}
				if !found {
					if !ref.Optional {
						return ErrWebsiteInvalid
					}
					delete(view.Links, name)
				}
			}
			data, e := json.Marshal(view.Fields)
			if e != nil {
				return ErrWebsiteInvalid
			}
			s.Entries = slices.DeleteFunc(s.Entries, func(v cms.PublishedValue) bool { return v.ID == r.Entry && v.Locale == locale })
			s.Entries = append(s.Entries, cms.PublishedValue{Kind: "content", ID: r.Entry, TypeID: r.Type, Locale: locale, ResolvedLocale: code, Revision: r.Revision, Data: data, Links: view.Links})
			return nil
		}
	}
	return ErrWebsiteInvalid
}
