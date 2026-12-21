#!/usr/bin/env bash
# Behavioural tests for the chart: renders scenarios and asserts on the output.
# Usage: helm/ci/test.sh   (needs only the helm binary)
set -uo pipefail

CHART="$(cd "$(dirname "$0")/.." && pwd)"
CI="$CHART/ci"
fail=0

render() { helm template t "$CHART" "$@" 2>&1; }

ok()   { echo "ok   - $1"; }
bad()  { echo "FAIL - $1"; fail=1; }

# expect_render <name> <grep -E pattern> <helm args...>
expect_render() {
  local name=$1 pat=$2; shift 2
  if render "$@" | grep -Eq -- "$pat"; then ok "$name"; else bad "$name (missing: $pat)"; fi
}
# expect_absent <name> <pattern> <helm args...>
expect_absent() {
  local name=$1 pat=$2; shift 2
  if render "$@" | grep -Eq -- "$pat"; then bad "$name (unexpected: $pat)"; else ok "$name"; fi
}
# expect_fail <name> <message fragment> <helm args...>
expect_fail() {
  local name=$1 msg=$2; shift 2
  local out; out=$(render "$@")
  if [ $? -ne 0 ] && grep -Fq -- "$msg" <<<"$out"; then ok "$name"; else bad "$name (expected failure containing: $msg)"; fi
}

PG=(-f "$CI/postgres-values.yaml")
HPA=(-f "$CI/hpa-values.yaml")
SQ=(-f "$CI/sqlite-values.yaml")

# --- autoscaling ---------------------------------------------------------
expect_absent  "hpa off by default"                    'kind: HorizontalPodAutoscaler' "${PG[@]}"
expect_render  "hpa renders when enabled"              'kind: HorizontalPodAutoscaler' "${HPA[@]}"
expect_absent  "deployment omits replicas with hpa"    '^  replicas:' "${HPA[@]}"
expect_render  "deployment sets replicas without hpa"  '^  replicas: 1' "${PG[@]}"
expect_render  "public url from an explicit value"       'SITREP_PUBLIC_URL' "${PG[@]}" --set publicUrl=https://sitrep.example.ch
expect_render  "public url from the ingress host"        'value: "https://sitrep.local"' "${PG[@]}" --set ingress.enabled=true --set 'ingress.tls[0].secretName=x'
expect_absent  "no public url without a value or ingress" 'SITREP_PUBLIC_URL' "${PG[@]}"
expect_render  "signing key encryption key reaches the pod"   'SITREP_SIGNING_KEY_ENCRYPTION_KEY' "${PG[@]}" --set secrets.signingKeyEncryptionKey=abc
expect_absent  "no encryption key env without a secret"      'SITREP_SIGNING_KEY_ENCRYPTION_KEY' "${PG[@]}"
expect_render  "pdb with hpa"                          'kind: PodDisruptionBudget' "${HPA[@]}"
expect_absent  "no pdb for a single replica"           'kind: PodDisruptionBudget' "${PG[@]}"
expect_render  "spread across nodes when scaled out"   'topologySpreadConstraints' "${HPA[@]}"
expect_fail    "hpa rejected with sqlite"              'SQLite is a single-writer' "${SQ[@]}" --set autoscaling.enabled=true --set secrets.cookieKey=x
expect_fail    "replicas>1 rejected with sqlite"       'SQLite is a single-writer' "${SQ[@]}" --set replicaCount=2
expect_fail    "hpa needs a cookie key"                'stable cookie key' "${PG[@]}" --set autoscaling.enabled=true
expect_fail    "hpa needs a cpu request"               'resources.requests.cpu' "${HPA[@]}" --set resources=null
expect_fail    "hpa rejects filesystem attachments"    'not shared between pods' "${HPA[@]}" --set attachments.backend=filesystem

