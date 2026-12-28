package service

import (
	"context"

	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
)

// Factory holds the cross-cutting infrastructure shared by every service and
// creates fully-wired service instances. Use functional options to inject the
// backend implementations; swap the entire set by changing a few lines at the
// composition root rather than threading every dependency through every call.
type Factory struct {
	tx            outbound.Transactor
	clock         outbound.Clock
	ids           outbound.IDs
	notifier      outbound.EventNotifier
	counter       outbound.MessageCounter
	hierarchy     outbound.IncidentHierarchyGuard
	accessGuard   outbound.AccessGuard
	accessChecker outbound.IncidentAccessChecker
	accessRepo    outbound.IncidentAccessRepository
	groupRepo     outbound.AccessGroupRepository
	globalRepo    outbound.GlobalAccessRepository
	globalChecker outbound.GlobalAccessChecker
	blobs         outbound.BlobStore
	queries       outbound.Queries
	accessQueries outbound.AccessQueries
}

// FactoryOption configures a Factory.
type FactoryOption func(*Factory)

func WithTransactor(tx outbound.Transactor) FactoryOption {
	return func(f *Factory) { f.tx = tx }
}

func WithClock(clock outbound.Clock) FactoryOption {
	return func(f *Factory) { f.clock = clock }
}

func WithIDs(ids outbound.IDs) FactoryOption {
	return func(f *Factory) { f.ids = ids }
}

func WithNotifier(notifier outbound.EventNotifier) FactoryOption {
	return func(f *Factory) { f.notifier = notifier }
}

func WithMessageCounter(counter outbound.MessageCounter) FactoryOption {
	return func(f *Factory) { f.counter = counter }
}

func WithIncidentHierarchyGuard(hierarchy outbound.IncidentHierarchyGuard) FactoryOption {
	return func(f *Factory) { f.hierarchy = hierarchy }
}

func WithAccessGuard(accessGuard outbound.AccessGuard) FactoryOption {
	return func(f *Factory) { f.accessGuard = accessGuard }
}

func WithIncidentAccessChecker(accessChecker outbound.IncidentAccessChecker) FactoryOption {
	return func(f *Factory) { f.accessChecker = accessChecker }
}

func WithIncidentAccessRepository(accessRepo outbound.IncidentAccessRepository) FactoryOption {
	return func(f *Factory) { f.accessRepo = accessRepo }
}

func WithAccessGroupRepository(groupRepo outbound.AccessGroupRepository) FactoryOption {
	return func(f *Factory) { f.groupRepo = groupRepo }
}

func WithGlobalAccessRepository(globalRepo outbound.GlobalAccessRepository) FactoryOption {
	return func(f *Factory) { f.globalRepo = globalRepo }
}

func WithGlobalAccessChecker(globalChecker outbound.GlobalAccessChecker) FactoryOption {
	return func(f *Factory) { f.globalChecker = globalChecker }
}

func WithBlobStore(blobs outbound.BlobStore) FactoryOption {
	return func(f *Factory) { f.blobs = blobs }
}

func WithQueries(queries outbound.Queries) FactoryOption {
	return func(f *Factory) { f.queries = queries }
}

func WithAccessQueries(accessQueries outbound.AccessQueries) FactoryOption {
	return func(f *Factory) { f.accessQueries = accessQueries }
}

// NewFactory builds a Factory from the supplied options.
func NewFactory(opts ...FactoryOption) *Factory {
	f := &Factory{}
	for _, o := range opts {
		o(f)
	}

	return f
}

// IncidentService creates a ready-to-use IncidentService.
func (f *Factory) IncidentService(repo outbound.IncidentRepository, layers outbound.LayerRepository) *IncidentService {
	svc := NewIncidentService(
		f.tx,
		repo,
		layers,
		f.hierarchy,
		f.accessChecker,
		f.accessRepo,
		f.clock,
		f.ids,
		f.notifier,
	)
	svc.accessQueries = f.accessQueries

	return svc
}

// ResourceService creates a ready-to-use ResourceService.
func (f *Factory) ResourceService(
	repo outbound.ResourceRepository,
	incidents outbound.IncidentRepository,
	schadenplaetze outbound.SchadenplatzRepository,
) *ResourceService {
	return NewResourceService(
		f.tx,
		repo,
		incidents,
		schadenplaetze,
		f.accessChecker,
		f.clock,
		f.ids,
		f.notifier,
	)
}

