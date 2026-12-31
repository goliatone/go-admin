package site

import (
	"context"
	"os"

	"github.com/goliatone/go-admin/admin"
	pub "github.com/goliatone/go-admin/pkg/go-site"
	command "github.com/goliatone/go-command"
	"github.com/google/uuid"
)

type websiteCommand[T any] struct {
	run func(context.Context, T) (WebsiteResult, error)
}

func (c websiteCommand[T]) Execute(ctx context.Context, m T) error {
	result, err := c.run(ctx, m)
	if sink := command.ResultFromContext[WebsiteResult](ctx); sink != nil {
		if err != nil {
			sink.StoreError(err)
		} else {
			sink.Store(result)
		}
	}
	return err
}

func registerWebsiteCommand[T any](set *admin.CommandRegistrationSet, name string, parse func(string, string) T, run func(context.Context, T) (WebsiteResult, error)) error {
	if err := admin.RegisterSetCommand[T](set, &websiteCommand[T]{run}); err != nil {
		return err
	}
	return admin.RegisterSetMessageResultFactory[T, WebsiteResult](set, name, func(m map[string]any, ids []string) (T, error) {
		var zero T
		if len(ids) != 0 {
			return zero, ErrWebsiteInvalid
		}
		if name == WebsiteBuild {
			attempt, ok := m["attempt"].(string)
			if !ok || len(m) != 1 {
				return zero, ErrWebsiteInvalid
			}
			return parse(attempt, ""), nil
		}
		candidate, c := m["candidate"].(string)
		expected, a := m["expected"].(string)
		if !c || !a || len(m) != 2 {
			return zero, ErrWebsiteInvalid
		}
		return parse(candidate, expected), nil
	})
}

func (p *Publishing) RegisterCommands(bus *admin.CommandBus) (admin.CommandRegistrationHandle, error) {
	if bus == nil {
		return nil, ErrWebsiteInvalid
	}
	set, err := bus.NewRegistrationSet("website." + p.scope)
	if err != nil {
		return nil, err
	}
	err = registerWebsiteCommand(set, WebsiteBuild, func(attempt, _ string) BuildWebsite { return BuildWebsite{attempt} }, p.build)
	if err != nil {
		return nil, err
	}
	err = registerWebsiteCommand(set, WebsitePromote, func(candidate, expected string) PromoteWebsite {
		return PromoteWebsite{candidate, expected}
	}, func(ctx context.Context, m PromoteWebsite) (WebsiteResult, error) {
		return p.activate(ctx, WebsitePromote, m.Candidate, m.Expected)
	})
	if err != nil {
		return nil, err
	}
	err = registerWebsiteCommand(set, WebsiteRollback, func(candidate, expected string) RollbackWebsite {
		return RollbackWebsite{candidate, expected}
	}, func(ctx context.Context, m RollbackWebsite) (WebsiteResult, error) {
		return p.activate(ctx, WebsiteRollback, m.Candidate, m.Expected)
	})
	if err != nil {
		return nil, err
	}
	return set.Commit()
}
func (p *Publishing) build(ctx context.Context, m BuildWebsite) (WebsiteResult, error) {
	receipt, e := p.attempt(ctx, m.Attempt, true)
	result := receipt.WebsiteResult
	p.audit(ctx, WebsiteAudit{Operation: WebsiteBuild, Attempt: m.Attempt, Candidate: result.Candidate, Outcome: result.Status}, e)
	return result, websiteError(e)
}
func (p *Publishing) activate(ctx context.Context, op, id, expected string) (result WebsiteResult, err error) {
	defer func() {
		err = websiteError(err)
		p.audit(ctx, WebsiteAudit{Operation: op, Candidate: id, Expected: expected, Activation: result.Activation}, err)
	}()
	if !p.allowed(ctx, op, uuid.Nil) {
		return result, ErrWebsiteDenied
	}
	if p.cfg.Site.Mode != pub.Local {
		return result, ErrWebsiteUnsupported
	}
	var a pub.Activation
	switch op {
	case WebsitePromote:
		a, err = p.publisher.Promote(ctx, id, expected)
	case WebsiteRollback:
		a, err = p.publisher.Rollback(ctx, id, expected)
	default:
		return result, ErrWebsiteInvalid
	}
	if err != nil {
		return result, err
	}
	return WebsiteResult{Status: "active", Candidate: a.CandidateID, Activation: a.ID}, nil
}
func dispatchWebsite(ctx context.Context, bus *admin.CommandBus, name string, params map[string]any) (WebsiteResult, error) {
	out, err := bus.DispatchByNameWithOutcome(ctx, name, params, nil, command.DispatchOptions{})
	if err != nil {
		return WebsiteResult{}, websiteError(err)
	}
	result, ok := out.Result.(WebsiteResult)
	if !ok {
		return WebsiteResult{}, ErrWebsiteFailed
	}
	return result, nil
}
func (p *Publishing) Inspect(ctx context.Context, id string) (pub.Candidate, error) {
	if !p.allowed(ctx, WebsiteInspect, uuid.Nil) {
		return pub.Candidate{}, ErrWebsiteDenied
	}
	c, err := p.publisher.Verify(ctx, id)
	c.Directory = ""
	return c, websiteError(err)
}
func (p *Publishing) Export(ctx context.Context, id string) (data []byte, err error) {
	defer func() {
		err = websiteError(err)
		p.audit(ctx, WebsiteAudit{Operation: WebsiteExport, Candidate: id}, err)
	}()
	if !p.allowed(ctx, WebsiteExport, uuid.Nil) {
		return nil, ErrWebsiteDenied
	}
	return p.publisher.Archive(ctx, id)
}

