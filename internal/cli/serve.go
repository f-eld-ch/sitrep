package cli

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/f-eld-ch/sitrep/internal/adapter/inbound/tilesync"
	"github.com/f-eld-ch/sitrep/internal/adapter/outbound/tilestore/mbtiles"
	"github.com/f-eld-ch/sitrep/internal/core/service"
	"github.com/f-eld-ch/sitrep/server"
	"github.com/f-eld-ch/sitrep/server/auth"
)

// Version and Sha are set by main.go via SetBuildInfo before Execute() is called.
var (
	Version         = "dev"
	Sha             = "dev"
	OtelEndpoint    = ""
	OtelEnvironment = "self-hosted"
)

// SetBuildInfo injects the link-time build identity before Execute() is called.
func SetBuildInfo(version, sha, otelEndpoint, otelEnvironment string) {
	Version = version
	Sha = sha
	OtelEndpoint = otelEndpoint
	OtelEnvironment = otelEnvironment
}

var serveConfigOptions = []configOption{
	uintOption("port", 4180, "Server port", "SITREP_SERVER_PORT", "SERVER_PORT"),
	uintOption("auto-close-incidents", 0, "Automatically close incidents after this many days (0 disables)"),
	uintOption("auto-archive-incidents", 0, "Archive closed incidents after this many days (0 disables)"),
	stringOption("oidc-client-id", "", "OIDC client ID", "OIDC_CLIENT_ID", "OAUTH2_PROXY_CLIENT_ID"),
	stringOption("oidc-issuer", "", "OIDC issuer URL", "OIDC_ISSUER", "OAUTH2_PROXY_OIDC_ISSUER_URL"),
	stringOption("oidc-client-secret", "", "OIDC client secret", "OIDC_CLIENT_SECRET", "OAUTH2_PROXY_CLIENT_SECRET"),
	stringOption(
		"signing-key-encryption-key",
		"",
		"Key (32 bytes, base64) that encrypts the private signing key of this server in the database. Without it the key is stored in the clear. Generate with: openssl rand -base64 32",
	),
	boolOption(
		"key-discovery-allow-private",
		false,
		"Look up the signing keys of other servers on private addresses and over http, to verify the incident files they signed. Off: only public https servers",
	),
	stringOption(
		"public-url",
		"",
		"Public address of this server, e.g. https://sitrep.example.ch. Names the server in exported incident files",
		"SITREP_PUBLIC_URL",
	),
	stringOption(
		"oidc-scopes",
		auth.DefaultOIDCScopes,
		"OIDC scopes requested at login, separated by spaces. offline_access asks for a refresh token that outlives the "+
			"SSO session; leave it out if the provider refuses it, the session then ends with the ID token or the SSO session",
		"OIDC_SCOPES",
	),
	stringOption(
		"oidc-user-id-claim",
		auth.DefaultUserIDClaim,
		"ID token claim that identifies a user, sub by default. Changing it later makes existing users unknown, because "+
			"their roles and authorship are stored under the old identifier",
		"OIDC_USER_ID_CLAIM",
	),
	stringOption("oidc-redirect-url", "", "OIDC redirect URL", "OIDC_REDIRECT_URL", "OAUTH2_PROXY_REDIRECT_URL"),
	stringOption(
		"cookie-key",
		"",
		"Cookie signing key. Empty: a random key is generated at every start, so sessions end on restart and do not "+
			"work across replicas. Set it in production",
		"COOKIE_KEY", "OAUTH2_PROXY_COOKIE_SECRET", "OIDC_COOKIE_KEY",
	),
	boolOption(
		"graphql-introspection",
		false,
		"Enable GraphQL introspection and playground (dev only)",
		"GRAPHQL_INTROSPECTION",
	),
	boolOption("migrate-on-startup", false, "Run database migrations before starting the server", "MIGRATE_ON_STARTUP"),
	boolOption(
		"insecure-local-auth",
		false,
		"Allow unauthenticated access using a hardcoded local identity (development only)",
		"INSECURE_LOCAL_AUTH",
	),
	stringSliceOption(
		"allowed-origins",
		nil,
		"Allowed CORS origins (e.g. https://sitrep.example.com). Empty = same-origin only.",
		"ALLOWED_ORIGINS",
	),
	boolOption(
		"hsts",
		false,
		"Send Strict-Transport-Security (one year, this host only) so browsers use https only. Takes effect when "+
			"TLS is enabled or public-url is an https address, and is ignored otherwise",
		"SITREP_HSTS",
	),
	stringOption("tls-cert", "", "Path to a PEM certificate; enables HTTPS together with --tls-key", "TLS_CERT"),
	stringOption("tls-key", "", "Path to the PEM private key matching --tls-cert", "TLS_KEY"),
	stringSliceOption(
		"acme-domains",
		nil,
		"Hostnames to obtain a Let's Encrypt certificate for; enables ACME and requires --port 443",
	),
	stringOption("acme-email", "", "Contact address registered with the ACME CA for expiry notices"),
	stringOption("acme-cache-dir", "/var/lib/sitrep/acme", "Directory persisting ACME account keys and certificates"),
	stringOption("acme-directory-url", "", "ACME directory URL; empty uses Let's Encrypt production"),
	boolOption("telemetry-disabled", false, "Disable OpenTelemetry telemetry export", "OTEL_SDK_DISABLED"),

	// Attachment storage
	boolOptionF(
		"storage.attachments.enabled",
		"attachments-enabled",
		true,
		"Enable file attachments on messages",
	),
	stringOptionF(
		"storage.attachments.backend",
		"attachments-backend",
		"",
		"Blob backend: filesystem | ephemeral | database (default: database when database-url is set, ephemeral otherwise)",
	),
	stringOptionF(
		"storage.attachments.max-size",
		"attachments-max-size",
		"25mb",
		"Maximum attachment size (e.g. 25mb, 10kb, 1gb)",
	),
	stringOptionF(
		"storage.attachments.filesystem.dir",
		"attachments-dir",
		"/var/lib/sitrep/attachments",
		"Root directory for attachment blobs (backend=filesystem only)",
	),

	// Incident import
	stringOptionF(
		"import.staging-dir",
		"import-staging-dir",
		"",
		"Directory for uploaded incident bundles until they are imported (default: a directory in the system temp dir)",
	),
	stringOptionF(
		"import.max-size",
		"import-max-size",
		"1gb",
		"Maximum size of an incident bundle that can be uploaded (e.g. 500mb, 1gb)",
	),
	stringOptionF(
		"import.unfinished-max-age",
		"import-unfinished-max-age",
		"168h",
		"How long an incident import that failed or was interrupted may wait to be continued before the partly imported incident is removed (e.g. 72h, 168h; 0 removes only discarded imports)",
	),

	// Map tiles
	stringOptionF(
		"map.tiles.dir",
		"tiles-dir",
		"/var/lib/sitrep/tiles",
		"Directory with the swisstopo MBTiles archives (<dir>/<tileset>/<version>/<tileset>.mbtiles); tiles are served from it when present, from swisstopo otherwise",
	),
	boolOptionF(
		"map.tiles.auto-download",
		"tiles-auto-download",
		false,
		"Download the swisstopo tile archives (about 2.5 GB) into map.tiles.dir and keep them up to date",
	),
	boolOptionF(
		"map.tiles.leader-only",
		"tiles-leader-only",
		false,
		"Several instances share map.tiles.dir (a shared volume): only the one that holds the leader lock downloads and prunes, the others pick up what it installs. Leave off when every instance has a directory of its own",
	),
	stringOptionF(
		"map.tiles.update-interval",
		"tiles-update-interval",
		"24h",
		"How often to check swisstopo for a newer tile archive (e.g. 24h); at least 1m",
	),
	stringOptionF(
		"map.tiles.part-max-age",
		"tiles-part-max-age",
		"168h",
		"Remove interrupted tile downloads that have not progressed for this long (e.g. 168h)",
	),
}

