package admin

import (
	"context"
	"errors"
	"strings"

	delivery "github.com/goliatone/go-admin/admin/graphql"
	"github.com/goliatone/go-admin/internal/primitives"
	crud "github.com/goliatone/go-crud"
	repository "github.com/goliatone/go-repository-bun"
)

var errDeliveryReadOnly = errors.New("delivery service is read-only")

// DeliveryServices bundles CRUD-compatible services for GraphQL resolvers.
type DeliveryServices struct {
	Contents crud.Service[delivery.Content] `json:"contents"`
	Pages    crud.Service[delivery.Page]    `json:"pages"`
	Menus    crud.Service[delivery.Menu]    `json:"menus"`
}

// DeliveryOptions configures delivery adapters.
type DeliveryOptions struct {
	DefaultLocale string `json:"default_locale"`
}

// NewDeliveryServices builds read-only services backed by CMS adapters.
func NewDeliveryServices(container CMSContainer, opts DeliveryOptions) DeliveryServices {
	return DeliveryServices{
		Contents: NewDeliveryContentService(container, opts),
		Pages:    NewDeliveryPageService(container, opts),
		Menus:    NewDeliveryMenuService(container, opts),
	}
}

// DeliveryContentService adapts CMS content for delivery.
type DeliveryContentService struct {
	readOnlyCRUD[delivery.Content]
	content       CMSContentService
	contentTypes  CMSContentTypeService
	defaultLocale string
}

// NewDeliveryContentService constructs a delivery content service.
func NewDeliveryContentService(container CMSContainer, opts DeliveryOptions) *DeliveryContentService {
	var svc CMSContentService
	var types CMSContentTypeService
	if container != nil {
		svc, types = container.ContentService(), container.ContentTypeService()
	}
	return &DeliveryContentService{
		readOnlyCRUD:  newReadOnlyCRUD[delivery.Content](errDeliveryReadOnly),
		content:       svc,
		contentTypes:  types,
		defaultLocale: strings.TrimSpace(opts.DefaultLocale),
	}
}

func (s *DeliveryContentService) Index(ctx crud.Context, _ []repository.SelectCriteria) ([]delivery.Content, int, error) {
	return deliveryIndexRecords(ctx, s.content, s.defaultLocale, s.content.Contents, func(record CMSContent) string {
		return record.Status
	}, s.deliver(ctx))
}

// deliver returns a function that prepares entries for an answer.
func (s *DeliveryContentService) deliver(ctx crud.Context) func(CMSContent) (delivery.Content, error) {
	entries := newPublicEntries(ctx.UserContext(), nil, s.content, s.contentTypes)
	return func(record CMSContent) (delivery.Content, error) {
		shown, err := entries.content(record)
		return mapDeliveryContent(shown), err
	}
}

func (s *DeliveryContentService) Show(ctx crud.Context, id string, _ []repository.SelectCriteria) (delivery.Content, error) {
	return deliveryShowRecord(ctx, id, s.content, s.defaultLocale, func(inner context.Context, recordID, locale string) (CMSContent, error) {
		record, err := s.content.Content(inner, recordID, locale)
		if err != nil {
			return CMSContent{}, err
		}
		if record == nil {
			return CMSContent{}, ErrNotFound
		}
		return *record, nil
	}, func(record CMSContent) string {
		return record.Status
	}, s.deliver(ctx))
}

// DeliveryPageService adapts CMS pages for delivery.
type DeliveryPageService struct {
	readOnlyCRUD[delivery.Page]
	content       CMSContentService
	contentTypes  CMSContentTypeService
	defaultLocale string
}

// NewDeliveryPageService constructs a delivery page service.
func NewDeliveryPageService(container CMSContainer, opts DeliveryOptions) *DeliveryPageService {
	var svc CMSContentService
	var types CMSContentTypeService
	if container != nil {
		svc, types = container.ContentService(), container.ContentTypeService()
	}
	return &DeliveryPageService{
		readOnlyCRUD:  newReadOnlyCRUD[delivery.Page](errDeliveryReadOnly),
		content:       svc,
		contentTypes:  types,
		defaultLocale: strings.TrimSpace(opts.DefaultLocale),
	}
}

func (s *DeliveryPageService) Index(ctx crud.Context, _ []repository.SelectCriteria) ([]delivery.Page, int, error) {
	return deliveryIndexRecords(ctx, s.content, s.defaultLocale, s.content.Pages, func(record CMSPage) string {
		return record.Status
	}, s.deliver(ctx))
}

// deliver returns a function that prepares pages for an answer.
func (s *DeliveryPageService) deliver(ctx crud.Context) func(CMSPage) (delivery.Page, error) {
	entries := newPublicEntries(ctx.UserContext(), nil, s.content, s.contentTypes)
	return func(record CMSPage) (delivery.Page, error) {
		shown, err := entries.page(record)
		return mapDeliveryPage(shown), err
	}
}

func (s *DeliveryPageService) Show(ctx crud.Context, id string, _ []repository.SelectCriteria) (delivery.Page, error) {
	return deliveryShowRecord(ctx, id, s.content, s.defaultLocale, func(inner context.Context, recordID, locale string) (CMSPage, error) {
		record, err := s.content.Page(inner, recordID, locale)
		if err != nil {
			return CMSPage{}, err
		}
		if record == nil {
			return CMSPage{}, ErrNotFound
		}
		return *record, nil
	}, func(record CMSPage) string {
		return record.Status
	}, s.deliver(ctx))
}

// DeliveryMenuService adapts CMS menus for delivery.
type DeliveryMenuService struct {
	readOnlyCRUD[delivery.Menu]
	menus         CMSMenuService
	defaultLocale string
}

