package service_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/f-eld-ch/sitrep/internal/core/domain/incident"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/service"
)

func TestIncidentService_CreateIncident(t *testing.T) {
	t.Run("creates incident and returns IDs", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		result, err := svc.CreateIncident(ctx(), "Hochwasser", nil, nil, nil, testActor)
		require.NoError(t, err)
		assert.NotEqual(t, shared.IncidentID{}, result.IncidentID)
		// no layer unless asked for: the message map layer is separate and always there
		assert.Empty(t, result.LayerIDs)
		assert.NotEqual(t, shared.LayerID{}, result.MessageMapLayerID)
	})

	t.Run("creates requested layers", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		result, err := svc.CreateIncident(ctx(), "Brand", nil, nil, []string{"Lage", "Rettung"}, testActor)
		require.NoError(t, err)
		assert.Len(t, result.LayerIDs, 2)
	})

	t.Run("legacy message map layer name does not create a duplicate", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		result, err := svc.CreateIncident(
			ctx(),
			"Brand",
			nil,
			nil,
			[]string{shared.MessageMapLayerName, "Rettung"},
			testActor,
		)
		require.NoError(t, err)
		assert.Len(t, result.LayerIDs, 1)
	})

	t.Run("incident is loadable after creation", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		result, err := svc.CreateIncident(ctx(), "Sturm", nil, nil, nil, testActor)
		require.NoError(t, err)

		inc, err := svc.LoadIncident(ctx(), result.IncidentID)
		require.NoError(t, err)
		assert.True(t, inc.IsOpen())
		assert.Equal(t, "Sturm", inc.Name())
	})

	t.Run("creates divisions on incident", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		divs := []incident.DivisionData{
			{Name: "Feuerwehr Alpha", Description: "Löschzug 1"},
			{Name: "Polizei Beta", Description: "Streife"},
		}
		result, err := svc.CreateIncident(ctx(), "Massenanfall", nil, divs, nil, testActor)
		require.NoError(t, err)

		inc, err := svc.LoadIncident(ctx(), result.IncidentID)
		require.NoError(t, err)
		// two requested divisions + the system message map division
		assert.Len(t, inc.Divisions(), 3)

		mapDiv, ok := inc.MessageMapDivision()
		require.True(t, ok)
		assert.Equal(t, shared.DivisionKindMessageMap, mapDiv.Kind)
	})

	t.Run("creates child incident with parent atomically", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		parent, err := svc.CreateIncident(ctx(), "KFS", nil, nil, nil, testActor)
		require.NoError(t, err)

		result, err := svc.CreateIncidentWithParent(
			ctx(),
			"GFS Altdorf",
			nil,
			nil,
			nil,
			&parent.IncidentID,
			testActor,
		)
		require.NoError(t, err)
		require.NotNil(t, result.ParentID)
		assert.Equal(t, parent.IncidentID, *result.ParentID)

		child, err := svc.LoadIncident(ctx(), result.IncidentID)
		require.NoError(t, err)
		require.NotNil(t, child.ParentID())
		assert.Equal(t, parent.IncidentID, *child.ParentID())
	})
}

func TestIncidentService_CloseAndReopen(t *testing.T) {
	t.Run("close then reopen", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		result, err := svc.CreateIncident(ctx(), "Unfall", nil, nil, nil, testActor)
		require.NoError(t, err)

		id := result.IncidentID

		_, err = svc.CloseIncident(ctx(), id, testActor)
		require.NoError(t, err)

		inc, err := svc.LoadIncident(ctx(), id)
		require.NoError(t, err)
		assert.False(t, inc.IsOpen())

		_, err = svc.ReopenIncident(ctx(), id, testActor)
		require.NoError(t, err)

		inc, err = svc.LoadIncident(ctx(), id)
		require.NoError(t, err)
		assert.True(t, inc.IsOpen())
	})

	t.Run("closing an already-closed incident fails", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		result, _ := svc.CreateIncident(ctx(), "Test", nil, nil, nil, testActor)
		_, err := svc.CloseIncident(ctx(), result.IncidentID, testActor)
		require.NoError(t, err)

		_, err = svc.CloseIncident(ctx(), result.IncidentID, testActor)
		assert.ErrorIs(t, err, shared.ErrAlreadyClosed)
	})

	t.Run("reopening an open incident fails", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		result, _ := svc.CreateIncident(ctx(), "Test", nil, nil, nil, testActor)

		_, err := svc.ReopenIncident(ctx(), result.IncidentID, testActor)
		assert.ErrorIs(t, err, shared.ErrAlreadyOpen)
	})
}

