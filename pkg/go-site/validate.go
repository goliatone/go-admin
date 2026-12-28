package site

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"mime"
	"net/url"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/net/html"
)

type reference struct {
	source, target    string
	navigation        bool
	image, stylesheet bool
}

func stylesheetLink(n *html.Node) bool {
	if n.Data != "link" {
		return false
	}
	for _, a := range n.Attr {
		if a.Key == "rel" {
			for _, rel := range strings.Fields(a.Val) {
				if strings.EqualFold(rel, "stylesheet") {
					return true
				}
			}
		}
	}
	return false
}

func pageLinks(data []byte, route string) ([]string, []reference, error) {
	doc, err := html.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, nil, err
	}
	var ids []string
	var refs []reference
	for node := range doc.Descendants() {
		if node.Type != html.ElementNode {
			continue
		}
		if node.Data == "base" {
			return nil, nil, errors.New("base element overrides site routes")
		}
		for _, a := range node.Attr {
			switch a.Key {
			case "id":
				if a.Val != "" {
					ids = append(ids, a.Val)
				}
			case "name":
				if node.Data == "a" {
					ids = append(ids, a.Val)
				}
			case "src", "href", "poster", "action", "formaction", "cite":
				refs = append(refs, reference{
					source: route, target: a.Val,
					navigation: a.Key == "href" && (node.Data == "a" || node.Data == "area"),
					stylesheet: a.Key == "href" && stylesheetLink(node),
					image:      a.Key == "poster" || a.Key == "src" && node.Data == "img" || a.Key == "href" && node.Data == "image",
				})
			case "srcset", "imagesrcset":
				for _, candidate := range strings.Split(a.Val, ",") {
					fields := strings.Fields(candidate)
					if len(fields) == 0 {
						return nil, nil, errors.New("empty image candidate")
					}
					refs = append(refs, reference{source: route, target: fields[0], image: true})
				}
			case "http-equiv":
				if node.Data == "meta" && strings.EqualFold(strings.TrimSpace(a.Val), "refresh") {
					return nil, nil, errors.New("use an approved redirect")
				}
			}
		}
	}
	return ids, refs, nil
}

func effectivePort(u *url.URL) string {
	if port := u.Port(); port != "" {
		return port
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}

func (p *Publisher) references(ctx context.Context, dir string, m Manifest, in BuildInput) error {
	routes := maps.Clone(p.cfg.HostRoutes)
	pages := map[string]bool{}
	media := map[string]string{}
	var refs []reference
	var sitemap []byte
	expected := map[string]bool{}
	for _, f := range m.Files {
		if err := ctx.Err(); err != nil {
			return err
		}
		data, err := checked(dir, f)
		if err != nil {
			return err
		}
		route := p.mount + f.Route
		routes[route] = nil
		media[route], _, _ = mime.ParseMediaType(f.MediaType) // validated by fileShape
		switch {
		case f.Page:
			ids, links, err := pageLinks(data, route)
			if err != nil {
				return fmt.Errorf("parse %q: %w", route, err)
			}
			pages[route] = true
			routes[route] = ids
			refs = append(refs, links...)
			if f.Indexable {
				expected[p.cfg.Scope.BaseURL+(&url.URL{Path: f.Route}).EscapedPath()] = true
			}
		case f.Path == "sitemap.xml" && in.Sitemap:
			sitemap = data
		case f.Path == "robots.txt" && in.Robots:
			if in.Sitemap && !strings.Contains(string(data), "Sitemap: "+p.cfg.Scope.BaseURL+"/sitemap.xml\n") {
				return errors.New("wrong robots sitemap")
			}
		}
	}
	if in.Sitemap {
		var doc struct {
			XMLName   xml.Name `xml:"urlset"`
			Locations []string `xml:"url>loc"`
		}
		if xml.Unmarshal(sitemap, &doc) != nil {
			return errors.New("invalid sitemap")
		}
		for _, loc := range doc.Locations {
			if !expected[loc] {
				return errors.New("unexpected sitemap entry")
			}
			delete(expected, loc)
		}
		if len(expected) > 0 {
			return errors.New("missing sitemap entry")
		}
	}
	resolve := func(link reference, search bool) error {
		raw := strings.TrimSpace(link.target)
		if raw == "" || strings.Contains(raw, "\\") || strings.HasPrefix(raw, "//") || strings.IndexFunc(raw, unicode.IsControl) >= 0 {
			return errors.New("empty or unsafe URL")
		}
		u, err := url.Parse(raw)
		if err != nil || u.User != nil {
			return errors.New("invalid URL")
		}
		switch u.Scheme {
		case "mailto", "tel":
			if link.navigation && !search {
				return nil
			}
			return errors.New("non-web asset URL")
		case "http", "https":
			if u.Hostname() == "" {
				return errors.New("missing hostname")
			}
			if !strings.EqualFold(u.Hostname(), p.base.Hostname()) || (u.Scheme == p.base.Scheme && effectivePort(u) != effectivePort(p.base)) {
				if search {
					return errors.New("external search result")
				}
				return nil
			}
			if u.Scheme != p.base.Scheme {
				return errors.New("wrong scheme")
			}
		case "":
		default:
			return errors.New("unsafe URL scheme")
		}
		// Literal UTF-8 sets RawPath to Path. Encoded aliases differ from
		// Path, while canonical escapes leave RawPath empty.
		if (u.RawPath != "" && u.RawPath != u.Path) || strings.ContainsAny(u.Path, "%\\") || strings.Contains(u.Path, "//") {
			return errors.New("noncanonical URL")
		}
		base := *p.base
		base.Path = link.source
		dest := base.ResolveReference(u)
		route := dest.Path
		for strings.HasPrefix(route, p.mount+"/") {
			next, ok := m.Redirects[strings.TrimPrefix(route, p.mount)]
			if !ok {
				break
			}
			route = p.mount + next
		}
		anchors, ok := routes[route]
		if !ok || search && !pages[route] {
			return fmt.Errorf("missing destination %q", route)
		}
		if link.stylesheet && media[route] != "text/css" {
			return fmt.Errorf("expected stylesheet at %q", route)
		}
		if link.image && !strings.HasPrefix(media[route], "image/") {
			return fmt.Errorf("expected image at %q", route)
		}
		if dest.Fragment != "" && !slices.Contains(anchors, dest.Fragment) {
			return fmt.Errorf("missing fragment on %q", route)
		}
		return nil
	}
	for _, link := range refs {
		if err := resolve(link, false); err != nil {
			return fmt.Errorf("link from %q: %w", link.source, err)
		}
	}
	for _, raw := range in.SearchURLs {
		if err := resolve(reference{source: p.mount + "/", target: raw}, true); err != nil {
			return fmt.Errorf("search: %w", err)
		}
	}
	return nil
}