// splitList accepts a repeated flag, a comma-separated string, or a YAML list,
// so the same value works from the command line, the environment and the file.
func splitList(values []string) []string {
	out := make([]string, 0, len(values))

	for _, value := range values {
		for part := range strings.SplitSeq(value, ",") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	}

	return out
}

// tlsOptions returns the TLS server option, or nothing when the server should
// serve plain HTTP behind a terminating proxy.
func tlsOptions(v *viper.Viper) []server.Option {
	cfg := server.TLSConfig{
		CertFile:         v.GetString("tls-cert"),
		KeyFile:          v.GetString("tls-key"),
		ACMEDomains:      splitList(v.GetStringSlice("acme-domains")),
		ACMEEmail:        v.GetString("acme-email"),
		ACMECacheDir:     v.GetString("acme-cache-dir"),
		ACMEDirectoryURL: v.GetString("acme-directory-url"),
	}

	if cfg.CertFile == "" && cfg.KeyFile == "" && len(cfg.ACMEDomains) == 0 {
		return nil
	}

	return []server.Option{server.WithTLS(cfg)}
}

// hstsOptions returns the HSTS server option when --hsts is set and the deployment is served over
// https: this server terminates TLS (tlsOn), or the public address is an https one, which is how
// a deployment behind a terminating proxy says so. Without either, the flag is ignored with a
// warning, because a browser that saw the header over a deployment that later falls back to plain
// http would refuse to reach it.
func hstsOptions(ctx context.Context, v *viper.Viper, tlsOn bool) []server.Option {
	if !v.GetBool("hsts") {
		return nil
	}

	if !tlsOn && !isHTTPSURL(v.GetString("public-url")) {
		slog.WarnContext(ctx, "hsts ignored: neither TLS is enabled nor is public-url an https address",
			slog.String("public_url", v.GetString("public-url")))

		return nil
	}

	return []server.Option{server.WithHSTS()}
}

