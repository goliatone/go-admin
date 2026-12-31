package site

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

var ErrConflict = errors.New("site: stale activation or baseline")
var errExpiredCandidate = fmt.Errorf("%w: expired candidate", ErrConflict)
var ErrExternal = errors.New("site: local activation disabled")

type Activation struct{ ID, CandidateID string }
type transition struct {
	Activation
	Operation, Prior string
}

type state struct {
	Version int
	Scope   Scope
	History []transition
}

type envelope struct {
	State  state
	Digest string
}

func (s state) last() transition {
	if len(s.History) == 0 {
		return transition{}
	}
	return s.History[len(s.History)-1]
}

const stateName = "active.json"
const activationLock = "activation.lock"

// Initialize explicitly creates the empty state. The lock file also records
// initialization so losing the state cannot silently authorize a fresh site.
func (p *Publisher) Initialize(ctx context.Context) (result error) {
	if p.cfg.Mode != Local {
		return ErrExternal
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	lock, err := p.lock(ctx, true)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := lock.Close(); closeErr != nil {
			result = errors.Join(result, closeErr)
		}
	}()
	// Serialize first setup independently. Only publish the permanent lock
	// once empty state is durable. An existing lock also protects legacy sites.
	marker := filepath.Join(p.root, activationLock)
	if _, err = os.Lstat(marker); !os.IsNotExist(err) {
		return errors.New("site already initialized or lock inaccessible")
	}
	if _, err = os.Lstat(filepath.Join(p.root, stateName)); !os.IsNotExist(err) {
		// A previous setup may have stopped between commit and marker creation.
		s, loadErr := p.loadState()
		if loadErr != nil {
			return loadErr
		}
		if len(s.History) != 0 {
			return errors.New("activation lock missing from existing site")
		}
	}
	if err = p.syncPath(filepath.Dir(p.root)); err != nil {
		return err
	}
	if err = p.commit(ctx, state{Version: format, Scope: p.cfg.Scope}); err != nil {
		return err
	}
	root, err := os.OpenRoot(p.root)
	if err != nil {
		return err
	}
	f, err := root.OpenFile(activationLock, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		return errors.Join(err, root.Close())
	}
	if err = errors.Join(f.Sync(), f.Close(), root.Close()); err != nil {
		return err
	}
	return p.syncPath(p.root)
}

func (p *Publisher) readState(ctx context.Context) (state, error) {
	if p.cfg.Mode != Local {
		return state{}, ErrExternal
	}
	if err := ctx.Err(); err != nil {
		return state{}, err
	}
	info, err := os.Lstat(filepath.Join(p.root, activationLock))
	if err != nil || !info.Mode().IsRegular() {
		return state{}, errors.New("missing or invalid activation lock")
	}
	return p.loadState()
}

func (p *Publisher) loadState() (state, error) {
	raw, err := regular(p.root, stateName, maxDescriptor)
	if err != nil {
		return state{}, fmt.Errorf("load activation: %w", err)
	}
	var e envelope
	if json.Unmarshal(raw, &e) != nil || e.State.Version != format || e.State.Scope != p.cfg.Scope {
		return state{}, errors.New("invalid activation state")
	}
	b, err := canonical(e.State)
	if err != nil || Digest(b) != e.Digest {
		return state{}, errors.New("damaged activation state")
	}
	prior := ""
	ids, live := map[string]bool{}, map[string]bool{}
	for _, tr := range e.State.History {
		if !validID(tr.ID) || !validID(tr.CandidateID) || tr.Prior != prior || ids[tr.ID] || (tr.Operation != "promote" && (tr.Operation != "rollback" || !live[tr.CandidateID])) {
			return state{}, errors.New("invalid activation history")
		}
		ids[tr.ID] = true
		live[tr.CandidateID] = true
		prior = tr.ID
	}
	return e.State, nil
}

func (p *Publisher) commit(ctx context.Context, s state) error {
	body, err := canonical(s)
	if err != nil {
		return err
	}
	data, err := canonical(envelope{s, Digest(body)})
	if err != nil {
		return err
	}
	if len(data) > maxDescriptor {
		return errors.New("activation state too large")
	}
	f, err := os.CreateTemp(p.root, ".active-")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err == nil {
		err = ctx.Err()
	}
	if err == nil {
		err = os.Rename(f.Name(), filepath.Join(p.root, stateName))
	}
	if err != nil {
		if removeErr := os.Remove(f.Name()); removeErr != nil {
			return errors.Join(err, removeErr)
		}
		return err
	}
	return p.syncPath(p.root)
}

func (p *Publisher) Active(ctx context.Context) (Activation, error) {
	s, err := p.readState(ctx)
	return s.last().Activation, err
}

// VerifiedActive checks the recorded files and archive under their original
// manifest. A rollout can change the theme or policy for the next build.
func (p *Publisher) VerifiedActive(ctx context.Context) (Activation, error) {
	active, err := p.Active(ctx)
	if err != nil {
		return Activation{}, err
	}
	if _, err = p.activeBaseline(ctx, active.CandidateID); err != nil {
		return Activation{}, err
	}
	return active, nil
}

