package site

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/goliatone/go-admin/admin"
	pub "github.com/goliatone/go-admin/pkg/go-site"
	cms "github.com/goliatone/go-cms"
	"github.com/goliatone/go-cms/content"
	"github.com/goliatone/go-cms/environments"
	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
)

type reviewStore struct {
	mu      sync.Mutex
	pending map[string]bool
}

func (*reviewStore) Validate(_ context.Context, _ string, r WebsiteRevision) error {
	if len(r.Snapshot.Translations) == 0 {
		return ErrWebsiteInvalid
	}
	return nil
}
func (*reviewStore) RequiresApproval(context.Context, WebsiteRevision) bool { return true }
func (s *reviewStore) Submit(_ context.Context, r WebsiteRevision) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending[r.Expected] = true
	return nil
}
func (s *reviewStore) Submitted(_ context.Context, r WebsiteRevision) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pending[r.Expected], nil
}
func (*reviewStore) Committed(context.Context, string, WebsiteRevision) {}

type pubSession struct{}
type pubActor struct {
	WebsitePrincipal
	deny string
}

func webcheck(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

type publicationFixture struct {
	p      *Publishing
	cfg    PublishingConfig
	panel  *admin.Panel
	ac     admin.AdminContext
	db     *bun.DB
	audits *[]WebsiteAudit
}

func newPublicationFixture(t *testing.T) publicationFixture {
	t.Helper()
	ctx := t.Context()
	raw, e := sql.Open("sqlite3", filepath.Join(t.TempDir(), "site.db")+"?_journal_mode=WAL")
	webcheck(t, e)
	db := bun.NewDB(raw, sqlitedialect.New())
	t.Cleanup(func() { webcheck(t, db.Close()) })
	for _, model := range []any{new(environments.Environment), new(content.Locale), new(content.ContentType), new(content.Content), new(content.ContentVersion), new(content.ContentTranslation)} {
		_, e = db.ExecContext(ctx, strings.ReplaceAll(db.NewCreateTable().Model(model).String(), "::jsonb", ""))
		webcheck(t, e)
	}
	env, typ := uuid.New(), uuid.New()
	for _, v := range []any{&environments.Environment{ID: env, Key: "live", Name: "Live", IsActive: true}, &content.Locale{ID: uuid.New(), Code: "en", Display: "English", IsActive: true, IsDefault: true}, &content.Locale{ID: uuid.New(), Code: "fr", Display: "French", IsActive: true}, &content.ContentType{ID: typ, EnvironmentID: env, Slug: "guide", Status: "published", Name: "Guide", Schema: map[string]any{"type": "object"}}} {
		_, e = db.NewInsert().Model(v).Exec(ctx)
		webcheck(t, e)
	}
	settings := cms.DefaultConfig()
	settings.Features.Versioning = true
	module, e := cms.New(settings, cms.WithBunDB(db))
	webcheck(t, e)
	panel := &admin.Panel{}
	enabled := true
	h := pub.Digest([]byte("test"))
	var mu sync.Mutex
	var events []WebsiteAudit
	cfg := PublishingConfig{AdminRoot: "/ops", CMS: module, Workflow: &reviewStore{pending: map[string]bool{}},
		Publication: cms.PublicationRequest{Scope: cms.PublicationScope{Site: "test", Channel: "live", EnvironmentID: env, ContentTypes: []uuid.UUID{typ}, Project: func(v cms.PublicationSource) (cms.PublicationView, bool, error) {
			return cms.PublicationView{Fields: map[string]any{"title": v.Title, "slug": v.Fields["slug"], "path": v.Fields["path"], "body": v.Fields["body"], "image": v.Fields["image"], "related": v.Fields["related"]}}, true, nil
		}}, Locales: []string{"fr"}, Fallbacks: map[string][]string{"fr": {"en"}}},
		Site:     pub.Config{Scope: pub.Scope{Site: "test", Channel: "live", BaseURL: "https://example.org/help"}, Root: t.TempDir(), Render: ExampleWebsiteRenderer, Mode: pub.Local, Locales: []string{"fr"}, Versions: pub.Versions{Schema: h, Configuration: h, Theme: h, Renderer: h}},
		Types:    map[uuid.UUID]WebsiteType{typ: {Template: "guide", Panel: panel, Delivery: testDeliveryPathContentType(typ.String(), "guide", "page", "", "")}},
		Delivery: ResolveSiteConfig(admin.Config{DefaultLocale: "en"}, SiteConfig{SupportedLocales: []string{"en", "fr"}, LocalePrefixMode: LocalePrefixAlways, Features: SiteFeatures{EnableI18N: &enabled}}),
		Principal: func(ctx context.Context) (WebsitePrincipal, bool) {
			a, ok := ctx.Value(pubSession{}).(pubActor)
			return a.WebsitePrincipal, ok
		},
		Allow: func(ctx context.Context, perm string, id uuid.UUID) bool {
			a, ok := ctx.Value(pubSession{}).(pubActor)
			return ok && a.deny != perm
		},
		CheckWrite: func(r *http.Request) bool {
			return r.FormValue("csrf") == "ok" && r.Header.Get("Origin") == "https://example.org"
		},
		Audit: func(_ context.Context, a WebsiteAudit) { mu.Lock(); defer mu.Unlock(); events = append(events, a) },
	}
	logo := []byte("image")
	cfg.Assets = []pub.Asset{{Path: "logo.png", Data: logo, MediaType: "image/png", SHA256: pub.Digest(logo)}}
	p, e := OpenPublishing(ctx, cfg)
	webcheck(t, e)
	webcheck(t, p.BindPanels())
	ac := admin.AdminContext{Context: context.WithValue(ctx, pubSession{}, pubActor{WebsitePrincipal{uuid.New(), "one"}, ""}), Locale: "fr"}
	return publicationFixture{p, cfg, panel, ac, db, &events}
}
func draftPayload(title, slug string, previous map[string]any) map[string]any {
	tr := content.ContentVersionTranslationSnapshot{Locale: "en", Title: title, Content: map[string]any{"body": title, "private": "secret", "path": "/" + slug, "image": "/help/logo.png", "related": "/help/fr/other#start"}}
	return map[string]any{"slug": slug, "snapshot": content.ContentVersionSnapshot{Translations: []content.ContentVersionTranslationSnapshot{tr}}, "expected": previous["expected"], "revision": previous["revision"]}
}
func (f publicationFixture) publish(t *testing.T, slug string) map[string]any {
	t.Helper()
	row, e := f.panel.Create(f.ac, draftPayload("Initial", slug, nil))
	webcheck(t, e)
	id := websiteField[string](t, row, "id")
	row, e = f.panel.Update(f.ac, id, draftPayload("Published "+slug, slug, row))
	webcheck(t, e)
	row, e = f.panel.RunAction(f.ac, "submit", row, []string{id})
	webcheck(t, e)
	row, e = f.panel.RunAction(f.ac, "publish", row, []string{id})
	webcheck(t, e)
	return row
}
func TestWebsiteEditorial(t *testing.T) {
	f := newPublicationFixture(t)
	f.publish(t, "other")
	row := f.publish(t, "guide")
	id := websiteField[string](t, row, "id")
	older := row
	draft, e := f.panel.Update(f.ac, id, draftPayload("Private", "new", row))
	webcheck(t, e)
	if draft["revision"] == older["revision"] {
		t.Fatal("version did not advance")
	}
	second := f.ac
	second.Context = context.WithValue(t.Context(), pubSession{}, pubActor{WebsitePrincipal{uuid.New(), "two"}, ""})
	for _, op := range []string{"publish", "unpublish"} {
		if _, e = f.panel.RunAction(second, op, older, []string{id}); !errors.Is(e, ErrWebsiteStale) {
			t.Fatal("stale", op, e)
		}
	}
	if _, e = f.panel.RunAction(f.ac, "publish", draft, []string{id}); e == nil {
		t.Fatal("skipped review")
	}
	if _, e = f.panel.Update(f.ac, id, map[string]any{"status": "published"}); e == nil {
		t.Fatal("generic update")
	}
	if e = f.panel.RunBulkAction(f.ac, "publish", nil, []string{id}); e == nil {
		t.Fatal("bulk")
	}
	if _, e = f.panel.RunAction(f.ac, "create_translation", nil, []string{id}); e == nil {
		t.Fatal("translation")
	}
	denied := second
	denied.Context = context.WithValue(t.Context(), pubSession{}, pubActor{WebsitePrincipal{uuid.New(), "three"}, EntryEdit})
	if _, e = f.panel.Update(denied, id, draftPayload("No", "no", draft)); e == nil {
		t.Fatal("unauthorized edit")
	}
	draft, e = f.panel.RunAction(f.ac, "submit", draft, []string{id})
	webcheck(t, e)
	in, e := f.p.plan(f.ac.Context, nil, "")
	webcheck(t, e)
	if len(in.Targets) != 2 {
		t.Fatal(in.Targets)
	}
	for _, target := range in.Targets {
		if strings.Contains(string(target.View), "Private") || strings.Contains(string(target.View), "secret") || target.Path == "/fr/new" || !strings.Contains(string(target.View), `"resolved_locale":"en"`) {
			t.Fatal("draft or projection leak", target.Path)
		}
	}
	preview := fmt.Sprintf("/ops/website/preview/%s/%v/fr", id, draft["revision"])
	get := func(c context.Context, route string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(c, "GET", route, nil)
		mux := http.NewServeMux()
		f.p.previewRoutes(mux)
		mux.ServeHTTP(w, req)
		return w
	}
	w := get(f.ac.Context, preview)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Private") || !strings.Contains(w.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatal(w.Code, w.Body.String())
	}
	links := regexp.MustCompile(`(?:href|src)="([^"#]+)`).FindAllStringSubmatch(w.Body.String(), -1)
	if len(links) != 2 {
		t.Fatal(w.Body.String())
	}
	for _, link := range links {
		if !strings.HasPrefix(link[1], preview+"/files/") || get(f.ac.Context, link[1]).Code != 200 || get(second.Context, link[1]).Code == 200 {
			t.Fatal(link)
		}
		if denied := get(t.Context(), link[1]); denied.Code == 200 || !strings.Contains(denied.Header().Get("Cache-Control"), "no-store") {
			t.Fatal("unprotected")
		}
	}
	for k, v := range f.p.previews {
		v.expires = time.Now().Add(-time.Second)
		f.p.previews[k] = v
	}
	if get(f.ac.Context, links[0][1]).Code == 200 {
		t.Fatal("expired display")
	}
	_, e = f.panel.RunAction(f.ac, "unpublish", draft, []string{id})
	webcheck(t, e)
	in, e = f.p.plan(f.ac.Context, nil, "")
	webcheck(t, e)
	if len(in.Targets) != 1 {
		t.Fatal("withdrawal")
	}
}

