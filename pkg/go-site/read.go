package site

import (
	"context"
	"io/fs"
	"net/url"
	"strings"
)

// Resource is a single selection. An HTTP adapter maps Location to a redirect
// and fs.ErrNotExist to an uncached 404. Never expose filesystem errors.
type Resource struct {
	Data                                    []byte
	MediaType, ETag, CacheControl, Location string
}

// Read takes an escaped absolute URL path without query or fragment.
func (p *Publisher) Read(ctx context.Context, requestPath string) (Resource, error) {
	var miss Resource
	if p.cfg.Mode != Local {
		return miss, ErrExternal
	}
	decoded, err := url.PathUnescape(requestPath)
	if err != nil || (&url.URL{Path: decoded}).EscapedPath() != requestPath {
		return miss, fs.ErrNotExist
	}
	route, ok := strings.CutPrefix(decoded, p.mount)
	if !ok || !p.allowed(route) {
		return miss, fs.ErrNotExist
	}
	s, err := p.readState(ctx)
	if err != nil {
		return miss, err
	}
	active := len(s.History) - 1
	for i := active; i >= 0; i-- {
		if err = ctx.Err(); err != nil {
			return miss, err
		}
		id := s.History[i].CandidateID
		dir := p.directory(id)
		m, err := p.manifest(dir, id)
		if err != nil {
			return miss, err
		}
		res, found, readErr := p.readRoute(dir, m, route, i == active)
		if readErr != nil {
			return miss, readErr
		}
		if found {
			return res, ctx.Err()
		}
	}
	return miss, fs.ErrNotExist
}

func (p *Publisher) readRoute(dir string, m Manifest, route string, active bool) (Resource, bool, error) {
	var miss Resource
	if active {
		if target := m.Redirects[route]; target != "" {
			if !p.allowed(target) || p.cfg.ApprovedRedirects[route] != target {
				return miss, false, fs.ErrNotExist
			}
			return Resource{Location: (&url.URL{Path: p.mount + target}).EscapedPath(), CacheControl: "no-store"}, true, nil
		}
	}
	for _, f := range m.Files {
		if f.Route != route || !active && !f.Immutable {
			continue
		}
		data, err := checked(dir, f)
		if err != nil {
			return miss, false, err
		}
		policy := "public, max-age=0, must-revalidate"
		if f.Immutable {
			policy = "public, max-age=31536000, immutable"
		}
		return Resource{Data: data, MediaType: f.MediaType, ETag: "W/\"" + f.SHA256 + "\"", CacheControl: policy}, true, nil
	}
	return miss, false, nil
}