# --- database / migrations ----------------------------------------------
expect_render  "postgres migrates with a hook job"     'helm.sh/hook": pre-install,pre-upgrade' "${PG[@]}"
expect_absent  "postgres does not migrate on startup"  'migrate-on-startup' "${PG[@]}"
expect_render  "sqlite migrates on startup"            'migrate-on-startup' "${SQ[@]}"
expect_render  "sqlite uses Recreate rollout"          'type: Recreate' "${SQ[@]}"
expect_render  "sqlite mounts the volume"              'kind: PersistentVolumeClaim' "${SQ[@]}"
expect_fail    "sqlite needs persistence"              'requires persistence.enabled' "${SQ[@]}" --set persistence.enabled=false
expect_fail    "postgres needs a database url"         'requires database.postgres.existingSecret' --set database.type=postgres
expect_fail    "startup migrations rejected at scale"  'races between replicas' "${HPA[@]}" --set migrations.mode=startup
expect_absent  "existingSecret creates no Secret"      'kind: Secret' "${HPA[@]}" --set secrets.existingSecret=mine --set database.postgres.url= --set secrets.oidcClientSecret= --set secrets.cookieKey=

# --- external database secret (e.g. a managed database's connection Secret) -----
EXT=(-f "$CI/hpa-values.yaml" --set database.postgres.url= --set database.postgres.existingSecret=sitrep-db --set database.postgres.urlKey=POSTGRESQL_URL)
expect_render  "pod reads the url from the external secret"  'name: sitrep-db' "${EXT[@]}"
expect_render  "pod reads the configured key"                'key: POSTGRESQL_URL' "${EXT[@]}"
expect_render  "migration job reads it too"                  'POSTGRESQL_URL' --set autoscaling.enabled=false "${EXT[@]}"
expect_absent  "default key unchanged elsewhere"             'key: database-url' "${EXT[@]}"
expect_render  "default still database-url"                  'key: database-url' "${PG[@]}"

# --- rollout / shutdown ---------------------------------------------------
expect_render  "zero-unavailable rolling update"       'maxUnavailable: 0' "${PG[@]}"
expect_render  "preStop sleep before shutdown"         'seconds: 5' "${PG[@]}"
expect_render  "readiness uses /ready"                 'path: /ready' "${PG[@]}"
expect_render  "liveness uses /health"                 'path: /health' "${PG[@]}"

# --- image ---------------------------------------------------------------
expect_render  "mutable tag is always pulled"          'imagePullPolicy: Always' "${PG[@]}" --set image.tag=develop
expect_render  "versioned tag is pulled if absent"     'imagePullPolicy: IfNotPresent' "${PG[@]}" --set image.tag=v26.11.0
expect_render  "digest wins over tag"                  'sitrep@sha256:abc' "${PG[@]}" --set image.tag=v1 --set image.digest=sha256:abc

# --- operations ----------------------------------------------------------
expect_render  "secret version rolls pods"             'sitrep.ch/secret-version: "2"' "${PG[@]}" --set secrets.version=2
expect_absent  "no secret-version annotation by default" 'secret-version' "${PG[@]}"
expect_absent  "networkpolicy is opt-in"               'kind: NetworkPolicy' "${PG[@]}"
expect_fail    "networkpolicy needs egress rules"      'networkPolicy.egress' "${PG[@]}" --set networkPolicy.enabled=true
expect_render  "networkpolicy renders"                 'kind: NetworkPolicy' "${PG[@]}" --set networkPolicy.enabled=true --set 'networkPolicy.egress[0].ports[0].port=5432'
expect_render  "memory limit raised, request kept"     'memory: 1Gi' "${PG[@]}"
expect_render  "memory request kept"                  'memory: 128Mi' "${PG[@]}"

