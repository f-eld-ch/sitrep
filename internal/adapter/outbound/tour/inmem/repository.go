// Package inmem implements outbound.TourCompletionRepository in memory, for tests.
// The in-memory backend has no users, so completions are accepted for any sub.
package inmem

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

var _ outbound.TourCompletionRepository = (*Repository)(nil)

// Repository implements outbound.TourCompletionRepository in memory.
type Repository struct {
	mu          sync.RWMutex
	completions map[string]map[string]outbound.TourCompletion // by sub, then tour ID
}

// NewRepository returns a repository that keeps completions in memory.
func NewRepository() *Repository {
	return &Repository{completions: map[string]map[string]outbound.TourCompletion{}}
}

// ListTourCompletions returns the tours the user has completed, ordered by tour ID.
func (r *Repository) ListTourCompletions(_ context.Context, sub string) ([]outbound.TourCompletion, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	completions := []outbound.TourCompletion{}
	for _, c := range r.completions[sub] {
		completions = append(completions, c)
	}

	slices.SortFunc(completions, func(a, b outbound.TourCompletion) int {
		return strings.Compare(a.TourID, b.TourID)
	})

	return completions, nil
}

// SaveTourCompletion records a completed tour. Only a newer version replaces the recorded one.
func (r *Repository) SaveTourCompletion(_ context.Context, sub, tourID string, version int, at time.Time) error {
	if tourID == "" {
		return errors.New("inmem: empty tour ID")
	}

	if version < 1 {
		return errors.New("inmem: tour version must be at least 1")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	tours, ok := r.completions[sub]
	if !ok {
		tours = map[string]outbound.TourCompletion{}
		r.completions[sub] = tours
	}

	if existing, ok := tours[tourID]; ok && version <= existing.Version {
		return nil
	}

	tours[tourID] = outbound.TourCompletion{TourID: tourID, Version: version, CompletedAt: at}

	return nil
}
