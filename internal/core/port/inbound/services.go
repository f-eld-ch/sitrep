// Package inbound defines the driving (inbound) ports — use-case interfaces
// the application core exposes to adapters. Resolvers depend only on these;
// they never import concrete service types or outbound adapters.
package inbound

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"

	"github.com/f-eld-ch/sitrep/internal/core/domain/access"
	"github.com/f-eld-ch/sitrep/internal/core/domain/incident"
	"github.com/f-eld-ch/sitrep/internal/core/domain/kpi"
	"github.com/f-eld-ch/sitrep/internal/core/domain/maptile"
	"github.com/f-eld-ch/sitrep/internal/core/domain/resource"
	"github.com/f-eld-ch/sitrep/internal/core/domain/schadenplatz"
	"github.com/f-eld-ch/sitrep/internal/core/domain/shared"
	"github.com/f-eld-ch/sitrep/internal/platform/identity"
)

type IncidentAccessService interface {
	GrantIncidentRole(
		ctx context.Context,
		incidentID shared.IncidentID,
		principal access.Principal,
		role access.Role,
		actor identity.Actor,
	) error
	RevokeIncidentRole(
		ctx context.Context,
		incidentID shared.IncidentID,
		principal access.Principal,
		role access.Role,
		actor identity.Actor,
	) error
	ChangeIncidentAccessMode(
		ctx context.Context,
		incidentID shared.IncidentID,
		mode access.IncidentMode,
		actor identity.Actor,
	) (access.IncidentMode, error)
}

type GroupAccessService interface {
	CreateAccessGroup(ctx context.Context, name, description string, actor identity.Actor) (uuid.UUID, error)
	RenameAccessGroup(ctx context.Context, groupID uuid.UUID, name string, actor identity.Actor) error
	UpdateAccessGroupDescription(ctx context.Context, groupID uuid.UUID, description string, actor identity.Actor) error
	ArchiveAccessGroup(ctx context.Context, groupID uuid.UUID, actor identity.Actor) error
	AddGroupMember(ctx context.Context, groupID uuid.UUID, subject string, actor identity.Actor) error
	RemoveGroupMember(ctx context.Context, groupID uuid.UUID, subject string, actor identity.Actor) error
	GrantGlobalRole(ctx context.Context, subject string, role access.GlobalRole, actor identity.Actor) error
	RevokeGlobalRole(ctx context.Context, subject string, role access.GlobalRole, actor identity.Actor) error
}

// DefaultAccessResult is returned from default-access template mutations so
// resolvers can build responses from aggregate state without a projection read.
type DefaultAccessResult struct {
	Mode   access.IncidentMode
	Grants []access.Grant
}

// DefaultAccessService manages the default-access template applied to new incidents.
type DefaultAccessService interface {
	InitializeDefaultAccess(
		ctx context.Context,
		mode access.IncidentMode,
		grants []access.Grant,
		actor identity.Actor,
	) (DefaultAccessResult, error)
	SetDefaultAccessMode(
		ctx context.Context,
		mode access.IncidentMode,
		actor identity.Actor,
	) (DefaultAccessResult, error)
	GrantDefaultRole(
		ctx context.Context,
		principal access.Principal,
		role access.Role,
		actor identity.Actor,
	) (DefaultAccessResult, error)
	RevokeDefaultRole(
		ctx context.Context,
		principal access.Principal,
		role access.Role,
		actor identity.Actor,
	) (DefaultAccessResult, error)
}

type AccessService interface {
	IncidentAccessService
	GroupAccessService
	DefaultAccessService
	BootstrapFirstSystemAdmin(ctx context.Context, subject string, actor identity.Actor) error
}