// SchadenplatzService creates a ready-to-use SchadenplatzService.
func (f *Factory) SchadenplatzService(
	repo outbound.SchadenplatzRepository,
	incidents outbound.IncidentRepository,
) *SchadenplatzService {
	return NewSchadenplatzService(
		f.tx,
		repo,
		incidents,
		f.accessChecker,
		f.clock,
		f.ids,
		f.notifier,
	)
}

func (f *Factory) AccessService() *AccessService {
	return NewAccessService(
		f.tx,
		f.accessRepo,
		f.groupRepo,
		f.globalRepo,
		f.accessChecker,
		f.globalChecker,
		f.accessGuard,
		f.clock,
		f.ids,
		f.notifier,
	)
}

// MessageService creates a ready-to-use MessageService.
func (f *Factory) MessageService(
	repo outbound.MessageRepository,
	incidents outbound.IncidentRepository,
) *MessageService {
	svc := NewMessageService(f.tx, repo, incidents, f.counter, f.accessChecker, f.clock, f.ids, f.notifier)
	if f.blobs != nil {
		svc.WithBlobStore(f.blobs)
	}

	if f.queries != nil {
		svc.WithQueries(f.queries)
	}

	return svc
}

// LayerService creates a ready-to-use LayerService.
func (f *Factory) LayerService(repo outbound.LayerRepository, incidents outbound.IncidentRepository) *LayerService {
	return NewLayerService(f.tx, repo, incidents, f.accessChecker, f.clock, f.ids, f.notifier)
}

// TourService creates a ready-to-use TourService.
func (f *Factory) TourService(repo outbound.TourCompletionRepository) *TourService {
	return NewTourService(repo, f.clock)
}

// TimelineService creates a ready-to-use TimelineService.
func (f *Factory) TimelineService(events outbound.EventStore, queries outbound.Queries) *TimelineService {
	return NewTimelineService(events, queries)
}

// FeatureService creates a ready-to-use FeatureService.
func (f *Factory) FeatureService(
	repo outbound.FeatureRepository,
	incidents outbound.IncidentRepository,
	layers outbound.LayerRepository,
	messages outbound.MessageRepository,
) *FeatureService {
	return NewFeatureService(f.tx, repo, incidents, layers, messages, f.accessChecker, f.clock, f.notifier)
}

// TransferService creates a ready-to-use TransferService. instanceID and version are written
// into the bundles it exports.
func (f *Factory) TransferService(
	events outbound.EventTransferStore,
	codec outbound.BundleCodec,
	incidents outbound.IncidentRepository,
	transfers outbound.IncidentTransferRepository,
	instanceID, version string,
) *TransferService {
	svc := NewTransferService(f.tx, events, codec, incidents, transfers, f.accessChecker, f.clock, f.notifier).
		WithInstance(instanceID, version)
	if f.blobs != nil {
		svc.WithBlobStore(f.blobs)
	}

	return svc
}

// ImportDeps are the dependencies of an ImportService that are not shared by every service.
type ImportDeps struct {
	Events    outbound.EventTransferStore
	Codec     outbound.BundleCodec
	Staging   outbound.ImportStaging
	Incidents outbound.IncidentRepository
	Transfers outbound.IncidentTransferRepository
	Linker    ParentLinker
	// MaxUploadSize caps a staged upload, MaxBlobSize one attachment (0: no cap).
	MaxUploadSize int64
	MaxBlobSize   int64
	InstanceID    string
	Version       string
}

// ImportService creates a ready-to-use ImportService whose background jobs run until ctx ends.
func (f *Factory) ImportService(ctx context.Context, d ImportDeps) *ImportService {
	svc := NewImportService(ctx, f.tx, d.Events, d.Codec, d.Staging, d.Incidents, f.accessRepo, d.Transfers,
		f.counter, f.globalChecker, f.clock, f.ids, f.notifier).
		WithLimits(d.MaxUploadSize).
		WithInstance(d.InstanceID, d.Version).
		WithParentLinker(d.Linker)

	if f.accessQueries != nil {
		svc.WithAccessQueries(f.accessQueries)
	}

	if f.blobs != nil {
		svc.WithBlobStore(f.blobs, d.MaxBlobSize)
	}

	return svc
}

// InstanceKeyService creates a ready-to-use InstanceKeyService.
func (f *Factory) InstanceKeyService(
	keyRepo outbound.InstanceKeyRepository,
	identity outbound.InstanceIdentityRepository,
	sealer outbound.KeySealer,
) *InstanceKeyService {
	return NewInstanceKeyService(f.tx, keyRepo, identity, sealer, f.clock)
}
