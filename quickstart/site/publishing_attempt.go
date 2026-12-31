package site

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

type websiteReceipt struct {
	Inventory map[string]string `json:"inventory,omitempty"`
	Actor     uuid.UUID
	Scope     string
	WebsiteResult
}

func (p *Publishing) attemptDir() string { return filepath.Join(p.cfg.Site.Root, p.scope, "attempts") }

// Keep the same directory handle for the lock and all receipt operations.
func (p *Publishing) attemptRoot(create bool) (dir *os.Root, result error) {
	base, err := os.OpenRoot(p.cfg.Site.Root)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := base.Close(); closeErr != nil {
			if dir != nil {
				closeErr = errors.Join(closeErr, dir.Close())
				dir = nil
			}
			result = errors.Join(result, closeErr)
		}
	}()
	name := filepath.Join(p.scope, "attempts")
	if create {
		if err = base.Mkdir(name, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
	}
	info, err := base.Lstat(name)
	if err != nil || !info.IsDir() {
		return nil, ErrWebsiteInvalid
	}
	return base.OpenRoot(name)
}

func closeAttempt(c io.Closer, result *error) {
	if err := c.Close(); err != nil {
		*result = errors.Join(*result, ErrWebsiteFailed)
	}
}

func writeAttemptFile(dir *os.Root, name string, a websiteReceipt) error {
	tmp := ".receipt-" + uuid.NewString()
	f, err := dir.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	err = json.NewEncoder(f).Encode(a)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err == nil {
		err = dir.Rename(tmp, name+".json")
	}
	if err != nil {
		return errors.Join(err, dir.Remove(tmp))
	}
	d, err := dir.Open(".")
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}
func (p *Publishing) IssueAttempt(ctx context.Context) (string, error) {
	return p.issueAttempt(ctx, false)
}

// Browser navigation reuses one unclaimed attempt per actor and site.
// Explicit CLI issues remain independent. Only issuance holds the index lock.
func (p *Publishing) issueAttempt(ctx context.Context, reuse bool) (id string, result error) {
	if !p.allowed(ctx, WebsiteBuild, uuid.Nil) || !p.allowed(ctx, WebsiteInspect, uuid.Nil) {
		return "", ErrWebsiteDenied
	}
	actor, _ := p.cfg.Principal(ctx)
	root, err := p.attemptRoot(true)
	if err != nil {
		return "", ErrWebsiteFailed
	}
	defer closeAttempt(root, &result)
	index := "pending-" + actor.ID.String()
	if reuse {
		guard, lockErr := pendingLock(ctx, root, index+".lock")
		if lockErr != nil {
			return "", ErrWebsiteFailed
		}
		defer closeAttempt(guard, &result)
		if pending, lookupErr := p.pendingAttempt(root, index, actor.ID); lookupErr != nil || pending != "" {
			return pending, lookupErr
		}
	}
	return p.createAttempt(root, actor.ID, index, reuse)
}

func (p *Publishing) pendingAttempt(root *os.Root, index string, actor uuid.UUID) (string, error) {
	raw, err := root.ReadFile(index + ".json")
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	var last websiteReceipt
	if err != nil || json.Unmarshal(raw, &last) != nil || last.Actor != actor || last.Scope != p.scope || !validAttemptID(last.Attempt) {
		return "", ErrWebsiteFailed
	}
	current, err := p.readReceipt(root, last.Attempt, actor)
	if err != nil {
		return "", err
	}
	if current.Status == "issued" {
		return current.Attempt, nil
	}
	return "", nil
}

func (p *Publishing) createAttempt(root *os.Root, actor uuid.UUID, index string, reuse bool) (id string, result error) {
	a := websiteReceipt{Actor: actor, Scope: p.scope, WebsiteResult: WebsiteResult{Attempt: uuid.NewString(), Status: "issued"}}

	lock, err := attemptLock(root, a.Attempt+".lock", true)
	if err != nil || lock == nil {
		return "", ErrWebsiteFailed
	}
	defer closeAttempt(lock, &result)
	if writeAttemptFile(root, a.Attempt, a) != nil || (reuse && writeAttemptFile(root, index, a) != nil) {
		return "", ErrWebsiteFailed
	}
	return a.Attempt, nil
}