# --- map tiles -------------------------------------------------------------
TILES=(--set mapTiles.enabled=true)
expect_absent  "tiles are off by default"              'SITREP_MAP_TILES|name: tiles|-tiles' "${PG[@]}"
expect_render  "tiles: env points at the volume"       'SITREP_MAP_TILES_DIR' "${PG[@]}" "${TILES[@]}"
expect_render  "tiles: download is on by default"      'SITREP_MAP_TILES_AUTO_DOWNLOAD' "${PG[@]}" "${TILES[@]}"
expect_render  "tiles: volume is mounted"              'mountPath: /var/lib/sitrep-tiles' "${PG[@]}" "${TILES[@]}"
expect_render  "tiles: one replica gets a PVC"         'name: t-sitrep-tiles' "${PG[@]}" "${TILES[@]}"
expect_render  "tiles: PVC survives uninstall"         'helm.sh/resource-policy: keep' "${PG[@]}" "${TILES[@]}"
expect_render  "tiles: PVC size covers two archives"   'storage: 6Gi' "${PG[@]}" "${TILES[@]}"
expect_render  "tiles: storage class is used"          'storageClassName: "fast"' "${PG[@]}" "${TILES[@]}" --set mapTiles.persistence.storageClass=fast
expect_render  "tiles: pvc rollout is Recreate"        'type: Recreate' "${PG[@]}" "${TILES[@]}"
expect_absent  "tiles: no rolling update with a pvc"   'maxUnavailable: 0' "${PG[@]}" "${TILES[@]}"
expect_render  "tiles: existing claim is mounted"      'claimName: my-tiles' "${PG[@]}" "${TILES[@]}" --set mapTiles.persistence.existingClaim=my-tiles
expect_absent  "tiles: existing claim creates no pvc"  'name: t-sitrep-tiles' "${PG[@]}" "${TILES[@]}" --set mapTiles.persistence.existingClaim=my-tiles
expect_render  "tiles: scaled out uses own volumes"    'volumeClaimTemplate' "${HPA[@]}" "${TILES[@]}"
expect_absent  "tiles: scaled out shares no pvc"       'name: t-sitrep-tiles' "${HPA[@]}" "${TILES[@]}"
expect_render  "tiles: scaled out keeps rolling update" 'maxUnavailable: 0' "${HPA[@]}" "${TILES[@]}"
expect_absent  "tiles: scaled out needs no Recreate"   'type: Recreate' "${HPA[@]}" "${TILES[@]}"
expect_render  "tiles: ephemeral on one replica"       'volumeClaimTemplate' "${PG[@]}" "${TILES[@]}" --set mapTiles.persistence.type=ephemeral
expect_render  "tiles: ephemeral keeps rolling update" 'maxUnavailable: 0' "${PG[@]}" "${TILES[@]}" --set mapTiles.persistence.type=ephemeral
expect_render  "tiles: manual fill mounts read-only"   'readOnly: true' "${PG[@]}" "${TILES[@]}" --set mapTiles.autoDownload=false
if render "${PG[@]}" "${TILES[@]}" --set mapTiles.autoDownload=false | grep -A1 "SITREP_MAP_TILES_AUTO_DOWNLOAD" | grep -q 'value: "false"'; then ok "tiles: manual fill disables download"; else bad "tiles: manual fill disables download"; fi
expect_fail    "tiles: pvc rejected when scaled out"   'cannot be used with more than one replica' "${HPA[@]}" "${TILES[@]}" --set mapTiles.persistence.type=pvc
expect_fail    "tiles: existing claim rejected when scaled out" 'existingClaim only works' "${HPA[@]}" "${TILES[@]}" --set mapTiles.persistence.existingClaim=x
expect_fail    "tiles: empty per-pod volumes need download" 'empty forever' "${HPA[@]}" "${TILES[@]}" --set mapTiles.autoDownload=false
expect_fail    "tiles: unknown volume type rejected"   'mapTiles' "${PG[@]}" "${TILES[@]}" --set mapTiles.persistence.type=nfs
expect_fail    "tiles: mount must not overlap data"    'must not be the same as, or inside' "${PG[@]}" "${TILES[@]}" --set mapTiles.mountPath=/var/lib/sitrep/tiles
expect_fail    "tiles: mount must not contain data"    'must not be the same as, or inside' "${PG[@]}" "${TILES[@]}" --set mapTiles.mountPath=/var/lib
expect_fail    "tiles: same mount as data rejected"    'must not be the same as, or inside' "${PG[@]}" "${TILES[@]}" --set mapTiles.mountPath=/var/lib/sitrep
expect_render  "tiles: coexists with sqlite data"      'name: t-sitrep-tiles' "${SQ[@]}" "${TILES[@]}"