// plainHTTPOptions returns the option that lets the page policy allow http map servers. It does so
// only where the deployment says it is served over http: public-url is an http address, or
// --insecure-local-auth is set (local development). Without either, the policy stays https-only,
// which is also right behind a proxy that terminates TLS without public-url being set.
func plainHTTPOptions(v *viper.Viper) []server.Option {
	if v.GetBool("insecure-local-auth") || isURLWithScheme(v.GetString("public-url"), "http") {
		return []server.Option{server.WithPlainHTTPSources()}
	}

	return nil
}

// isHTTPSURL reports whether raw is an https URL with a host.
func isHTTPSURL(raw string) bool { return isURLWithScheme(raw, "https") }

// isURLWithScheme reports whether raw is a URL with the given scheme and a host.
func isURLWithScheme(raw, scheme string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))

	return err == nil && u.Scheme == scheme && u.Host != ""
}

func newServeCmd(v *viper.Viper) (*cobra.Command, error) {
	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the SitRep API server",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runServe(cmd, args, v)
		},
	}

	if err := configureOptions(v, serveConfigOptions); err != nil {
		return nil, err
	}

	if err := bindFlags(v, serveCmd.Flags(), serveConfigOptions); err != nil {
		return nil, err
	}

	return serveCmd, nil
}