func TestIncidentService_Delete(t *testing.T) {
	t.Run("delete requires closed incident", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		result, _ := svc.CreateIncident(ctx(), "Test", nil, nil, nil, testActor)

		err := svc.DeleteIncident(ctx(), result.IncidentID, testActor)
		assert.ErrorIs(t, err, shared.ErrIncidentNotClosed)
	})

	t.Run("delete succeeds after close", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		result, _ := svc.CreateIncident(ctx(), "Test", nil, nil, nil, testActor)
		id := result.IncidentID
		_, err := svc.CloseIncident(ctx(), id, testActor)
		require.NoError(t, err)
		require.NoError(t, svc.DeleteIncident(ctx(), id, testActor))

		inc, err := svc.LoadIncident(ctx(), id)
		require.NoError(t, err)
		assert.True(t, inc.IsDeleted())
	})
}

func TestIncidentService_LinkIncidentParent(t *testing.T) {
	t.Run("links and unlinks child parent", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		parent, err := svc.CreateIncident(ctx(), "Regional", nil, nil, nil, testActor)
		require.NoError(t, err)
		child, err := svc.CreateIncident(ctx(), "Municipal", nil, nil, nil, testActor)
		require.NoError(t, err)

		linked, err := svc.LinkIncidentParent(ctx(), child.IncidentID, parent.IncidentID, testActor)
		require.NoError(t, err)
		require.NotNil(t, linked.ParentID)
		assert.Equal(t, parent.IncidentID, *linked.ParentID)

		loaded, err := svc.LoadIncident(ctx(), child.IncidentID)
		require.NoError(t, err)
		require.NotNil(t, loaded.ParentID())
		assert.Equal(t, parent.IncidentID, *loaded.ParentID())

		unlinked, err := svc.UnlinkIncidentParent(ctx(), child.IncidentID, testActor)
		require.NoError(t, err)
		assert.Nil(t, unlinked.ParentID)
	})

	t.Run("missing parent is rejected", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		child, err := svc.CreateIncident(ctx(), "Municipal", nil, nil, nil, testActor)
		require.NoError(t, err)

		_, err = svc.LinkIncidentParent(ctx(), child.IncidentID, shared.IncidentID(newID()), testActor)
		assert.ErrorIs(t, err, shared.ErrNotFound)
	})

	t.Run("closed parent is allowed", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		parent, err := svc.CreateIncident(ctx(), "Regional", nil, nil, nil, testActor)
		require.NoError(t, err)
		child, err := svc.CreateIncident(ctx(), "Municipal", nil, nil, nil, testActor)
		require.NoError(t, err)
		_, err = svc.CloseIncident(ctx(), parent.IncidentID, testActor)
		require.NoError(t, err)

		linked, err := svc.LinkIncidentParent(ctx(), child.IncidentID, parent.IncidentID, testActor)
		require.NoError(t, err)
		require.NotNil(t, linked.ParentID)
		assert.Equal(t, parent.IncidentID, *linked.ParentID)
	})

	t.Run("deleted parent is rejected", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		parent, err := svc.CreateIncident(ctx(), "Regional", nil, nil, nil, testActor)
		require.NoError(t, err)
		child, err := svc.CreateIncident(ctx(), "Municipal", nil, nil, nil, testActor)
		require.NoError(t, err)
		_, err = svc.CloseIncident(ctx(), parent.IncidentID, testActor)
		require.NoError(t, err)
		require.NoError(t, svc.DeleteIncident(ctx(), parent.IncidentID, testActor))

		_, err = svc.LinkIncidentParent(ctx(), child.IncidentID, parent.IncidentID, testActor)
		assert.ErrorIs(t, err, shared.ErrIncidentDeleted)
	})

	t.Run("parent that already has a parent is rejected", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		root, err := svc.CreateIncident(ctx(), "KFS", nil, nil, nil, testActor)
		require.NoError(t, err)
		child, err := svc.CreateIncident(ctx(), "GFS Altdorf", nil, nil, nil, testActor)
		require.NoError(t, err)
		grandchild, err := svc.CreateIncident(ctx(), "GFS Ahausen", nil, nil, nil, testActor)
		require.NoError(t, err)

		_, err = svc.LinkIncidentParent(ctx(), child.IncidentID, root.IncidentID, testActor)
		require.NoError(t, err)

		_, err = svc.LinkIncidentParent(ctx(), grandchild.IncidentID, child.IncidentID, testActor)
		assert.ErrorIs(t, err, shared.ErrInvalidParent)
	})

	t.Run("closed child is rejected", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		parent, err := svc.CreateIncident(ctx(), "Regional", nil, nil, nil, testActor)
		require.NoError(t, err)
		child, err := svc.CreateIncident(ctx(), "Municipal", nil, nil, nil, testActor)
		require.NoError(t, err)
		_, err = svc.CloseIncident(ctx(), child.IncidentID, testActor)
		require.NoError(t, err)

		_, err = svc.LinkIncidentParent(ctx(), child.IncidentID, parent.IncidentID, testActor)
		assert.ErrorIs(t, err, shared.ErrIncidentNotOpen)
	})

	t.Run("using an existing child as a parent is rejected", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		parent, err := svc.CreateIncident(ctx(), "Regional", nil, nil, nil, testActor)
		require.NoError(t, err)
		child, err := svc.CreateIncident(ctx(), "Municipal", nil, nil, nil, testActor)
		require.NoError(t, err)

		_, err = svc.LinkIncidentParent(ctx(), child.IncidentID, parent.IncidentID, testActor)
		require.NoError(t, err)

		_, err = svc.LinkIncidentParent(ctx(), parent.IncidentID, child.IncidentID, testActor)
		assert.ErrorIs(t, err, shared.ErrInvalidParent)
	})

	t.Run("child that already has children is rejected", func(t *testing.T) {
		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc := factory.IncidentService(incidents, layers)

		root, err := svc.CreateIncident(ctx(), "KFS", nil, nil, nil, testActor)
		require.NoError(t, err)
		child, err := svc.CreateIncident(ctx(), "GFS Altdorf", nil, nil, nil, testActor)
		require.NoError(t, err)
		otherRoot, err := svc.CreateIncident(ctx(), "Other KFS", nil, nil, nil, testActor)
		require.NoError(t, err)

		_, err = svc.LinkIncidentParent(ctx(), child.IncidentID, root.IncidentID, testActor)
		require.NoError(t, err)

		_, err = svc.LinkIncidentParent(ctx(), root.IncidentID, otherRoot.IncidentID, testActor)
		assert.ErrorIs(t, err, shared.ErrInvalidParent)
	})
}