func TestWebsiteRecoveryAndRoutes(t *testing.T) {
	f := newPublicationFixture(t)
	ctx := f.ac.Context
	row, e := f.panel.Create(f.ac, draftPayload("Legacy", "legacy", nil))
	webcheck(t, e)
	id := websiteField[string](t, row, "id")
	_, e = f.db.ExecContext(ctx, "UPDATE contents SET status='published', published_version=NULL WHERE id=?", id)
	webcheck(t, e)
	if _, e = f.p.plan(ctx, nil, ""); e == nil {
		t.Fatal("legacy record exported")
	}
	row, e = f.panel.Get(f.ac, id)
	webcheck(t, e)
	if !websiteField[WebsiteView](t, row, "website").Legacy {
		t.Fatal("missing recovery hint")
	}
	row, e = f.panel.Update(f.ac, id, draftPayload("Repaired", "legacy", row))
	webcheck(t, e)
	row, e = f.panel.RunAction(f.ac, "submit", row, []string{id})
	webcheck(t, e)
	row, e = f.panel.RunAction(f.ac, "publish", row, []string{id})
	webcheck(t, e)
	in, e := f.p.plan(ctx, nil, "")
	webcheck(t, e)
	if len(in.Targets) != 1 || in.Targets[0].Path != "/fr/legacy" {
		t.Fatal("republish")
	}
	bad := draftPayload("bad", "bad", row)
	s := websiteField[content.ContentVersionSnapshot](t, bad, "snapshot")
	delete(s.Translations[0].Content, "path")
	row, e = f.panel.Update(f.ac, id, bad)
	webcheck(t, e)
	rev, _, e := f.p.revision(ctx, uuid.MustParse(id))
	webcheck(t, e)
	if _, e = f.p.plan(ctx, &rev, "fr"); e == nil {
		t.Fatal("missing route")
	}
	bad = draftPayload("bad", "bad", row)
	s = websiteField[content.ContentVersionSnapshot](t, bad, "snapshot")
	s.Translations[0].Content["image"] = "https://outside.invalid/tracker"
	row, e = f.panel.Update(f.ac, id, bad)
	webcheck(t, e)
	mux := http.NewServeMux()
	f.p.previewRoutes(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequestWithContext(ctx, "GET", websiteField[WebsiteView](t, row, "website").PreviewURL, nil))
	if w.Code == 200 {
		t.Fatal("external image")
	}
}

