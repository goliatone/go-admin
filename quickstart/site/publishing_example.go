package site

import (
	"bytes"
	"context"
	"html/template"

	"github.com/goliatone/go-cms/generator"
)

// ExampleWebsiteRenderer is the synthetic theme used by the publishing walkthrough.
func ExampleWebsiteRenderer(ctx context.Context, page generator.PlanPage) ([]byte, error) {
	var b bytes.Buffer
	if err := exampleWebsiteTheme.Execute(&b, page); err != nil {
		return nil, err
	}
	return b.Bytes(), ctx.Err()
}

var exampleWebsiteTheme = template.Must(template.New("guide").Parse(`<!doctype html><html lang="{{.Locale}}"><title>{{.View.title}}</title><main><h1 id="start">{{.View.title}}</h1><p>{{.View.body}}</p>{{with .View.related}}<a href="{{.}}">Related guide</a>{{end}}{{with .View.image}}<img src="{{.}}" alt="Guide illustration">{{end}}</main></html>`))

// ExampleWebsiteViews supplies isolated synthetic states for the admin shell.
func ExampleWebsiteViews(root string) map[string]WebsiteView {
	out := map[string]WebsiteView{}
	for _, state := range []string{"empty", "submit", "pending", "legacy", "denied", "stale", "failed", "cancelled", "interrupted", "recovered", "export-only", "unknown", "first", "active", "rollback"} {
		v := WebsiteView{Root: root, Entry: "guide", Locale: "fr", Expected: "reviewed", Revision: 3, Published: 2, CanPreview: true, CanEdit: true, CanPublish: true, CanWithdraw: true, CanInspect: true, CanBuild: true, CanExport: true, Attempt: "attempt", Status: "ready", LiveState: "unknown", ReadyCandidate: "candidate-b", Predecessor: "candidate-a", Expires: "2031-01-01T00:00:00Z", Added: []string{"/fr/start"}, Changed: []string{"/fr/docs"}, Removed: []string{"/fr/old"}, Files: []WebsiteFile{{"Guide", root + BuildsPath + "/candidate-b/files/guide"}}, PreviewURL: root + PreviewPath + "/guide/3/fr"}
		switch state {
		case "empty":
			v = WebsiteView{Root: root, LiveState: "first", CanBuild: true, CanInspect: true, Attempt: "attempt", Status: "issued"}
		case "submit":
			v.CanSubmit = true
			v.ApprovalRequired = true
			v.CanPublish = false
		case "legacy":
			v.Legacy = true
			v.CanPublish = false
			v.CanWithdraw = false
			v.CanPreview = false
			v.Revision = 0
			v.Published = 0
		case "pending":
			v.Pending = true
			v.ApprovalRequired = true
			v.CanPublish = false
			v.Status = "running"
		case "denied":
			v = WebsiteView{Root: root, Diagnostic: "denied"}
		case "stale", "failed", "interrupted", "cancelled":
			v.Diagnostic = state
			v.Status = state
		case "export-only":
			v.LiveState = state
		case "first":
			v.LiveState = state
			v.CanPromote = true
			v.Predecessor = ""
		case "active", "rollback":
			v.LiveState = "active"
			v.LiveCandidate = "candidate-a"
			v.Activation = "activation"
			v.CanPromote = state == "active"
			v.CanRollback = state == "rollback"
		}
		out[state] = v
	}
	return out
}
