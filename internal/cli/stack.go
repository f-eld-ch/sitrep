package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/blobs/filesystem"
	pgblobs "github.com/f-eld-ch/sitrep/internal/adapter/outbound/blobs/postgres"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/inmem"
	inprojection "github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/inmem/projection"
	pgstore "github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/postgres"
	pgprojection "github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/postgres/projection"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/projection"
	sqstore "github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/sqlite"
	sqprojection "github.com/f-eld-ch/sitrep/internal/adapter/outbound/eventstore/sqlite/projection"
	sqlitex "github.com/f-eld-ch/sitrep/internal/adapter/outbound/helpers/sqlite"
	inmemkeys "github.com/f-eld-ch/sitrep/internal/adapter/outbound/instancekey/inmem"
	pgkeys "github.com/f-eld-ch/sitrep/internal/adapter/outbound/instancekey/postgres"
	sqkeys "github.com/f-eld-ch/sitrep/internal/adapter/outbound/instancekey/sqlite"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/keydirectory"
	inmemqueries "github.com/f-eld-ch/sitrep/internal/adapter/outbound/queries/inmem"
	pgqueries "github.com/f-eld-ch/sitrep/internal/adapter/outbound/queries/postgres"
	sqqueries "github.com/f-eld-ch/sitrep/internal/adapter/outbound/queries/sqlite"
	inmemtour "github.com/f-eld-ch/sitrep/internal/adapter/outbound/tour/inmem"
	pgtour "github.com/f-eld-ch/sitrep/internal/adapter/outbound/tour/postgres"
	sqtour "github.com/f-eld-ch/sitrep/internal/adapter/outbound/tour/sqlite"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/transfer/bundle"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/transfer/staging"
	pguser "github.com/f-eld-ch/sitrep/internal/adapter/outbound/user/postgres"
	squser "github.com/f-eld-ch/sitrep/internal/adapter/outbound/user/sqlite"
	"github.com/f-eld-ch/sitrep/internal/core/domain/message"
	"github.com/f-eld-ch/sitrep/internal/core/port/inbound"
	"github.com/f-eld-ch/sitrep/internal/core/port/outbound"
	"github.com/f-eld-ch/sitrep/internal/core/service"
	"github.com/f-eld-ch/sitrep/internal/platform/keys"
	"github.com/f-eld-ch/sitrep/migrations"
)

// attachmentConfig carries blob-storage configuration derived from viper flags.
type attachmentConfig struct {
	enabled bool
	backend string
	maxSize int64
	dir     string
}

// stack holds all wired-up application services and the infrastructure teardown.
type stack struct {
	IncidentSvc           inbound.IncidentService
	MessageSvc            inbound.MessageService
	LayerSvc              inbound.LayerService
	FeatureSvc            inbound.FeatureService
	AccessSvc             inbound.AccessService
	SchadenplatzSvc       inbound.SchadenplatzService
	ResourceSvc           inbound.ResourceService
	TimelineSvc           inbound.TimelineService
	TransferSvc           inbound.TransferService
	ImportSvc             *service.ImportService
	InstanceKeySvc        *service.InstanceKeyService
	TourSvc               inbound.TourService
	Queries               outbound.Queries
	AccessQueries         outbound.AccessQueries
	IncidentAccessChecker outbound.IncidentAccessChecker
	GlobalAccessChecker   outbound.GlobalAccessChecker
	// UserRepo is nil when running with the in-memory backend.
	UserRepo outbound.UserRepository
	// Ping reports whether the backing database is reachable; nil when there is nothing to probe
	// (in-memory and SQLite, which live inside the process).
	Ping func(ctx context.Context) error
	// Teardown stops the projector and releases infrastructure resources.
	Teardown func()
}

// stackOption is a functional option for buildStack.
type stackOption func(*stackConfig)

// stackConfig holds all configuration for buildStack.
type stackConfig struct {
	dsn             string
	autoCloseDays   uint
	autoArchiveDays uint
	attCfg          attachmentConfig
	impCfg          importConfig
	// keyEncryption is the key that encrypts the private signing key at rest; empty stores it in the clear.
	keyEncryption string
	// keyDiscoveryAllowPrivate lets the server ask servers on private addresses, and over http, for their keys.
	keyDiscoveryAllowPrivate bool
	// xidCheck is what to do at startup when the event store holds events the projector cannot read.
	xidCheck xidCheckMode
}

