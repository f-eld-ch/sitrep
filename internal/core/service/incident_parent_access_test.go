package service_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/inmem"
	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

var (
	parentStranger = identity.Actor{Sub: "stranger"}
	parentViewer   = identity.Actor{Sub: "viewer"}
	parentEditor   = identity.Actor{Sub: "editor"}
)

// The two ways to put an incident under a parent: creating it there, and linking an incident
// the actor owns.
var attachKinds = []string{"createIncident", "linkIncidentParent"}

// newParentAccessStack returns an access stack with one restricted parent that testActor owns and
// that has a viewer and an editor. The stranger holds no role on it.
func newParentAccessStack(t *testing.T) (*incidentAccessStack, shared.IncidentID) {
	t.Helper()

	s := newIncidentAccessStack(t, nil)

	parent, err := s.svc.CreateIncident(ctx(), "Regional", nil, nil, nil, testActor)
	require.NoError(t, err)
	require.Equal(t, access.Restricted, parent.AccessMode)

	for _, g := range []struct {
		actor identity.Actor
		role  access.Role
	}{{parentViewer, access.Viewer}, {parentEditor, access.Editor}} {
		require.NoError(t, s.access.GrantIncidentRole(
			ctx(), parent.IncidentID,
			access.Principal{Kind: access.UserPrincipal, ID: g.actor.Sub}, g.role, testActor,
		))
	}

	s.catchUp()

	return s, parent.IncidentID
}

// attach puts an incident under parent the way kind says and returns what the service answers.
func (s *incidentAccessStack) attach(
	t *testing.T,
	kind string,
	actor identity.Actor,
	parent shared.IncidentID,
) error {
	t.Helper()

	if kind == "createIncident" {
		_, err := s.svc.CreateIncidentWithParent(ctx(), "Municipal", nil, nil, nil, &parent, actor)

		return err
	}

	own, err := s.svc.CreateIncident(ctx(), "Own", nil, nil, nil, actor)
	require.NoError(t, err)
	s.catchUp()

	_, err = s.svc.LinkIncidentParent(ctx(), own.IncidentID, parent, actor)

	return err
}

func (s *incidentAccessStack) requireNoChildren(t *testing.T, parent shared.IncidentID) {
	t.Helper()

	hasChildren, err := inmem.NewIncidentHierarchyGuard(s.store).HasChildren(ctx(), parent)
	require.NoError(t, err)
	assert.False(t, hasChildren, "nothing was attached to the parent")
}

// An incident can only be put under a parent the actor may write to: the parent's map then shows
// everything of the child, which is a change to the parent.
func TestIncidentServiceParentRequiresWriteAccess(t *testing.T) {
	for _, kind := range attachKinds {
		t.Run(kind, func(t *testing.T) {
			s, parent := newParentAccessStack(t)

			err := s.attach(t, kind, parentStranger, parent)
			require.ErrorIs(t, err, shared.ErrNotFound, "a stranger is told the parent does not exist")
			require.NotErrorIs(t, err, shared.ErrForbidden)
			s.requireNoChildren(t, parent)

			err = s.attach(t, kind, parentViewer, parent)
			require.ErrorIs(t, err, shared.ErrNotFound, "a viewer reads the parent but may not write to it")
			s.requireNoChildren(t, parent)

			require.NoError(t, s.attach(t, kind, parentEditor, parent), "an editor may attach")
			require.NoError(t, s.attach(t, kind, testActor, parent), "the owner may attach")
		})
	}
}

// A parent the actor may not write to must look like one that does not exist: neither the
// sentinel, nor the text, nor the other parent errors tell the two apart.
func TestIncidentServiceDeniedParentLooksMissing(t *testing.T) {
	s, parent := newParentAccessStack(t)

	// One parent is closed and deleted, another one is itself a child and so no valid parent.
	deleted, err := s.svc.CreateIncident(ctx(), "Deleted", nil, nil, nil, testActor)
	require.NoError(t, err)
	s.catchUp()
	_, err = s.svc.CloseIncident(ctx(), deleted.IncidentID, testActor)
	require.NoError(t, err)
	require.NoError(t, s.svc.DeleteIncident(ctx(), deleted.IncidentID, testActor))

	nested, err := s.svc.CreateIncidentWithParent(ctx(), "Nested", nil, nil, nil, &parent, testActor)
	require.NoError(t, err)
	s.catchUp()

	missing := shared.IncidentID(newID())
	// What the repository says about an incident that is not there.
	_, repoErr := s.svc.LoadIncident(ctx(), missing)
	require.ErrorIs(t, repoErr, shared.ErrNotFound)

	normalise := func(err error, id shared.IncidentID) string {
		return strings.ReplaceAll(err.Error(), id.String(), "<parent>")
	}

	want := normalise(repoErr, missing)
	parents := map[string]shared.IncidentID{
		"unknown":         missing,
		"existing":        parent,
		"deleted":         deleted.IncidentID,
		"already a child": nested.IncidentID,
	}

	for _, kind := range attachKinds {
		t.Run(kind, func(t *testing.T) {
			for what, id := range parents {
				err := s.attach(t, kind, parentStranger, id)
				require.ErrorIs(t, err, shared.ErrNotFound, what)
				assert.Equal(t, want, normalise(err, id), what)
			}

			// Whoever may write to a parent is still told what is wrong with it.
			assert.ErrorIs(t, s.attach(t, kind, testActor, nested.IncidentID), shared.ErrInvalidParent)
		})
	}
}

// Linking needs the right to link on the child as well; the parent check is in addition.
func TestIncidentServiceLinkParentStillChecksTheChild(t *testing.T) {
	s, parent := newParentAccessStack(t)

	// An editor of the parent holds no right on the stranger's incident.
	own, err := s.svc.CreateIncident(ctx(), "Own", nil, nil, nil, parentStranger)
	require.NoError(t, err)
	s.catchUp()

	_, err = s.svc.LinkIncidentParent(ctx(), own.IncidentID, parent, parentEditor)
	require.ErrorIs(t, err, shared.ErrForbidden)

	loaded, err := s.svc.LoadIncident(ctx(), own.IncidentID)
	require.NoError(t, err)
	assert.Nil(t, loaded.ParentID())
}

// An open incident with an owner is open to every actor for everything but deleting and
// exporting, so anyone may put an incident under it.
func TestIncidentServiceParentOfAnOpenIncident(t *testing.T) {
	s := newIncidentAccessStack(t, nil)

	parent, err := s.svc.CreateIncidentWithParentMode(
		ctx(), "Open", nil, nil, nil, nil, access.OpenOperational, testActor)
	require.NoError(t, err)
	s.catchUp()

	for _, kind := range attachKinds {
		t.Run(kind, func(t *testing.T) {
			require.NoError(t, s.attach(t, kind, parentStranger, parent.IncidentID))
		})
	}
}

// The importer is checked by the import service (system administrators only), not against the
// incident it files the import under.
func TestIncidentServiceLinkImportedIncidentSkipsAccessChecks(t *testing.T) {
	s, parent := newParentAccessStack(t)

	imported, err := s.svc.CreateIncident(ctx(), "Imported", nil, nil, nil, testActor)
	require.NoError(t, err)

	_, err = s.svc.LinkImportedIncident(ctx(), imported.IncidentID, parent, parentStranger)
	require.NoError(t, err)

	loaded, err := s.svc.LoadIncident(ctx(), imported.IncidentID)
	require.NoError(t, err)
	require.NotNil(t, loaded.ParentID())
	assert.Equal(t, parent, *loaded.ParentID())
}
