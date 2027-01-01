package quickstart

import (
	"context"
	"errors"
	"html"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/goliatone/go-admin/admin"
	"github.com/goliatone/go-admin/internal/pathutil"
	goerrors "github.com/goliatone/go-errors"
	router "github.com/goliatone/go-router"
)

func (h *contentEntryHandlers) New(c router.Context) error {
	return h.newForPanel(c, "")
}

func (h *contentEntryHandlers) newForPanel(c router.Context, panelSlug string) error {
	panel, panelName, contentType, adminCtx, err := h.resolvePanelContext(c, panelSlug)
	if err != nil {
		return err
	}
	if contentTypeSchema(contentType, panel.Schema()) == nil {
		return admin.ErrNotFound
	}
	if guardErr := h.guardPanel(c, panelName, panel, "create"); guardErr != nil {
		return guardErr
	}
	values := map[string]any{
		"locale": defaultLocaleValue("", h.cfg.DefaultLocale),
		"status": "draft",
	}
	return h.withJSONMessages(adminCtx.Locale).renderForm(c, panelName, panel, contentType, adminCtx, values, nil, false, "")
}

func (h *contentEntryHandlers) Create(c router.Context) error {
	return h.createForPanel(c, "")
}

func (h *contentEntryHandlers) createForPanel(c router.Context, panelSlug string) error {
	return h.createForPanelWithCanonicalTarget(c, panelSlug, admin.PanelEntryModeList, "")
}

func (h *contentEntryHandlers) createForCanonicalPanel(c router.Context, panelSlug string, entryMode admin.PanelEntryMode, canonicalPath string) error {
	return h.createForPanelWithCanonicalTarget(c, panelSlug, entryMode, canonicalPath)
}

func (h *contentEntryHandlers) createForPanelWithCanonicalTarget(c router.Context, panelSlug string, entryMode admin.PanelEntryMode, canonicalPath string) error {
	panel, panelName, contentType, adminCtx, err := h.resolvePanelContext(c, panelSlug)
	if err != nil {
		return err
	}
	schema := contentTypeSchema(contentType, panel.Schema())
	if schema == nil {
		return admin.ErrNotFound
	}
	if guardErr := h.guardPanel(c, panelName, panel, "create"); guardErr != nil {
		return guardErr
	}
	record, err := h.parseFormPayload(c, schema)
	if err != nil {
		return err
	}
	if locale := strings.TrimSpace(anyToString(record["locale"])); locale == "" {
		record["locale"] = defaultLocaleValue("", h.cfg.DefaultLocale)
	}
	if panel.HasEditorialBinding() && !panel.AllowEditorialWrite(c) {
		return admin.ErrForbidden
	}
	save := &contentEntrySave{
		panel: panel, panelName: panelName, contentType: contentType, adminCtx: adminCtx, schema: schema, record: record,
	}
	if refused, refuseErr := h.refuseSave(c, save); refused {
		return refuseErr
	}
	record = save.finish(save.record)
	if panel.HasEditorialBinding() {
		record = editorialPayload(record, schema)
	} else if status := strings.TrimSpace(anyToString(record["status"])); status == "" {
		record["status"] = "draft"
	}
	created, err := panel.Create(adminCtx, record)
	if err != nil {
		return contentEntryRouteError(panelName, "create record", "", err)
	}
	baseSlug := contentTypeSlug(contentType, panelName)
	routes := newContentEntryRoutes(h.cfg.BasePath, baseSlug, adminCtx.Channel)
	createdID := anyToString(created["id"])
	if panel.HasEditorialBinding() {
		return editorialRedirect(c, created, appendQueryParam(routes.edit(createdID), "locale", adminCtx.Locale))
	}
	decision, hasDecision := resolveContentEntryPostCreateDecision(baseSlug, createdID, routes, h.postCreate)
	requestedLocale := contentEntryRequestedLocale(c, "")
	if target := canonicalPanelMutationRedirectTarget(
		entryMode,
		canonicalPath,
		adminCtx.Channel,
		canonicalContentEntryPostCreateQuery(decision, hasDecision, requestedLocale),
	); target != "" {
		return c.Redirect(target)
	}
	return c.Redirect(contentEntryCreateRedirectTargetFromDecision(createdID, routes, decision, hasDecision))
}

func (h *contentEntryHandlers) Edit(c router.Context) error {
	return h.editForPanel(c, "")
}