func withDSN(dsn string) stackOption { return func(c *stackConfig) { c.dsn = dsn } }
func withAutoClose(days uint) stackOption {
	return func(c *stackConfig) { c.autoCloseDays = days }
}

func withAutoArchive(days uint) stackOption {
	return func(c *stackConfig) { c.autoArchiveDays = days }
}

func withImportConfig(cfg importConfig) stackOption {
	return func(c *stackConfig) { c.impCfg = cfg }
}

func withKeyDiscoveryAllowPrivate(allow bool) stackOption {
	return func(c *stackConfig) { c.keyDiscoveryAllowPrivate = allow }
}

func withXIDCheck(mode xidCheckMode) stackOption {
	return func(c *stackConfig) { c.xidCheck = mode }
}

func withKeyEncryption(key string) stackOption {
	return func(c *stackConfig) { c.keyEncryption = key }
}

func withAttachmentConfig(cfg attachmentConfig) stackOption {
	return func(c *stackConfig) { c.attCfg = cfg }
}

// buildStack wires the full application stack. When DATABASE_URL is set it uses
// PostgreSQL; otherwise it falls back to in-memory stores (useful for local dev
// without a running database).
func buildStack(ctx context.Context, opts ...stackOption) (*stack, error) {
	cfg := &stackConfig{}
	for _, o := range opts {
		o(cfg)
	}

	dir := cfg.impCfg.dir
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "sitrep-import")
	}

	staged, err := staging.New(dir)
	if err != nil {
		return nil, fmt.Errorf("import staging directory: %w", err)
	}

	cfg.impCfg.staging = staged
	cfg.impCfg.directory = keydirectory.New(cfg.keyDiscoveryAllowPrivate)

	sealer, err := keys.NewSealer(cfg.keyEncryption)
	if err != nil {
		return nil, fmt.Errorf("signing key encryption: %w", err)
	}

	if cfg.impCfg.instance == "" {
		cfg.impCfg.instance = instanceName("")
	}

	if cfg.dsn == "" {
		slog.WarnContext(ctx, "no database_url set, using in-memory stores (data will not persist)")
		return buildInmemStack(ctx, cfg.attCfg, cfg.impCfg, sealer)
	}

	if migrations.IsSQLiteDSN(cfg.dsn) {
		return buildSQLiteStack(ctx, cfg.dsn, cfg.autoCloseDays, cfg.autoArchiveDays, cfg.attCfg, cfg.impCfg, sealer)
	}

	return buildPostgresStack(
		ctx, cfg.dsn, cfg.autoCloseDays, cfg.autoArchiveDays, cfg.attCfg, cfg.impCfg, sealer, cfg.xidCheck,
	)
}

// buildBlobStore constructs the BlobStore for the given config and returns a teardown function.
// The teardown must be called even when an error is returned (it is a no-op in that case).
func buildBlobStore(ctx context.Context, pool *pgxpool.Pool, cfg attachmentConfig) (outbound.BlobStore, func(), error) {
	if !cfg.enabled {
		return nil, func() {}, nil
	}

	backend := cfg.backend
	if backend == "" {
		if pool != nil {
			backend = "database"
		} else {
			backend = "ephemeral"
		}

		slog.InfoContext(ctx, "attachment backend not configured; using default",
			slog.String("backend", backend))
	}

	switch backend {
	case "ephemeral":
		dir, err := os.MkdirTemp("", "sitrep-attachments-*")
		if err != nil {
			return nil, func() {}, fmt.Errorf("create ephemeral attachment dir: %w", err)
		}

		slog.WarnContext(ctx, "attachment backend is ephemeral; files will be lost on restart",
			slog.String("dir", dir))

		store, err := filesystem.New(dir)
		if err != nil {
			_ = os.RemoveAll(dir)

			return nil, func() {}, fmt.Errorf("open ephemeral attachment store: %w", err)
		}

		return store, func() {
			_ = store.Close()
			_ = os.RemoveAll(dir)
		}, nil

	case "database":
		if pool == nil {
			return nil, func() {}, fmt.Errorf("attachment backend=database requires database-url to be configured")
		}

		return pgblobs.New(pool), func() {}, nil

	default: // "filesystem"
		store, err := filesystem.New(cfg.dir)
		if err != nil {
			return nil, func() {}, fmt.Errorf("open attachment store at %q: %w", cfg.dir, err)
		}

		return store, func() { _ = store.Close() }, nil
	}
}