// WasActive checks verified activation history for display only.
// Rollback rechecks eligibility and the expected activation under the writer lock.
func (p *Publisher) WasActive(ctx context.Context, candidate string) (bool, error) {
	s, err := p.readState(ctx)
	if err != nil {
		return false, err
	}
	for _, tr := range s.History {
		if tr.CandidateID == candidate {
			return true, nil
		}
	}
	return false, nil
}

// The active candidate may predate a policy or theme change. Verify its
// recorded bytes without applying today's settings to yesterday's inventory.
func (p *Publisher) activeBaseline(ctx context.Context, id string) (Inventory, error) {
	if id == "" {
		return normalize(Inventory{Scope: p.cfg.Scope}), nil
	}
	dir := p.directory(id)
	m, err := p.manifest(dir, id)
	if err != nil {
		return Inventory{}, err
	}
	if err = checkNames(m.Files, m.Redirects); err != nil {
		return Inventory{}, err
	}
	if err = verifyTree(ctx, dir, m); err != nil {
		return Inventory{}, err
	}
	raw, err := regular(dir, archiveName, maxArchive)
	if err != nil || Digest(raw) != m.InputDigest {
		return Inventory{}, errors.New("damaged active archive")
	}
	for _, f := range m.Files {
		if err = ctx.Err(); err != nil {
			return Inventory{}, err
		}
		if _, err = checked(dir, f); err != nil {
			return Inventory{}, err
		}
	}
	return (Candidate{ID: id, Manifest: m}).Inventory(), nil
}

func (p *Publisher) Promote(ctx context.Context, id, expected string) (Activation, error) {
	return p.transition(ctx, "promote", id, expected)
}

func (p *Publisher) Rollback(ctx context.Context, id, expected string) (Activation, error) {
	return p.transition(ctx, "rollback", id, expected)
}

func (p *Publisher) transition(ctx context.Context, op, id, expected string) (activation Activation, result error) {
	var empty Activation
	if p.cfg.Mode != Local {
		return empty, ErrExternal
	}
	lock, err := p.lock(ctx, false)
	if err != nil {
		return empty, err
	}
	defer func() {
		if closeErr := lock.Close(); closeErr != nil {
			result = errors.Join(result, closeErr)
		}
	}()
	s, err := p.readState(ctx)
	if err != nil {
		return empty, err
	}
	c, err := p.verifiedSeal(ctx, id)
	if err != nil {
		return empty, err
	}
	expiry := c.Manifest.ExpiresAt
	if !expiry.IsZero() && !time.Now().Before(expiry) {
		return empty, errExpiredCandidate
	}
	last := s.last()
	if last.Operation == op && last.CandidateID == id && last.Prior == expected {
		return last.Activation, nil
	}
	if last.ID != expected {
		return empty, ErrConflict
	}
	if err = p.checkTransition(ctx, s, c, op); err != nil {
		return empty, err
	}
	return p.activate(ctx, s, c, op, expected)
}

func (p *Publisher) checkTransition(ctx context.Context, s state, c Candidate, op string) error {
	if op == "promote" {
		prior, err := p.activeBaseline(ctx, s.last().CandidateID)
		if err != nil {
			return err
		}
		sum, err := InventoryDigest(prior)
		if err != nil || sum != c.Manifest.BaselineDigest {
			return ErrConflict
		}
	}
	seen := map[string]bool{}
	for _, tr := range s.History {
		if err := ctx.Err(); err != nil {
			return err
		}
		if seen[tr.CandidateID] {
			continue
		}
		seen[tr.CandidateID] = true
		old, err := p.manifest(p.directory(tr.CandidateID), tr.CandidateID)
		if err != nil {
			return err
		}
		if err = immutableURLs(old.Files, old.Redirects, c.Manifest); err != nil {
			return err
		}
	}
	if op == "rollback" && !seen[c.ID] {
		return errors.New("candidate was never active")
	}
	return nil
}

func (p *Publisher) activate(ctx context.Context, s state, c Candidate, op, expected string) (Activation, error) {
	var empty Activation
	id, expiry := c.ID, c.Manifest.ExpiresAt
	var token [32]byte
	if _, err := rand.Read(token[:]); err != nil {
		return empty, err
	}
	a := Activation{hex.EncodeToString(token[:]), id}
	s.History = append(s.History, transition{a, op, expected})
	if !expiry.IsZero() && !time.Now().Before(expiry) {
		return empty, errExpiredCandidate
	}
	if err := p.commit(ctx, s); err != nil {
		return empty, err
	}
	return a, nil
}

func immutableURLs(files []File, redirects map[string]string, next Manifest) error {
	prior := map[string]File{}
	for _, f := range files {
		prior[f.Route] = f
		if f.Immutable && next.Redirects[f.Route] != "" {
			return fmt.Errorf("redirect replaces immutable URL %q", f.Route)
		}
	}
	for _, f := range next.Files {
		a, ok := prior[f.Route]
		if f.Immutable && redirects[f.Route] != "" || ok && (a.Immutable || f.Immutable) && a != f {
			return fmt.Errorf("changed immutable URL %q", f.Route)
		}
	}
	return nil
}