// A single-locale form must not overwrite the unrendered translations.
func TestWebsiteLocaleEdit(t *testing.T) {
	f := newPublicationFixture(t)
	row := f.publish(t, "guide")
	form := map[string]any{"revision": row["revision"], "expected": row["expected"], "editor_fields": map[string]any{"title": "Guide FR", "path": "/guide", "body": "Bonjour"}}
	saved, e := f.panel.Update(f.ac, websiteField[string](t, row, "id"), form)
	webcheck(t, e)
	translations := websiteField[content.ContentVersionSnapshot](t, saved, "snapshot").Translations
	if len(translations) != 2 || saved["title"] != "Guide FR" {
		t.Fatal("lost translation", translations)
	}
	en := f.ac
	en.Locale = "en"
	again, e := f.panel.Get(en, websiteField[string](t, row, "id"))
	webcheck(t, e)
	if again["title"] != "Published guide" {
		t.Fatal("overwrote original locale", again["title"])
	}
	if _, e = f.panel.Update(f.ac, websiteField[string](t, row, "id"), form); !errors.Is(e, admin.ErrEditorialConflict) {
		t.Fatal("missed conflict", e)
	}
}

func TestWebsitePanelRefresh(t *testing.T) {
	f := newPublicationFixture(t)
	ctx := f.ac.Context
	adm, e := admin.New(admin.Config{BasePath: "/ops", Title: "Example", DefaultLocale: "en"}, admin.Dependencies{})
	webcheck(t, e)
	factory := admin.NewDynamicPanelFactory(adm)
	cfg := f.cfg
	id := cfg.Publication.Scope.ContentTypes[0]
	def := cfg.Types[id]
	typ := admin.CMSContentType{ID: id.String(), Name: "Guide", Slug: "guide", Status: "active", Schema: map[string]any{"type": "object", "properties": map[string]any{"title": map[string]any{"type": "string"}}}, Capabilities: map[string]any{"panel_slug": "guides"}}
	panel, e := factory.CreatePanelFromContentType(ctx, &typ)
	webcheck(t, e)
	def.Panel = panel
	cfg.Types[id] = def
	p, e := OpenPublishing(ctx, cfg)
	webcheck(t, e)
	webcheck(t, p.BindPanels())
	before, ok := adm.Registry().Panel("guides")
	if !ok || before == nil || !before.HasEditorialBinding() {
		t.Fatal("expected opt-in panel")
	}
	typ.Name = "Updated guide"
	webcheck(t, factory.RefreshPanel(ctx, &typ))
	current, ok := adm.Registry().Panel("guides")
	if !ok || current == nil {
		t.Fatal("expected refreshed panel")
	}
	if current == before || !current.HasEditorialBinding() {
		t.Fatal("refresh lost the editorial binding")
	}
	if err := current.BindEditorial(websitePanel{p, id}); err == nil {
		t.Fatal("duplicate binding accepted")
	}
	typ.Channel = "staging"
	typ.Capabilities = map[string]any{"panel_slug": "staging-guides"}
	other, e := factory.CreatePanelFromContentType(ctx, &typ)
	webcheck(t, e)
	if other.HasEditorialBinding() {
		t.Fatal("binding leaked across environments")
	}
}

