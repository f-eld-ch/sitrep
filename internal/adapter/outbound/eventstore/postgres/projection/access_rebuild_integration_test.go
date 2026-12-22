//go:build integration

package projection_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pgstore "github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/postgres"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/postgres/projection"
	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// stepStore reads one event per call once capped, and runs onRead before each read, so that a test can look
// at the access read model between two events of a rebuild.
type stepStore struct {
	*pgstore.EventStore
	capped bool
	onRead func() error
}

func (s *stepStore) Read(
	ctx context.Context, after outbound.Cursor, limit int,
) ([]eventsourcing.Event, outbound.Cursor, error) {
	if s.onRead != nil {
		if err := s.onRead(); err != nil {
			return nil, nil, err
		}
	}

	if s.capped {
		limit = 1
	}

	return s.EventStore.Read(ctx, after, limit)
}

// accessFixture holds two incidents whose history is more permissive than their present: the first was
// open and is restricted now, the second granted a viewer who has been revoked since.
type accessFixture struct {
	*env
	proj     *projection.Projector
	steps    *stepStore
	checker  *pgstore.IncidentAccessChecker
	switched shared.IncidentID
	revoked  shared.IncidentID
}

func newAccessFixture(t *testing.T) *accessFixture {
	t.Helper()

	e := newEnv(t)
	steps := &stepStore{EventStore: e.store}
	f := &accessFixture{
		env:      e,
		steps:    steps,
		checker:  pgstore.NewIncidentAccessChecker(e.pool),
		switched: shared.IncidentID(uuid.New()),
		revoked:  shared.IncidentID(uuid.New()),
	}
	f.proj = projection.NewProjector(e.pool, steps, e.notifier,
		[]projection.Handler{projection.NewAccessHandler(e.pool)})

	owner := "sub|owner"
	viewer := access.Principal{Kind: access.UserPrincipal, ID: "sub|viewer"}
	at := time.Now().UTC()
	switched, revoked := access.NewIncidentAccess(f.switched), access.NewIncidentAccess(f.revoked)

	// The first event of each incident makes it more accessible than it ends up.
	require.NoError(t, switched.Initialize(&owner, access.OpenOperational, "sys", at))
	f.append(t, switched)
	require.NoError(t, revoked.Initialize(&owner, access.Restricted, "sys", at))
	require.NoError(t, revoked.GrantRole(viewer, access.Viewer, "sys", at))
	f.append(t, revoked)
	require.NoError(t, revoked.RevokeRole(viewer, access.Viewer, "sys", at))
	f.append(t, revoked)
	require.NoError(t, switched.ChangeAccessMode(access.Restricted, "sys", at))
	f.append(t, switched)

	require.NoError(t, f.proj.CatchUp(t.Context()))

	return f
}

func (f *accessFixture) append(t *testing.T, a eventsourcing.Aggregate) {
	t.Helper()

	require.NoError(t, f.tx.WithinTx(t.Context(), func(ctx context.Context) error {
		_, err := f.steps.Append(ctx, a)

		return err
	}))
}

// outsiders returns what the checker allows to people the present state keeps out. A reader that had to
// wait for the rebuild would run into the deadline.
func (f *accessFixture) outsiders(t *testing.T) []string {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	var allowed []string

	for _, probe := range []struct {
		subject string
		id      shared.IncidentID
		action  access.Action
	}{
		{"sub|stranger", f.switched, access.IncidentRead},
		{"sub|stranger", f.switched, access.IncidentWrite},
		{"sub|stranger", f.switched, access.IncidentManageAccess},
		{"sub|viewer", f.revoked, access.IncidentRead},
		{"sub|stranger", f.revoked, access.IncidentRead},
	} {
		can, err := f.checker.Can(ctx, probe.subject, probe.id, probe.action)
		require.NoError(t, err)

		if can {
			allowed = append(allowed, probe.subject+" "+string(probe.action)+" "+probe.id.String())
		}
	}

	return allowed
}