// CreateIncidentResult is returned from CreateIncident so resolvers can build
// the mutation response from aggregate state without a projection read.
type CreateIncidentResult struct {
	IncidentID shared.IncidentID
	ParentID   *shared.IncidentID
	// LayerIDs are the layers requested by the caller; none by default (the message map layer is separate).
	LayerIDs []shared.LayerID
	// MessageMapLayerID is the system-managed Nachrichtenkarte layer.
	MessageMapLayerID shared.LayerID
	Name              string
	Location          *incident.LocationData
	Divisions         []incident.DivisionData
	CreatedAt         time.Time
	AccessMode        access.IncidentMode
	AccessGrants      []access.Grant
}

// IncidentState is returned from incident mutation services so resolvers can
// build responses from aggregate state without a projection read.
type IncidentState struct {
	ID        shared.IncidentID
	ParentID  *shared.IncidentID
	Name      string
	Location  *incident.LocationData
	Divisions []incident.DivisionData
	CreatedAt time.Time
	UpdatedAt time.Time
	IsClosed  bool
	ClosedAt  *time.Time
}

// AttachmentState carries attachment metadata returned from service operations.
type AttachmentState struct {
	ID          shared.AttachmentID
	MessageID   shared.MessageID
	IncidentID  shared.IncidentID
	Filename    string
	ContentType string
	Size        int64
	Checksum    string
	StorageKey  string
	UploaderSub string
	CreatedAt   time.Time
	URL         string
}

// AttachFileInput groups parameters for AttachFile to avoid a long positional list.
type AttachFileInput struct {
	Filename    string
	ContentType string
	Size        int64
	Content     io.Reader
}

// MessageState is returned from message mutation services so resolvers can
// build responses from aggregate state without a projection read.
type MessageState struct {
	ID                shared.MessageID
	IncidentID        shared.IncidentID
	Number            int
	Content           string
	Sender            string
	SenderDetail      string
	Receiver          string
	ReceiverDetail    string
	Medium            shared.Medium
	Time              time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Triage            shared.TriageStatus
	Priority          shared.PriorityStatus
	DivisionIDs       []shared.DivisionID
	LinkedResourceIDs []shared.ResourceID
	Attachments       []AttachmentState
	Acknowledgements  []AcknowledgementState
	AuthorSub         string
}

// AcknowledgementState says that a division has dealt with a message.
type AcknowledgementState struct {
	DivisionID shared.DivisionID
	At         time.Time
	By         string
}

// FeatureState is returned from ModifyFeature so the resolver can build the
// mutation response with the full post-update geometry and properties without
// a projection read (which would race the asynchronous projector).
type FeatureState struct {
	ID         shared.FeatureID
	IncidentID shared.IncidentID
	LayerID    shared.LayerID
	Geometry   map[string]any
	Properties map[string]any
	// MessageIDs are all messages that touched the feature, in first-linked order.
	MessageIDs []shared.MessageID
	// PlacedAt is when the feature first appeared on the map timeline. Later changes do not move it;
	// a time the user gives a feature on the free map does, earlier or later.
	PlacedAt time.Time
}

// FeatureChange says when a feature change takes effect on the map timeline.
// Changes on the message map layer must carry a MessageID and take effect at that
// message's time; changes on other layers may carry an explicit EffectiveAt (never in
// the future), which is the feature's time: a move or restyle puts the placement there, earlier
// or later (a removal or restore is only dated then). With neither, the change takes effect now.
type FeatureChange struct {
	MessageID   *shared.MessageID
	EffectiveAt *time.Time
}

// BackfillResult is what BackfillReviewSummaries did.
type BackfillResult struct {
	// Recorded incidents got a review headline, Skipped ones had nothing to keep (imported), and
	// Failed ones could not be worked out.
	Recorded int
	Skipped  int
	Failed   int
}

