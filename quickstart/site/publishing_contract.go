package site

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/goliatone/go-admin/admin"
	publisher "github.com/goliatone/go-admin/pkg/go-site"
	cms "github.com/goliatone/go-cms"
	"github.com/goliatone/go-cms/content"
	"github.com/google/uuid"
)

const (
	WebsitePreview  = "website.preview"
	WebsiteInspect  = "website.inspect"
	WebsiteBuild    = "website.build"
	WebsiteExport   = "website.export"
	WebsitePromote  = "website.promote"
	WebsiteRollback = "website.rollback"
	EntryRead       = "website.entry.read"
	EntryEdit       = "website.entry.edit"
	EntrySubmit     = "website.entry.submit"
	EntryPublish    = "website.entry.publish"
	EntryWithdraw   = "website.entry.withdraw"
	BuildsPath      = "/website/builds"
	PreviewPath     = "/website/preview"
	WebsiteAPI      = "/api/website"
)

var (
	ErrWebsiteDenied      = errors.New("denied")
	ErrWebsiteInvalid     = errors.New("invalid")
	ErrWebsiteStale       = admin.ErrEditorialConflict
	ErrWebsiteFailed      = errors.New("failed")
	ErrWebsiteUnsupported = errors.New("unsupported")
)

type BuildWebsite struct{ Attempt string }

func (BuildWebsite) Type() string { return WebsiteBuild }

type PromoteWebsite struct{ Candidate, Expected string }

func (PromoteWebsite) Type() string { return WebsitePromote }

type RollbackWebsite struct{ Candidate, Expected string }

func (RollbackWebsite) Type() string { return WebsiteRollback }

type WebsiteResult struct {
	Attempt, Status, Candidate, Activation, Diagnostic string
}

type WebsiteAudit struct {
	Actor                                                               uuid.UUID
	Scope                                                               publisher.Scope
	Environment                                                         uuid.UUID
	Operation, Entry, Attempt, Candidate, Expected, Activation, Outcome string
	Revision                                                            int
}

// Principal and authorization come from the trusted host context. Session is
// required for previews. Command payloads never carry either credential.
type WebsitePrincipal struct {
	ID      uuid.UUID
	Session string
}
type WebsiteCMS interface {
	Content() cms.ContentService
	ExportPublished(context.Context, cms.PublicationRequest) (*cms.PublishedSnapshot, error)
}

var _ WebsiteCMS = (*cms.Module)(nil)

type WebsiteType struct {
	Delivery         admin.CMSContentType
	Template         string
	Home, Supporting bool
	Panel            *admin.Panel
}

type WebsiteRevision struct {
	Entry, Type                       uuid.UUID
	Slug                              string
	Revision                          int
	Expected                          string
	Published                         int
	Legacy, Pending, ApprovalRequired bool
	Snapshot                          content.ContentVersionSnapshot
}

// WebsiteWorkflow binds the site's existing workflow and translation policy.
// Submitted must read the exact entry, revision and expected state from trusted storage.
type WebsiteWorkflow interface {
	Validate(context.Context, string, WebsiteRevision) error
	RequiresApproval(context.Context, WebsiteRevision) bool
	Submit(context.Context, WebsiteRevision) error
	Submitted(context.Context, WebsiteRevision) (bool, error)
	Committed(context.Context, string, WebsiteRevision)
}

// PublishingConfig is immutable after registration. Scope.Project is the
// allowlist for every published and draft value. Assets never come from request paths.
type PublishingConfig struct {
	// DraftOnly marks private working copies with no public delivery lifecycle.
	DraftOnly   func(WebsiteRevision) bool
	AdminRoot   string
	CMS         WebsiteCMS
	Publication cms.PublicationRequest
	Site        publisher.Config
	Delivery    ResolvedSiteConfig
	Types       map[uuid.UUID]WebsiteType
	Media       map[uuid.UUID]publisher.Asset
	Assets      []publisher.Asset
	Redirects   map[string]string
	Retirements []string
	// Prepare may derive navigation, search files and links from the projected snapshot.
	Prepare func(context.Context, *cms.PublishedSnapshot, *publisher.BuildInput) error
	// PrepareWithReport replaces Prepare when supplied. Decisions stay in the
	// actor-scoped attempt receipt and never enter the portable build input.
	PrepareWithReport func(context.Context, *cms.PublishedSnapshot, *publisher.BuildInput) (map[string]string, error)
	// PreparePreview can apply the same projection with a single private revision.
	PreparePreview      func(context.Context, *cms.PublishedSnapshot, *publisher.BuildInput, WebsiteRevision) error
	Principal           func(context.Context) (WebsitePrincipal, bool)
	Allow               func(context.Context, string, uuid.UUID) bool
	Audit               func(context.Context, WebsiteAudit)
	Workflow            WebsiteWorkflow
	CheckWrite          func(*http.Request) bool
	Timeout, PreviewTTL time.Duration
}

type WebsiteFile struct{ Label, URL string }
type WebsiteView struct {
	Inventory                                                map[string]string
	Root, CSRF, Locale, Entry, Expected                      string
	Revision, Published                                      int
	Pending, ApprovalRequired, Legacy                        bool
	CanEdit, CanPreview, CanSubmit, CanPublish, CanWithdraw  bool
	CanBuild, CanInspect, CanExport, CanPromote, CanRollback bool
	Attempt, Status, Diagnostic, ReadyCandidate, Predecessor string
	LiveState, LiveCandidate, Activation, PreviewURL         string
	Added, Changed, Removed                                  []string
	Files                                                    []WebsiteFile
	Expires                                                  string
}