# type=data: the tiles live in the directory "tiles" of the main volume (no volume of their own)
TILESDATA=(--set mapTiles.enabled=true --set mapTiles.persistence.type=data --set persistence.enabled=true --set persistence.existingClaim=shared)
expect_render  "tiles data: directory on the main volume"  'value: "/var/lib/sitrep/tiles"' "${PG[@]}" "${TILESDATA[@]}"
expect_absent  "tiles data: no volume of its own"          'name: tiles|-tiles|/var/lib/sitrep-tiles' "${PG[@]}" "${TILESDATA[@]}"
expect_render  "tiles data: main volume is the claim"      'claimName: shared' "${PG[@]}" "${TILESDATA[@]}"
expect_absent  "tiles data: no PVC is created"             'kind: PersistentVolumeClaim' "${PG[@]}" "${TILESDATA[@]}"
expect_render  "tiles data: import staging shares the volume" 'value: "/var/lib/sitrep/import"' "${PG[@]}" "${TILESDATA[@]}"
expect_render  "tiles data: a PVC is made without a claim" 'name: t-sitrep-data' "${PG[@]}" "${TILESDATA[@]}" --set persistence.existingClaim=
expect_fail    "tiles data: needs the main volume"         'enable persistence' "${PG[@]}" "${TILESDATA[@]}" --set persistence.enabled=false
expect_fail    "tiles data: scaled out needs ReadWriteMany"  'persistence.accessMode=ReadWriteMany' "${HPA[@]}" "${TILESDATA[@]}"
expect_render  "tiles data: scaled out, only the leader downloads" 'SITREP_MAP_TILES_LEADER_ONLY' "${HPA[@]}" "${TILESDATA[@]}" --set persistence.accessMode=ReadWriteMany
expect_absent  "tiles data: one replica on ReadWriteOnce has no election" 'SITREP_MAP_TILES_LEADER_ONLY' "${PG[@]}" "${TILESDATA[@]}"
expect_render  "tiles data: one replica on ReadWriteMany still elects (rolling update overlaps)" 'SITREP_MAP_TILES_LEADER_ONLY' "${PG[@]}" "${TILESDATA[@]}" --set persistence.accessMode=ReadWriteMany
expect_absent  "tiles data: sqlite has no election"          'SITREP_MAP_TILES_LEADER_ONLY' "${SQ[@]}" "${TILESDATA[@]}" --set persistence.accessMode=ReadWriteMany
expect_absent  "tiles ephemeral: every pod downloads"      'SITREP_MAP_TILES_LEADER_ONLY' "${HPA[@]}" "${TILES[@]}"
expect_fail    "tiles data: no own claim"                  'does not apply to type' "${PG[@]}" "${TILESDATA[@]}" --set mapTiles.persistence.existingClaim=x
expect_render  "tiles data: ReadWriteMany keeps rolling updates" 'type: RollingUpdate' "${PG[@]}" "${TILESDATA[@]}" --set persistence.accessMode=ReadWriteMany
expect_render  "tiles data: ReadWriteOnce rollout is Recreate"   'type: Recreate' "${PG[@]}" "${TILESDATA[@]}" --set persistence.accessMode=ReadWriteOnce
expect_absent  "main volume alone keeps its rollout (no tiles)"  'type: Recreate' "${PG[@]}" --set persistence.enabled=true
expect_render  "tiles data: custom data mount path"        'value: "/data/tiles"' "${PG[@]}" "${TILESDATA[@]}" --set persistence.mountPath=/data

