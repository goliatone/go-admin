package site

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

type websiteReceipt struct {
	Inventory map[string]string `json:",omitempty"`
	Actor     uuid.UUID
	Scope     string
	WebsiteResult
}

func (p *Publishing) attemptDir() string { return filepath.Join(p.cfg.Site.Root, p.scope, "attempts") }
func (p *Publishing) storeReceipt(a websiteReceipt) error {
	return p.writeAttemptFile(a.Attempt, a)
}

func (p *Publishing) writeAttemptFile(name string, a websiteReceipt) error {
	dir := p.attemptDir()
	f, err := os.CreateTemp(dir, ".receipt-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(a)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err = os.Rename(f.Name(), filepath.Join(dir, name+".json")); err != nil {
		return err
	}
	d, err := os.Open(dir)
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
func (p *Publishing) issueAttempt(ctx context.Context, reuse bool) (string, error) {
	if !p.allowed(ctx, WebsiteBuild, uuid.Nil) || !p.allowed(ctx, WebsiteInspect, uuid.Nil) {
		return "", ErrWebsiteDenied
	}
	actor, _ := p.cfg.Principal(ctx)
	dir := p.attemptDir()
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return "", ErrWebsiteFailed
	}
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
		return "", ErrWebsiteFailed
	}
	index := "pending-" + actor.ID.String()
	if reuse {
		guard, e := pendingLock(ctx, filepath.Join(dir, index+".lock"))
		if e != nil {
			return "", ErrWebsiteFailed
		}
		defer guard.Close()
		raw, e := os.ReadFile(filepath.Join(dir, index+".json"))
		if e == nil {
			var last websiteReceipt
			if json.Unmarshal(raw, &last) != nil || last.Actor != actor.ID || last.Scope != p.scope || !validAttemptID(last.Attempt) {
				return "", ErrWebsiteFailed
			}
			current, e := p.readReceipt(last.Attempt, actor.ID)
			if e != nil {
				return "", e
			}
			if current.Status == "issued" {
				return current.Attempt, nil
			}
		} else if !os.IsNotExist(e) {
			return "", ErrWebsiteFailed
		}
	}
	a := websiteReceipt{Actor: actor.ID, Scope: p.scope, WebsiteResult: WebsiteResult{Attempt: uuid.NewString(), Status: "issued"}}
	lock, err := attemptLock(filepath.Join(dir, a.Attempt+".lock"), true)
	if err != nil || lock == nil {
		return "", ErrWebsiteFailed
	}
	defer lock.Close()
	if p.storeReceipt(a) != nil || (reuse && p.writeAttemptFile(index, a) != nil) {
		return "", ErrWebsiteFailed
	}
	return a.Attempt, nil
}

// Wait only for a concurrent index update, never for rendering.
func pendingLock(ctx context.Context, path string) (*os.File, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	for {
		f, err := attemptLock(path, true)
		if os.IsExist(err) {
			f, err = attemptLock(path, false)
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

func (p *Publishing) readReceipt(id string, actor uuid.UUID) (websiteReceipt, error) {
	var a websiteReceipt
	raw, err := os.ReadFile(filepath.Join(p.attemptDir(), id+".json"))
	if err != nil || json.Unmarshal(raw, &a) != nil || a.Attempt != id || a.Actor != actor || a.Scope != p.scope {
		return websiteReceipt{}, ErrWebsiteDenied
	}
	return a, nil
}

func (p *Publishing) Attempt(ctx context.Context, id string) (WebsiteResult, error) {
	a, err := p.attempt(ctx, id, false)
	return a.WebsiteResult, err
}
func (p *Publishing) attempt(ctx context.Context, id string, build bool) (websiteReceipt, error) {
	var empty websiteReceipt
	if !p.allowed(ctx, WebsiteInspect, uuid.Nil) || build && !p.allowed(ctx, WebsiteBuild, uuid.Nil) {
		return empty, ErrWebsiteDenied
	}
	actor, _ := p.cfg.Principal(ctx)
	if !validAttemptID(id) {
		return empty, ErrWebsiteInvalid
	}
	dir := p.attemptDir()
	if info, e := os.Lstat(dir); e != nil || !info.IsDir() {
		return empty, ErrWebsiteInvalid
	}
	// A refresh must not claim an issued attempt ahead of its first POST.
	if !build {
		a, err := p.readReceipt(id, actor.ID)
		if err != nil {
			return empty, err
		}
		if a.Status == "issued" {
			return a, nil
		}
	}
	lock, err := attemptLock(filepath.Join(dir, id+".lock"), false)
	if err != nil {
		return empty, ErrWebsiteInvalid
	}
	if lock != nil {
		defer lock.Close()
	}
	a, err := p.readReceipt(id, actor.ID)
	if err != nil {
		return empty, err
	}
	if lock == nil && (a.Status == "issued" || a.Status == "running") {
		a.Status = "running"
		return a, nil
	}
	switch a.Status {
	case "running":
		a.Status = "interrupted"
		if p.storeReceipt(a) != nil {
			return empty, ErrWebsiteFailed
		}
	case "issued":
		if !build {
			return a, nil
		}
		a.Status = "running"
		if p.storeReceipt(a) != nil {
			return empty, ErrWebsiteFailed
		}
		run, cancel := context.WithTimeout(ctx, p.cfg.Timeout)
		defer cancel()
		in, e := p.planForAttempt(run, nil, "", &a)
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
		if p.storeReceipt(a) != nil {
			return empty, ErrWebsiteFailed
		}
	case "ready":
		if _, err = p.publisher.Verify(ctx, a.Candidate); err != nil {
			return empty, ErrWebsiteFailed
		}
	case "cancelled", "failed", "interrupted":
	default:
		return empty, ErrWebsiteInvalid
	}
	return a, nil
}
