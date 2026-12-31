package admin

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/goliatone/go-admin/internal/primitives"

	"github.com/goliatone/go-featuregate/adapters/optionsadapter"
	"github.com/goliatone/go-featuregate/ferrors"
	"github.com/goliatone/go-featuregate/gate"
	"github.com/goliatone/go-featuregate/store"
	"github.com/goliatone/go-options/pkg/state"
)

var (
	// ErrPreferencesStoreRequired indicates a missing preferences store.
	ErrPreferencesStoreRequired = optionsadapter.ErrPreferencesStoreRequired
	// ErrPreferencesScopeMetadataInvalid indicates malformed options scope metadata.
	ErrPreferencesScopeMetadataInvalid = optionsadapter.ErrPreferencesScopeMetadataInvalid
	// ErrPreferencesPathInvalid indicates an invalid flatten/unflatten path.
	ErrPreferencesPathInvalid = optionsadapter.ErrPreferencesPathInvalid
)

// PreferencesOption customizes the PreferencesStore adapter.
type PreferencesOption func(*PreferencesStoreAdapter)

// PreferencesStoreAdapter adapts admin.PreferencesStore into a state.Store.
type PreferencesStoreAdapter struct {
	delegate      *optionsadapter.PreferencesStoreAdapter
	keyPrefix     string
	keys          []string
	deleteMissing bool
}

// NewPreferencesStoreAdapter constructs a new adapter for PreferencesStore.
func NewPreferencesStoreAdapter(store PreferencesStore, opts ...PreferencesOption) *PreferencesStoreAdapter {
	adapter := &PreferencesStoreAdapter{deleteMissing: true}
	for _, opt := range opts {
		if opt != nil {
			opt(adapter)
		}
	}

	upstreamOpts := make([]optionsadapter.PreferencesOption, 0, 3)
	if prefix := strings.TrimSpace(adapter.keyPrefix); prefix != "" {
		upstreamOpts = append(upstreamOpts, optionsadapter.WithKeyPrefix(prefix))
	}
	if len(adapter.keys) > 0 {
		upstreamOpts = append(upstreamOpts, optionsadapter.WithKeys(adapter.keys...))
	}
	// Keep historical go-admin behavior: Save deletes keys missing from snapshot.
	upstreamOpts = append(upstreamOpts, optionsadapter.WithDeleteMissing(adapter.deleteMissing))

	var bridge optionsadapter.PreferencesStore
	if store != nil {
		bridge = &preferencesStoreBridge{store: store}
	}
	adapter.delegate = optionsadapter.NewPreferencesStoreAdapter(bridge, upstreamOpts...)
	return adapter
}

// WithKeyPrefix overrides the key prefix used for domain names.
func WithKeyPrefix(prefix string) PreferencesOption {
	return func(adapter *PreferencesStoreAdapter) {
		if adapter == nil {
			return
		}
		adapter.keyPrefix = strings.TrimSpace(prefix)
	}
}

// WithKeys restricts loads to the provided feature keys (without prefix).
func WithKeys(keys ...string) PreferencesOption {
	return func(adapter *PreferencesStoreAdapter) {
		if adapter == nil {
			return
		}
		cleaned := make([]string, 0, len(keys))
		for _, key := range keys {
			key = strings.TrimSpace(key)
			if key == "" {
				continue
			}
			cleaned = append(cleaned, key)
		}
		adapter.keys = cleaned
	}
}

// WithDeleteMissing controls whether Save deletes persisted keys missing in snapshot.
func WithDeleteMissing(enabled bool) PreferencesOption {
	return func(adapter *PreferencesStoreAdapter) {
		if adapter == nil {
			return
		}
		adapter.deleteMissing = enabled
	}
}

// Load implements state.Store.
func (a *PreferencesStoreAdapter) Load(ctx context.Context, ref state.Ref) (map[string]any, state.Meta, bool, error) {
	if a == nil || a.delegate == nil {
		return nil, state.Meta{}, false, prefStoreRequiredError(ref, "load")
	}
	return a.delegate.Load(ctx, ref)
}

// Save implements state.Store.
func (a *PreferencesStoreAdapter) Save(ctx context.Context, ref state.Ref, snapshot map[string]any, meta state.Meta) (state.Meta, error) {
	_ = meta // upstream adapter currently ignores state.Meta.
	if a == nil || a.delegate == nil {
		return state.Meta{}, prefStoreRequiredError(ref, "save")
	}
	return a.delegate.Save(ctx, ref, snapshot, state.Meta{})
}

func prefStoreRequiredError(ref state.Ref, operation string) error {
	meta := map[string]any{
		ferrors.MetaAdapter:   "options_preferences",
		ferrors.MetaStore:     "preferences",
		ferrors.MetaOperation: operation,
		ferrors.MetaScope:     ref.Scope,
	}
	if domain := strings.TrimSpace(ref.Domain); domain != "" {
		meta[ferrors.MetaDomain] = domain
	}
	return ferrors.WrapSentinel(ErrPreferencesStoreRequired, "optionsadapter: preferences store is required", meta)
}

// NewPreferenceFlagStore isolates each flag before the options adapter expands
// dotted paths. Both "users" and "users.signup" are independent booleans.
func NewPreferenceFlagStore(prefs PreferencesStore) store.ReadWriter {
	return &preferenceFlagStore{bridge: &preferencesStoreBridge{store: prefs, exactFlags: true}}
}

type preferenceFlagStore struct{ bridge *preferencesStoreBridge }