func runServe(cmd *cobra.Command, _ []string, v *viper.Viper) error {
	ctx := cmd.Context()
	slog.InfoContext(ctx, "starting sitrep", slog.String("version", Version), slog.String("sha", Sha))

	shutdown, err := setupOpenTelemetry(ctx, v.GetBool("telemetry-disabled"))
	if err != nil {
		slog.ErrorContext(ctx, "failed to configure OpenTelemetry", slog.String("error", err.Error()))
		return err
	}
	defer func() {
		if err := shutdown(ctx); err != nil {
			slog.ErrorContext(ctx, "failed to shutdown OpenTelemetry", slog.String("error", err.Error()))
		}
	}()

	if v.GetBool("migrate-on-startup") {
		slog.InfoContext(ctx, "running startup migrations")

		if err := runMigrateUp(cmd, v.GetString("database-url")); err != nil {
			slog.ErrorContext(ctx, "failed to run startup migrations", slog.String("error", err.Error()))
			return err
		}
	}

	s, err := buildStack(
		ctx,
		withDSN(v.GetString("database-url")),
		withAutoClose(v.GetUint("auto-close-incidents")),
		withAutoArchive(v.GetUint("auto-archive-incidents")),
		withKeyEncryption(v.GetString("signing-key-encryption-key")),
		withKeyDiscoveryAllowPrivate(v.GetBool("key-discovery-allow-private")),
		withImportConfig(importConfig{
			dir:      v.GetString("import.staging-dir"),
			instance: instanceName(v.GetString("public-url")),
			//nolint:gosec // viper returns uint64 safely bounded by config validation
			maxSize:          int64(v.GetSizeInBytes("import.max-size")),
			unfinishedMaxAge: v.GetDuration("import.unfinished-max-age"),
		}),
		withAttachmentConfig(attachmentConfig{
			enabled: v.GetBool("storage.attachments.enabled"),
			backend: v.GetString("storage.attachments.backend"),
			//nolint:gosec // viper returns uint64 safely bounded by config validation
			maxSize: int64(v.GetSizeInBytes("storage.attachments.max-size")),
			dir:     v.GetString("storage.attachments.filesystem.dir"),
		}),
	)
	if err != nil {
		slog.ErrorContext(ctx, "failed to build stack", slog.String("error", err.Error()))
		return err
	}
	defer s.Teardown()

	keyInfo, err := s.InstanceKeySvc.EnsureKey(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "failed to set up the signing key", slog.String("error", err.Error()))

		return err
	}

	slog.InfoContext(ctx, "signing key ready",
		slog.String("key_id", keyInfo.KeyID), slog.String("algorithm", keyInfo.Algorithm))

	if !keyInfo.Encrypted {
		slog.WarnContext(ctx, "the signing key is stored unencrypted; set signing-key-encryption-key to encrypt it")
	}

	go sweepImports(ctx, s.ImportSvc)

	tilesCfg, err := readTilesConfig(v)
	if err != nil {
		slog.ErrorContext(ctx, "invalid tile configuration", slog.String("error", err.Error()))

		return err
	}

	tileStore := mbtiles.New(tilesCfg.dir)
	defer func() { _ = tileStore.Close() }()

	tileSvc := service.NewTileService(tileStore)
	logTilesAtStartup(ctx, tileSvc, tilesCfg)

	if tilesCfg.autoDownload {
		runnerOpts := []tilesync.Option{
			tilesync.WithInterval(tilesCfg.interval),
			tilesync.WithJitter(updaterJitter(tileSvc.LocalStatus(ctx))),
			tilesync.WithAfterSync(tileSvc.Refresh),
		}

		if tilesCfg.leaderOnly && s.TileLock != nil {
			runnerOpts = append(runnerOpts, tilesync.WithLeader(s.TileLock, tilesync.DefaultLeaderRetry))
		}

		// The runner may hold the leader lock on a pooled connection, so it has to be stopped, and
		// waited for, before the stack is torn down: ListenAndServe handles the shutdown signal
		// with a context of its own, which does not end ctx. Deferred after Teardown, it runs first.
		runnerCtx, stopRunner := context.WithCancel(ctx)
		runnerDone := make(chan struct{})

		go func() {
			defer close(runnerDone)

			tilesync.New(newTileSyncService(tilesCfg), runnerOpts...).Run(runnerCtx)
		}()

		defer func() {
			stopRunner()
			<-runnerDone
		}()
	}

	apiOpts := []server.APIV2Option{}
	if v.GetBool("graphql-introspection") {
		apiOpts = append(apiOpts, server.WithGraphQLIntrospection())
	}

	opts := []server.Option{
		server.WithPort(v.GetUint("port")),
		server.WithVersion(Version, Sha),
		server.WithAllowedOrigins(splitList(v.GetStringSlice("allowed-origins"))),
		server.WithInstanceKeys(s.InstanceKeySvc),
		server.WithApiV2(server.Stack{
			Incidents:             s.IncidentSvc,
			Messages:              s.MessageSvc,
			Layers:                s.LayerSvc,
			Features:              s.FeatureSvc,
			Access:                s.AccessSvc,
			Schadenplaetze:        s.SchadenplatzSvc,
			Resources:             s.ResourceSvc,
			Timeline:              s.TimelineSvc,
			Transfer:              s.TransferSvc,
			Imports:               s.ImportSvc,
			Tours:                 s.TourSvc,
			Tiles:                 tileSvc,
			IncidentAccessChecker: s.IncidentAccessChecker,
			GlobalAccessChecker:   s.GlobalAccessChecker,
			AccessQueries:         s.AccessQueries,
			Queries:               s.Queries,
			//nolint:gosec // viper returns uint64 safely bounded by config validation
			MaxAttachmentSize: int64(v.GetSizeInBytes("storage.attachments.max-size")),
		}, apiOpts...),
	}
	if s.Ping != nil {
		opts = append(opts, server.WithReadinessCheck(s.Ping))
	}

	tlsOpts := tlsOptions(v)
	opts = append(opts, tlsOpts...)
	opts = append(opts, hstsOptions(cmd.Context(), v, len(tlsOpts) > 0)...)
	opts = append(opts, plainHTTPOptions(v)...)

	oidcPartial := []string{"oidc-issuer", "oidc-client-secret", "oidc-redirect-url"}
	if v.GetString("oidc-client-id") != "" {
		for _, key := range oidcPartial {
			if v.GetString(key) == "" {
				err := fmt.Errorf(
					"oidc-client-id, oidc-issuer, oidc-client-secret, and oidc-redirect-url must be configured together",
				)
				slog.ErrorContext(
					ctx,
					"incomplete OIDC configuration",
					slog.String("missing", key),
					slog.String("error", err.Error()),
				)

				return err
			}
		}
	}

	if v.GetString("oidc-client-id") != "" {
		scopes, err := auth.ParseScopes(v.GetString("oidc-scopes"))
		if err != nil {
			slog.ErrorContext(ctx, "invalid OIDC configuration", slog.String("error", err.Error()))
			return err
		}

		oidcClient, err := auth.NewOIDC(ctx,
			v.GetString("oidc-issuer"),
			v.GetString("oidc-client-id"),
			v.GetString("oidc-client-secret"),
			v.GetString("oidc-redirect-url"),
			sessionKey(ctx, v),
			auth.WithScopes(scopes),
			auth.WithUserIDClaim(v.GetString("oidc-user-id-claim")),
		)
		if err != nil {
			slog.ErrorContext(ctx, "failed to create OIDC client", slog.String("error", err.Error()))
			return err
		}

		if s.UserRepo != nil {
			oidcClient.WithUserRepository(s.UserRepo)
		}

		if s.AccessSvc != nil {
			oidcClient.WithFirstUserBootstrap(s.AccessSvc.BootstrapFirstSystemAdmin)
		}

		opts = append(opts, server.WithOidc(oidcClient))
	} else if !v.GetBool("insecure-local-auth") {
		slog.ErrorContext(
			ctx,
			"OIDC not configured: set --oidc-client-id or pass --insecure-local-auth to allow unauthenticated access",
		)

		return fmt.Errorf(
			"OIDC client ID is required; pass --insecure-local-auth to explicitly allow unauthenticated local access",
		)
	} else {
		slog.WarnContext(ctx, "INSECURE: running without authentication, all requests accepted as local-user")

		// Without a login, nothing writes the local user into users; tables that refer to users need it.
		if s.UserRepo != nil {
			local := auth.NewLocalEnforcer().UserInfo
			if err := s.UserRepo.Upsert(ctx, local.User, local.Email, local.PreferredUsername); err != nil {
				slog.ErrorContext(ctx, "failed to write the local user", slog.String("error", err.Error()))
				return err
			}
		}
	}

	srv, err := server.NewServer(opts...)
	if err != nil {
		slog.ErrorContext(ctx, "failed to configure server", slog.String("error", err.Error()))
		return err
	}

	if err := srv.ListenAndServe(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.ErrorContext(ctx, "failed to start server", slog.String("error", err.Error()))
		return err
	}

	slog.InfoContext(ctx, "server stopped")

	return nil
}