// ── Postgres ──────────────────────────────────────────────────────────────────

func buildPostgresStack(
	ctx context.Context,
	dsn string,
	autoCloseDays, autoArchiveDays uint,
	attCfg attachmentConfig,
	impCfg importConfig,
	sealer outbound.KeySealer,
	xidCheck xidCheckMode,
) (*stack, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	cfg.ConnConfig.Tracer = otelpgx.NewTracer()
	// The projector leader holds one connection for the advisory lock for its
	// entire lifetime; Notifier.Wait keeps one persistent LISTEN connection. The pgx default of
	// max(4, NumCPU) is too small under concurrent load, so we enforce a floor.
	if cfg.MaxConns < 8 {
		cfg.MaxConns = 8
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	// Before anything that reads or writes events, and before the projector can rebuild a read model.
	if xidCheck == "" {
		xidCheck = xidCheckWarn
	}

	if err := checkEventOrder(ctx, pool, xidCheck); err != nil {
		pool.Close()

		return nil, err
	}

	store := pgstore.NewEventStore(pool)
	tx := pgstore.NewTransactor(pool)
	notifier := pgstore.NewNotifier(pool, "events")

	repos := eventstore.NewIncidentRepository(store)
	accessRepo := eventstore.NewIncidentAccessRepository(store)
	groupRepo := eventstore.NewAccessGroupRepository(store)
	globalRepo := eventstore.NewGlobalAccessRepository(store)
	messages := eventstore.NewMessageRepository(store)
	layers := eventstore.NewLayerRepository(store)
	features := eventstore.NewFeatureRepository(store)
	schadenplaetze := eventstore.NewSchadenplatzRepository(store)
	resources := eventstore.NewResourceRepository(store)
	accessChecker := pgstore.NewIncidentAccessChecker(pool)
	globalChecker := pgstore.NewGlobalAccessChecker(pool)
	retention := pgstore.NewIncidentRetention(pool)

	queries := pgqueries.NewQueries(pool, accessChecker)

	blobs, blobsTeardown, err := buildBlobStore(ctx, pool, attCfg)
	if err != nil {
		pool.Close()
		notifier.Close()

		return nil, err
	}

	pgAccessQueries := pgqueries.NewAccessQueries(pool)

	factoryOpts := []service.FactoryOption{
		service.WithTransactor(tx),
		service.WithClock(pgstore.WallClock{}),
		service.WithIDs(pgstore.UUIDGen{}),
		service.WithNotifier(notifier),
		service.WithMessageCounter(pgstore.NewMessageCounter()),
		service.WithIncidentHierarchyGuard(pgstore.NewIncidentHierarchyGuard()),
		service.WithIncidentAccessRepository(accessRepo),
		service.WithIncidentAccessChecker(accessChecker),
		service.WithAccessGuard(pgstore.NewAccessGuard()),
		service.WithAccessGroupRepository(groupRepo),
		service.WithGlobalAccessRepository(globalRepo),
		service.WithGlobalAccessChecker(globalChecker),
		service.WithAccessQueries(pgAccessQueries),
	}

	if blobs != nil {
		factoryOpts = append(factoryOpts,
			service.WithBlobStore(blobs),
			service.WithQueries(queries),
		)
	}

	factory := service.NewFactory(factoryOpts...)

	handlers := []pgprojection.Handler{
		pgprojection.NewIncidentHandler(pool),
		pgprojection.NewIncidentDivisionHandler(pool),
		pgprojection.NewMessageHandler(pool),
		pgprojection.NewLayerFeaturesHandler(pool),
		pgprojection.NewAccessHandler(pool),
		pgprojection.NewSchadenplatzHandler(pool),
		pgprojection.NewResourceHandler(pool),
	}
	projLock := pgstore.NewProjectorLock(pool)

	incidentSvcPg := factory.IncidentService(repos, layers)

	importSvc := newImportService(
		ctx, factory, store, repos, eventstore.NewIncidentTransferRepository(store), incidentSvcPg, impCfg,
	)

	incidentSvcPg.WithSchadenplatzRepository(schadenplaetze)
	incidentSvcPg.WithMessageSource(queries, messages)

	reviewBackfillPg := newReviewBackfill(incidentSvcPg)

	retentionSvc := service.NewRetentionService(tx, repos, retention, pgstore.WallClock{}, notifier)
	retentionSvc.WithUnfinishedImports(retention, impCfg.unfinishedMaxAge, importSvc)

	if blobs != nil {
		retentionSvc.WithBlobStore(blobs)
	}

	proj := projection.NewInstrumentedProjector(pgprojection.NewProjector(pool, store, notifier, handlers,
		pgprojection.WithLock(projLock),
		pgprojection.WithRetention(func(ctx context.Context) (bool, error) {
			result, err := retentionSvc.Run(ctx, autoCloseDays, autoArchiveDays)
			reviewBackfillPg.Start(ctx)

			return result.Archived > 0, err
		})), "postgres")

	importSvc.WithProjectionProgress(proj, 0, 0)

	keySvc := factory.InstanceKeyService(
		pgkeys.NewRepository(pool),
		eventstore.NewInstanceIdentityRepository(store),
		sealer,
	)

	transferSvc := factory.TransferService(
		store, bundle.Codec{}, repos, eventstore.NewIncidentTransferRepository(store), impCfg.instance, Version,
	).WithSigning(keySvc)
	importSvc.WithSignatureCheck(keySvc, impCfg.directory)

	projCtx, cancelProj := context.WithCancel(ctx)

	projDone := make(chan struct{})
	go func() {
		defer close(projDone)

		if err := proj.Run(projCtx); err != nil && !errors.Is(err, context.Canceled) {
			slog.ErrorContext(projCtx, "projector stopped unexpectedly", slog.String("error", err.Error()))
		}
	}()

	return &stack{
		Ping:                  pool.Ping,
		IncidentSvc:           incidentSvcPg,
		MessageSvc:            factory.MessageService(messages, repos),
		LayerSvc:              factory.LayerService(layers, repos),
		FeatureSvc:            factory.FeatureService(features, repos, layers, messages),
		AccessSvc:             factory.AccessService(),
		SchadenplatzSvc:       factory.SchadenplatzService(schadenplaetze, repos),
		ResourceSvc:           factory.ResourceService(resources, repos, schadenplaetze),
		TimelineSvc:           factory.TimelineService(store, queries),
		TransferSvc:           transferSvc,
		ImportSvc:             importSvc,
		InstanceKeySvc:        keySvc,
		TourSvc:               factory.TourService(pgtour.NewRepository(pool)),
		Queries:               queries,
		AccessQueries:         pgAccessQueries,
		IncidentAccessChecker: accessChecker,
		GlobalAccessChecker:   globalChecker,
		UserRepo:              pguser.NewRepository(pool),
		Teardown: func() {
			cancelProj()
			<-projDone
			proj.Unregister()
			blobsTeardown()
			notifier.Close()
			pool.Close()
		},
	}, nil
}

// ── In-memory ─────────────────────────────────────────────────────────────────

func buildInmemStack(
	ctx context.Context, attCfg attachmentConfig, impCfg importConfig, sealer outbound.KeySealer,
) (*stack, error) {
	store := inmem.NewEventStore()
	tx := inmem.NewTransactor()
	notifier := inmem.NewNotifier()

	repos := eventstore.NewIncidentRepository(store)
	accessRepo := eventstore.NewIncidentAccessRepository(store)
	groupRepo := eventstore.NewAccessGroupRepository(store)
	globalRepo := eventstore.NewGlobalAccessRepository(store)
	messages := eventstore.NewMessageRepository(store)
	layers := eventstore.NewLayerRepository(store)
	features := eventstore.NewFeatureRepository(store)
	schadenplaetzeInmem := eventstore.NewSchadenplatzRepository(store)
	resourcesInmem := eventstore.NewResourceRepository(store)
	accessHandler := inprojection.NewAccessHandler()
	accessChecker := inmem.NewIncidentAccessChecker(accessHandler)
	globalChecker := inmem.NewGlobalAccessChecker(accessHandler)

	incHandler := inprojection.NewIncidentHandler()
	divHandler := inprojection.NewIncidentDivisionHandler()
	msgHandler := inprojection.NewMessageHandler()
	layerHandler := inprojection.NewLayerFeaturesHandler()
	spHandler := inprojection.NewSchadenplatzHandler()
	resourceHandler := inprojection.NewResourceHandler()

	// For the no-DSN dev path, default to ephemeral if no backend is configured.
	if attCfg.enabled && attCfg.backend == "" {
		attCfg.backend = "ephemeral"
	}

	queries := inmemqueries.NewQueries(
		incHandler,
		divHandler,
		msgHandler,
		layerHandler,
		spHandler,
		resourceHandler,
		accessChecker,
	)

	blobs, blobsTeardown, err := buildBlobStore(ctx, nil, attCfg)
	if err != nil {
		return nil, err
	}

	inmemAccessQueries := inmemqueries.NewAccessQueries(accessHandler)

	inmemFactoryOpts := []service.FactoryOption{
		service.WithTransactor(tx),
		service.WithClock(pgstore.WallClock{}),
		service.WithIDs(inmem.UUIDGen{}),
		service.WithNotifier(notifier),
		service.WithMessageCounter(inmem.NewMessageCounter()),
		service.WithIncidentHierarchyGuard(inmem.NewIncidentHierarchyGuard(store)),
		service.WithIncidentAccessRepository(accessRepo),
		service.WithIncidentAccessChecker(accessChecker),
		service.WithAccessGuard(inmem.NewAccessGuard()),
		service.WithAccessGroupRepository(groupRepo),
		service.WithGlobalAccessRepository(globalRepo),
		service.WithGlobalAccessChecker(globalChecker),
		service.WithAccessQueries(inmemAccessQueries),
	}

	if blobs != nil {
		inmemFactoryOpts = append(inmemFactoryOpts,
			service.WithBlobStore(blobs),
			service.WithQueries(queries),
		)
	}

	factory := service.NewFactory(inmemFactoryOpts...)

	proj := projection.NewInstrumentedProjector(inprojection.NewProjector(store, []inprojection.Handler{
		incHandler, divHandler, msgHandler, layerHandler, accessHandler, spHandler, resourceHandler,
	}).WithNotifier(notifier), "inmem")

	projCtx, cancelProj := context.WithCancel(ctx)

	projDone := make(chan struct{})
	go func() {
		defer close(projDone)

		if err := proj.Run(projCtx); err != nil && !errors.Is(err, context.Canceled) {
			slog.ErrorContext(projCtx, "projector stopped unexpectedly", slog.String("error", err.Error()))
		}
	}()

	incidentSvcInmem := factory.IncidentService(repos, layers)

	importSvc := newImportService(
		ctx, factory, store, repos, eventstore.NewIncidentTransferRepository(store), incidentSvcInmem, impCfg,
	)
	importSvc.WithProjectionProgress(proj, 0, 0)

	keySvc := factory.InstanceKeyService(
		inmemkeys.NewRepository(),
		eventstore.NewInstanceIdentityRepository(store),
		sealer,
	)

	transferSvc := factory.TransferService(
		store, bundle.Codec{}, repos, eventstore.NewIncidentTransferRepository(store), impCfg.instance, Version,
	).WithSigning(keySvc)
	importSvc.WithSignatureCheck(keySvc, impCfg.directory)

	incidentSvcInmem.WithSchadenplatzRepository(schadenplaetzeInmem)
	incidentSvcInmem.WithMessageSource(queries, messages)

	return &stack{
		IncidentSvc:           incidentSvcInmem,
		MessageSvc:            factory.MessageService(messages, repos),
		LayerSvc:              factory.LayerService(layers, repos),
		FeatureSvc:            factory.FeatureService(features, repos, layers, messages),
		AccessSvc:             factory.AccessService(),
		SchadenplatzSvc:       factory.SchadenplatzService(schadenplaetzeInmem, repos),
		ResourceSvc:           factory.ResourceService(resourcesInmem, repos, schadenplaetzeInmem),
		TimelineSvc:           factory.TimelineService(store, queries),
		TransferSvc:           transferSvc,
		ImportSvc:             importSvc,
		InstanceKeySvc:        keySvc,
		TourSvc:               factory.TourService(inmemtour.NewRepository()),
		Queries:               queries,
		AccessQueries:         inmemAccessQueries,
		IncidentAccessChecker: accessChecker,
		GlobalAccessChecker:   globalChecker,
		UserRepo:              nil,
		Teardown: func() {
			cancelProj()
			<-projDone
			proj.Unregister()
			blobsTeardown()
		},
	}, nil
}

// ── SQLite ────────────────────────────────────────────────────────────────────

func buildSQLiteStack(
	ctx context.Context,
	dsn string,
	autoCloseDays, autoArchiveDays uint,
	attCfg attachmentConfig,
	impCfg importConfig,
	sealer outbound.KeySealer,
) (*stack, error) {
	path := sqlitePathFromDSN(dsn)

	read, write, err := sqlitex.Open(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("open SQLite database: %w", err)
	}

	clock := sqstore.WallClock{}

	store := sqstore.NewEventStore(read, write, clock)
	tx := sqstore.NewTransactor(write)
	notifier := sqstore.NewNotifier()

	repos := eventstore.NewIncidentRepository(store)
	accessRepo := eventstore.NewIncidentAccessRepository(store)
	groupRepo := eventstore.NewAccessGroupRepository(store)
	globalRepo := eventstore.NewGlobalAccessRepository(store)
	messages := eventstore.NewMessageRepository(store)
	layers := eventstore.NewLayerRepository(store)
	features := eventstore.NewFeatureRepository(store)
	schadenplaetzeSq := eventstore.NewSchadenplatzRepository(store)
	resourcesSq := eventstore.NewResourceRepository(store)

	accessChecker := sqstore.NewIncidentAccessChecker(read)
	globalChecker := sqstore.NewGlobalAccessChecker(read)
	retention := sqstore.NewIncidentRetention(read)

	queries := sqqueries.NewQueries(read, accessChecker)

	// SQLite does not support the database blob backend.
	if attCfg.backend == "database" {
		_ = read.Close()
		_ = write.Close()

		return nil, fmt.Errorf("attachment backend=database is not supported with SQLite; use filesystem or ephemeral")
	}

	if attCfg.enabled && attCfg.backend == "" {
		attCfg.backend = "filesystem"
	}

	blobs, blobsTeardown, err := buildBlobStore(ctx, nil, attCfg)
	if err != nil {
		_ = read.Close()
		_ = write.Close()

		return nil, err
	}

	sqAccessQueries := sqqueries.NewAccessQueries(read)

	factoryOpts := []service.FactoryOption{
		service.WithTransactor(tx),
		service.WithClock(clock),
		service.WithIDs(sqstore.UUIDGen{}),
		service.WithNotifier(notifier),
		service.WithMessageCounter(sqstore.NewMessageCounter()),
		service.WithIncidentHierarchyGuard(sqstore.NewIncidentHierarchyGuard()),
		service.WithIncidentAccessRepository(accessRepo),
		service.WithIncidentAccessChecker(accessChecker),
		service.WithAccessGuard(sqstore.NewAccessGuard()),
		service.WithAccessGroupRepository(groupRepo),
		service.WithGlobalAccessRepository(globalRepo),
		service.WithGlobalAccessChecker(globalChecker),
		service.WithAccessQueries(sqAccessQueries),
	}

	if blobs != nil {
		factoryOpts = append(factoryOpts,
			service.WithBlobStore(blobs),
			service.WithQueries(queries),
		)
	}

	factory := service.NewFactory(factoryOpts...)

	handlers := []sqprojection.Handler{
		sqprojection.NewIncidentHandler(write),
		sqprojection.NewIncidentDivisionHandler(write),
		sqprojection.NewMessageHandler(write),
		sqprojection.NewLayerFeaturesHandler(write),
		sqprojection.NewAccessHandler(write),
		sqprojection.NewSchadenplatzHandler(write),
		sqprojection.NewResourceHandler(write),
	}

	incidentSvcSq := factory.IncidentService(repos, layers)

	importSvc := newImportService(
		ctx, factory, store, repos, eventstore.NewIncidentTransferRepository(store), incidentSvcSq, impCfg,
	)

	incidentSvcSq.WithSchadenplatzRepository(schadenplaetzeSq)
	incidentSvcSq.WithMessageSource(queries, messages)

	reviewBackfillSq := newReviewBackfill(incidentSvcSq)

	retentionSvc := service.NewRetentionService(tx, repos, retention, clock, notifier)
	retentionSvc.WithUnfinishedImports(retention, impCfg.unfinishedMaxAge, importSvc)

	if blobs != nil {
		retentionSvc.WithBlobStore(blobs)
	}

	proj := projection.NewInstrumentedProjector(sqprojection.NewProjector(read, write, store, notifier, handlers,
		sqprojection.WithRetention(func(ctx context.Context) (bool, error) {
			result, err := retentionSvc.Run(ctx, autoCloseDays, autoArchiveDays)
			reviewBackfillSq.Start(ctx)

			return result.Archived > 0, err
		})), "sqlite")

	importSvc.WithProjectionProgress(proj, 0, 0)

	keySvc := factory.InstanceKeyService(
		sqkeys.NewRepository(write),
		eventstore.NewInstanceIdentityRepository(store),
		sealer,
	)

	transferSvc := factory.TransferService(
		store, bundle.Codec{}, repos, eventstore.NewIncidentTransferRepository(store), impCfg.instance, Version,
	).WithSigning(keySvc)
	importSvc.WithSignatureCheck(keySvc, impCfg.directory)

	projCtx, cancelProj := context.WithCancel(ctx)

	projDone := make(chan struct{})
	go func() {
		defer close(projDone)

		if err := proj.Run(projCtx); err != nil && !errors.Is(err, context.Canceled) {
			slog.ErrorContext(projCtx, "projector stopped unexpectedly", slog.String("error", err.Error()))
		}
	}()

	return &stack{
		IncidentSvc:           incidentSvcSq,
		MessageSvc:            factory.MessageService(messages, repos),
		LayerSvc:              factory.LayerService(layers, repos),
		FeatureSvc:            factory.FeatureService(features, repos, layers, messages),
		AccessSvc:             factory.AccessService(),
		SchadenplatzSvc:       factory.SchadenplatzService(schadenplaetzeSq, repos),
		ResourceSvc:           factory.ResourceService(resourcesSq, repos, schadenplaetzeSq),
		TimelineSvc:           factory.TimelineService(store, queries),
		TransferSvc:           transferSvc,
		ImportSvc:             importSvc,
		InstanceKeySvc:        keySvc,
		TourSvc:               factory.TourService(sqtour.NewRepository(read, write)),
		Queries:               queries,
		AccessQueries:         sqAccessQueries,
		IncidentAccessChecker: accessChecker,
		GlobalAccessChecker:   globalChecker,
		UserRepo:              squser.NewRepository(write, clock),
		//nolint:contextcheck // ctx is cancelled before teardown runs; checkpoint needs a fresh context.
		Teardown: func() {
			cancelProj()
			<-projDone
			proj.Unregister()
			blobsTeardown()

			checkpointCtx := context.Background()
			_ = sqlitex.CheckpointTruncate(checkpointCtx, write)
			_ = write.Close()
			_ = read.Close()
		},
	}, nil
}

// instanceName is how this server is named in the files it exports: the domain of its public
// address. Without a configured address it falls back to the host name, which is stable for a
// deployment but means little to the server that imports the file.
func instanceName(publicURL string) string {
	if host := hostOfURL(publicURL); host != "" {
		return host
	}

	if host, err := os.Hostname(); err == nil && host != "" {
		return host
	}

	return "unknown"
}

// hostOfURL returns the host (with a port, if one is given) of an http or https URL, or "".
func hostOfURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}

	return u.Host
}