func (h *contentEntryHandlers) editForPanel(c router.Context, panelSlug string) error {
	panel, panelName, contentType, adminCtx, err := h.resolvePanelContext(c, panelSlug)
	if err != nil {
		return err
	}
	if guardErr := h.guardPanel(c, panelName, panel, "edit"); guardErr != nil {
		return guardErr
	}
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		return admin.ErrNotFound
	}
	record, err := panel.Get(adminCtx, id)
	if err != nil {
		return contentEntryRouteError(panelName, "load record", id, err)
	}
	if h != nil && h.editGuard != nil {
		handled, guardErr := h.editGuard(c, panelName, record)
		if guardErr != nil {
			return guardErr
		}
		if handled {
			return nil
		}
	}
	previewURL := ""
	if !panel.HasEditorialBinding() {
		previewURL = h.previewActionURLForRecord(c, panelName, id, record, contentType)
	}
	return h.withJSONMessages(adminCtx.Locale).renderForm(c, panelName, panel, contentType, adminCtx, nil, record, true, previewURL)
}

func (h *contentEntryHandlers) Preview(c router.Context) error {
	return h.previewForPanel(c, "")
}

func (h *contentEntryHandlers) previewForPanel(c router.Context, panelSlug string) error {
	panel, panelName, contentType, adminCtx, err := h.resolvePanelContext(c, panelSlug)
	if err != nil {
		return err
	}
	if guardErr := h.guardPanel(c, panelName, panel, "edit"); guardErr != nil {
		return guardErr
	}
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		return admin.ErrNotFound
	}
	record, err := panel.Get(adminCtx, id)
	if err != nil {
		return contentEntryRouteError(panelName, "load record", id, err)
	}
	if panel.HasEditorialBinding() {
		return admin.ErrForbidden
	}
	previewURL, err := h.previewURLForRecord(c.Context(), panelName, id, record, contentType)
	if err != nil {
		return contentEntryRouteError(panelName, "generate preview token", id, err)
	}
	if strings.TrimSpace(previewURL) == "" {
		return admin.ErrNotFound
	}
	return c.Redirect(previewURL)
}

func (h *contentEntryHandlers) Update(c router.Context) error {
	return h.updateForPanel(c, "")
}

func (h *contentEntryHandlers) updateForPanel(c router.Context, panelSlug string) error {
	return h.updateForPanelWithCanonicalTarget(c, panelSlug, admin.PanelEntryModeList, "")
}

func (h *contentEntryHandlers) updateForCanonicalPanel(c router.Context, panelSlug string, entryMode admin.PanelEntryMode, canonicalPath string) error {
	return h.updateForPanelWithCanonicalTarget(c, panelSlug, entryMode, canonicalPath)
}

func (h *contentEntryHandlers) updateForPanelWithCanonicalTarget(c router.Context, panelSlug string, entryMode admin.PanelEntryMode, canonicalPath string) error {
	panel, panelName, contentType, adminCtx, err := h.resolvePanelContext(c, panelSlug)
	if err != nil {
		return err
	}
	if guardErr := h.guardPanel(c, panelName, panel, "edit"); guardErr != nil {
		return guardErr
	}
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		return admin.ErrNotFound
	}
	existingRecord, err := panel.Get(adminCtx, id)
	if err != nil {
		return contentEntryRouteError(panelName, "load existing record", id, err)
	}
	if panel.HasEditorialBinding() && !panel.AllowEditorialWrite(c) {
		return admin.ErrForbidden
	}
	existingTranslationState := contentEntryTranslationStateFromRecord(existingRecord)
	if fallbackErr := contentEntryFallbackUpdateError(c, panelName, id, existingTranslationState); fallbackErr != nil {
		return fallbackErr
	}
	schema := contentTypeSchema(contentType, panel.Schema())
	record, err := h.parseUpdateRecord(c, schema, existingRecord)
	if err != nil {
		return err
	}
	routes := newContentEntryRoutes(h.cfg.BasePath, contentTypeSlug(contentType, panelName), adminCtx.Channel)
	if handled, actionErr := runEditorialAction(c, panel, adminCtx, routes, id, record); handled {
		return actionErr
	}
	save := &contentEntrySave{
		panel: panel, panelName: panelName, contentType: contentType, adminCtx: adminCtx, schema: schema, id: id, stored: existingRecord, record: record,
	}
	if refused, refuseErr := h.refuseSave(c, save); refused {
		return refuseErr
	}
	record, err = h.applyFormUpdateIntent(c, contentType, schema, existingRecord, save.record)
	if err != nil {
		return err
	}
	record = save.finish(record)
	if panel.HasEditorialBinding() {
		reload := appendQueryParam(routes.edit(id), "locale", adminCtx.Locale)
		result, updateErr := panel.Update(adminCtx, id, editorialPayload(record, schema))
		if updateErr != nil {
			return editorialFormError(c, reload, updateErr)
		}
		return editorialRedirect(c, result, reload)
	}
	updated, err := panel.Update(adminCtx, id, record)
	if err != nil {
		return contentEntryRouteError(panelName, "update record", id, err)
	}
	requestedLocale := contentEntryRequestedLocale(c, existingTranslationState.RequestedLocale)
	return routes.redirectAfterUpdate(c, entryMode, canonicalPath, adminCtx.Channel, requestedLocale, updated)
}

