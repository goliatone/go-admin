package site

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/goliatone/go-admin/admin"
	pub "github.com/goliatone/go-admin/pkg/go-site"
	"github.com/goliatone/go-cms/content"
	"github.com/google/uuid"
)

type Publishing struct {
	cfg       PublishingConfig
	publisher *pub.Publisher
	editor    content.EditorialService
	scope     string
	mu        sync.Mutex
	previews  map[string]previewFiles
}

// OpenPublishing does not initialize or activate a site. The host explicitly
// initializes a new local root with go-site before the first publication.
func OpenPublishing(ctx context.Context, c PublishingConfig) (*Publishing, error) {
	scope := c.Publication.Scope
	if !validPublicationConfig(c) {
		return nil, ErrWebsiteInvalid
	}
	c.AdminRoot = strings.TrimSuffix(c.AdminRoot, "/")
	if c.AdminRoot != "" && (path.Clean(c.AdminRoot) != c.AdminRoot || !strings.HasPrefix(c.AdminRoot, "/") || strings.ContainsAny(c.AdminRoot, "?#%{}\\ ")) {
		return nil, ErrWebsiteInvalid
	}
	if !validPublicationTypes(c) {
		return nil, ErrWebsiteInvalid
	}
	if c.Timeout <= 0 {
		c.Timeout = time.Minute
	}
	if c.PreviewTTL <= 0 || c.PreviewTTL > 10*time.Minute {
		c.PreviewTTL = 5 * time.Minute
	}
	editor, ok := c.CMS.Content().(content.EditorialService)
	if !ok {
		return nil, ErrWebsiteUnsupported
	}
	if c.Site.Render == nil {
		return nil, ErrWebsiteInvalid
	}
	c.Site.Render = checkedRenderer(c.Site.Render)
	data, err := json.Marshal([]any{c.Site.Scope, scope.EnvironmentID})
	if err != nil {
		return nil, ErrWebsiteInvalid
	}
	key := pub.Digest(data)
	// Keep candidates in separate environments even if a host shares the parent directory.
	p, err := openScopedPublisher(ctx, c, key)
	if err != nil {
		return nil, err
	}
	return &Publishing{cfg: c, publisher: p, editor: editor, scope: key, previews: map[string]previewFiles{}}, nil
}

func (p *Publishing) allowed(ctx context.Context, perm string, id uuid.UUID) bool {
	actor, ok := p.cfg.Principal(ctx)
	return ok && actor.ID != uuid.Nil && p.cfg.Allow(ctx, perm, id)
}
func (p *Publishing) audit(ctx context.Context, e WebsiteAudit, err error) {
	a, _ := p.cfg.Principal(ctx)
	e.Actor = a.ID
	e.Scope = p.cfg.Site.Scope
	e.Environment = p.cfg.Publication.Scope.EnvironmentID
	if err != nil {
		e.Outcome = websiteError(err).Error()
	} else if e.Outcome == "" {
		e.Outcome = "ok"
	}
	p.cfg.Audit(context.WithoutCancel(ctx), e)
}
func websiteError(e error) error {
	if e == nil {
		return nil
	}
	if errors.Is(e, content.ErrContentVersionConflict) || errors.Is(e, pub.ErrConflict) {
		return ErrWebsiteStale
	}
	if errors.Is(e, pub.ErrExternal) {
		return ErrWebsiteUnsupported
	}
	for _, v := range []error{ErrWebsiteDenied, ErrWebsiteStale, ErrWebsiteInvalid, ErrWebsiteUnsupported, context.Canceled, context.DeadlineExceeded} {
		if errors.Is(e, v) {
			return v
		}
	}
	return ErrWebsiteFailed
}

