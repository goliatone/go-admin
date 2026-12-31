package site

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/goliatone/go-cms/generator"
)

type Mode string

const (
	Local      Mode = "local"
	ExportOnly Mode = "export"
)

// Config comes from the host. Freeze its maps and callbacks while a publisher is in use.
// Reserved and HostRoutes are absolute URL paths. Publication routes are mount-relative.
type Config struct {
	Root                                   string
	Scope                                  Scope
	Versions                               Versions
	Locales, Reserved, ApprovedRetirements []string
	HostRoutes                             map[string][]string
	ApprovedRedirects                      map[string]string
	Mode                                   Mode
	FirstPublication, AllowEmpty           bool
	Baseline                               *Inventory
	BaselineDigest                         string
	Render                                 generator.PlanRenderer
	Workers                                int
	RenderTimeout                          time.Duration
}

type Publisher struct {
	cfg                 Config
	root, mount, policy string
	base                *url.URL
	syncPath            func(string) error
}

func Open(ctx context.Context, c Config) (*Publisher, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	base, err := baseURL(c.Scope.BaseURL)
	if err != nil {
		return nil, err
	}
	if err = validatePublisherConfig(c); err != nil {
		return nil, err
	}
	c.Locales = sorted(c.Locales)
	if err = validateSitePaths(&c); err != nil {
		return nil, err
	}
	policy, err := canonical([]any{sorted(c.Reserved), c.HostRoutes, c.ApprovedRedirects, sorted(c.ApprovedRetirements), c.AllowEmpty})
	if err != nil {
		return nil, err
	}
	root, err := publisherDirectory(c)
	if err != nil {
		return nil, err
	}
	p := &Publisher{cfg: c, root: root, mount: base.Path, policy: Digest(policy), base: base}
	p.syncPath = p.syncLocalPath
	return p, nil
}

func (p *Publisher) baseline(ctx context.Context) (Inventory, error) {
	c := p.cfg
	if c.Mode == Local {
		active, err := p.Active(ctx)
		if err != nil {
			return Inventory{}, err
		}
		return p.activeBaseline(ctx, active.CandidateID)
	}
	if c.FirstPublication && c.Baseline == nil && c.BaselineDigest == "" {
		return normalize(Inventory{Scope: c.Scope}), nil
	}
	if c.Baseline == nil || c.FirstPublication || !validID(c.Baseline.SourceID) {
		return Inventory{}, errors.New("reviewed baseline or explicit first publication required")
	}
	inv := normalize(*c.Baseline)
	sum, err := InventoryDigest(inv)
	if err != nil || sum != c.BaselineDigest || inv.Scope != c.Scope {
		return Inventory{}, errors.New("baseline pin mismatch")
	}
	return inv, nil
}

func (p *Publisher) inputs(ctx context.Context, in BuildInput) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	inv, err := p.baseline(ctx)
	if err != nil {
		return nil, err
	}
	sum, err := InventoryDigest(inv)
	if err != nil {
		return nil, err
	}
	return encode(descriptor{format, p.cfg.Scope, p.cfg.Locales, p.cfg.Versions, p.policy, inv, sum, in})
}

func (p *Publisher) render(ctx context.Context, dir string, d descriptor, files []File) error {
	in := d.Input
	plan := generator.Plan{BaseURL: d.Scope.BaseURL, GeneratedAt: in.Cutoff, Targets: in.Targets, Workers: p.cfg.Workers, RenderTimeout: p.cfg.RenderTimeout, Sitemap: in.Sitemap, Robots: in.Robots}
	for _, a := range slices.Concat(in.Assets, in.HostFiles) {
		plan.Assets = append(plan.Assets, generator.PlanAsset{Path: a.Path, Data: a.Data})
	}
	writer, err := generator.NewRootedWriter(dir)
	if err != nil {
		return err
	}
	res, runErr := generator.BuildPlan(ctx, plan, p.cfg.Render, writer)
	if err = errors.Join(runErr, writer.Close()); err != nil {
		return err
	}
	if res == nil || res.DryRun || len(res.Files) != len(files) {
		return errors.New("incomplete build")
	}
	for _, diag := range res.Diagnostics {
		if diag.Err != nil {
			return fmt.Errorf("render %q: %w", diag.Path, diag.Err)
		}
	}
	output := map[string]generator.PlanFile{}
	for _, f := range res.Files {
		output[f.Path] = f
	}
	for i, f := range files {
		x, ok := output[f.Path]
		if !ok || !validID(x.SHA256) {
			return fmt.Errorf("missing output %q", f.Path)
		}
		files[i].Size = x.Size
		files[i].SHA256 = x.SHA256
	}
	return ctx.Err()
}

// stage owns its fresh directory until the caller seals or discards it.
func (p *Publisher) stage(ctx context.Context, archive []byte) (string, descriptor, Manifest, error) {
	var m Manifest
	d, err := decode(archive)
	if err != nil {
		return "", d, m, err
	}
	files, err := p.preflight(d)
	if err != nil {
		return "", d, m, err
	}
	dir, err := os.MkdirTemp(p.root, ".stage-")
	if err != nil {
		return "", d, m, err
	}
	public := filepath.Join(dir, "public")
	if err = os.Mkdir(public, 0700); err == nil {
		err = p.render(ctx, public, d, files)
	}
	if err != nil {
		return "", d, m, errors.Join(err, os.RemoveAll(dir))
	}
	m = Manifest{format, d.Scope, Digest(archive), d.Versions.Theme, d.BaselineDigest, d.Input.ExpiresAt, files, d.Input.Redirects}
	return dir, d, m, nil
}

func validatePublisherConfig(c Config) error {
	if c.Root == "" || c.Scope.Site == "" || c.Scope.Channel == "" || len(c.Locales) == 0 || c.Render == nil || (c.Mode != Local && c.Mode != ExportOnly) {
		return errors.New("incomplete publisher settings")
	}
	if c.Mode == Local && (c.FirstPublication || c.Baseline != nil || c.BaselineDigest != "") {
		return errors.New("local publisher owns baseline")
	}
	for _, v := range []string{c.Versions.Schema, c.Versions.Configuration, c.Versions.Theme, c.Versions.Renderer} {
		if !validID(v) {
			return errors.New("expected SHA-256 version identifiers")
		}
	}
	return nil
}

func validateSitePaths(c *Config) error {
	for i, l := range c.Locales {
		if l == "" || i > 0 && l == c.Locales[i-1] {
			return errors.New("invalid locales")
		}
	}
	for _, r := range c.Reserved {
		if !routeOK(r) || r == "/" {
			return errors.New("invalid reserved prefix")
		}
	}
	host := map[string][]string{}
	for r, ids := range c.HostRoutes {
		if !routeOK(r) {
			return errors.New("invalid host route")
		}
		host[r] = sorted(ids)
	}
	c.HostRoutes = host
	return nil
}

func publisherDirectory(c Config) (string, error) {
	root, err := filepath.Abs(c.Root)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() {
		return "", errors.New("create a private publisher directory first")
	}
	scope, err := canonical(c.Scope)
	if err != nil {
		return "", err
	}
	root = filepath.Join(root, Digest(scope))
	for _, dir := range []string{root, filepath.Join(root, "candidates")} {
		if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
			return "", err
		}
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() {
			return "", errors.New("unsafe publisher directory")
		}
	}
	return root, nil
}