func (routes contentEntryRoutes) redirectAfterUpdate(c router.Context, entryMode admin.PanelEntryMode, canonicalPath, channel, requestedLocale string, updated map[string]any) error {
	if target := canonicalPanelMutationRedirectTarget(entryMode, canonicalPath, channel, map[string]string{
		"locale": requestedLocale,
		"saved":  "1",
	}); target != "" {
		return c.Redirect(target)
	}
	if updatedID := strings.TrimSpace(anyToString(updated["id"])); updatedID != "" {
		target := routes.edit(updatedID)
		if requestedLocale != "" {
			target = appendQueryParam(target, "locale", requestedLocale)
		}
		return c.Redirect(target)
	}
	return c.Redirect(routes.index())
}

func contentEntryFallbackUpdateError(c router.Context, panelName, id string, state contentEntryTranslationState) error {
	if !state.InFallbackMode {
		return nil
	}
	requestedLocale := strings.TrimSpace(state.RequestedLocale)
	if requestedLocale == "" {
		requestedLocale = contentEntryRequestedLocale(c, "")
	}
	return goerrors.New("cannot save fallback content; create the requested translation first", goerrors.CategoryValidation).
		WithCode(http.StatusConflict).
		WithTextCode(textCodeTranslationFallbackEditBlocked).
		WithMetadata(map[string]any{
			"panel":                    strings.TrimSpace(panelName),
			"id":                       strings.TrimSpace(id),
			"requested_locale":         requestedLocale,
			"resolved_locale":          strings.TrimSpace(state.ResolvedLocale),
			"missing_requested_locale": state.MissingRequestedLocale,
			"fallback_used":            state.FallbackUsed,
		})
}

func (h *contentEntryHandlers) Delete(c router.Context) error {
	return h.deleteForPanel(c, "")
}

func (h *contentEntryHandlers) deleteForPanel(c router.Context, panelSlug string) error {
	panel, panelName, contentType, adminCtx, err := h.resolvePanelContext(c, panelSlug)
	if err != nil {
		return err
	}
	if err := h.guardPanel(c, panelName, panel, "delete"); err != nil {
		return err
	}
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		return admin.ErrNotFound
	}
	if err := panel.Delete(adminCtx, id); err != nil {
		return contentEntryRouteError(panelName, "delete record", id, err)
	}
	routes := newContentEntryRoutes(h.cfg.BasePath, contentTypeSlug(contentType, panelName), adminCtx.Channel)
	return c.Redirect(routes.index())
}

func (h *contentEntryHandlers) previewActionURLForRecord(c router.Context, panelName, id string, record map[string]any, contentType *admin.CMSContentType) string {
	if h == nil || h.admin == nil || h.admin.Preview() == nil || strings.TrimSpace(id) == "" {
		return ""
	}
	targetPath := h.previewTargetPathForRecord(record, contentType)
	if targetPath == "" || h.admin.BuildSitePreviewURL(targetPath, "preview-token-probe") == "" {
		return ""
	}
	slug := contentTypeSlug(contentType, canonicalPanelName(panelName))
	target := pathutil.JoinResolvedPath(resolveAdminContentEntryBasePath(h.adminURLs(), h.cfg.BasePath), path.Join(slug, id, "preview"))
	if channel := resolveContentChannel(c); channel != "" {
		target = appendQueryParam(target, "channel", channel)
	}
	if locale := contentEntryRequestedLocale(c, contentEntryTranslationStateFromRecord(record).RequestedLocale); locale != "" {
		target = appendQueryParam(target, "locale", locale)
	}
	return target
}

func (h *contentEntryHandlers) previewURLForRecord(ctx context.Context, panelName, id string, record map[string]any, contentType *admin.CMSContentType) (string, error) {
	if h == nil || h.admin == nil || strings.TrimSpace(id) == "" {
		return "", nil
	}
	targetPath := h.previewTargetPathForRecord(record, contentType)
	if targetPath == "" {
		return "", nil
	}
	previewSvc := h.admin.Preview()
	if previewSvc == nil {
		return "", nil
	}
	token, err := previewSvc.Generate(strings.TrimSpace(panelName), strings.TrimSpace(id), time.Hour)
	if err != nil {
		return "", err
	}
	return h.admin.BuildSitePreviewURL(targetPath, token), nil
}

func (h *contentEntryHandlers) previewTargetPathForRecord(record map[string]any, contentType *admin.CMSContentType) string {
	return admin.ResolveContentPreviewPathWithOptions(record, admin.ContentPreviewPathOptions{
		AllowSlugFallback: contentTypeAllowsSlugPreviewFallback(contentType),
	})
}