func (p *Publishing) revisionMetadata(ctx context.Context, id uuid.UUID) (WebsiteRevision, content.EditorialState, error) {
	var r WebsiteRevision
	var state content.EditorialState
	if id == uuid.Nil || !p.allowed(ctx, EntryRead, id) {
		return r, state, ErrWebsiteDenied
	}
	scope := p.cfg.Publication.Scope
	state, err := p.editor.ReadEditorialState(ctx, id, scope.EnvironmentID)
	if err != nil || state.ContentID != id || state.EnvironmentID != scope.EnvironmentID {
		return r, state, ErrWebsiteDenied
	}
	svc := p.cfg.CMS.Content()
	rec, err := svc.Get(ctx, id, content.WithTranslations())
	if err != nil || rec == nil || rec.ID != id || rec.EnvironmentID != scope.EnvironmentID || !slices.Contains(scope.ContentTypes, rec.ContentTypeID) {
		return r, state, ErrWebsiteDenied
	}
	return p.describeRevision(rec, state)
}

func (p *Publishing) describeRevision(rec *content.Content, state content.EditorialState) (WebsiteRevision, content.EditorialState, error) {
	var r WebsiteRevision
	data, err := json.Marshal([]any{p.scope, state})
	if err != nil {
		return r, state, ErrWebsiteFailed
	}
	r = WebsiteRevision{Entry: rec.ID, Type: rec.ContentTypeID, Slug: rec.Slug, Expected: pub.Digest(data), Revision: state.DraftHead, Legacy: state.PublishedVersion == nil && state.Status == "published"}
	if state.PublishedVersion != nil {
		r.Published = *state.PublishedVersion
	}
	if r.Revision <= 0 {
		r.Snapshot.Metadata = rec.Metadata
		for _, t := range rec.Translations {
			if t == nil || t.Locale == nil {
				return r, state, ErrWebsiteInvalid
			}
			r.Snapshot.Translations = append(r.Snapshot.Translations, content.ContentVersionTranslationSnapshot{Locale: t.Locale.Code, Title: t.Title, Summary: t.Summary, Content: t.Content})
		}
	}

	return r, state, nil
}

func (p *Publishing) revision(ctx context.Context, id uuid.UUID) (WebsiteRevision, content.EditorialState, error) {
	r, state, err := p.revisionMetadata(ctx, id)
	if err != nil {
		return r, state, err
	}
	if r.Revision > 0 {
		if err = p.loadDraft(ctx, &r); err != nil {
			return r, state, err
		}
	}
	return p.reviewState(ctx, r, state)
}

func (p *Publishing) loadDraft(ctx context.Context, r *WebsiteRevision) error {
	vs, err := p.cfg.CMS.Content().ListVersions(ctx, r.Entry)
	if err != nil {
		return ErrWebsiteFailed
	}
	for _, v := range vs {
		if v != nil && v.ContentID == r.Entry && v.Version == r.Revision {
			r.Snapshot = v.Snapshot
			return nil
		}
	}
	return ErrWebsiteStale
}

func (p *Publishing) reviewState(ctx context.Context, r WebsiteRevision, state content.EditorialState) (WebsiteRevision, content.EditorialState, error) {
	var err error
	r.ApprovalRequired = p.cfg.Workflow.RequiresApproval(ctx, r)
	if r.ApprovalRequired && r.Revision > 0 {
		r.Pending, err = p.cfg.Workflow.Submitted(ctx, r)
		if err != nil {
			return r, state, ErrWebsiteFailed
		}
	}
	return r, state, nil
}

type websitePanel struct {
	p   *Publishing
	typ uuid.UUID
}