// IncidentService is the driving port for incident lifecycle commands.
//
//nolint:interfacebloat // All methods operate on the Incident aggregate and belong together as a single port.
type IncidentService interface {
	// IncidentReview works out the review of the incident's messages as they are now, nil for an
	// imported incident. The caller has to have checked that the actor may read the incident.
	IncidentReview(ctx context.Context, id shared.IncidentID) (*kpi.Report, error)
	// CompareIncident sets an incident's review headline against the other incidents the actor can
	// read. The caller has to have checked that the actor may read the incident.
	CompareIncident(ctx context.Context, id shared.IncidentID, current kpi.Summary) (kpi.Comparison, error)
	// BackfillReviewSummaries keeps the review headline of the closed incidents that have none or an
	// out of date one; with force, of all of them.
	BackfillReviewSummaries(ctx context.Context, actor string, force bool) (BackfillResult, error)

	CreateIncident(
		ctx context.Context,
		name string,
		location *incident.LocationData,
		divisions []incident.DivisionData,
		layerNames []string,
		actor identity.Actor,
	) (CreateIncidentResult, error)

	CreateIncidentWithParent(
		ctx context.Context,
		name string,
		location *incident.LocationData,
		divisions []incident.DivisionData,
		layerNames []string,
		parentID *shared.IncidentID,
		actor identity.Actor,
	) (CreateIncidentResult, error)

	CreateIncidentWithParentMode(
		ctx context.Context,
		name string,
		location *incident.LocationData,
		divisions []incident.DivisionData,
		layerNames []string,
		parentID *shared.IncidentID,
		mode access.IncidentMode,
		actor identity.Actor,
	) (CreateIncidentResult, error)

	UpdateIncident(
		ctx context.Context,
		id shared.IncidentID,
		name *string,
		location *incident.LocationData,
		divisions []incident.DivisionData,
		actor identity.Actor,
	) (IncidentState, error)

	CloseIncident(ctx context.Context, id shared.IncidentID, actor identity.Actor) (IncidentState, error)
	ReopenIncident(ctx context.Context, id shared.IncidentID, actor identity.Actor) (IncidentState, error)
	DeleteIncident(ctx context.Context, id shared.IncidentID, actor identity.Actor) error
	LinkIncidentParent(
		ctx context.Context,
		childID, parentID shared.IncidentID,
		actor identity.Actor,
	) (IncidentState, error)
	UnlinkIncidentParent(ctx context.Context, childID shared.IncidentID, actor identity.Actor) (IncidentState, error)
	LoadIncident(ctx context.Context, id shared.IncidentID) (*incident.Incident, error)
}

// MessageService is the driving port for message commands.
type MessageService interface {
	RecordMessage(
		ctx context.Context,
		incidentID shared.IncidentID,
		content, sender, senderDetail, receiver, receiverDetail string,
		medium shared.Medium,
		msgTime *time.Time,
		actor identity.Actor,
	) (MessageState, error)

	CorrectMessage(
		ctx context.Context,
		id shared.MessageID,
		content, sender, senderDetail, receiver, receiverDetail *string,
		medium *shared.Medium,
		msgTime *time.Time,
		actor identity.Actor,
	) (MessageState, error)

	TriageMessage(
		ctx context.Context,
		id shared.MessageID,
		triage shared.TriageStatus,
		priority shared.PriorityStatus,
		divisionIDs []shared.DivisionID,
		linkedResourceIDs []shared.ResourceID,
		actor identity.Actor,
	) (MessageState, error)

	// AcknowledgeMessage records that a division has dealt with the message (for the
	// Nachrichtenkarte division: the message has been drawn). The message must currently
	// be triaged to the division. Acknowledging again is a no-op.
	AcknowledgeMessage(
		ctx context.Context,
		id shared.MessageID,
		divisionID shared.DivisionID,
		actor identity.Actor,
	) (MessageState, error)

	// RevokeMessageAcknowledgement withdraws a division's acknowledgement.
	RevokeMessageAcknowledgement(
		ctx context.Context,
		id shared.MessageID,
		divisionID shared.DivisionID,
		actor identity.Actor,
	) (MessageState, error)

	DeleteMessage(ctx context.Context, id shared.MessageID, actor identity.Actor) error

	// AttachFile streams a file onto an existing message.
	// The blob is persisted before the event is committed; on commit failure
	// the implementation performs a best-effort compensating delete of the blob.
	AttachFile(
		ctx context.Context,
		messageID shared.MessageID,
		input AttachFileInput,
		actor identity.Actor,
	) (AttachmentState, error)

	// RemoveAttachment deletes an attachment from a message.
	// The blob is removed after a successful commit.
	RemoveAttachment(
		ctx context.Context,
		messageID shared.MessageID,
		attachmentID shared.AttachmentID,
		actor identity.Actor,
	) error

	// OpenAttachment resolves attachment metadata and opens the blob for reading.
	// Authorization (IncidentRead) is enforced before the store is touched.
	OpenAttachment(
		ctx context.Context,
		attachmentID shared.AttachmentID,
		actor identity.Actor,
	) (AttachmentState, io.ReadSeekCloser, error)
}

