// Package cabinet provides functionality to select Cabinet candidate pages
// from a Notion database based on configurable criteria.
package cabinet

import (
	"context"
	"strings"

	"github.com/notion-filter/notion"
)

const (
	// DefaultCabinetDatabaseID is the default Cabinet database ID.
	DefaultCabinetDatabaseID = "3f36c137-cecd-410a-95f9-e7f867da1b4d"

	// StatusReady is the "Ready" status value in the Cabinet database.
	StatusReady = "Ready"
)

// Selector selects Cabinet candidate pages from Notion.
type Selector struct {
	client             *notion.Client
	cabinetDatabaseID  string
	// excludeStatuses lists statuses to exclude from candidates.
	excludeStatuses    []string
}

// Option is a functional option for Selector.
type Option func(*Selector)

// WithDatabaseID sets a custom Cabinet database ID.
func WithDatabaseID(id string) Option {
	return func(s *Selector) {
		s.cabinetDatabaseID = id
	}
}

// WithExcludeStatuses sets statuses to exclude from candidates.
func WithExcludeStatuses(statuses ...string) Option {
	return func(s *Selector) {
		s.excludeStatuses = statuses
	}
}

// NewSelector creates a new Cabinet Selector.
func NewSelector(client *notion.Client, opts ...Option) *Selector {
	s := &Selector{
		client:            client,
		cabinetDatabaseID: DefaultCabinetDatabaseID,
		excludeStatuses:   []string{"Done"},
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Candidate represents a Cabinet page that is a candidate for processing.
type Candidate struct {
	*notion.Page
	// Score represents a relevance/priority score for sorting candidates.
	Score float64
}

// SelectAll returns all Cabinet pages that are not in excluded statuses.
func (s *Selector) SelectAll(ctx context.Context) ([]*Candidate, error) {
	pages, err := s.client.QueryDatabase(ctx, s.cabinetDatabaseID, nil)
	if err != nil {
		return nil, err
	}
	return s.filterAndScore(pages), nil
}

// SelectByQuery returns Cabinet pages matching the given query string.
func (s *Selector) SelectByQuery(ctx context.Context, query string) ([]*Candidate, error) {
	pages, err := s.client.SearchPages(ctx, query)
	if err != nil {
		return nil, err
	}

	// Filter to only Cabinet pages
	var cabinetPages []*notion.Page
	for _, p := range pages {
		if p.DatabaseID == s.cabinetDatabaseID {
			cabinetPages = append(cabinetPages, p)
		}
	}

	return s.filterAndScore(cabinetPages), nil
}

// SelectByStatus returns Cabinet pages with the specified status.
func (s *Selector) SelectByStatus(ctx context.Context, status string) ([]*Candidate, error) {
	pages, err := s.client.QueryDatabase(ctx, s.cabinetDatabaseID, nil)
	if err != nil {
		return nil, err
	}

	var matched []*notion.Page
	for _, p := range pages {
		if strings.EqualFold(p.Status, status) {
			matched = append(matched, p)
		}
	}

	return s.filterAndScore(matched), nil
}

// filterAndScore filters out excluded statuses and assigns scores to candidates.
func (s *Selector) filterAndScore(pages []*notion.Page) []*Candidate {
	excludeSet := make(map[string]bool)
	for _, st := range s.excludeStatuses {
		excludeSet[strings.ToLower(st)] = true
	}

	var candidates []*Candidate
	for _, p := range pages {
		if excludeSet[strings.ToLower(p.Status)] {
			continue
		}
		score := s.computeScore(p)
		candidates = append(candidates, &Candidate{
			Page:  p,
			Score: score,
		})
	}

	// Sort by score descending
	sortCandidates(candidates)

	return candidates
}

// computeScore computes a relevance score for a Cabinet page.
// Higher score = higher priority.
func (s *Selector) computeScore(p *notion.Page) float64 {
	score := 1.0

	// Ready status gets higher score
	if strings.EqualFold(p.Status, StatusReady) {
		score += 10.0
	}

	// Pages with tags get a bonus
	if len(p.Tags) > 0 {
		score += float64(len(p.Tags)) * 0.5
	}

	return score
}

// sortCandidates sorts candidates by Score descending (simple insertion sort).
func sortCandidates(candidates []*Candidate) {
	for i := 1; i < len(candidates); i++ {
		for j := i; j > 0 && candidates[j].Score > candidates[j-1].Score; j-- {
			candidates[j], candidates[j-1] = candidates[j-1], candidates[j]
		}
	}
}