func (f *accessFixture) checkpoint(t *testing.T) (version int, required bool) {
	t.Helper()

	require.NoError(t, f.pool.QueryRow(t.Context(),
		`SELECT version, rebuild_required FROM eventsourcing.projection_checkpoint WHERE name = 'readmodel.access'`,
	).Scan(&version, &required))

	return version, required
}

// grantRows counts the rows of readmodel.incident_access, revoked grants included: the owners of both
// incidents and the viewer of the second.
func (f *accessFixture) grantRows(t *testing.T) int {
	t.Helper()

	var n int

	require.NoError(t, f.pool.QueryRow(t.Context(), `SELECT count(*) FROM readmodel.incident_access`).Scan(&n))

	return n
}

// requireRebuild makes the next start rebuild the access model: either the handler is a version ahead of the
// stored one, or retention has asked for a rebuild.
func (f *accessFixture) requireRebuild(t *testing.T, bump bool) {
	t.Helper()

	query := `UPDATE eventsourcing.projection_checkpoint SET rebuild_required = true WHERE name = 'readmodel.access'`
	if bump {
		query = `UPDATE eventsourcing.projection_checkpoint SET version = version - 1 WHERE name = 'readmodel.access'`
	}

	_, err := f.pool.Exec(t.Context(), query)
	require.NoError(t, err)
}

// A request is never authorized against an earlier state of the history while the access model is rebuilt:
// until the commit the readers have the model of before, and after it the rebuilt one. Neither a version bump
// nor a rebuild after retention makes readers wait for it.
func TestAccessRebuild_NoRequestSeesAnEarlierStateOfTheHistory(t *testing.T) {
	for name, bump := range map[string]bool{"version bump": true, "rebuild required": false} {
		t.Run(name, func(t *testing.T) {
			f := newAccessFixture(t)
			require.Empty(t, f.outsiders(t), "the present state keeps these people out")

			f.requireRebuild(t, bump)

			var (
				looks int
				leaks []string
			)

			f.steps.capped = true
			f.steps.onRead = func() error {
				looks++

				leaks = append(leaks, f.outsiders(t)...)

				return nil
			}

			require.NoError(t, f.proj.CatchUp(t.Context()))

			assert.Greater(t, looks, 5, "the model was looked at between the events of the rebuild")
			assert.Empty(t, leaks, "nobody was let in during the rebuild")

			version, required := f.checkpoint(t)
			assert.Equal(t, 6, version, "the rebuild stored the version of the handler")
			assert.False(t, required)

			// The rebuilt model is the present state.
			f.steps.onRead = nil
			assert.Empty(t, f.outsiders(t))

			can, err := f.checker.Can(t.Context(), "sub|owner", f.revoked, access.IncidentManageAccess)
			require.NoError(t, err)
			assert.True(t, can, "the owner holds the policies derived at the end of the rebuild")

			can, err = f.checker.Can(t.Context(), "sub|owner", f.switched, access.IncidentWrite)
			require.NoError(t, err)
			assert.True(t, can)
		})
	}
}

// A rebuild that fails leaves the model, the stored version and the cursor as they were.
func TestAccessRebuild_FailedRebuildKeepsThePreviousModel(t *testing.T) {
	f := newAccessFixture(t)
	f.requireRebuild(t, true)

	reads := 0
	f.steps.capped = true
	f.steps.onRead = func() error {
		reads++
		if reads == 3 {
			return errors.New("injected read failure")
		}

		return nil
	}

	require.ErrorContains(t, f.proj.CatchUp(t.Context()), "injected read failure")

	version, _ := f.checkpoint(t)
	assert.Equal(t, 5, version, "the version of the rebuild is not stored")
	assert.Equal(t, 3, f.grantRows(t), "the model is not left half replayed")
	assert.Empty(t, f.outsiders(t))

	// The next start rebuilds again.
	f.steps.onRead = nil
	require.NoError(t, f.proj.CatchUp(t.Context()))

	version, _ = f.checkpoint(t)
	assert.Equal(t, 6, version)
	assert.Empty(t, f.outsiders(t))
}