// LayerService is the driving port for layer commands.
type LayerService interface {
	CreateLayer(
		ctx context.Context,
		incidentID shared.IncidentID,
		name string,
		actor identity.Actor,
	) (shared.LayerID, error)
	RenameLayer(ctx context.Context, id shared.LayerID, name string, actor identity.Actor) error
	RemoveLayer(ctx context.Context, id shared.LayerID, actor identity.Actor) error
}

// FeatureService is the driving port for feature (map object) commands.
type FeatureService interface {
	// PlaceFeature places a feature. The feature ID is derived server-side from the
	// incident and the client's draw key, which makes a re-sent create idempotent: the
	// same key with the same payload returns the existing state, a different payload
	// returns ErrConflict.
	PlaceFeature(
		ctx context.Context,
		incidentID shared.IncidentID,
		layerID shared.LayerID,
		clientKey string,
		geometry, properties map[string]any,
		change FeatureChange,
		actor identity.Actor,
	) (FeatureState, error)

	// ModifyFeature updates geometry and/or properties in a single aggregate load,
	// avoiding the optimistic concurrency conflict that would occur from two parallel saves.
	// Returns the complete post-update state so the resolver can respond without a projection read.
	ModifyFeature(
		ctx context.Context,
		id shared.FeatureID,
		geometry, properties map[string]any,
		change FeatureChange,
		actor identity.Actor,
	) (FeatureState, error)
	RemoveFeature(ctx context.Context, id shared.FeatureID, change FeatureChange, actor identity.Actor) error
	// RestoreFeature brings a removed feature back as it last was. The restore takes effect at
	// or after the removal; at the removal's own time (the same message) it cancels it.
	RestoreFeature(
		ctx context.Context, id shared.FeatureID, change FeatureChange, actor identity.Actor,
	) (FeatureState, error)
}

// TimelineService is the driving port for reading how an incident looked at a past time.
// Both methods enforce read access through the read models they start from.
type TimelineService interface {
	// ResourcesAsOf returns the resources of an incident and its direct children (relieved
	// included) as they were at asOf. Resources that did not exist yet are left out.
	ResourcesAsOf(ctx context.Context, incidentID shared.IncidentID, asOf time.Time) ([]ResourceState, error)

	// SchadenplaetzeAsOf returns the incident's Schadenplätze as they were at asOf, with the
	// casualty totals recorded up to then and merged ones flagged as of that time.
	SchadenplaetzeAsOf(ctx context.Context, incidentID shared.IncidentID, asOf time.Time) ([]SchadenplatzState, error)
}

// TourCompletion is the newest version of a tour of the UI that a user has completed.
type TourCompletion struct {
	TourID      string
	Version     int
	CompletedAt time.Time
}

// TourService is the driving port for the tours of the UI a user has completed.
type TourService interface {
	// ListTourCompletions returns the tours the actor has completed, ordered by tour ID.
	ListTourCompletions(ctx context.Context, actor identity.Actor) ([]TourCompletion, error)

	// RecordTourCompletion records that the actor completed a version of a tour and returns the
	// completion as stored. Completing the same or an older version again changes nothing and
	// returns the recorded one.
	RecordTourCompletion(
		ctx context.Context,
		tourID string,
		version int,
		actor identity.Actor,
	) (TourCompletion, error)
}