func (s *preferenceFlagStore) forKey(key string) *optionsadapter.Store {
	adapter := optionsadapter.NewPreferencesStoreAdapter(s.bridge, optionsadapter.WithKeys(gate.NormalizeKey(key)), optionsadapter.WithDeleteMissing(true))
	return optionsadapter.NewStore(adapter)
}

func (s *preferenceFlagStore) GetAll(ctx context.Context, key string, chain gate.ScopeChain) ([]store.OverrideMatch, error) {
	return s.forKey(key).GetAll(ctx, key, chain)
}
func (s *preferenceFlagStore) Set(ctx context.Context, key string, scope gate.ScopeRef, enabled bool, actor gate.ActorRef) error {
	return s.forKey(key).Set(ctx, key, scope, enabled, actor)
}
func (s *preferenceFlagStore) Unset(ctx context.Context, key string, scope gate.ScopeRef, actor gate.ActorRef) error {
	return s.forKey(key).Unset(ctx, key, scope, actor)
}

type flagLayerKey struct {
	bridge *preferencesStoreBridge
	level  PreferenceLevel
	scope  PreferenceScope
}

type flagLayerRead struct {
	once      sync.Once
	effective map[string]any
	err       error
}

type preferencesStoreBridge struct {
	exactFlags bool
	store      PreferencesStore
}

func (b *preferencesStoreBridge) Resolve(ctx context.Context, input optionsadapter.PreferencesResolveInput) (optionsadapter.PreferencesSnapshot, error) {
	if b == nil || b.store == nil {
		return optionsadapter.PreferencesSnapshot{}, ErrPreferencesStoreRequired
	}
	levels := make([]PreferenceLevel, 0, len(input.Levels))
	for _, level := range input.Levels {
		levels = append(levels, PreferenceLevel(level))
	}
	in := PreferencesResolveInput{
		Scope:  fromUpstreamScope(input.Scope),
		Levels: levels,
		Keys:   append([]string(nil), input.Keys...),
	}
	// Read a layer once per request and return only the exact key to the
	// path adapter. Ordinary filtered preference reads keep their own filters.
	cache := preferenceReadsFromContext(ctx)
	if cache != nil && len(levels) == 1 && (b.exactFlags || (in.Scope == (PreferenceScope{}) && len(in.Keys) == 0 && levels[0] == PreferenceLevelSystem)) {
		return b.resolveFlagLayer(ctx, cache, in)
	}
	snapshot, err := b.store.Resolve(ctx, in)
	if err != nil {
		return optionsadapter.PreferencesSnapshot{}, err
	}
	return optionsadapter.PreferencesSnapshot{Effective: snapshot.Effective}, nil
}

func (b *preferencesStoreBridge) Upsert(ctx context.Context, input optionsadapter.PreferencesUpsertInput) (optionsadapter.PreferencesSnapshot, error) {
	if b == nil || b.store == nil {
		return optionsadapter.PreferencesSnapshot{}, ErrPreferencesStoreRequired
	}
	defer invalidatePreferenceReads(ctx)
	snapshot, err := b.store.Upsert(ctx, PreferencesUpsertInput{
		Scope:  fromUpstreamScope(input.Scope),
		Level:  PreferenceLevel(input.Level),
		Values: input.Values,
	})
	if err != nil {
		return optionsadapter.PreferencesSnapshot{}, err
	}
	return optionsadapter.PreferencesSnapshot{Effective: snapshot.Effective}, nil
}

func (b *preferencesStoreBridge) Delete(ctx context.Context, input optionsadapter.PreferencesDeleteInput) error {
	if b == nil || b.store == nil {
		return ErrPreferencesStoreRequired
	}
	defer invalidatePreferenceReads(ctx)
	return b.store.Delete(ctx, PreferencesDeleteInput{
		Scope: fromUpstreamScope(input.Scope),
		Level: PreferenceLevel(input.Level),
		Keys:  append([]string(nil), input.Keys...),
	})
}

func fromUpstreamScope(scope optionsadapter.PreferenceScope) PreferenceScope {
	return PreferenceScope{
		TenantID: scope.TenantID,
		OrgID:    scope.OrgID,
		UserID:   scope.UserID,
	}
}

var _ optionsadapter.PreferencesStore = (*preferencesStoreBridge)(nil)
var _ state.Store[map[string]any] = (*PreferencesStoreAdapter)(nil)

func (b *preferencesStoreBridge) resolveFlagLayer(ctx context.Context, cache *preferenceReads, in PreferencesResolveInput) (optionsadapter.PreferencesSnapshot, error) {
	keys := in.Keys
	layer := flagLayerKey{b, in.Levels[0], in.Scope}
	value, _ := cache.flagLayers.LoadOrStore(layer, &flagLayerRead{})
	read, ok := value.(*flagLayerRead)
	if !ok || read == nil {
		return optionsadapter.PreferencesSnapshot{}, errors.New("invalid request flag cache entry")
	}
	in.Keys = nil
	read.once.Do(func() {
		snapshot, err := b.store.Resolve(ctx, in)
		if err != nil {
			read.err = err
			cache.flagLayers.CompareAndDelete(layer, read)
			return
		}
		read.effective = primitives.CloneAnyMapDeep(snapshot.Effective)
	})
	effective := read.effective
	if len(keys) > 0 {
		effective = make(map[string]any, len(keys))
		for _, key := range keys {
			if value, ok := read.effective[key]; ok {
				effective[key] = value
			}
		}
	}
	return optionsadapter.PreferencesSnapshot{Effective: primitives.CloneAnyMapDeep(effective)}, read.err
}
