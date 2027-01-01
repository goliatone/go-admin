package site

import (
	"context"

	"github.com/goliatone/go-admin/admin"
)

// contentValueHider leaves out the sensitive values of entries. This module also
// builds against root module releases without it, and the JSON of their sites
// contains these values.
type contentValueHider interface {
	HideContentValues(ctx context.Context, content admin.CMSContentService, contentTypes admin.CMSContentTypeService, entries []admin.CMSContent) ([]admin.CMSContent, error)
}

// withoutSensitiveValues returns a resolution for an answer in JSON, which contains
// all of its entries. A template gets them as they are and decides what it shows.
func (r *deliveryRuntime) withoutSensitiveValues(ctx context.Context, resolution *deliveryResolution) (*deliveryResolution, error) {
	hider, ok := any(r.admin).(contentValueHider)
	if !ok {
		return resolution, nil
	}
	shown := *resolution
	var err error
	if shown.Records, err = hider.HideContentValues(ctx, r.contentSvc, r.contentTypeSvc, resolution.Records); err != nil {
		return nil, err
	}
	if resolution.Record != nil {
		record, err := hider.HideContentValues(ctx, r.contentSvc, r.contentTypeSvc, []admin.CMSContent{*resolution.Record})
		if err != nil {
			return nil, err
		}
		shown.Record = &record[0]
	}
	return &shown, nil
}