// The schema validates translation fields independently of the CMS columns.
func TestWebsiteRequiredFormFields(t *testing.T) {
	f := newPublicationFixture(t)
	f.ac.Locale = "en"
	ctx := f.ac.Context
	schema := map[string]any{"type": "object", "properties": map[string]any{"title": map[string]any{"type": "string"}, "slug": map[string]any{"type": "string"}}, "required": []any{"title", "slug"}}
	_, e := f.db.NewUpdate().Model(&content.ContentType{ID: f.cfg.Publication.Scope.ContentTypes[0], Schema: schema}).Column("schema").WherePK().Exec(ctx)
	webcheck(t, e)
	row, e := f.panel.Create(f.ac, map[string]any{"slug": "entry", "editor_fields": map[string]any{"title": "Entry", "slug": "entry"}})
	webcheck(t, e)
	id := websiteField[string](t, row, "id")
	row, e = f.panel.Update(f.ac, id, map[string]any{"expected": row["expected"], "revision": row["revision"], "editor_fields": map[string]any{"title": "Edited"}})
	webcheck(t, e)
	fields := websiteField[map[string]any](t, row, "content")
	if fields["title"] != "Edited" || fields["slug"] != "entry" {
		t.Fatal(fields)
	}
	r, _, e := f.p.revision(ctx, uuid.MustParse(id))
	webcheck(t, e)
	preview, e := f.p.plan(ctx, &r, "fr")
	webcheck(t, e)
	_, e = f.panel.RunAction(f.ac, "submit", row, []string{id})
	webcheck(t, e)
	_, e = f.panel.RunAction(f.ac, "publish", row, []string{id})
	webcheck(t, e)
	out, e := f.p.plan(ctx, nil, "")
	webcheck(t, e)
	if len(preview.Targets) != 1 || len(out.Targets) != 1 || preview.Targets[0].Path != out.Targets[0].Path || !strings.HasSuffix(out.Targets[0].Path, "/entry") {
		t.Fatal(preview.Targets, out.Targets)
	}
}