// SchadenplatzState carries the command result for Schadenplatz write operations.
type SchadenplatzState struct {
	ID         shared.SchadenplatzID
	IncidentID shared.IncidentID
	Name       string
	IsDefault  bool
	GeoJSON    []byte
	Casualties schadenplatz.CasualtyTotals
	IsMerged   bool
	MergedInto *shared.SchadenplatzID
}

// SchadenplatzService is the driving port for Schadenplatz commands.
type SchadenplatzService interface {
	CreateSchadenplatz(
		ctx context.Context,
		incidentID shared.IncidentID,
		name string,
		at *time.Time,
		actor identity.Actor,
	) (SchadenplatzState, error)

	RenameSchadenplatz(
		ctx context.Context,
		id shared.SchadenplatzID,
		name string,
		actor identity.Actor,
	) (SchadenplatzState, error)

	SetSchadenplatzGeometry(
		ctx context.Context,
		id shared.SchadenplatzID,
		geoJSON []byte,
		actor identity.Actor,
	) (SchadenplatzState, error)

	RecordCasualties(
		ctx context.Context,
		schadenplatzID shared.SchadenplatzID,
		sourceMessageID shared.MessageID,
		deltas schadenplatz.CasualtyDeltas,
		occurredAt *time.Time,
		actor identity.Actor,
	) (SchadenplatzState, error)

	MergeSchadenplatz(
		ctx context.Context,
		id shared.SchadenplatzID,
		messageTime *time.Time,
		actor identity.Actor,
	) error
}

// ResourceState carries the command result for Resource write operations.
type ResourceState struct {
	ID                 shared.ResourceID
	IncidentID         shared.IncidentID
	SchadenplatzID     shared.SchadenplatzID
	Formation          resource.Formation
	Name               string
	Size               resource.UnitSize
	PersonnelCount     int
	Hauptaufgabe       string
	Contact            *resource.Contact
	HomeLocation       *resource.Location
	DeploymentLocation *resource.DeploymentLocation
	Status             resource.ResourceStatus
	StatusAt           time.Time
	AlertedAt          time.Time
	ReadyAt            *time.Time
	DeployedAt         *time.Time
	StoodDownAt        *time.Time
	RelievedAt         *time.Time
	EinsatzBeginn      *time.Time
	EinsatzEnde        *time.Time
	PredecessorID      *shared.ResourceID
	SuccessorID        *shared.ResourceID
	SourceMessageID    *shared.MessageID
	DeploymentHistory  []resource.DeploymentPeriod
}

// AlertResourceInput groups parameters for AlertResource to avoid a long positional list.
type AlertResourceInput struct {
	IncidentID      shared.IncidentID
	SchadenplatzID  *shared.SchadenplatzID
	Formation       resource.Formation
	Name            string
	Size            resource.UnitSize
	PersonnelCount  int
	Hauptaufgabe    string
	Contact         *resource.Contact
	HomeLocation    *resource.Location
	SourceMessageID *shared.MessageID
	// OccurredAt overrides the service clock when set (e.g. message timestamp during triage).
	OccurredAt *time.Time
}

// HandOverState carries the result of a HandOver operation.
type HandOverState struct {
	Relieved  ResourceState
	Successor ResourceState
}