// sessionKey returns the key that signs and encrypts the session cookies, derived from cookie-key.
// Without cookie-key it is random, which is fine for a single development process but not for
// production: sessions end on every restart and are not valid on another replica. That is only
// logged, not refused, so existing single-instance setups keep starting.
func sessionKey(ctx context.Context, v *viper.Viper) string {
	key := v.GetString("cookie-key")
	if key == "" {
		slog.WarnContext(ctx, "cookie-key is not set: a random session key is generated at startup, "+
			"so sessions end on restart and do not work across replicas; set cookie-key in production")
	}

	return deriveCookieKey(key)
}

func deriveCookieKey(input string) string {
	if input == "" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			panic(fmt.Sprintf("crypto/rand unavailable, cannot generate cookie signing key: %v", err))
		}

		return string(b)
	}

	sum := sha256.Sum256([]byte(input))

	return string(sum[:])
}

// importStagingMaxAge is how long an upload that was never imported is kept.
const importStagingMaxAge = 24 * time.Hour

// sweepImports marks imports that a stopped server left running as interrupted and removes old
// uploads, once at startup and then every minute.
func sweepImports(ctx context.Context, svc *service.ImportService) {
	if svc == nil {
		return
	}

	run := func() {
		if err := svc.Recover(ctx, importStagingMaxAge); err != nil && !errors.Is(err, context.Canceled) {
			slog.WarnContext(ctx, "import sweep failed", slog.String("error", err.Error()))
		}
	}

	run()

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			run()
		}
	}
}