func TestWebsiteCommitOutcome(t *testing.T) {
	f := newPublicationFixture(t)
	ctx := f.ac.Context
	actor, _ := f.cfg.Principal(ctx)
	denied := f.ac
	denied.Context = context.WithValue(ctx, pubSession{}, pubActor{actor, EntryRead})
	payload := draftPayload("Example", "example", nil)
	_, e := f.panel.Create(denied, payload)
	if !errors.Is(e, ErrWebsiteDenied) {
		t.Fatal(e)
	}
	count, err := f.db.NewSelect().Model((*content.Content)(nil)).Count(ctx)
	webcheck(t, err)
	if count != 0 || (*f.audits)[0].Outcome != "denied" {
		t.Fatal("denied create committed")
	}
	// Collection access succeeds, but the actor cannot read the new entry.
	f.p.cfg.Allow = func(_ context.Context, perm string, id uuid.UUID) bool { return perm != EntryRead || id == uuid.Nil }
	result, e := f.panel.Create(f.ac, payload)
	webcheck(t, e)
	count, err = f.db.NewSelect().Model((*content.Content)(nil)).Count(ctx)
	webcheck(t, err)
	event := (*f.audits)[len(*f.audits)-1]
	if count != 1 || event.Outcome != "committed" || event.Entry == "" || result["refresh_required"] != true || result["committed"] != true || len(result) != 2 {
		t.Fatal(event, result, count)
	}
}