// ResourceService is the driving port for Resource commands.
//
//nolint:interfacebloat // All methods operate on the Resource aggregate and belong together as a single port.
type ResourceService interface {
	AlertResource(ctx context.Context, input AlertResourceInput, actor identity.Actor) (ResourceState, error)
	MarkResourceReady(
		ctx context.Context,
		id shared.ResourceID,
		at *time.Time,
		actor identity.Actor,
	) (ResourceState, error)
	DeployResource(
		ctx context.Context,
		id shared.ResourceID,
		at *time.Time,
		actor identity.Actor,
	) (ResourceState, error)
	StandDownResource(
		ctx context.Context,
		id shared.ResourceID,
		at *time.Time,
		actor identity.Actor,
	) (ResourceState, error)
	// ReactivateResource returns a relieved resource to AUFGEBOTEN on the incident's default
	// Schadenplatz, keeping its deployment history.
	ReactivateResource(
		ctx context.Context,
		id shared.ResourceID,
		at *time.Time,
		actor identity.Actor,
	) (ResourceState, error)
	RelieveResource(
		ctx context.Context,
		id shared.ResourceID,
		successorID *shared.ResourceID,
		at *time.Time,
		actor identity.Actor,
	) (ResourceState, error)
	ReassignResource(
		ctx context.Context,
		id shared.ResourceID,
		schadenplatzID shared.SchadenplatzID,
		at *time.Time,
		actor identity.Actor,
	) (ResourceState, error)
	UpdateDeploymentLocation(
		ctx context.Context,
		id shared.ResourceID,
		loc *resource.DeploymentLocation,
		at *time.Time,
		actor identity.Actor,
	) (ResourceState, error)
	ChangeHauptaufgabe(
		ctx context.Context,
		id shared.ResourceID,
		hauptaufgabe string,
		at *time.Time,
		actor identity.Actor,
	) (ResourceState, error)
	UpdateContact(
		ctx context.Context,
		id shared.ResourceID,
		contact resource.Contact,
		at *time.Time,
		actor identity.Actor,
	) (ResourceState, error)
	UpdatePersonnelCount(
		ctx context.Context,
		id shared.ResourceID,
		count int,
		at *time.Time,
		actor identity.Actor,
	) (ResourceState, error)
	Rename(
		ctx context.Context,
		id shared.ResourceID,
		name string,
		at *time.Time,
		actor identity.Actor,
	) (ResourceState, error)
	HandOver(
		ctx context.Context,
		predecessorID shared.ResourceID,
		successorID shared.ResourceID,
		at *time.Time,
		actor identity.Actor,
	) (HandOverState, error)
}

// TileJSONState is the TileJSON of a tileset plus where its tiles come from.
type TileJSONState struct {
	TileJSON maptile.TileJSON
	// Local is true when the tiles are served by this instance.
	Local bool
}

// TileState is the outcome of a tile lookup.
type TileState struct {
	// Data is the gzip-compressed MVT. Empty when Redirect or Empty is set.
	Data []byte
	// ETag identifies the archive version (empty when Redirect is set).
	ETag string
	// Redirect is true when there is no local archive; the caller sends the
	// client to RedirectURL.
	Redirect    bool
	RedirectURL string
	// Empty is true when the local archive has no tile at the coordinate.
	Empty bool
}

// TileService serves swisstopo vector tiles from a local archive when one exists
// and describes the public swisstopo tiles otherwise.
type TileService interface {
	// TileJSON returns the TileJSON for ts. tileBaseURL is the absolute base URL
	// of the tile endpoint (e.g. "https://host/api/v2/tiles"); it is used only for
	// local tiles.
	TileJSON(ctx context.Context, ts maptile.Tileset, tileBaseURL string) (TileJSONState, error)

	// Tile returns one tile, a redirect to swisstopo, or an empty result.
	Tile(ctx context.Context, ts maptile.Tileset, c maptile.Coord) (TileState, error)

	// Refresh re-checks the local archives now. The updater calls it after each sync so that a
	// downloaded archive is switched to (and logged) right away.
	Refresh(ctx context.Context)

	// LocalStatus opens every local archive and reports which tilesets are served locally. It
	// never contacts swisstopo.
	LocalStatus(ctx context.Context) []TilesetLocal

	// ETag returns the current archive ETag without reading a tile, so a
	// conditional request can be answered without a database lookup. It returns
	// "" when there is no local archive.
	ETag(ctx context.Context, ts maptile.Tileset) string
}

// ErrSyncInProgress is returned by TileSyncService.Sync when another sync is running.
var ErrSyncInProgress = errors.New("tile sync already in progress")

// SyncOutcome is what a sync did for one tileset.
type SyncOutcome string