func contentTypeAllowsSlugPreviewFallback(contentType *admin.CMSContentType) bool {
	if contentType == nil {
		return false
	}
	contracts := admin.ReadContentTypeCapabilityContracts(*contentType)
	delivery := contracts.Delivery
	if siteAnyBool(delivery["enabled"]) {
		return true
	}
	routeOwner := strings.ToLower(strings.TrimSpace(admin.ContentTypeCapabilityString(contracts.Normalized, "route_owner")))
	if routeOwner == "" {
		routeOwner = strings.ToLower(strings.TrimSpace(admin.ContentTypeCapabilityString(contentType.Capabilities, "route_owner")))
	}
	return routeOwner != "" && routeOwner != "none"
}

func contentEntryValues(record map[string]any) map[string]any {
	values := map[string]any{}
	if record == nil {
		return values
	}
	for key, val := range record {
		if key == "data" {
			continue
		}
		values[key] = val
	}
	if data, ok := record["data"].(map[string]any); ok {
		for key, val := range data {
			if _, exists := values[key]; exists {
				continue
			}
			values[key] = val
		}
	}
	return values
}

func editorialPayload(record, schema map[string]any) map[string]any {
	fields := map[string]any{}
	properties := editorialProperties(schema)
	for key := range properties {
		// Slug is hidden during edits. Keep its schema declaration so the
		// adapter can fill a new translation from the current entry.
		if value, exists := record[key]; exists || key == "slug" {
			fields[key] = value
		}
	}
	m := map[string]any{"editor_fields": fields, "expected": record["expected"], "revision": record["revision"], "slug": record["slug"]}
	if v, ok := record["status"]; ok {
		m["status"] = v
	}
	return m
}

func editorialRedirect(c router.Context, result map[string]any, target string) error {
	if result["committed"] == true && result["refresh_required"] == true {
		c.SetHeader("Cache-Control", "private, no-store")
		return c.Status(http.StatusOK).SendString("Changes saved. The editor could not refresh. Reopen the entry before making more changes.")
	}
	return c.Redirect(target)
}

func editorialFormError(c router.Context, reload string, err error) error {
	if !errors.Is(err, admin.ErrEditorialConflict) {
		return err
	}
	c.SetHeader("Cache-Control", "private, no-store")
	c.SetHeader("Content-Type", "text/html; charset=utf-8")
	return c.Status(http.StatusConflict).SendString(`<p role="alert">This revision has changed. <a href="` + html.EscapeString(reload) + `">Reload</a> and review the newer revision before trying again.</p>`)
}

func (h *contentEntryHandlers) applyFormUpdateIntent(c router.Context, contentType *admin.CMSContentType, schema, existingRecord, record map[string]any) (map[string]any, error) {
	uiSchema := contentTypeUISchema(contentType)
	capabilities := contentTypeCapabilities(contentType)
	intentPolicy := contentEntryUpdateIntentPolicy(schema, uiSchema, capabilities, h.updateIntent)

	if len(intentPolicy.Arrays) == 0 {
		return record, nil
	}
	if isJSONRequest(c) {
		return nil, goerrors.New("content-entry update intent is not supported for JSON requests", goerrors.CategoryValidation).
			WithCode(http.StatusBadRequest).
			WithTextCode("INVALID_FORM")
	}
	return contentEntryApplyUpdateIntent(record, existingRecord, schema, uiSchema, capabilities, h.updateIntent)
}

func (h *contentEntryHandlers) parseUpdateRecord(c router.Context, schema, existingRecord map[string]any) (map[string]any, error) {
	record, err := h.parseFormPayload(c, schema)
	if err != nil {
		return nil, err
	}
	if locale := strings.TrimSpace(anyToString(record["locale"])); locale == "" {
		record["locale"] = defaultLocaleValue("", h.cfg.DefaultLocale)
	}
	if !isJSONRequest(c) {
		keepStoredJSON(record, contentEntryValues(existingRecord), schema)
	}
	return record, nil
}

func runEditorialAction(c router.Context, panel *admin.Panel, adminCtx admin.AdminContext, routes contentEntryRoutes, id string, record map[string]any) (bool, error) {
	action, ok := record["website_action"].(string)
	if !panel.HasEditorialBinding() || !ok || action == "" {
		return false, nil
	}
	reload := appendQueryParam(routes.edit(id), "locale", adminCtx.Locale)
	result, err := panel.RunAction(adminCtx, action, map[string]any{"expected": record["expected"], "revision": record["revision"]}, []string{id})
	if err != nil {
		return true, editorialFormError(c, reload, err)
	}
	return true, editorialRedirect(c, result, reload)
}
