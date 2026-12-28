package projection_test

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sqstore "github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/sqlite"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/sqlite/projection"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/helpers/sqlite"
	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/eventsourcing"
)

// stepStore reads one event per call and runs onRead before each read, so that a test can look at the
// access read model between two events of a rebuild.
type stepStore struct {
	*sqstore.EventStore
	onRead func() error
}

func (s *stepStore) Read(
	ctx context.Context, after outbound.Cursor, _ int,
) ([]eventsourcing.Event, outbound.Cursor, error) {
	if s.onRead != nil {
		if err := s.onRead(); err != nil {
			return nil, nil, err
		}
	}

	return s.EventStore.Read(ctx, after, 1)
}

func insertAccessEvent(t *testing.T, db *sql.DB, stream uuid.UUID, version int, eventType string, data any) {
	t.Helper()

	raw, err := json.Marshal(data)
	require.NoError(t, err)

	now := sqlite.FormatTime(time.Now())
	_, err = db.ExecContext(t.Context(), `
		INSERT INTO eventsourcing_events
		  (stream_type, stream_id, version, event_type, data, metadata, occurred_at, recorded_at)
		VALUES ('IncidentAccess', ?, ?, ?, ?, '{}', ?, ?)`,
		stream.String(), version, eventType, string(raw), now, now)
	require.NoError(t, err)
}

// accessFixture holds two incidents whose history is more permissive than their present: the first was
// open and is restricted now, the second granted a viewer who has been revoked since.
type accessFixture struct {
	read, write *sql.DB
	proj        *projection.Projector
	store       *stepStore
	checker     *sqstore.IncidentAccessChecker
	switched    shared.IncidentID
	revoked     shared.IncidentID
}

func newAccessFixture(t *testing.T) *accessFixture {
	t.Helper()

	read, write := openTestDB(t)
	f := &accessFixture{
		read:     read,
		write:    write,
		store:    &stepStore{EventStore: sqstore.NewEventStore(read, write, sqstore.WallClock{})},
		checker:  sqstore.NewIncidentAccessChecker(read),
		switched: shared.IncidentID(uuid.New()),
		revoked:  shared.IncidentID(uuid.New()),
	}
	f.proj = projection.NewProjector(read, write, f.store, sqstore.NewNotifier(),
		[]projection.Handler{projection.NewAccessHandler(write)})

	owner := "sub|owner"
	viewer := access.Principal{Kind: access.UserPrincipal, ID: "sub|viewer"}

	// The first event of each incident makes it more accessible than it ends up.
	insertAccessEvent(t, write, uuid.UUID(f.switched), 1, "AccessInitialized",
		access.AccessInitialized{Mode: access.OpenOperational, OwnerSub: &owner})
	insertAccessEvent(t, write, uuid.UUID(f.revoked), 1, "AccessInitialized",
		access.AccessInitialized{Mode: access.Restricted, OwnerSub: &owner})
	insertAccessEvent(t, write, uuid.UUID(f.revoked), 2, "RoleGranted",
		access.RoleGranted{Principal: viewer, Role: access.Viewer})
	insertAccessEvent(t, write, uuid.UUID(f.revoked), 3, "RoleRevoked",
		access.RoleRevoked{Principal: viewer, Role: access.Viewer})
	insertAccessEvent(t, write, uuid.UUID(f.switched), 2, "AccessModeChanged",
		access.AccessModeChanged{Mode: access.Restricted})

	require.NoError(t, f.proj.CatchUp(t.Context()))

	return f
}

// outsiders returns what the checker allows to people the present state keeps out.
func (f *accessFixture) outsiders(t *testing.T) []string {
	t.Helper()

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
		can, err := f.checker.Can(t.Context(), probe.subject, probe.id, probe.action)
		require.NoError(t, err)

		if can {
			allowed = append(allowed, probe.subject+" "+string(probe.action)+" "+probe.id.String())
		}
	}

	return allowed
}

func (f *accessFixture) storedVersion(t *testing.T) int {
	t.Helper()

	var version int

	require.NoError(t, f.write.QueryRowContext(t.Context(),
		`SELECT version FROM eventsourcing_projection_checkpoint WHERE name = 'readmodel.access'`).Scan(&version))

	return version
}

// grantRows counts the rows of readmodel_incident_access, revoked grants included: the owners of both
// incidents and the viewer of the second.
func (f *accessFixture) grantRows(t *testing.T) int {
	t.Helper()

	var n int

	require.NoError(t, f.write.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM readmodel_incident_access`).Scan(&n))

	return n
}

// A request is never authorized against an earlier state of the history while the access model is rebuilt:
// until the commit the readers have the model of before, and after it the rebuilt one.
func TestAccessRebuild_NoRequestSeesAnEarlierStateOfTheHistory(t *testing.T) {
	f := newAccessFixture(t)
	require.Empty(t, f.outsiders(t), "the present state keeps these people out")

	// The next start finds a handler that is one version ahead of the stored one.
	_, err := f.write.ExecContext(t.Context(),
		`UPDATE eventsourcing_projection_checkpoint SET version = version - 1 WHERE name = 'readmodel.access'`)
	require.NoError(t, err)

	var (
		looks int
		leaks []string
	)

	f.store.onRead = func() error {
		looks++

		leaks = append(leaks, f.outsiders(t)...)

		return nil
	}

	require.NoError(t, f.proj.CatchUp(t.Context()))

	assert.Greater(t, looks, 5, "the model was looked at between the events of the rebuild")
	assert.Empty(t, leaks, "nobody was let in during the rebuild")
	assert.Equal(t, 6, f.storedVersion(t), "the rebuild stored the version of the handler")

	// The rebuilt model is the present state.
	f.store.onRead = nil
	assert.Empty(t, f.outsiders(t))

	can, err := f.checker.Can(t.Context(), "sub|owner", f.revoked, access.IncidentManageAccess)
	require.NoError(t, err)
	assert.True(t, can, "the owner holds the policies derived at the end of the rebuild")

	can, err = f.checker.Can(t.Context(), "sub|owner", f.switched, access.IncidentWrite)
	require.NoError(t, err)
	assert.True(t, can)
}

// A rebuild that fails leaves the model, the stored version and the cursor as they were.
func TestAccessRebuild_FailedRebuildKeepsThePreviousModel(t *testing.T) {
	f := newAccessFixture(t)

	_, err := f.write.ExecContext(t.Context(),
		`UPDATE eventsourcing_projection_checkpoint SET version = version - 1 WHERE name = 'readmodel.access'`)
	require.NoError(t, err)

	reads := 0
	f.store.onRead = func() error {
		reads++
		if reads == 3 {
			return errors.New("injected read failure")
		}

		return nil
	}

	require.ErrorContains(t, f.proj.CatchUp(t.Context()), "injected read failure")

	assert.Equal(t, 5, f.storedVersion(t), "the version of the rebuild is not stored")
	assert.Equal(t, 3, f.grantRows(t), "the model is not left half replayed")
	assert.Empty(t, f.outsiders(t))

	// The next start rebuilds again.
	f.store.onRead = nil
	require.NoError(t, f.proj.CatchUp(t.Context()))
	assert.Equal(t, 6, f.storedVersion(t))
	assert.Empty(t, f.outsiders(t))
}