const (
	SyncUpToDate         SyncOutcome = "up_to_date"
	SyncDownloaded       SyncOutcome = "downloaded"
	SyncResumed          SyncOutcome = "resumed"
	SyncSkippedDiskSpace SyncOutcome = "skipped_disk_space"
	SyncFailed           SyncOutcome = "failed"
)

// TilesetSync is the result of syncing one tileset.
type TilesetSync struct {
	Tileset maptile.Tileset
	Outcome SyncOutcome
	// Bytes is the number of bytes downloaded in this run.
	Bytes int64
	// Err is set when Outcome is SyncFailed.
	Err error
}

// SyncReport is the result of one sync over all tilesets.
type SyncReport struct {
	Tilesets []TilesetSync
}

// TilesetStatus compares the installed archive of a tileset with upstream.
type TilesetStatus struct {
	Tileset      maptile.Tileset
	Installed    bool
	LocalETag    string
	LocalSize    int64
	DownloadedAt time.Time
	// RemoteETag is empty when upstream could not be reached (see RemoteErr).
	RemoteETag string
	RemoteSize int64
	RemoteErr  string
	UpToDate   bool
	// PartSize is the size of a partial download, 0 when there is none.
	PartSize int64
}

// PrunedFile is a file removed by Prune.
type PrunedFile struct {
	Path string
	Size int64
}

// TileSyncService downloads and updates the local tile archives from swisstopo.
type TileSyncService interface {
	// Sync brings every tileset up to date, one at a time. It returns ErrSyncInProgress when
	// another sync is running. A failure of one tileset does not stop the others; it is
	// reported in the result.
	Sync(ctx context.Context) (SyncReport, error)

	// Status compares what is installed with what upstream offers.
	Status(ctx context.Context) ([]TilesetStatus, error)

	// Prune removes archives and partial downloads that are no longer needed.
	Prune(ctx context.Context) ([]PrunedFile, error)
}

// TilesetLocal describes the local archive of one tileset, for the startup report.
type TilesetLocal struct {
	Tileset maptile.Tileset
	// Ready is true when the archive exists and could be opened, so tiles are served locally.
	Ready       bool
	Size        int64
	InstalledAt time.Time
	// Err is set when an archive exists but cannot be used; tiles then fail instead of
	// falling back, which is why it is worth reporting at startup.
	Err error
}

// ExportOptions selects what an export contains.
type ExportOptions struct {
	// WithAttachments includes the files attached to messages.
	WithAttachments bool
}

// ExportResult reports what an export wrote.
type ExportResult struct {
	Events int64
	Blobs  int
	// MissingBlobs counts attachments the events mention but whose file could not be found.
	// They are not in the bundle.
	MissingBlobs int
}

// TransferService is the driving port for exporting and importing incidents.
type TransferService interface {
	// ExportIncident writes the incident as a bundle to w. Access, existence and options are
	// checked before the first byte is written, so a caller that streams to an HTTP response
	// can still answer with an error status until then.
	ExportIncident(
		ctx context.Context,
		id shared.IncidentID,
		opts ExportOptions,
		w io.Writer,
		actor identity.Actor,
	) (ExportResult, error)
}

// ImportMode says how an imported incident is placed on this server.
type ImportMode string

const (
	// ImportVerbatim keeps every ID. Refused when the incident already exists here.
	ImportVerbatim ImportMode = "VERBATIM"
	// ImportCopy gives the incident and everything in it new IDs.
	ImportCopy ImportMode = "COPY"
)

// ImportShiftKind selects how the times of an imported incident move.
type ImportShiftKind string

const (
	ShiftNone  ImportShiftKind = "NONE"
	ShiftToNow ImportShiftKind = "TO_NOW"
	// ShiftToTime moves the newest entry to a given time.
	ShiftToTime ImportShiftKind = "TO_TIME"
)