// The schema allows no empty text and no null for a number, nor for a summary that
// has a length.
func TestWebsiteEmptiedFields(t *testing.T) {
	f := newPublicationFixture(t)
	f.ac.Locale = "en"
	text := map[string]any{"type": "string"}
	schema := map[string]any{"type": "object", "properties": map[string]any{"title": text, "note": text, "count": map[string]any{"type": "integer"}, "summary": map[string]any{"type": "string", "minLength": 3}}}
	_, e := f.db.NewUpdate().Model(&content.ContentType{ID: f.cfg.Publication.Scope.ContentTypes[0], Schema: schema}).Column("schema").WherePK().Exec(f.ac.Context)
	webcheck(t, e)
	row, e := f.panel.Create(f.ac, map[string]any{"slug": "entry", "editor_fields": map[string]any{"title": "Entry", "note": "A", "count": 3, "summary": "Short"}})
	webcheck(t, e)
	if row["summary"] != "Short" {
		t.Fatal(row)
	}
	row, e = f.panel.Update(f.ac, websiteField[string](t, row, "id"), map[string]any{"expected": row["expected"], "revision": row["revision"], "editor_fields": map[string]any{"title": "Entry", "count": nil, "summary": nil}})
	webcheck(t, e)
	fields := websiteField[map[string]any](t, row, "content")
	_, hasCount := fields["count"]
	_, hasSummary := fields["summary"]
	if hasCount || hasSummary || row["summary"] != nil || fields["note"] != "A" {
		t.Fatal(fields, row["summary"])
	}
}

func TestWebsiteDraftMedia(t *testing.T) {
	f := newPublicationFixture(t)
	ctx := f.ac.Context
	row := f.publish(t, "guide")
	id := websiteField[string](t, row, "id")
	row, e := f.panel.Update(f.ac, id, draftPayload("Next", "guide", row))
	webcheck(t, e)
	cfg := f.cfg
	media := uuid.New()
	data := []byte("pinned")
	h := pub.Digest(data)
	expiry := time.Now().Add(time.Minute).UTC()
	cfg.Publication.Scope.Media = map[uuid.UUID]cms.PublicationMedia{media: {ExpiresAt: expiry, SHA256: h, Load: func(context.Context) ([]byte, error) { return data, nil }}}
	cfg.Media = map[uuid.UUID]pub.Asset{media: {Path: "new.png", MediaType: "image/png", SHA256: h}}
	project := cfg.Publication.Scope.Project
	cfg.Publication.Scope.Project = func(src cms.PublicationSource) (cms.PublicationView, bool, error) {
		v, ok, projectErr := project(src)
		if src.Title == "Next" {
			v.Links = map[string]cms.PublicationRef{"image": {Kind: "media", ID: media}}
			v.Fields["image"] = "/help/new.png"
		}
		return v, ok, projectErr
	}
	p, e := OpenPublishing(ctx, cfg)
	webcheck(t, e)
	r, _, e := p.revision(ctx, uuid.MustParse(id))
	webcheck(t, e)
	in, e := p.plan(ctx, &r, "fr")
	webcheck(t, e)
	if len(in.Assets) != 2 || !in.ExpiresAt.Equal(expiry) {
		t.Fatal(in.Assets, in.ExpiresAt)
	}
	ordinary, e := p.plan(ctx, nil, "")
	webcheck(t, e)
	if len(ordinary.Assets) != 1 {
		t.Fatal("draft image leaked")
	}
	pin := cfg.Publication.Scope.Media[media]
	bad := pin
	bad.SHA256 = pub.Digest([]byte("different"))
	cfg.Publication.Scope.Media[media] = bad
	if _, e = p.plan(ctx, &r, "fr"); e == nil {
		t.Fatal("accepted changed pin")
	}
	bad = pin
	bad.ExpiresAt = time.Now().Add(-time.Minute)
	cfg.Publication.Scope.Media[media] = bad
	if _, e = p.plan(ctx, &r, "fr"); e == nil {
		t.Fatal("accepted expired asset")
	}
	cfg.Publication.Scope.Media[media] = pin
	_, e = f.panel.RunAction(f.ac, "submit", row, []string{id})
	webcheck(t, e)
	_, e = f.panel.RunAction(f.ac, "publish", row, []string{id})
	webcheck(t, e)
	plan, e := p.plan(ctx, nil, "")
	webcheck(t, e)
	if len(plan.Assets) != 2 {
		t.Fatal("published asset missing")
	}
}

func websiteField[T any](t *testing.T, row map[string]any, key string) T {
	t.Helper()
	v, ok := row[key].(T)
	if !ok {
		t.Fatalf("unexpected %s type %T", key, row[key])
	}
	return v
}