func TestIncidentService_LoadUnknown(t *testing.T) {
	factory, store := testStack(t)
	incidents, _, layers, _ := repos(store)
	svc := factory.IncidentService(incidents, layers)

	_, err := svc.LoadIncident(ctx(), shared.IncidentID(newID()))
	assert.ErrorIs(t, err, shared.ErrNotFound)
}

// A division id the caller names must belong to the incident being updated: the read models key
// divisions by id alone, so a foreign id would overwrite or remove another incident's division.
func TestIncidentService_UpdateDivisions_OnlyOwnIDs(t *testing.T) {
	setup := func(t *testing.T) (svc *service.IncidentService, victim, attacker shared.IncidentID, victimDiv shared.DivisionID) {
		t.Helper()

		factory, store := testStack(t)
		incidents, _, layers, _ := repos(store)
		svc = factory.IncidentService(incidents, layers)

		v, err := svc.CreateIncident(ctx(), "Opfer", nil,
			[]incident.DivisionData{{Name: "Alpha", Description: "a"}}, nil, testActor)
		require.NoError(t, err)

		a, err := svc.CreateIncident(ctx(), "Angreifer", nil, nil, nil, testActor)
		require.NoError(t, err)

		inc, err := svc.LoadIncident(ctx(), v.IncidentID)
		require.NoError(t, err)

		for _, d := range inc.Divisions() {
			if d.Name == "Alpha" {
				victimDiv = d.ID
			}
		}

		require.NotEqual(t, shared.DivisionID{}, victimDiv)

		return svc, v.IncidentID, a.IncidentID, victimDiv
	}

	t.Run("an id from another incident is refused", func(t *testing.T) {
		svc, victim, attacker, victimDiv := setup(t)

		_, err := svc.UpdateIncident(ctx(), attacker, nil, nil,
			[]incident.DivisionData{{ID: victimDiv, Name: "x", Description: "x"}}, testActor)
		require.ErrorIs(t, err, shared.ErrInvalidInput)

		inc, err := svc.LoadIncident(ctx(), attacker)
		require.NoError(t, err)

		_, taken := inc.Division(victimDiv)
		assert.False(t, taken, "the foreign id was not taken over")
		assert.Len(t, inc.Divisions(), 1, "only the message map division is left")

		inc, err = svc.LoadIncident(ctx(), victim)
		require.NoError(t, err)

		d, ok := inc.Division(victimDiv)
		require.True(t, ok)
		assert.Equal(t, "Alpha", d.Name)
	})

	t.Run("the derived id of another incident's message map division is refused", func(t *testing.T) {
		svc, victim, attacker, _ := setup(t)

		victimMap := incident.MessageMapDivisionID(victim)

		_, err := svc.UpdateIncident(ctx(), attacker, nil, nil,
			[]incident.DivisionData{{ID: victimMap, Name: "x", Description: "x"}}, testActor)
		require.ErrorIs(t, err, shared.ErrInvalidInput)
	})

	t.Run("an unknown id is refused and nothing is half applied", func(t *testing.T) {
		svc, _, attacker, _ := setup(t)
		name := "Neu"

		_, err := svc.UpdateIncident(ctx(), attacker, &name, nil,
			[]incident.DivisionData{{ID: shared.DivisionID(newID()), Name: "x", Description: "x"}}, testActor)
		require.ErrorIs(t, err, shared.ErrInvalidInput)

		inc, err := svc.LoadIncident(ctx(), attacker)
		require.NoError(t, err)
		assert.Equal(t, "Angreifer", inc.Name())
	})

	t.Run("an own id is kept and an empty id gets a server generated one", func(t *testing.T) {
		svc, victim, _, victimDiv := setup(t)

		state, err := svc.UpdateIncident(ctx(), victim, nil, nil, []incident.DivisionData{
			{ID: victimDiv, Name: "Alpha 2", Description: "a"},
			{Name: "Beta", Description: "b"},
		}, testActor)
		require.NoError(t, err)

		byName := map[string]shared.DivisionID{}
		for _, d := range state.Divisions {
			byName[d.Name] = d.ID
		}

		assert.Equal(t, victimDiv, byName["Alpha 2"])
		assert.NotEqual(t, shared.DivisionID{}, byName["Beta"])
		assert.NotEqual(t, victimDiv, byName["Beta"])
	})
}

func TestIncidentService_UpdateDivisions(t *testing.T) {
	factory, store := testStack(t)
	incidents, _, layers, _ := repos(store)
	svc := factory.IncidentService(incidents, layers)

	result, err := svc.CreateIncident(ctx(), "Übung", nil, nil, nil, testActor)
	require.NoError(t, err)

	id := result.IncidentID

	newName := "Führungsstab"
	divs := []incident.DivisionData{{Name: newName, Description: "HQ"}}
	_, err = svc.UpdateIncident(ctx(), id, nil, nil, divs, testActor)
	require.NoError(t, err)

	inc, err := svc.LoadIncident(ctx(), id)
	require.NoError(t, err)

	// the system message map division survives the set-replacement
	if assert.Len(t, inc.Divisions(), 2) {
		_, ok := inc.MessageMapDivision()
		assert.True(t, ok)

		for _, d := range inc.Divisions() {
			if !d.IsSystem() {
				assert.Equal(t, newName, d.Name)
			}
		}
	}
}