# --- incident import staging -----------------------------------------------
IMPORT=(--set incidentImport.staging.persistence.enabled=true)
expect_absent  "import: default staging is the pod temp dir" 'SITREP_IMPORT_STAGING_DIR|-import' "${PG[@]}"
expect_render  "import: sqlite data volume holds the staging" 'value: "/var/lib/sitrep/import"' "${SQ[@]}"
expect_render  "import: unfinished imports are removed after a week" 'SITREP_IMPORT_UNFINISHED_MAX_AGE' "${PG[@]}"
expect_render  "import: the age can be changed"             'value: "72h"' "${PG[@]}" --set incidentImport.unfinishedMaxAge=72h
expect_render  "import: own volume sets the directory"       'value: "/var/lib/sitrep-import"' "${PG[@]}" "${IMPORT[@]}"
expect_render  "import: own volume is mounted"               'mountPath: /var/lib/sitrep-import' "${PG[@]}" "${IMPORT[@]}"
expect_render  "import: own volume gets a PVC"               'name: t-sitrep-import' "${PG[@]}" "${IMPORT[@]}"
expect_render  "import: the PVC is ReadWriteMany by default" '- ReadWriteMany' "${PG[@]}" "${IMPORT[@]}"
expect_render  "import: storage class is used"               'storageClassName: "nfs"' "${PG[@]}" "${IMPORT[@]}" --set incidentImport.staging.persistence.storageClass=nfs
expect_render  "import: size is set"                         'storage: 5Gi' "${PG[@]}" "${IMPORT[@]}"
expect_render  "import: an existing claim is used"           'claimName: shared-import' "${PG[@]}" "${IMPORT[@]}" --set incidentImport.staging.persistence.existingClaim=shared-import
expect_absent  "import: an existing claim creates no PVC"    'name: t-sitrep-import$' "${PG[@]}" "${IMPORT[@]}" --set incidentImport.staging.persistence.existingClaim=shared-import
expect_render  "import: ReadWriteMany keeps rolling updates" 'type: RollingUpdate' "${PG[@]}" "${IMPORT[@]}"
expect_render  "import: ReadWriteOnce rollout is Recreate"   'type: Recreate' "${PG[@]}" "${IMPORT[@]}" --set incidentImport.staging.persistence.accessMode=ReadWriteOnce
expect_render  "import: scaled out without a volume still renders" 'kind: HorizontalPodAutoscaler' "${HPA[@]}"
expect_fail    "import: several replicas need ReadWriteMany" 'must be ReadWriteMany' "${HPA[@]}" "${IMPORT[@]}" --set incidentImport.staging.persistence.accessMode=ReadWriteOnce
expect_render  "import: several replicas run with a shared volume" 'claimName: t-sitrep-import' "${HPA[@]}" "${IMPORT[@]}"
expect_render  "import: main volume holds the staging"       'value: "/var/lib/sitrep/import"' "${PG[@]}" --set persistence.enabled=true
expect_absent  "import: several replicas on a ReadWriteOnce main volume do not stage there" 'SITREP_IMPORT_STAGING_DIR' "${HPA[@]}" --set persistence.enabled=true
expect_render  "import: several replicas on a ReadWriteMany main volume stage there" 'value: "/var/lib/sitrep/import"' "${HPA[@]}" --set persistence.enabled=true --set persistence.accessMode=ReadWriteMany
expect_render  "import: an own volume wins over the main volume" 'value: "/var/lib/sitrep-import"' "${HPA[@]}" "${IMPORT[@]}" --set persistence.enabled=true --set persistence.accessMode=ReadWriteMany
expect_fail    "import: unknown access mode rejected"       'accessMode must be' "${PG[@]}" "${IMPORT[@]}" --set incidentImport.staging.persistence.accessMode=Foo
expect_fail    "import: mount must not overlap data"         'must not be the same as, or inside' "${SQ[@]}" "${IMPORT[@]}" --set incidentImport.staging.mountPath=/var/lib/sitrep/import

# --- OIDC scopes ---------------------------------------------------------
OIDC=(--set oidc.clientId=sitrep --set oidc.issuer=https://sso.example.org/realms/r --set oidc.redirectUrl=https://sitrep.example.org/oauth2/callback)
expect_absent  "oidc: scopes unset keeps the app default"     'SITREP_OIDC_SCOPES' "${PG[@]}" "${OIDC[@]}"
expect_render  "oidc: scopes are passed to the app"           'SITREP_OIDC_SCOPES' "${PG[@]}" "${OIDC[@]}" --set 'oidc.scopes=openid profile email'
expect_render  "oidc: scopes carry the configured value"      'value: "openid profile email"' "${PG[@]}" "${OIDC[@]}" --set 'oidc.scopes=openid profile email'
expect_absent  "oidc: scopes are ignored without oidc.clientId" 'SITREP_OIDC_SCOPES' "${PG[@]}" --set oidc.clientId= --set 'oidc.scopes=openid profile email'

exit $fail
