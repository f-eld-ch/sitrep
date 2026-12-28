package graphql_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	gqlresolver "github.com/f-eld-ch/sitrep/internal/adapter/inbound/graphql"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

func TestTourCompletions_NoneIsEmpty(t *testing.T) {
	s := newTestStack(t)

	got, err := s.resolver.Query().TourCompletions(ctxFor("alice"))
	require.NoError(t, err)
	assert.NotNil(t, got, "no completions is an empty list, not nil")
	assert.Empty(t, got)
}

func TestRecordTourCompletion_ThenListed(t *testing.T) {
	s := newTestStack(t)
	ctx := ctxFor("alice")

	recorded, err := s.resolver.Mutation().RecordTourCompletion(ctx, "incident-list", 1)
	require.NoError(t, err)
	assert.Equal(t, "incident-list", recorded.TourID)
	assert.Equal(t, 1, recorded.Version)
	assert.False(t, recorded.CompletedAt.IsZero(), "the completion time is set by the server")

	got, err := s.resolver.Query().TourCompletions(ctx)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, recorded, got[0])
}

func TestRecordTourCompletion_OlderVersionReturnsTheNewer(t *testing.T) {
	s := newTestStack(t)
	ctx := ctxFor("alice")

	_, err := s.resolver.Mutation().RecordTourCompletion(ctx, "incident-list", 2)
	require.NoError(t, err)

	got, err := s.resolver.Mutation().RecordTourCompletion(ctx, "incident-list", 1)
	require.NoError(t, err)
	assert.Equal(t, 2, got.Version)
}

func TestRecordTourCompletion_InvalidInput(t *testing.T) {
	s := newTestStack(t)
	ctx := ctxFor("alice")

	_, err := s.resolver.Mutation().RecordTourCompletion(ctx, "", 1)
	require.ErrorIs(t, err, shared.ErrInvalidInput, "empty tour ID")

	_, err = s.resolver.Mutation().RecordTourCompletion(ctx, "incident-list", 0)
	require.ErrorIs(t, err, shared.ErrInvalidInput, "version 0")
}

func TestTourCompletions_OnlyTheUsers(t *testing.T) {
	s := newTestStack(t)

	_, err := s.resolver.Mutation().RecordTourCompletion(ctxFor("alice"), "incident-list", 1)
	require.NoError(t, err)

	got, err := s.resolver.Query().TourCompletions(ctxFor("bob"))
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestTours_WithoutUser(t *testing.T) {
	s := newTestStack(t)

	_, err := s.resolver.Query().TourCompletions(context.Background())
	require.ErrorIs(t, err, identity.ErrUnauthenticated)

	_, err = s.resolver.Mutation().RecordTourCompletion(context.Background(), "incident-list", 1)
	require.ErrorIs(t, err, identity.ErrUnauthenticated)
}

func TestTours_WithoutTourService(t *testing.T) {
	bare := &gqlresolver.Resolver{}

	_, err := bare.Query().TourCompletions(ctxFor("alice"))
	require.ErrorIs(t, err, shared.ErrForbidden)

	_, err = bare.Mutation().RecordTourCompletion(ctxFor("alice"), "incident-list", 1)
	require.ErrorIs(t, err, shared.ErrForbidden)
}
