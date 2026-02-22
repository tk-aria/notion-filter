// Package tag provides AI-assisted tag resolution for Cabinet pages.
// It resolves Tag relation IDs to actual tag names and suggests new tags
// based on page content using keyword matching.
package tag

import (
	"context"
	"strings"

	"github.com/notion-filter/notion"
)

const (
	// DefaultTagDatabaseID is the default Tag database ID.
	DefaultTagDatabaseID = "b3e7bf59-fed3-4700-b7be-33f2bc439825"
)

// KnownTagLabels maps well-known tag names to keywords for auto-detection.
var KnownTagLabels = map[string][]string{
	"Development": {"api", "code", "implement", "develop", "sdk", "library", "github"},
	"Golang":      {"go", "golang", "goroutine", "gofmt"},
	"Kubernetes":  {"k8s", "kubernetes", "kubectl", "pod", "cluster", "helm"},
	"Notion":      {"notion", "database", "page", "block"},
	"Business":    {"mtg", "meeting", "pdca", "business", "strategy"},
	"Infra":       {"infra", "server", "cloud", "aws", "gcp", "azure", "terraform"},
	"Community":   {"community", "event", "discord", "slack"},
	"Project":     {"project", "milestone", "sprint", "roadmap"},
	".BackOffice": {"backoffice", "back office", "admin", "management"},
}

// Resolver resolves and suggests tags for Cabinet pages.
type Resolver struct {
	client          *notion.Client
	tagDatabaseID   string
	tagCache        map[string]*notion.TagPage // pageID -> TagPage
	cacheLoaded     bool
}

// ResolvedPage represents a Cabinet page with resolved tag information.
type ResolvedPage struct {
	*notion.Page
	ResolvedTags   []*notion.TagPage
	SuggestedTags  []string
}

// Option is a functional option for Resolver.
type Option func(*Resolver)

// WithTagDatabaseID sets a custom Tag database ID.
func WithTagDatabaseID(id string) Option {
	return func(r *Resolver) {
		r.tagDatabaseID = id
	}
}

// NewResolver creates a new tag Resolver.
func NewResolver(client *notion.Client, opts ...Option) *Resolver {
	r := &Resolver{
		client:        client,
		tagDatabaseID: DefaultTagDatabaseID,
		tagCache:      make(map[string]*notion.TagPage),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// LoadTagCache preloads all tag pages from the Tag database into cache.
func (r *Resolver) LoadTagCache(ctx context.Context) error {
	tagPages, err := r.client.QueryTagDatabase(ctx, r.tagDatabaseID)
	if err != nil {
		return err
	}
	for _, tp := range tagPages {
		r.tagCache[tp.ID] = tp
	}
	r.cacheLoaded = true
	return nil
}

// Resolve resolves tag relations and suggests additional tags for a single page.
func (r *Resolver) Resolve(ctx context.Context, page *notion.Page) (*ResolvedPage, error) {
	resolved := &ResolvedPage{Page: page}

	// Resolve existing tag relations
	for _, tagID := range page.Tags {
		tp, err := r.resolveTagPage(ctx, tagID)
		if err != nil {
			continue
		}
		resolved.ResolvedTags = append(resolved.ResolvedTags, tp)
	}

	// Suggest additional tags based on page title
	resolved.SuggestedTags = r.suggestTags(page.Title, resolved.ResolvedTags)

	return resolved, nil
}

// ResolveAll resolves tags for multiple pages.
func (r *Resolver) ResolveAll(ctx context.Context, pages []*notion.Page) ([]*ResolvedPage, error) {
	// Preload cache if not loaded
	if !r.cacheLoaded {
		if err := r.LoadTagCache(ctx); err != nil {
			return nil, err
		}
	}

	var resolved []*ResolvedPage
	for _, page := range pages {
		rp, err := r.Resolve(ctx, page)
		if err != nil {
			continue
		}
		resolved = append(resolved, rp)
	}
	return resolved, nil
}

// resolveTagPage retrieves a tag page from cache or API.
func (r *Resolver) resolveTagPage(ctx context.Context, tagID string) (*notion.TagPage, error) {
	if tp, ok := r.tagCache[tagID]; ok {
		return tp, nil
	}

	tp, err := r.client.GetTagPage(ctx, tagID)
	if err != nil {
		return nil, err
	}

	r.tagCache[tagID] = tp
	return tp, nil
}

// suggestTags uses keyword matching to suggest tags based on page title.
// It excludes tags that are already resolved.
func (r *Resolver) suggestTags(title string, existing []*notion.TagPage) []string {
	lowerTitle := strings.ToLower(title)

	existingNames := make(map[string]bool)
	for _, tp := range existing {
		existingNames[tp.Name] = true
		for _, t := range tp.Tags {
			existingNames[t] = true
		}
	}

	var suggestions []string
	seen := make(map[string]bool)

	for tagName, keywords := range KnownTagLabels {
		if existingNames[tagName] || seen[tagName] {
			continue
		}
		for _, kw := range keywords {
			if strings.Contains(lowerTitle, kw) {
				suggestions = append(suggestions, tagName)
				seen[tagName] = true
				break
			}
		}
	}

	return suggestions
}

// TagNames returns the list of resolved tag names for display.
func (rp *ResolvedPage) TagNames() []string {
	var names []string
	for _, tp := range rp.ResolvedTags {
		if tp.Name != "" {
			names = append(names, tp.Name)
		}
		names = append(names, tp.Tags...)
	}
	return deduplicate(names)
}

// AllTagNames returns both resolved and suggested tag names.
func (rp *ResolvedPage) AllTagNames() []string {
	all := rp.TagNames()
	for _, s := range rp.SuggestedTags {
		all = append(all, s+" (suggested)")
	}
	return all
}

func deduplicate(ss []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, s := range ss {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}