// importConfig carries the import settings derived from viper flags.
type importConfig struct {
	// dir holds uploaded bundles until they are imported. Empty means a directory under the
	// operating system's temporary directory.
	dir string
	// staging is opened from dir by buildStack, before any other resource exists.
	staging outbound.ImportStaging
	// instance names this server in the files it exports.
	instance string
	// unfinishedMaxAge is how long an unfinished import may wait to be continued before what it left
	// behind is removed; zero removes only the imports that were discarded.
	unfinishedMaxAge time.Duration
	// directory finds the public keys of other servers, to verify the bundles they signed.
	directory outbound.KeyDirectory
	// maxSize is the largest bundle that is accepted.
	maxSize int64
}

// newImportService creates the import service with its staging directory.
func newImportService(
	ctx context.Context,
	factory *service.Factory,
	store outbound.EventTransferStore,
	incidents outbound.IncidentRepository,
	transfers outbound.IncidentTransferRepository,
	linker service.ParentLinker,
	cfg importConfig,
) *service.ImportService {
	return factory.ImportService(ctx, service.ImportDeps{
		Events:        store,
		Codec:         bundle.Codec{},
		Staging:       cfg.staging,
		Incidents:     incidents,
		Transfers:     transfers,
		Linker:        linker,
		MaxUploadSize: cfg.maxSize,
		MaxBlobSize:   message.MaxAttachmentSize,
		InstanceID:    cfg.instance,
		Version:       Version,
	})
}
