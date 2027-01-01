package site

import (
	"context"
	"maps"
	"strings"

	"github.com/goliatone/go-admin/admin"
	router "github.com/goliatone/go-router"
)

type deliveryRuntime struct {
	siteCfg         ResolvedSiteConfig
	admin           *admin.Admin
	contentSvc      admin.CMSContentService
	contentTypeSvc  admin.CMSContentTypeService
	navigation      *navigationRuntime
	modules         []SiteModule
	renderCache     renderCacheConfig
	redirectStore   ContentURLRedirectStore
	redirectSiteKey string
	revalidation    renderCacheRevalidationGroup
}

func newDeliveryRuntime(
	siteCfg ResolvedSiteConfig,
	adm *admin.Admin,
	contentSvc admin.CMSContentService,
	contentTypeSvc admin.CMSContentTypeService,
	renderCache ...renderCacheConfig,
) *deliveryRuntime {
	if contentSvc == nil || contentTypeSvc == nil {
		return nil
	}
	cacheConfig := renderCacheConfig{}
	if len(renderCache) > 0 {
		cacheConfig = renderCache[0]
		cacheConfig.policy = normalizeRenderCachePolicy(cacheConfig.policy)
		cacheConfig.observers = composeRenderCacheRequestObservers(cacheConfig.observers)
	}
	return &deliveryRuntime{
		siteCfg:        siteCfg,
		admin:          adm,
		contentSvc:     contentSvc,
		contentTypeSvc: contentTypeSvc,
		navigation:     newNavigationRuntime(siteCfg, adm, contentSvc, contentTypeSvc),
		modules:        compactModules(siteCfg.Modules),
		renderCache:    cacheConfig,
	}
}

func (r *deliveryRuntime) listSiteContentsCached(ctx context.Context, locale string, cache *siteContentCache) ([]admin.CMSContent, error) {
	if r == nil || r.contentSvc == nil {
		return nil, nil
	}
	return cache.List(ctx, r.contentSvc, locale)
}

func (r *deliveryRuntime) listSiteContentsForCapabilityCached(ctx context.Context, capability deliveryCapability, locale string, cache *siteContentCache) ([]admin.CMSContent, error) {
	if r == nil || r.contentSvc == nil {
		return nil, nil
	}
	return cache.ListForContentType(ctx, r.contentSvc, locale, capability.TypeID, capability.TypeSlug)
}

func (r *deliveryRuntime) strictLocalizedPathsEnabled() bool {
	if r == nil {
		return false
	}
	return r.siteCfg.Features.EnableI18N && r.siteCfg.Features.StrictLocalizedPaths
}

func translationMissingSiteError(requestedLocale string, availableLocales []string, contentType, slugOrPath string) SiteRuntimeError {
	return SiteRuntimeError{
		Code:             siteErrorCodeTranslationMissing,
		Status:           404,
		Message:          "translation missing",
		RequestedLocale:  strings.TrimSpace(requestedLocale),
		AvailableLocales: cloneStrings(availableLocales),
		ContentType:      strings.TrimSpace(contentType),
		SlugOrPath:       strings.TrimSpace(slugOrPath),
	}
}

func hasSiteRuntimeError(err SiteRuntimeError) bool {
	return err.Status > 0 || strings.TrimSpace(err.Code) != "" || strings.TrimSpace(err.Message) != ""
}

func anyStringList(raw any) []string {
	switch typed := raw.(type) {
	case []string:
		return append([]string{}, typed...)
	case []any:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			value := strings.TrimSpace(anyString(item))
			if value == "" {
				continue
			}
			out = append(out, value)
		}
		return out
	default:
		return nil
	}
}

func anyMap(raw any) map[string]any {
	if raw == nil {
		return nil
	}
	if typed, ok := raw.(map[string]any); ok {
		return typed
	}
	if typed, ok := raw.(router.ViewContext); ok {
		out := map[string]any{}
		maps.Copy(out, typed)
		return out
	}
	if typed, ok := raw.(map[string]string); ok {
		out := map[string]any{}
		for key, value := range typed {
			out[key] = value
		}
		return out
	}
	return nil
}

func anyString(raw any) string {
	switch typed := raw.(type) {
	case string:
		return typed
	default:
		return ""
	}
}

func anyBool(raw any) bool {
	switch typed := raw.(type) {
	case bool:
		return typed
	case string:
		switch strings.ToLower(strings.TrimSpace(typed)) {
		case "1", "true", "yes", "on":
			return true
		}
	case int:
		return typed != 0
	case int64:
		return typed != 0
	case float64:
		return typed != 0
	}
	return false
}
