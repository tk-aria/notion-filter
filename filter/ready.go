// Package filter provides functionality to extract "Ready" status pages
// from the Cabinet database after tag resolution.
package filter

import (
	"context"
	"fmt"
	"strings"

	"github.com/notion-filter/cabinet"
	"github.com/notion-filter/notion"
	"github.com/notion-filter/tag"
)

// ReadyStatus is the target status for extraction.
const ReadyStatus = "Ready"

// ReadyPage represents a Cabinet page that is in "Ready" status with resolved tags.
type ReadyPage struct {
	*tag.ResolvedPage
}

// Extractor extracts Ready pages from the Cabinet database.
type Extractor struct {
	notionClient    *notion.Client
	cabinetSelector *cabinet.Selector
	tagResolver     *tag.Resolver
}

// Config holds configuration for the Extractor.
type Config struct {
	NotionToken         string
	CabinetDatabaseID   string
	TagDatabaseID       string
}

// NewExtractor creates a new Extractor with the given Notion client and dependencies.
func NewExtractor(client *notion.Client, sel *cabinet.Selector, resolver *tag.Resolver) *Extractor {
	return &Extractor{
		notionClient:    client,
		cabinetSelector: sel,
		tagResolver:     resolver,
	}
}

// NewExtractorFromConfig creates a new Extractor from a Config.
func NewExtractorFromConfig(cfg Config) *Extractor {
	client := notion.NewClient(cfg.NotionToken)

	selOpts := []cabinet.Option{}
	if cfg.CabinetDatabaseID != "" {
		selOpts = append(selOpts, cabinet.WithDatabaseID(cfg.CabinetDatabaseID))
	}
	sel := cabinet.NewSelector(client, selOpts...)

	tagOpts := []tag.Option{}
	if cfg.TagDatabaseID != "" {
		tagOpts = append(tagOpts, tag.WithTagDatabaseID(cfg.TagDatabaseID))
	}
	resolver := tag.NewResolver(client, tagOpts...)

	return NewExtractor(client, sel, resolver)
}

// ExtractReady performs the full pipeline:
// 1. Search Notion for all Cabinet pages
// 2. Select Cabinet candidates
// 3. Resolve AI tags
// 4. Extract pages with "Ready" status
func (e *Extractor) ExtractReady(ctx context.Context) ([]*ReadyPage, error) {
	// Step 1 & 2: Select all Cabinet candidates
	candidates, err := e.cabinetSelector.SelectAll(ctx)
	if err != nil {
		return nil, err
	}

	// Step 3: Resolve tags for all candidates
	var pages []*notion.Page
	for _, c := range candidates {
		pages = append(pages, c.Page)
	}

	resolvedPages, err := e.tagResolver.ResolveAll(ctx, pages)
	if err != nil {
		return nil, err
	}

	// Step 4: Extract only Ready pages
	return extractReadyPages(resolvedPages), nil
}

// ExtractReadyByQuery performs the pipeline with an initial search query filter.
func (e *Extractor) ExtractReadyByQuery(ctx context.Context, query string) ([]*ReadyPage, error) {
	// Step 1 & 2: Select Cabinet candidates matching query
	candidates, err := e.cabinetSelector.SelectByQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	// Step 3: Resolve tags
	var pages []*notion.Page
	for _, c := range candidates {
		pages = append(pages, c.Page)
	}

	resolvedPages, err := e.tagResolver.ResolveAll(ctx, pages)
	if err != nil {
		return nil, err
	}

	// Step 4: Extract only Ready pages
	return extractReadyPages(resolvedPages), nil
}

// ExtractReadyDirect queries the Cabinet DB directly for Ready status pages
// and resolves their tags.
func (e *Extractor) ExtractReadyDirect(ctx context.Context) ([]*ReadyPage, error) {
	// Select pages with Ready status directly
	candidates, err := e.cabinetSelector.SelectByStatus(ctx, ReadyStatus)
	if err != nil {
		return nil, err
	}

	var pages []*notion.Page
	for _, c := range candidates {
		pages = append(pages, c.Page)
	}

	resolvedPages, err := e.tagResolver.ResolveAll(ctx, pages)
	if err != nil {
		return nil, err
	}

	return wrapAsReadyPages(resolvedPages), nil
}

// extractReadyPages filters resolved pages to only those with Ready status.
func extractReadyPages(pages []*tag.ResolvedPage) []*ReadyPage {
	var ready []*ReadyPage
	for _, rp := range pages {
		if strings.EqualFold(rp.Status, ReadyStatus) {
			ready = append(ready, &ReadyPage{ResolvedPage: rp})
		}
	}
	return ready
}

// wrapAsReadyPages wraps resolved pages as ReadyPages (already filtered).
func wrapAsReadyPages(pages []*tag.ResolvedPage) []*ReadyPage {
	var ready []*ReadyPage
	for _, rp := range pages {
		ready = append(ready, &ReadyPage{ResolvedPage: rp})
	}
	return ready
}

// Summary returns a text summary of the ready pages.
func Summary(pages []*ReadyPage) string {
	if len(pages) == 0 {
		return "No Ready pages found."
	}

	var sb strings.Builder
	sb.WriteString("Ready Pages:\n")
	for i, p := range pages {
		sb.WriteString(strings.Repeat("-", 40) + "\n")
		sb.WriteString(strings.Join([]string{
			fmt.Sprintf("%d. %s (ID: %s)", i+1, p.Title, p.ID),
			"   Tags: " + strings.Join(p.TagNames(), ", "),
			"   Suggested: " + strings.Join(p.SuggestedTags, ", "),
		}, "\n") + "\n")
	}
	return sb.String()
}
