// Package notion provides a wrapper around the Notion API for searching and
// retrieving pages and databases.
package notion

import (
	"context"
	"fmt"

	"github.com/jomei/notionapi"
)

// Client wraps the Notion API client.
type Client struct {
	api *notionapi.Client
}

// NewClient creates a new Notion API client with the given token.
func NewClient(token string) *Client {
	return &Client{
		api: notionapi.NewClient(notionapi.Token(token)),
	}
}

// Page represents a simplified Notion page.
type Page struct {
	ID         string
	Title      string
	Status     string
	Tags       []string // Tag page IDs (relations)
	DatabaseID string
}

// TagPage represents a page in the Tag database.
type TagPage struct {
	ID     string
	Name   string
	Tags   []string // multi-select tag values
	Status string
}

// SearchPages searches Notion pages by query string.
// Returns all matching pages across databases.
func (c *Client) SearchPages(ctx context.Context, query string) ([]*Page, error) {
	var pages []*Page
	var startCursor notionapi.Cursor

	for {
		req := &notionapi.SearchRequest{
			Query: query,
			Filter: notionapi.SearchFilter{
				Value:    "page",
				Property: "object",
			},
			PageSize: 100,
		}
		if startCursor != "" {
			req.StartCursor = startCursor
		}

		resp, err := c.api.Search.Do(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("notion search failed: %w", err)
		}

		for _, result := range resp.Results {
			p, ok := result.(*notionapi.Page)
			if !ok {
				continue
			}
			page, err := c.convertPage(p)
			if err != nil {
				continue
			}
			pages = append(pages, page)
		}

		if !resp.HasMore {
			break
		}
		startCursor = notionapi.Cursor(resp.NextCursor)
	}

	return pages, nil
}

// QueryDatabase queries all pages in a specific database with optional filters.
func (c *Client) QueryDatabase(ctx context.Context, databaseID string, filter *notionapi.AndCompoundFilter) ([]*Page, error) {
	var pages []*Page
	var startCursor notionapi.Cursor

	for {
		req := &notionapi.DatabaseQueryRequest{
			PageSize: 100,
		}
		if filter != nil {
			req.Filter = filter
		}
		if startCursor != "" {
			req.StartCursor = startCursor
		}

		resp, err := c.api.Database.Query(ctx, notionapi.DatabaseID(databaseID), req)
		if err != nil {
			return nil, fmt.Errorf("notion database query failed: %w", err)
		}

		for _, result := range resp.Results {
			page, err := c.convertPage(&result)
			if err != nil {
				continue
			}
			pages = append(pages, page)
		}

		if !resp.HasMore {
			break
		}
		startCursor = notionapi.Cursor(resp.NextCursor)
	}

	return pages, nil
}

// GetTagPage retrieves a single tag page by its ID.
func (c *Client) GetTagPage(ctx context.Context, pageID string) (*TagPage, error) {
	page, err := c.api.Page.Get(ctx, notionapi.PageID(pageID))
	if err != nil {
		return nil, fmt.Errorf("failed to get tag page %s: %w", pageID, err)
	}
	return c.convertTagPage(page), nil
}

// QueryTagDatabase queries all pages in the Tag database.
func (c *Client) QueryTagDatabase(ctx context.Context, databaseID string) ([]*TagPage, error) {
	var tagPages []*TagPage
	var startCursor notionapi.Cursor

	for {
		req := &notionapi.DatabaseQueryRequest{
			PageSize: 100,
		}
		if startCursor != "" {
			req.StartCursor = startCursor
		}

		resp, err := c.api.Database.Query(ctx, notionapi.DatabaseID(databaseID), req)
		if err != nil {
			return nil, fmt.Errorf("notion tag database query failed: %w", err)
		}

		for _, result := range resp.Results {
			tp := c.convertTagPage(&result)
			tagPages = append(tagPages, tp)
		}

		if !resp.HasMore {
			break
		}
		startCursor = notionapi.Cursor(resp.NextCursor)
	}

	return tagPages, nil
}

// convertPage converts a notionapi.Page to our simplified Page struct.
func (c *Client) convertPage(p *notionapi.Page) (*Page, error) {
	page := &Page{
		ID: string(p.ID),
	}

	// Extract parent database ID
	if p.Parent.Type == notionapi.ParentTypeDatabaseID {
		page.DatabaseID = string(p.Parent.DatabaseID)
	}

	// Extract title
	if titleProp, ok := p.Properties["Name"]; ok {
		if tp, ok := titleProp.(*notionapi.TitleProperty); ok {
			for _, rt := range tp.Title {
				page.Title += rt.PlainText
			}
		}
	}

	// Extract Status
	if statusProp, ok := p.Properties["Status"]; ok {
		if sp, ok := statusProp.(*notionapi.StatusProperty); ok && sp.Status.Name != "" {
			page.Status = sp.Status.Name
		}
	}

	// Extract Tag relation IDs
	if tagProp, ok := p.Properties["Tag"]; ok {
		if rp, ok := tagProp.(*notionapi.RelationProperty); ok {
			for _, rel := range rp.Relation {
				page.Tags = append(page.Tags, string(rel.ID))
			}
		}
	}

	return page, nil
}

// convertTagPage converts a notionapi.Page to a TagPage struct.
func (c *Client) convertTagPage(p *notionapi.Page) *TagPage {
	tp := &TagPage{
		ID: string(p.ID),
	}

	// Extract title/name
	for _, prop := range p.Properties {
		if titleProp, ok := prop.(*notionapi.TitleProperty); ok {
			for _, rt := range titleProp.Title {
				tp.Name += rt.PlainText
			}
			break
		}
	}

	// Extract multi-select tags
	if tagProp, ok := p.Properties["tag"]; ok {
		if msp, ok := tagProp.(*notionapi.MultiSelectProperty); ok {
			for _, opt := range msp.MultiSelect {
				tp.Tags = append(tp.Tags, opt.Name)
			}
		}
	}

	// Extract Status (select)
	if statusProp, ok := p.Properties["Status"]; ok {
		if sp, ok := statusProp.(*notionapi.SelectProperty); ok && sp.Select.Name != "" {
			tp.Status = sp.Select.Name
		}
	}

	return tp
}