// Wait only for a concurrent index update, never for rendering.
func pendingLock(ctx context.Context, root *os.Root, name string) (*os.File, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	for {
		f, err := attemptLock(root, name, true)
		if os.IsExist(err) {
			f, err = attemptLock(root, name, false)
		}
		if err != nil || f != nil {
			return f, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func validAttemptID(id string) bool {
	uid, e := uuid.Parse(id)
	return e == nil && uid != uuid.Nil && uid.String() == id
}

func (p *Publishing) readReceipt(root *os.Root, id string, actor uuid.UUID) (websiteReceipt, error) {
	var a websiteReceipt
	if !validAttemptID(id) {
		return a, ErrWebsiteInvalid
	}
	raw, err := root.ReadFile(id + ".json")
	if err != nil || json.Unmarshal(raw, &a) != nil || a.Attempt != id || a.Actor != actor || a.Scope != p.scope {
		return websiteReceipt{}, ErrWebsiteDenied
	}
	return a, nil
}

func (p *Publishing) Attempt(ctx context.Context, id string) (WebsiteResult, error) {
	a, err := p.attempt(ctx, id, false)
	return a.WebsiteResult, err
}
func (p *Publishing) attempt(ctx context.Context, id string, build bool) (receipt websiteReceipt, result error) {
	var empty websiteReceipt
	if !p.allowed(ctx, WebsiteInspect, uuid.Nil) || build && !p.allowed(ctx, WebsiteBuild, uuid.Nil) {
		return empty, ErrWebsiteDenied
	}
	actor, _ := p.cfg.Principal(ctx)
	if !validAttemptID(id) {
		return empty, ErrWebsiteInvalid
	}
	root, openErr := p.attemptRoot(false)
	if openErr != nil {
		return empty, ErrWebsiteInvalid
	}
	defer closeAttempt(root, &result)
	return p.inspectAttempt(ctx, root, id, actor.ID, build)
}

func (p *Publishing) inspectAttempt(ctx context.Context, root *os.Root, id string, actor uuid.UUID, build bool) (receipt websiteReceipt, result error) {
	var empty websiteReceipt
	// A refresh must not claim an issued attempt ahead of its first POST.
	if !build {
		a, err := p.readReceipt(root, id, actor)
		if err != nil {
			return empty, err
		}
		if a.Status == "issued" {
			return a, nil
		}
	}
	lock, err := attemptLock(root, id+".lock", false)
	if err != nil {
		return empty, ErrWebsiteInvalid
	}
	if lock != nil {
		defer closeAttempt(lock, &result)
	}
	a, err := p.readReceipt(root, id, actor)
	if err != nil {
		return empty, err
	}
	if lock == nil && (a.Status == "issued" || a.Status == "running") {
		a.Status = "running"
		return a, nil
	}
	return p.resolveAttempt(ctx, root, a, build)
}

func (p *Publishing) resolveAttempt(ctx context.Context, root *os.Root, a websiteReceipt, build bool) (websiteReceipt, error) {
	var empty websiteReceipt
	switch a.Status {
	case "running":
		a.Status = "interrupted"
		if writeAttemptFile(root, a.Attempt, a) != nil {
			return empty, ErrWebsiteFailed
		}
	case "issued":
		if !build {
			return a, nil
		}
		a.Status = "running"
		if writeAttemptFile(root, a.Attempt, a) != nil {
			return empty, ErrWebsiteFailed
		}
		p.buildAttempt(ctx, &a)
		if writeAttemptFile(root, a.Attempt, a) != nil {
			return empty, ErrWebsiteFailed
		}
	case "ready":
		if _, err := p.publisher.Verify(ctx, a.Candidate); err != nil {
			return empty, ErrWebsiteFailed
		}
	case "cancelled", "failed", "interrupted":
	default:
		return empty, ErrWebsiteInvalid
	}
	return a, nil
}

func (p *Publishing) buildAttempt(ctx context.Context, a *websiteReceipt) {
	run, cancel := context.WithTimeout(ctx, p.cfg.Timeout)
	defer cancel()
	in, e := p.planForAttempt(run, nil, "", a)
	if e == nil {
		c, err := p.publisher.Build(run, in)
		e = err
		if err == nil {
			a.Candidate = c.ID
		}
	}
	if run.Err() != nil {
		e = run.Err()
	}
	if e != nil {
		a.Status = "failed"
		if errors.Is(e, context.Canceled) || errors.Is(e, context.DeadlineExceeded) {
			a.Status = "cancelled"
		}
		a.Candidate = ""
		a.Inventory = nil
		a.Diagnostic = websiteError(e).Error()
		if a.Status == "cancelled" {
			a.Diagnostic = "cancelled"
		}
	} else {
		a.Status = "ready"
	}
}