// NewDeliveryMenuService constructs a delivery menu service.
func NewDeliveryMenuService(container CMSContainer, opts DeliveryOptions) *DeliveryMenuService {
	var svc CMSMenuService
	if container != nil {
		svc = container.MenuService()
	}
	return &DeliveryMenuService{
		readOnlyCRUD:  newReadOnlyCRUD[delivery.Menu](errDeliveryReadOnly),
		menus:         svc,
		defaultLocale: strings.TrimSpace(opts.DefaultLocale),
	}
}

func (s *DeliveryMenuService) Index(ctx crud.Context, _ []repository.SelectCriteria) ([]delivery.Menu, int, error) {
	if s == nil || s.menus == nil {
		return nil, 0, ErrNotFound
	}
	return []delivery.Menu{}, 0, nil
}

func (s *DeliveryMenuService) Show(ctx crud.Context, id string, _ []repository.SelectCriteria) (delivery.Menu, error) {
	if s == nil || s.menus == nil {
		return delivery.Menu{}, ErrNotFound
	}
	locale := resolveDeliveryLocale(ctx, s.defaultLocale)
	record, err := s.menus.MenuByLocation(ctx.UserContext(), id, locale)
	if err != nil && shouldFallbackDeliveryLocale(locale, s.defaultLocale) {
		record, err = s.menus.MenuByLocation(ctx.UserContext(), id, s.defaultLocale)
	}
	if err != nil {
		return delivery.Menu{}, err
	}
	return mapDeliveryMenu(*record), nil
}

func resolveDeliveryLocale(ctx crud.Context, fallback string) string {
	fallback = strings.TrimSpace(fallback)
	if ctx == nil {
		return fallback
	}
	if locale := strings.TrimSpace(LocaleFromContext(ctx.UserContext())); locale != "" {
		return locale
	}
	if locale := strings.TrimSpace(ctx.Query("locale")); locale != "" {
		return locale
	}
	return fallback
}

func shouldFallbackDeliveryLocale(locale, fallback string) bool {
	fallback = strings.TrimSpace(fallback)
	return fallback != "" && locale != "" && locale != fallback
}

func deliveryIndexRecords[Record any, Out any](
	ctx crud.Context,
	content CMSContentService,
	defaultLocale string,
	list func(context.Context, string) ([]Record, error),
	status func(Record) string,
	mapRecord func(Record) (Out, error),
) ([]Out, int, error) {
	if content == nil {
		return nil, 0, ErrNotFound
	}
	locale := resolveDeliveryLocale(ctx, defaultLocale)
	records, err := list(ctx.UserContext(), locale)
	if err != nil {
		if shouldFallbackDeliveryLocale(locale, defaultLocale) {
			records, err = list(ctx.UserContext(), defaultLocale)
		}
		if err != nil {
			return nil, 0, err
		}
	}
	filtered := make([]Out, 0, len(records))
	for _, record := range records {
		if !deliveryPublished(status(record)) {
			continue
		}
		shown, err := mapRecord(record)
		if err != nil {
			return nil, 0, err
		}
		filtered = append(filtered, shown)
	}
	return filtered, len(filtered), nil
}

func deliveryShowRecord[Record any, Out any](
	ctx crud.Context,
	id string,
	content CMSContentService,
	defaultLocale string,
	get func(context.Context, string, string) (Record, error),
	status func(Record) string,
	mapRecord func(Record) (Out, error),
) (Out, error) {
	var zero Out
	if content == nil {
		return zero, ErrNotFound
	}
	locale := resolveDeliveryLocale(ctx, defaultLocale)
	record, err := get(ctx.UserContext(), id, locale)
	if err != nil && shouldFallbackDeliveryLocale(locale, defaultLocale) {
		record, err = get(ctx.UserContext(), id, defaultLocale)
	}
	if err != nil {
		return zero, err
	}
	if !deliveryPublished(status(record)) {
		return zero, ErrNotFound
	}
	return mapRecord(record)
}

func deliveryPublished(status string) bool {
	return strings.EqualFold(strings.TrimSpace(status), "published")
}

func mapDeliveryContent(record CMSContent) delivery.Content {
	applyEmbeddedBlocksToContent(&record)
	contentType := strings.TrimSpace(record.ContentTypeSlug)
	if contentType == "" {
		contentType = strings.TrimSpace(record.ContentType)
	}
	return delivery.Content{
		ID:     record.ID,
		Type:   contentType,
		Slug:   record.Slug,
		Locale: record.Locale,
		Status: record.Status,
		Data:   primitives.CloneAnyMap(record.Data),
	}
}

func mapDeliveryPage(record CMSPage) delivery.Page {
	applyEmbeddedBlocksToPage(&record)
	return delivery.Page{
		ID:     record.ID,
		Title:  record.Title,
		Slug:   record.Slug,
		Locale: record.Locale,
		Status: record.Status,
		Data:   primitives.CloneAnyMap(record.Data),
	}
}

func mapDeliveryMenu(record Menu) delivery.Menu {
	return delivery.Menu{
		ID:       record.ID,
		Code:     record.Code,
		Location: record.Location,
		Items:    mapDeliveryMenuItems(record.Items),
	}
}

func mapDeliveryMenuItems(items []MenuItem) []delivery.MenuItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]delivery.MenuItem, 0, len(items))
	for _, item := range items {
		target := primitives.CloneAnyMap(item.Target)
		url := ""
		if raw, ok := target["url"].(string); ok {
			url = strings.TrimSpace(raw)
		}
		out = append(out, delivery.MenuItem{
			ID:       item.ID,
			Type:     item.Type,
			Label:    item.Label,
			URL:      url,
			Target:   target,
			Children: mapDeliveryMenuItems(item.Children),
		})
	}
	return out
}