func (p *Publishing) BindPanels() error {
	for _, typ := range p.cfg.Publication.Scope.ContentTypes {
		if panel := p.cfg.Types[typ].Panel; panel != nil {
			if err := panel.BindEditorial(websitePanel{p, typ}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (b websitePanel) Read(ac admin.AdminContext, raw string) (map[string]any, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, ErrWebsiteInvalid
	}
	r, _, err := b.p.revision(ac.Context, id)
	if err != nil {
		return nil, err
	}
	if r.Type != b.typ {
		return nil, ErrWebsiteDenied
	}
	return b.record(ac, r), nil
}

func (b websitePanel) record(ac admin.AdminContext, r WebsiteRevision) map[string]any {
	m := map[string]any{"id": r.Entry.String(), "revision": r.Revision, "published_revision": r.Published, "expected": r.Expected, "snapshot": r.Snapshot, "website": b.p.EditorView(ac.Context, r, ac.Locale)}
	for _, t := range r.Snapshot.Translations {
		if t.Locale == ac.Locale {
			m["title"] = t.Title
			m["content"] = t.Content
			m["data"] = t.Content
			if t.Summary != nil {
				m["summary"] = *t.Summary
			}
			m["locale"] = t.Locale
		}
	}
	return m
}

func (b websitePanel) Write(ac admin.AdminContext, op, raw string, body map[string]any) (out map[string]any, err error) {
	p, ctx := b.p, ac.Context
	a, _ := p.cfg.Principal(ctx)
	event := WebsiteAudit{Operation: op, Entry: raw}
	defer func() { err = websiteError(err); p.audit(ctx, event, err) }()
	perm := map[string]string{"new": EntryEdit, "save": EntryEdit, "submit": EntrySubmit, "publish": EntryPublish, "unpublish": EntryWithdraw}[op]
	id, parseErr := uuid.Parse(raw)
	if perm == "" || (op != "new" && parseErr != nil) || !p.allowed(ctx, perm, id) {
		return nil, ErrWebsiteDenied
	}
	if _, ok := body["status"]; ok {
		return nil, ErrWebsiteInvalid
	}
	if op == "new" {
		return b.createEntry(ac, a, body, &event)
	}
	return b.updateEntry(ac, a, op, raw, id, body, &event)
}

func (b websitePanel) createEntry(ac admin.AdminContext, a WebsitePrincipal, body map[string]any, event *WebsiteAudit) (map[string]any, error) {
	p, ctx := b.p, ac.Context
	// Creation returns an editor record. Check collection access before
	// allocating an entry, then check the new identity again on refresh.
	if !p.allowed(ctx, EntryRead, uuid.Nil) {
		return nil, ErrWebsiteDenied
	}
	slug, ok := body["slug"].(string)
	if !ok || !validWebsiteRoute(slug) || strings.Contains(slug, "/") {
		return nil, ErrWebsiteInvalid
	}
	snap, e := editorSnapshot(ac, body, content.ContentVersionSnapshot{}, slug)
	if e != nil {
		return nil, e
	}
	if e = p.cfg.Workflow.Validate(ctx, "new", WebsiteRevision{Type: b.typ, Slug: slug, Snapshot: snap}); e != nil {
		return nil, ErrWebsiteDenied
	}
	req := content.CreateContentRequest{ContentTypeID: b.typ, Slug: slug, Status: "draft", EnvironmentKey: p.cfg.Publication.Scope.EnvironmentID.String(), CreatedBy: a.ID, UpdatedBy: a.ID, Metadata: snap.Metadata}
	for _, t := range snap.Translations {
		req.Translations = append(req.Translations, content.ContentTranslationInput{Locale: t.Locale, Title: t.Title, Content: t.Content, Summary: t.Summary})
	}
	entry, e := p.cfg.CMS.Content().Create(ctx, req)
	if e != nil {
		return nil, e
	}
	id := entry.ID
	event.Entry = id.String()
	return b.afterCommit(ac, id.String(), event), nil

}

func (b websitePanel) updateEntry(ac admin.AdminContext, a WebsitePrincipal, op, raw string, id uuid.UUID, body map[string]any, event *WebsiteAudit) (map[string]any, error) {
	p, ctx := b.p, ac.Context
	r, state, e := p.revision(ctx, id)
	if e != nil {
		return nil, e
	}
	if r.Type != b.typ || (op != "save" && op != "unpublish" && p.draftOnly(r)) {
		return nil, ErrWebsiteDenied
	}
	event.Revision = r.Revision
	expected, ok := body["expected"].(string)
	if !ok || expected == "" || expected != r.Expected || toRevision(body["revision"]) != r.Revision {
		return nil, ErrWebsiteStale
	}
	if op == "save" {
		r.Snapshot, e = editorSnapshot(ac, body, r.Snapshot, r.Slug)
		if e != nil {
			return nil, e
		}
	}
	if e = p.cfg.Workflow.Validate(ctx, op, r); e != nil {
		return nil, ErrWebsiteDenied
	}
	if e = p.commitEntry(ctx, a, op, r, state, event); e != nil {
		return nil, e
	}
	p.cfg.Workflow.Committed(ctx, op, r)
	return b.afterCommit(ac, raw, event), nil
}

func (p *Publishing) commitEntry(ctx context.Context, a WebsitePrincipal, op string, r WebsiteRevision, state content.EditorialState, event *WebsiteAudit) error {
	id := r.Entry
	switch op {
	case "save":
		v, e := p.cfg.CMS.Content().CreateDraft(ctx, content.CreateContentDraftRequest{ContentID: id, Snapshot: r.Snapshot, BaseVersion: &state.DraftHead, CreatedBy: a.ID, UpdatedBy: a.ID})
		if e != nil {
			return e
		}
		event.Revision = v.Version
	case "submit":
		if !r.ApprovalRequired || r.Revision == 0 {
			return ErrWebsiteInvalid
		}

		return p.cfg.Workflow.Submit(ctx, r)
	case "publish":
		if r.Revision == 0 || r.ApprovalRequired && !r.Pending {
			return ErrWebsiteDenied
		}
		_, e := p.editor.PublishIfCurrent(ctx, content.PublishContentDraftRequest{ContentID: id, Version: r.Revision, PublishedBy: a.ID}, state)
		return e
	case "unpublish":
		_, e := p.editor.WithdrawIfCurrent(ctx, id, a.ID, state)
		return e
	}
	return nil
}

// A committed write must not appear retryable because the subsequent
// read failed. Return no draft data when access has changed.
func (b websitePanel) afterCommit(ac admin.AdminContext, id string, event *WebsiteAudit) map[string]any {
	row, err := b.Read(ac, id)
	if err == nil {
		return row
	}
	event.Outcome = "committed"
	return map[string]any{"committed": true, "refresh_required": true}
}

// Schema forms change only the selected translation. Start from the checked
// server revision so unrendered data and other languages survive the edit.
func editorSnapshot(ac admin.AdminContext, body map[string]any, prior content.ContentVersionSnapshot, slug string) (content.ContentVersionSnapshot, error) {
	fields, form := body["editor_fields"].(map[string]any)
	if !form {
		return readSnapshot(body, prior.Translations)
	}
	title, ok := fields["title"].(string)
	if !ok || ac.Locale == "" || strings.TrimSpace(title) == "" {
		return prior, ErrWebsiteInvalid
	}
	index := slices.IndexFunc(prior.Translations, func(t content.ContentVersionTranslationSnapshot) bool { return t.Locale == ac.Locale })
	if index < 0 {
		index = len(prior.Translations)
		prior.Translations = append(prior.Translations, content.ContentVersionTranslationSnapshot{Locale: ac.Locale, Content: map[string]any{}})
	}
	t := &prior.Translations[index]
	if t.Content == nil {
		return prior, ErrWebsiteInvalid
	}
	t.Title = title
	// A form sends null for a field that somebody has emptied.
	switch summary, sent := fields["summary"]; summary := summary.(type) {
	case string:
		t.Summary = &summary
	case nil:
		if sent {
			t.Summary = nil
		}
	}
	for name, v := range fields {
		switch name {
		case "slug":
			// Edits cannot change the entry identity. Keep the reviewed value
			// available to schema validation and the versioned projection.
			if _, present := t.Content[name]; !present {
				t.Content[name] = slug
			}
		case "locale", "status", "id":
			continue
		default:
			if t.Content[name] = v; v == nil {
				delete(t.Content, name)
			}
		}
	}
	return readSnapshot(map[string]any{"snapshot": prior}, prior.Translations)
}

func readSnapshot(body map[string]any, prior []content.ContentVersionTranslationSnapshot) (content.ContentVersionSnapshot, error) {
	var s content.ContentVersionSnapshot
	data, err := json.Marshal(body["snapshot"])
	if x, ok := body["snapshot"].(string); ok {
		data = []byte(x)
	}
	if err != nil || json.Unmarshal(data, &s) != nil || len(s.Translations) == 0 {
		return s, ErrWebsiteInvalid
	}
	seen := map[string]bool{}
	for _, t := range s.Translations {
		if t.Locale == "" || seen[t.Locale] || t.Content == nil || strings.TrimSpace(t.Title) == "" {
			return s, ErrWebsiteInvalid
		}
		seen[t.Locale] = true
	}
	for _, t := range prior {
		if !seen[t.Locale] {
			return s, ErrWebsiteInvalid
		}
	}
	return s, nil
}

func (p *Publishing) draftOnly(r WebsiteRevision) bool {
	return p.cfg.DraftOnly != nil && p.cfg.DraftOnly(r)
}

func (p *Publishing) EditorView(ctx context.Context, r WebsiteRevision, locale string) WebsiteView {
	v := WebsiteView{Root: p.cfg.AdminRoot, Entry: r.Entry.String(), Locale: locale, Expected: r.Expected, Revision: r.Revision, Published: r.Published, Legacy: r.Legacy, Pending: r.Pending, ApprovalRequired: r.ApprovalRequired}
	if !p.allowed(ctx, EntryRead, r.Entry) {
		return WebsiteView{Diagnostic: "denied"}
	}
	v.CanEdit = p.allowed(ctx, EntryEdit, r.Entry)
	if p.draftOnly(r) {
		v.Pending, v.ApprovalRequired = false, false
		return v
	}
	v.CanPreview = !p.cfg.Types[r.Type].Supporting && r.Revision > 0 && p.allowed(ctx, WebsitePreview, r.Entry) && slices.Contains(p.cfg.Site.Locales, locale)
	unpublished := r.Revision > 0 && r.Revision != r.Published
	v.CanSubmit = unpublished && r.ApprovalRequired && !r.Pending && p.allowed(ctx, EntrySubmit, r.Entry)
	v.CanPublish = unpublished && (!r.ApprovalRequired || r.Pending) && p.allowed(ctx, EntryPublish, r.Entry)
	v.CanWithdraw = r.Published > 0 && p.allowed(ctx, EntryWithdraw, r.Entry)
	if v.CanPreview {
		v.PreviewURL = v.Root + PreviewPath + "/" + v.Entry + "/" + strconv.Itoa(v.Revision) + "/" + url.PathEscape(locale)
	}
	return v
}
func toRevision(v any) int {
	n, e := strconv.Atoi(fmt.Sprint(v))
	if e != nil {
		return -1
	}
	return n
}

func validPublicationConfig(c PublishingConfig) bool {
	scope := c.Publication.Scope
	if c.CMS == nil || c.Allow == nil || c.Principal == nil || c.Audit == nil || c.Workflow == nil || c.CheckWrite == nil || scope.EnvironmentID == uuid.Nil || scope.Project == nil || scope.Site != c.Site.Scope.Site || scope.Channel != c.Site.Scope.Channel || len(scope.ContentTypes) == 0 || !slices.Equal(c.Publication.Locales, c.Site.Locales) {
		return false
	}
	return true
}

func validPublicationTypes(c PublishingConfig) bool {
	for _, id := range c.Publication.Scope.ContentTypes {
		b, ok := c.Types[id]
		if !ok || id == uuid.Nil || (!b.Supporting && (b.Template == "" || b.Delivery.ID != id.String())) {
			return false
		}
	}
	return true
}