// WebsiteCLI uses the same trusted actor context and registered bus as HTTP.
// Issue before dispatch so a lost build response is recoverable by attempt ID.
type WebsiteCLI struct {
	Service *Publishing
	Bus     *admin.CommandBus
}

func (cli WebsiteCLI) Run(ctx context.Context, args ...string) (WebsiteResult, error) {
	p := cli.Service
	var empty WebsiteResult
	if p == nil || cli.Bus == nil || len(args) == 0 {
		return empty, ErrWebsiteInvalid
	}
	switch args[0] {
	case "issue":
		if len(args) != 1 {
			break
		}
		id, e := p.IssueAttempt(ctx)
		if e != nil {
			return empty, e
		}
		return WebsiteResult{Attempt: id, Status: "issued"}, nil
	case "build", "attempt", "replay":
		if len(args) != 2 {
			break
		}
		if args[0] == "build" {
			return dispatchWebsite(ctx, cli.Bus, WebsiteBuild, map[string]any{"attempt": args[1]})
		}
		if args[0] == "attempt" {
			return p.Attempt(ctx, args[1])
		}
		return p.replay(ctx, args[1])
	case "promote", "rollback":
		if len(args) != 3 {
			break
		}
		return dispatchWebsite(ctx, cli.Bus, "website."+args[0], map[string]any{"candidate": args[1], "expected": args[2]})
	}
	return empty, ErrWebsiteInvalid
}

func (p *Publishing) replay(ctx context.Context, id string) (empty WebsiteResult, result error) {
	if !p.allowed(ctx, WebsiteInspect, uuid.Nil) {
		return empty, ErrWebsiteDenied
	}
	data, e := p.Export(ctx, id)
	if e != nil {
		return empty, e
	}
	c := p.cfg.Site
	c.Root, e = os.MkdirTemp(c.Root, ".replay-")
	if e != nil {
		return empty, ErrWebsiteFailed
	}
	defer func() {
		if err := os.RemoveAll(c.Root); err != nil && result == nil {
			result = ErrWebsiteFailed
		}
	}()
	q, e := pub.Open(ctx, c)
	if e != nil {
		return empty, ErrWebsiteFailed
	}
	rebuilt, e := q.Rebuild(ctx, data, id)
	if e != nil {
		return empty, websiteError(e)
	}
	return WebsiteResult{Candidate: rebuilt.ID, Status: "verified"}, nil
}