// ImportOptions are chosen when an import is confirmed.
type ImportOptions struct {
	Mode ImportMode
	// Shift moves all times; it needs ImportCopy.
	Shift ImportShiftKind
	// ShiftTo is the time the newest entry moves to for ShiftToTime.
	ShiftTo *time.Time
	// WholeDays keeps the clock time across daylight saving: the shift is a whole number of days.
	WholeDays bool
	// ParentID links the imported incident under an existing one.
	ParentID *shared.IncidentID
}

// ImportPreview is what reading an uploaded bundle found out.
type ImportPreview struct {
	SourceInstance      string
	SitrepVersion       string
	SourceIncidentID    uuid.UUID
	IncidentName        string
	ExportedAt          time.Time
	FirstEventAt        time.Time
	LastEventAt         time.Time
	Events              int64
	Messages            int
	Layers              int
	Features            int
	Resources           int
	Schadenplaetze      int
	Attachments         int
	AttachmentBytes     int64
	IncludesAttachments bool
	Unsupported         []string
	Exists              bool
	Signed              bool
	// Signature is NONE, VERIFIED, UNVERIFIABLE or INVALID; see the import service.
	Signature       string
	Signer          string
	SignerKeyID     string
	SignatureReason string
}

// ImportStatus is what a client sees of an import.
type ImportStatus struct {
	ID            uuid.UUID
	State         string
	UploadedBytes int64
	Preview       *ImportPreview
	// ProcessedEvents and TotalEvents show the progress of a running import.
	ProcessedEvents int64
	TotalEvents     int64
	IncidentID      *shared.IncidentID
	// Finalized is true when the incident is complete, even if the import then failed while waiting
	// for the read models. Only an import that is not finalized leaves a partial, invisible incident.
	Finalized    bool
	Warnings     []string
	ErrorCode    string
	ErrorMessage string
}

// ImportService is the driving port for importing incidents.
type ImportService interface {
	// BeginImport starts an upload and returns its ID.
	BeginImport(ctx context.Context, actor identity.Actor) (ImportStatus, error)
	// AppendImportChunk adds the next chunk of an upload and returns the new size. A chunk that
	// does not continue the file fails with an error whose size field says where to resume.
	AppendImportChunk(ctx context.Context, id uuid.UUID, offset int64, r io.Reader, actor identity.Actor) (int64, error)
	// PreviewImport reads the whole uploaded bundle once and reports what it holds.
	PreviewImport(ctx context.Context, id uuid.UUID, actor identity.Actor) (ImportStatus, error)
	// ConfirmImport starts the import in the background; poll ImportStatus for progress.
	ConfirmImport(ctx context.Context, id uuid.UUID, opts ImportOptions, actor identity.Actor) (ImportStatus, error)
	GetImportStatus(ctx context.Context, id uuid.UUID, actor identity.Actor) (ImportStatus, error)
	// DiscardImport removes the upload. An import that is running cannot be discarded.
	DiscardImport(ctx context.Context, id uuid.UUID, actor identity.Actor) error
}

// PublicKey is a public signing key of this server, as published for others to verify with.
type PublicKey struct {
	KeyID     string
	Algorithm string
	// X is the raw public key, unpadded URL-safe base64 (the "x" member of an OKP JWK).
	X string
	// Active is true for the key that signs now; retired keys stay listed for verification.
	Active bool
}

// InstanceKeyInfo describes the active signing key of this server.
type InstanceKeyInfo struct {
	PublicKey
	CreatedAt time.Time
	// Encrypted is false when the private key is stored in the clear because no encryption key is
	// configured.
	Encrypted bool
}

// InstanceKeyService is the driving port for the signing key of this server.
type InstanceKeyService interface {
	// PublicKeys lists the public keys, the active one first.
	PublicKeys(ctx context.Context) ([]PublicKey, error)
	// ActiveKey describes the key that signs.
	ActiveKey(ctx context.Context) (InstanceKeyInfo, error)
	// Sign signs message with the active key and returns the key's ID with the signature.
	Sign(ctx context.Context, message []byte) (keyID string, signature []byte, err error)
}
