# Changelog

All notable changes to Vine are documented in this file.

The project follows [Semantic Versioning](https://semver.org/). The public
version history starts at `v0.9.0`; versions from the former private repository
are not part of the public compatibility commitment.

## [Unreleased]

## [0.35.2] - 2026-12-28

### Fixed

- Preserve the incoming `Host` through Portal and Link for Web requests,
  including HTTP upgrades.
- Have Portal set `X-Forwarded-Host` and `X-Forwarded-Proto` from the incoming
  host and entry scheme, overriding values supplied by the client. Web
  backends that route requests or construct URLs from these headers now see
  the origin as Portal receives it.

### Changed

- Update stable Hub, Link, and Portal Kubernetes images to v0.35.2.

## [0.35.1] - 2026-12-25

### Fixed

- Compile the Vine binary for each container image's target architecture so
  Linux AMD64 and ARM64 images run on the intended platform.

### Security

- Build release binaries and images with Go 1.27.5. Update Zstandard, Brotli,
  `golang.org/x/net`, and MIME detection dependencies to address crashes and
  excessive resource use when processing malformed input.
- Update Hub Dashboard dependencies, including Vite, shadcn, and TanStack,
  and rebuild the embedded assets.

### Changed

- Update NATS, Redis, miniredis, PostgreSQL, SQLite, and MCP SDK dependencies.
  Regenerate the built-in descriptors with Skel v0.39.0.
- Update stable Hub, Link, and Portal Kubernetes images to v0.35.1.

## [0.35.0] - 2026-11-22

### Changed

- Require a plain semantic version in Rpc client and server identity headers.
- Upgrade vRPC Go to v0.18.0 and pass application instance IDs directly to the
  identity encoder. Rpc identity headers continue to carry UUID text.
- Update stable Hub, Link, and Portal Kubernetes images to v0.35.0.

### Removed

- Remove `apiPort`, `redisPort`, `natsPort`, and `mqEndpoint` from the Hub Info
  response. Link and Portal use the current Watch, NATS, and lock fields.

### Upgrade Notes

- For deployments that still rely on legacy Hub Info fields, upgrade all
  components to v0.34.0 before rolling out v0.35.0. Consumers of Hub Info use
  `watchPort` for Watch and `mqNatsPort` or `mqNatsEndpoint` for NATS. Configure
  the control API address directly.
- If you construct Rpc identity headers, send versions such as `1.2.3`.
  The Go module form `v1.2.3` remains valid for application metadata.
- Go applications that also use `vrpc.Identity` should pass a `uuid.UUID`
  to `InstanceID`. Use `uuid.Parse` for IDs read from configuration.

## [0.34.0] - 2026-11-19

### Changed

- Use `uuid.UUID` for application instance IDs in the public `core/meta` API.
  `App.InstanceId()` and `Initiator.InstanceId()` now return a UUID, and
  `meta.NewApp`, `meta.MustNewApp`, and `meta.NewInitiator` accept a UUID.
- Reduce Hub Dashboard list queries by batching field-source and portal-rule
  reads. Index route conflict candidates and batch startup rule publication.
  Create DI execution resolvers on demand to reduce per-execution allocations.
- Update stable Hub, Link, and Portal Kubernetes images to v0.34.0.

### Fixed

- Roll back incomplete Link registrations and retry incomplete Hub lease
  cleanup. Finish Link and Portal heartbeat recovery before unregistering,
  and handle IPv6 Watch and NATS addresses correctly.
- Publish Watch updates in revision order and reconcile network subscriptions
  against consistent snapshots to recover missed updates. Temporarily isolate
  failed Portal Rpc endpoints and probe them after a cooldown. Retry failed
  Portal listener updates automatically.
- Pull Events only when a handler slot is available. Return unstarted deliveries
  to JetStream during drain, renew acknowledgements for long-running Event and
  Task handlers, and retry consumers whose streams are unavailable on reconnect.
- Deduplicate identical cron schedules across task descriptor versions during
  rolling upgrades. Skip invalid registrations so valid schedules can refresh.
  Recover missing descriptor hashes for v0.27 registrations from unambiguous
  legacy definitions supplied by the same instance.
- Keep the first successfully decoded eternal configuration per app and isolate
  instant subscriptions. Allow reuse of soft-deleted Hub configuration names.
  Order Hub config, descriptor, and route changes through Watch publication
  and coordinate Portal certificate and entry writes.
- Fix DI resolution for abstract bindings and inherited singletons, and dispose
  constructed instances when initialization fails. Accept nil arguments for
  nullable controller parameters and isolate in-process Rpc arguments before
  dispatch. Report cancellation and timeout errors during HTTP response reads.
- Skip directories during embedded Web asset lookup, ignore stale default
  responses in Dashboard Event and Task debug forms, and scan PostgreSQL text
  columns into Go UUID fields.

### Upgrade Notes

- Update Go callers and custom implementations of `meta.App` and
  `meta.Initiator` that use string instance IDs. Parse external ID strings with
  `uuid.Parse` before construction and use `.String()` when emitting text. Rpc
  application and initiator metadata continue to carry UUID text on the wire.

## [0.33.0] - 2026-11-11

### Added

- Support one direct impersonator alongside the effective actor. Expose
  `Actor.IsImpersonated()`, `Actor.Impersonator()` and
  `meta.NewImpersonatedActor`; impersonated actors remain authenticated and
  service audience and permission checks continue to use the effective identity.
- Accept Skel-generated AuthResult authentication responses at Portal while
  retaining legacy ActorInfo responses. Resolve declared impersonators from
  descriptor references and propagate complete operator metadata downstream,
  including through processes without the operator's registered Go info type.
- Expose `Actor.LogFields()` and include actor type, realm and identifier plus
  impersonator realm and identifier in business context and Rpc lifecycle logs.
  Empty identity fields are omitted and actor info payloads are not logged.

### Changed

- Use native `uuid.UUID` in generated contracts, with shared Skel JSON/CBOR
  payload rules for Rpc, Event and Task traffic. Legacy UUID wrapper values
  retain their existing wire representation.
- Upgrade Skel to v0.35.0, vRPC Go to v0.17.0, CBOR to v2.10.0 and decimal to
  v1.6.0. Remove the redundant Rpc CBOR scalar-validation pass now handled by
  the shared codec.
- Reject nested impersonation in both construction and wire decoding.
- Update stable Hub, Link and Portal Kubernetes images to v0.33.0.

### Fixed

- Align Hub Dashboard decimal validation with the runtime's effective-exponent
  limit after fractional digits, while retaining the input exponent's int32
  range check. Update the shared boundary cases and embedded assets.

### Removed

- Remove `vcode.MarshalCbor`, `vcode.MustMarshalCbor`, `vcode.UnmarshalCbor` and
  `vcode.MustUnmarshalCbor` in favor of the shared Skel payload codec.

### Upgrade Notes

- Upgrade Portal before deploying authentication services that return the new
  AuthResult structure. Before enabling impersonation, upgrade all receiving
  Vine applications and forwarding components: older runtimes cannot decode
  the impersonated actor payload. Legacy ActorInfo auth services remain usable
  during migration.
- Session management and impersonation authorization remain the business auth
  service's responsibility. With AuthResult, populate `info` and omit or null
  `impersonatorInfo` for ordinary authentication; otherwise populate exactly one
  declared operator info field. Only one direct impersonator is supported.
- Regenerate native UUID contracts with Skel v0.35.0 and update hand-written
  code that expected wrapper methods such as `.Value()`. Use `uuid.UUID`
  directly; deprecated `core/skel` UUID aliases and constructors remain for
  existing callers.
- Replace removed CBOR helpers with `go.yorun.ai/skel/types/codec.MarshalCBOR`
  and `UnmarshalCBOR`. The decoder takes a destination pointer and returns an
  error; it does not allocate a generic result. For Rpc envelopes, use
  `go.yorun.ai/vrpc/transport/http`.

## [0.32.6] - 2026-11-07

### Changed

- Upgrade the shared vRPC Go transport to v0.16.0. HTTP RPC requests now allow
  encoded CBOR bodies up to 128 MiB while JSON requests remain limited to 32 MiB.
  Portal and backend RPC readers enforce the encoding-specific limits; MCP
  requests remain limited to 32 MiB and response bodies to 128 MiB.
- Improve Hub Dashboard sidebar alignment and scene selection. Move Debug and
  Skeleton into a separate Developer Tools scene while preserving page URLs,
  and refine group expansion, keyboard navigation, and reduced-motion behavior.
- Normalize Go struct literal layouts and document choosing consistent compact
  or one-field-per-line forms for related assignments.
- Update stable Hub, Link, and Portal Kubernetes images to v0.32.6.

### Upgrade Notes

- Upgrade Portal, Link, and backend Vine applications on the request path to accept
  CBOR requests above 32 MiB. Limits apply to the complete encoded envelope,
  including its overhead; existing JSON and CBOR requests remain compatible.

## [0.32.5] - 2026-10-22

### Fixed

- Apply the 60-second SSE idle limit only at Portal, allowing internal Web
  forwarding to remain idle without independent timers. Idle expiry now ends
  unknown-length SSE responses normally and logs at Debug instead of aborting
  the response and propagating transfer errors through the proxy chain.
- Preserve request deadline, cancellation, and fixed-length truncation errors
  when handling idle expiry. Reuse one reader worker and timer per idle-controlled
  response, and release them when forwarding ends.

### Changed

- Update stable Hub, Link, and Portal Kubernetes images to v0.32.5.

### Upgrade Notes

- Upgrade Portal and Link together to remove internal SSE idle timers. The
  60-second external idle limit, explicit request timeouts, client cancellation
  isolation, and WebSocket behavior remain unchanged.

## [0.32.4] - 2026-10-22

### Fixed

- Register SIGINT and SIGTERM handling before application startup so signals
  received during startup trigger graceful shutdown after startup completes,
  across ordinary, linked, and standalone applications. Release signal handling
  before shutdown to preserve subsequent-signal behavior.

### Changed

- Update stable Hub, Link, and Portal Kubernetes images to v0.32.4.

## [0.32.3] - 2026-10-21

### Fixed

- Log downstream HTTP/2 stream-closed write and flush failures at Debug when
  the incoming request is canceled, including ordinary, streaming, compressed,
  and reverse-proxied Web responses. Upstream failures, deadlines, and failures
  on active requests retain their error classification.

### Changed

- Update stable Hub, Link, and Portal Kubernetes images to v0.32.3.

## [0.32.2] - 2026-10-21

### Added

- Add `web.ServeReverseProxy` for custom Vine Web handlers, preserving proxy
  hooks and failure diagnostics while classifying forwarded upstream responses.

### Fixed

- Log confirmed client cancellations at Debug across Web proxies, including
  WebSocket upgrades, while preserving errors for other transport failures.
- Log ordinary Web 4xx responses and successfully forwarded upstream 5xx
  responses at Debug; retain warnings for explicitly registered request errors
  and errors for local 5xx failures.
- Preserve response read, write, and flush failures in reverse proxies so failed
  transfers are not classified as successfully forwarded upstream responses.

### Changed

- Update stable Hub, Link, and Portal Kubernetes images to v0.32.2.

## [0.32.1] - 2026-10-21

### Fixed

- Select the most specific matching Portal Web timeout path so download-specific
  budgets override broad wildcard policies regardless of configuration order.
  Equally specific rules retain configuration order.

### Changed

- Update stable Hub, Link, and Portal Kubernetes images to v0.32.1.

### Upgrade Notes

- Review overlapping `webTimeout.paths` rules when upgrading Portal: specificity
  now takes priority over configuration order, so an existing request may select
  a different timeout. Matching still uses the decoded path after Entry rewriting.

## [0.32.0] - 2026-10-21

### Added

- Support Skel abstract configuration contracts and concrete configs that adopt
  them. Keep abstract/source metadata available while excluding abstract
  declarations from application config slots and rejecting values for them.
- Show abstract declarations in Hub Skeleton and source links in App Config and
  Skeleton details, preserving the selected version for same-domain navigation.
- Configure per-site WebGW total execution timeouts through `webTimeout`, with
  a default and ordered path wildcard overrides in Seed, Admin API, and Dashboard.
  Explicit policies support long downloads; client options can only shorten them.
- Accept MCP tool-call timeout options through `_meta["vmcp-options"]`, using
  the existing Rpc timeout format and 30-second default / 120-second maximum.

### Changed

- Forward only the fixed vRPC request contract from Portal RpcGW to backends,
  preserving admitted actor information, Portal-derived initiator/trace metadata,
  and remaining timeout. Reject unsupported request content encodings.
- Log request cancellation as a debug lifecycle event rather than an error.
- Upgrade Skel to v0.33.0 and vRPC Go to v0.15.1, regenerate built-in contracts,
  and refresh the embedded Dashboard.
- Update stable Hub, Link, and Portal Kubernetes images to v0.32.0.

### Fixed

- Preserve applicable response lengths and propagate body-copy failures through
  Web service, Link, and Portal forwarding so interrupted downloads fail visibly
  instead of appearing to complete successfully.
- Align accepted MCP tool execution with Rpc timeout and gateway shutdown policy,
  preventing client disconnects or SDK cancellation from cancelling business work.

### Upgrade Notes

- Generate abstract/adopted configs with skelc v0.33.0 or later and use Vine
  v0.32.0 or later. Existing concrete configurations continue to work.
- Upgrade Hub and Portal together to use `webTimeout`; older Portal versions
  do not enforce it. Sites without an explicit policy retain their timeout
  behavior. Regenerate custom Admin clients to access the new Site field.
- Applications relying on incidental custom-header forwarding through RpcGW
  must move business identity to actor information and invocation inputs to
  method parameters. Send RpcGW request bodies without content encoding.

## [0.31.2] - 2026-10-14

### Fixed

- Prevent blank pages during development server connection bursts by sharing a
  connection pool limited to eight connections per host in the Web development
  proxy.

### Changed

- Upgrade `golang.org/x/net` to v0.61.0 for upstream HTTP/2 fixes and update
  its related `x/crypto`, `x/sync`, `x/sys`, and `x/text` dependencies.
- Update stable Hub, Link, and Portal Kubernetes images to v0.31.2.

## [0.31.1] - 2026-10-12

### Fixed

- Prevent application startup failures when an event contract registers only a
  listener by excluding unregistered emitter factories from dependency injection.

### Changed

- Update stable Hub, Link, and Portal Kubernetes images to v0.31.1.

## [0.31.0] - 2026-10-11

### Changed

- Configure Portal transports with `http.http`, `http.https`, and
  `http.autohttps` using `ENABLED`, `DISABLED`, or `AUTO`. Omitted switches use
  `AUTO`; explicit nulls and invalid modes are rejected.
- Let Hub derive `effectiveHTTP` from entry configuration and enabled matching
  certificates. HTTP is enabled automatically; HTTPS also requires a domain
  host and a matching certificate, while automatic redirects require both
  transports. Certificate validity remains Portal's responsibility.
- Return raw configuration and effective transport state in the Admin API and
  Dashboard, and publish only effective switches and ports through Watch.
  Recompute entries when certificates change, and reserve potential HTTPS
  listeners before a certificate is available.
- Reject explicit HTTPS or automatic redirect activation without a matching
  enabled certificate, and reject certificate changes that remove a required
  match. Replacing an entry's HTTP block resets omitted switches to `AUTO`.
- Update stable Hub, Link, and Portal Kubernetes images to v0.31.0.

### Fixed

- Restrict empty-host entries to HTTP IP access. Match each TLS handshake's SNI
  against entries on its listener before selecting a certificate, including
  resumed sessions; reject absent, IP, or unmatched SNI and return `421` when
  request Host differs from SNI.
- Select HTTP and HTTPS entries before matching paths, so exact hosts do not
  inherit wildcard routes or automatic redirects. Match equivalent IPv6
  addresses correctly and keep explicit IP entries ahead of empty-host entries.
- Normalize entry host case and trailing dots before validation and storage.
  Reject duplicate normalized seed entries before importing any entities.
- Preserve non-nullable Skel enum validation when decoding CBOR Rpc requests.
- Migrate v0.27/v0.28 Portal storage directly to the current format on SQLite
  and PostgreSQL, preserving entry IDs, rule references, ports, enable state,
  and soft deletion. Retain each entry's original single transport without
  adding automatic redirects.

### Upgrade Notes

- Upgrade Hub and Portal together for the new `effectiveHTTP` Watch contract;
  upgrades from v0.27/v0.28 must also upgrade Link for the intervening descriptor
  contract changes. Regenerate application contracts with skelc v0.32.0 or later.
- Admin clients and current-format seeds must use the enum switches above;
  effective response booleans are `httpEnabled`, `httpsEnabled`, and
  `autohttpsEnabled`. Legacy seed `scheme`/`host`/`port` fields remain supported
  when they are not mixed with `protocol`/`http`.
- Direct database upgrades support the v0.27/v0.28 schema. Databases already
  converted by v0.29/v0.30 are not supported migration inputs. Existing HTTPS
  entries must have a domain host; empty or IP hosts are rejected. Resolve
  duplicate hosts that differ only by case or a trailing dot before upgrading.

## [0.30.0] - 2026-10-11

### Changed

- Move Portal entry host matching into `http.host`. Hub normalizes the protocol
  configuration and publishes resolved listener ports for Portal to consume.
- Use the canonical `protocol`/`http` structure throughout Hub, Portal, Admin API,
  and Dashboard. Rule responses expose `entryName` and `entryAddresses`.
- Upgrade the Go vRPC dependency to v0.15.0, aligned with Skel v0.32.0.
- Update stable Hub, Link, and Portal Kubernetes images to v0.30.0.

### Fixed

- Apply automatic HTTPS redirects only when HTTP, HTTPS, and `autoHTTPS` are
  all enabled. Single-transport entries can retain the default `autoHTTPS` value.

### Removed

- Remove top-level entry `scheme`, `host`, and `port` from Admin responses and
  internal models, and remove rule response `matchScheme`, `matchHost`, and
  `matchPort` projections. Database migration converts and drops legacy entry
  columns while preserving entry IDs and rule references.

### Upgrade Notes

- Upgrade Hub and Portal together because the Watch entry format now nests the
  request host under `http`.
- Seeds using `protocol` must move top-level `host` to `http.host`; mixing
  `protocol` with any legacy `scheme`, `host`, or `port` field is rejected.
  Legacy seeds without `protocol` remain supported at the seed decoding boundary.
- Admin clients must use `protocol` and `http` for entries and `entryName` and
  `entryAddresses` for rule addresses. Legacy fields are supported only during
  seed decoding and database migration.

## [0.29.0] - 2026-10-11

### Added

- Configure Portal entry `listenIPs` to bind explicit IPv4/IPv6 addresses.
  Entries support independent HTTP and HTTPS listeners, configurable ports,
  and automatic HTTPS redirects when a valid certificate matches the host.
- Enable read-only API inspection per RPCGW site with `inspectEnabled`,
  including service/method catalogs and JSON Schema 2020-12 input/output schemas.
- Enable MCP tools per RPCGW site with `mcpEnabled`. Support MCP `2026-07-28`,
  paginated tool discovery and calls using Vine credentials, actor admission,
  authentication and permission checks. Both inspection and MCP default to off.
- Accept versioned Skel config names such as `CheckoutConfigV2` in Hub and
  Dashboard while keeping each version independently configurable.

### Changed

- Upgrade Skel to v0.32.0 and regenerate built-in contracts without via
  metadata. Runtime admission and Portal configuration use actor audiences;
  legacy seed `actorVia` values are ignored with a warning.
- Publish all selected main descriptor kinds through Hub Watch. Portal keeps
  API services and their transitive Data/Enum dependencies in coordinated
  snapshots, with background refresh, reconnect reconciliation and retry.
- Require seed rules to reference an explicitly declared entry through
  `entryName`. Entries own listener and transport settings and remain published
  even without rules. Legacy seed entry `scheme`/`port` inputs still convert
  to their original single transport without automatic redirects.
- Use optional `enabled` switches for seed sites, entries, rules and
  certificates, defaulting to true. Disabled certificates may be placeholders;
  enabling them requires valid PEM certificate/key data.
- Stable Kubernetes overlays use v0.29.0 for Hub, Link and Portal images.

### Fixed

- Retain idle database connections up to the open-connection limit and reclaim
  them after ten idle minutes, avoiding connection churn after traffic bursts.
- Back off failed task delivery from one second up to ten minutes with jitter,
  releasing execution slots during the wait. Unlimited retry and `NoRetry`
  behavior remain unchanged.
- Compile legacy generated-schema adapters against Skel v0.32.0 by keeping
  deprecated via input types in Vine and dropping them during conversion.

### Removed

- Remove implicit seed entry creation, rule-owned `matchScheme`, `matchHost`
  and `matchPort`, and the seed `disabled` alias.
- Retire pre-v0.27 database conversion paths and Base64 certificate fields.
  Certificate storage and Watch publication use PEM fields only.
- Reject retired authentication spellings `auth`, `noauth` and `unset`;
  legacy empty-value defaults remain supported.

### Upgrade Notes

- Upgrade Hub, Link and Portal together because entry, site and descriptor
  Watch contracts changed. Existing databases must already use the v0.27
  schema; current entry migrations preserve IDs, rules, listener IPs and
  single-transport behavior.
- Regenerate application contracts with skelc v0.32.0. Update direct Skel
  descriptor consumers for removed via fields and the actor-only `HasAudience`
  signature. Vine's deprecated legacy schema registration and actor/scalar
  compatibility APIs remain available.
- Declare seed entries explicitly, reference them from rules, replace
  `disabled` with the corresponding `enabled` value, and use current auth
  modes. Admin entry inputs use `protocol` and the HTTP configuration block.
- Enable inspection only for APIs whose contracts should be exposed without
  authentication. MCP clients must support protocol `2026-07-28` and use Vine
  Authorization credentials; this endpoint does not provide OAuth discovery.

## [0.28.1] - 2026-10-09

### Added

- Show the running Hub runtime version in the Dashboard sidebar.

### Changed

- Refresh the Dashboard light and dark palettes, logo, and favicon with a teal primary color.
- Improve Dashboard visual hierarchy and responsive layouts.
- Stable Kubernetes overlays use v0.28.1 for Hub, Link, and Portal images.

### Fixed

- Suppress routine Portal TLS handshake disconnect and connection-reset noise while retaining other handshake errors.

## [0.28.0] - 2026-10-07

### Changed

- Use shared `go.yorun.ai/skel/descriptor` contracts throughout runtime
  registration, Hub discovery, Link, Portal, and the Dashboard. New generated
  code registers domains with `core/skel.RegisterDomainDescriptor`.
- Use `go.yorun.ai/skel/types` for Skel scalar representations and the shared
  `go.yorun.ai/vrpc/transport/http` codecs and error payloads for Rpc transport.
- Portal consumes effective authentication and permission policies validated
  at registration instead of deriving them independently for each request.
- Upgrade Skel to v0.31.0, vRPC Go to v0.14.0, and the Dashboard's vRPC TS
  runtime to v0.10.0. Regenerate internal contracts with skelc v0.31.0 and
  refresh the embedded Dashboard assets and third-party notices.
- Stable Kubernetes overlays use v0.28.0 for Hub, Link, and Portal images.
- Publish releases only after all binary archives and all three multi-platform
  images are verified; promote image `latest` after publication.

### Fixed

- Reject duplicate CBOR map keys consistently in Rpc transport and `vcode`
  decoding.
- Convert legacy generated schemas at registration while preserving legacy
  authentication defaults and permission short-circuit behavior. Compute and
  validate their effective policies before exposing them to the runtime.

### Deprecated

- Vine's Skel scalar aliases, constructors, legacy schema types, and generated
  actor markers remain in `core/skel` for old generated code. New code should
  use Skel's `types` and `descriptor` packages; regenerate contracts to remove
  the deprecated registration and actor markers.

### Removed

- Remove `core/skel.RegisteredDomainSchemas`; use
  `RegisteredDomainDescriptors` instead.
- Remove `vcode.Encoder`, `NewEncoder`, and `DefaultEncoder`; use the package
  JSON/CBOR helpers or the vRPC HTTP wire codec as appropriate.
- Remove the encoded-error helpers `core/ex.DecodeError`, `EncodeError`, and
  `ClearErrorDetail`; transport code now uses structured vRPC error payloads.

### Upgrade Notes

- Upgrade Hub, Link, and Portal together. Discovery and management payloads
  now use descriptors, including `descriptorHash`, `mainDescriptorHash`, and
  `domainDescriptorHash` in Hub management responses.
- Legacy schema registration remains supported, but non-API services with
  actor audiences or permission admission rules are rejected. Split those
  contracts into explicit API and internal services before upgrading.
- New descriptor registrations must supply consistent effective policies.
  Use skelc v0.31.0 to generate them; legacy schema adapters compute them
  automatically. The minimum accepted historical compiler version remains
  v0.17.1.


## [0.27.0] - 2026-10-05

### Added

- Method-only `AuthModeInherit` and canonical authentication-mode validation at
  local and Hub schema registration.

### Changed

- Replace `AuthModeGuest` / `guest` with `AuthModeAnonymous` / `anonymous`, without
  a compatibility alias. Update references and regenerate affected contracts.
- Normalize old generated authentication values during registration: empty or
  `unset` services/web become `required`, methods become `inherit`, `auth` becomes
  `required`, and `noauth` becomes `optional` for Rpc or `off` for web.
- Web endpoints without an explicit mode now require authentication instead of
  choosing behavior from the actor configuration. Regenerate with `optional`
  for anonymous access or `off` for native handler authentication as appropriate.
- Stable Kubernetes overlays use v0.27.0 for Hub, Link, and Portal images.

### Fixed

- Reject unknown authentication modes, service/web `inherit`, and Rpc `off`
  before registering or publishing schemas.
- Remove obsolete Dashboard `noauth` badge styling and refresh embedded assets.

## [0.26.0] - 2026-10-05

### Added

- Explicit Portal authentication modes: `required`, `optional`, and `guest`
  for Rpc and Web, plus Web-only `off` for handlers that own authentication.
- Web authentication modes in Hub registration, Watch schemas, and Dashboard
  schema views.

### Changed

- Required, optional, and guest authentication reject invalid credentials.
  Guest endpoints authenticate supplied credentials and distinguish invalid
  credentials from authenticated callers who are forbidden.
- Portal strips Authorization from forwarded Rpc requests and from Web requests
  using required, optional, or guest authentication. Web off preserves the
  original credentials for its handler.
- Internal contracts are regenerated with skelc v0.25.0; Hub admin APIs declare
  explicit optional authentication.
- Stable Kubernetes overlays use v0.26.0 for Hub, Link, and Portal images.

### Fixed

- Reject Rpc authentication mode off during local and Hub registration, before
  endpoint publication, and during Portal admission.
- Preserve Web authentication metadata through schema registration and updates.

### Upgrade Notes

- Existing generated auth/noauth schemas remain supported: auth maps to
  required; Rpc noauth maps to optional, while Web noauth maps to off.
  Unset continues to inherit authentication from its enclosing context.
- Rpc cannot use off. Use optional for anonymous Rpc calls; clients must omit
  stale or invalid credentials rather than relying on anonymous fallback.
- Web handlers that need the original Authorization header must use off and
  handle authentication themselves.

## [0.25.1] - 2026-10-04

### Added

- Runtime service and event schemas retain extension-contract metadata.
- Hub skeleton APIs expose extension markers; Dashboard lists, details and
  domain cards distinguish extension contracts from ordinary public contracts.

### Fixed

- Extension services no longer enter Portal API classification through legacy
  actor, authentication or permission rules.

### Changed

- Upgrade Go dependencies and their required transitive versions. Embedded NATS
  follows NATS 2.15's default limit of 1000 consumers per stream.
- Stable Kubernetes overlays use v0.25.1 for Hub, Link and Portal images.

### Upgrade Notes

- Existing generated contracts keep their behavior when extension markers are
  absent. Regenerate extension contracts with an ext-capable skelc and compile
  against this Vine release to preserve the markers.
- Deployments needing more than 1000 consumers per embedded NATS stream must
  account for the updated default limit.

## [0.25.0] - 2026-10-02

### Added

- Hub config definitions expose reachable data declarations, generic arguments,
  nested enum options, sensitive metadata, descriptions and examples.
- Hub validates nested data, generic bindings, nullable containers and binary
  base64 values recursively while preserving integer precision.
- Dashboard generates structured config defaults and provides nested JSON5/YAML
  field hints, completion and diagnostics. Sensitive diagnostics redact values
  and map keys, including inherited sensitive data declarations.

### Changed

- Fx config readers preserve original string whitespace for both eternal and
  instant configurations instead of automatically trimming string values.
- Stable Kubernetes overlays use v0.25.0 for Hub, Link and Portal images.

### Upgrade Notes

- Applications that relied on automatic config trimming must trim explicitly.
  Existing noTrim tags remain harmless and require no Vine runtime migration.
- Use skelc v0.23.0 to declare structured configs and generate nullable generic
  fields correctly. When regenerating `TValue?` fields, adapt Go code to pointers.
- Binary config values use padded base64 strings, including CR/LF in YAML literal
  blocks. Spaces, tabs and YAML `!!binary` tags are not supported. Dashboard
  editing retains its JavaScript safe-integer limit; backend validation supports
  the full int64 range.
- Complete JSON persistence, lifecycle and Link/Portal distribution are unchanged.

## [0.24.0] - 2026-10-02

### Added

- Standalone `VarFlags` recognizes bool paths in registered `app.Vars` schemas
  and supports native switches such as `--enabled`, `--enabled=true`, and
  `--enabled=false`. Nullable bools accept explicit `null`; omitted flags and
  environment variables preserve vars-file values and defaults. Other and
  unresolved types continue to accept explicit YAML values.
- Independent Hub, Link, and Portal commands accept `--log-level` and repeatable
  `--log-rule` with component-specific environment variables.

### Changed

- Independent service environment variables consistently use `VINE_HUB_*`,
  `VINE_LINK_*`, and `VINE_PORTAL_*`, matching corresponding embedded runtime
  settings. Backend mTLS and process logging also use these component prefixes.
  Previous standalone names are no longer read. Docker defaults and Kubernetes
  manifests use the new names; CLI parameter names are unchanged.
- `RenamedFlags` derives environment variables from application-owned flag names
  without automatically adding `VINE_`. For example, `vars-file` reads
  `VARS_FILE`. Flag and environment collision checks remain enforced.

### Upgrade Notes

- Update independent Hub environment variables to include `HUB_` after `VINE_`:
  `VINE_CONTROL_LISTEN`, `VINE_ADMIN_LISTEN`, `VINE_WATCH_LISTEN`,
  `VINE_NO_DB`, `VINE_DB_SQLITE_FILE`, `VINE_DB_POSTGRES_URL`, `VINE_MQ_MODE`,
  `VINE_MQ_NATS_ENDPOINT`, `VINE_LOCK_MODE`, `VINE_LOCK_REDIS_ENDPOINT`,
  `VINE_SEED_DATA_FILE`, `VINE_SEED_SOURCE_FILE`, `VINE_SEED_VAR`, and
  `VINE_SEED_VARS_FILE`. For example, use `VINE_HUB_ADMIN_LISTEN` and
  `VINE_HUB_SEED_VAR`.
- Link now reads `VINE_LINK_API_LISTEN`, `VINE_LINK_INGRESS_LISTEN`, and
  `VINE_LINK_HUB_ENDPOINT` instead of `VINE_API_LISTEN`, `VINE_INGRESS_LISTEN`,
  and `VINE_HUB_ENDPOINT`. Portal reads `VINE_PORTAL_HUB_ENDPOINT` instead of
  `VINE_HUB_ENDPOINT`.
- Replace independent-service `VINE_MTLS_CA_FILE`, `VINE_MTLS_CERT_FILE`, and
  `VINE_MTLS_KEY_FILE` with `VINE_HUB_MTLS_*`, `VINE_LINK_MTLS_*`, or
  `VINE_PORTAL_MTLS_*` for the respective component. Component certificates
  and private keys represent separate service identities; CA files may be shared.
- Independent services use `VINE_HUB_LOG_LEVEL` / `VINE_HUB_LOG_RULES`,
  `VINE_LINK_LOG_LEVEL` / `VINE_LINK_LOG_RULES`, or
  `VINE_PORTAL_LOG_LEVEL` / `VINE_PORTAL_LOG_RULES`. Embedded applications
  retain process-wide `VINE_LOG_LEVEL` and `VINE_LOG_RULES`; their built-in
  runtime environment names are otherwise unchanged.
- Applications using `RenamedFlags` must remove the automatic product prefix
  from the renamed environment variable, for example `VINE_VARS_FILE` becomes
  `VARS_FILE`. Declared old flag names and their original environments remain
  inactive after renaming.
- Registered bool variable flags follow native CLI syntax: use
  `--enabled=false` rather than `--enabled false`. Strings and unresolved
  variable types retain explicit YAML-valued flag syntax. Without a registered
  `app.Vars` schema, named variable flags keep their previous behavior.

## [0.23.2] - 2026-10-01

### Added

- Hub accepts repeatable `--seed-var path=YAML` assignments, and standalone
  applications accept `--hub-seed-var` and `Option.HubSeedVars`. Assignments
  override vars-file paths and preserve YAML scalar, list and object types through
  the existing seed validation.
- Standalone `Option.VarFlags` maps variable paths to business CLI flags and
  environment variables without a `VINE_` prefix. Named flags support repeated
  values, preserve explicit empty environment values, and apply command-line
  assignments in occurrence order after environment inputs.

### Fixed

- Application startup rejects environment-variable name collisions across
  built-in, renamed, business and logging parameters, alongside existing CLI
  flag-name checks.

## [0.23.1] - 2026-10-01

### Added

- RDB `Dao.Filter` updates or deletes matching records without loading models
  and returns affected row counts. `Dao.One` rolls back and panics unless a write
  affects exactly one row, including inside an existing transaction.
- RDB `Dao.Exists` and `Query.Exists` check for matching records without loading
  models or invoking `AfterFind` hooks, preserving UUID conditions and soft
  deletion scopes.

### Fixed

- Portal suppresses TLS handshake EOF messages from connections closed before
  completing the handshake.
- Portal Web gateway requests, Hub scheduled tasks, and Dashboard debug calls
  propagate the current application's actual version and instance identity.

## [0.23.0] - 2026-09-23

### Added

- Redis components support `redis+memory://name[/dbIndex]` for process-local
  caches and locks without an external server. Named instances share data within
  one process, support databases 0–15, and expire keys using wall-clock time.
  Idle expired data is reclaimed every 60 seconds; the final reference release
  stops the instance and discards its data.

### Changed

- External Redis components with identical endpoint strings share a reference-counted
  client pool. Memory Redis components share pools by instance name and database.
  Pools close only after their last component reference is released.
- Redis clients reject `SELECT` commands targeting a database other than the one
  configured in their endpoint. Pipelines containing such commands are rejected
  before any command in the batch executes.
- Modernize Go implementations and generated enum JSON formatting while preserving
  existing serialization output.

### Upgrade Notes

- Use separate Redis endpoints to access different databases instead of issuing
  `SELECT` to change a shared client's database.
- Memory Redis is ephemeral and process-local. Identical URLs in separate processes
  do not share cached data or coordinate locks; use external Redis for multi-process
  deployments that require shared state or locking.

## [0.22.3] - 2026-09-21

### Fixed

- Actor-info injection no longer panics when an Rpc call has no actor, such as
  calls originating from background tasks. Nullable actor-info fields receive nil.

## [0.22.2] - 2026-09-21

### Fixed

- Portal Web sites preserve native `Authorization` credentials when the configured
  actor has no auth block, allowing Web handlers to authenticate requests themselves.
  Vine actor metadata is set to anonymous. Actors with auth enabled continue to
  validate credentials through Vine and reject authentication failures.

## [0.22.1] - 2026-09-21

### Changed

- Portal certificates use raw PEM `certificate` and `privateKey` fields throughout
  Hub, Portal, seed files, and the Dashboard. The Dashboard accepts and displays
  PEM certificates and never returns private-key contents.
- Hub migrates existing SQLite and PostgreSQL certificate records to PEM on
  startup. Watch publishes both new PEM fields and deprecated Base64 fields so
  older Portal instances can continue receiving certificates during upgrades.

### Upgrade Notes

- **Breaking configuration/API change:** rename seed and Admin API fields
  `publicKeyBase64` to `certificate` and `privateKeyBase64` to `privateKey`, and
  supply PEM text instead of Base64. Decode existing Base64 values before writing
  the new fields; preserve the entire certificate chain and matching private key.
  Seed variable providers must supply PEM as well. Regenerate Admin API clients.
- Upgrade Hub before Portal. New Portal instances read only the PEM Watch fields;
  old Hub instances cannot supply them. Hub automatically migrates stored data,
  including soft-deleted records, and stops startup if a legacy certificate/key
  pair cannot be decoded or validated. Correct invalid data before retrying.
- Back up persistent Hub databases before upgrading. Legacy database columns are
  retained for migration but are not kept in sync with edits to the PEM fields;
  rollback requires restoring the backup and the matching old seed/configuration.

## [0.22.0] - 2026-09-21

### Added

- Portal entries support wildcard hosts such as `*.example.com` for WEBGW
  sites. Wildcards match exactly one subdomain label and cannot target Rpc
  sites or redirects. Seed and Admin API validation enforce the restriction;
  rules stop serving when their target site is removed or becomes non-Web.

### Changed

- **Breaking:** Portal matches exact hosts before wildcard hosts, then empty-host
  fallback rules. Longer path prefixes take precedence within each host group.
  Existing exact-host rules now win over empty-host rules even when the latter
  have longer path prefixes. Review overlapping host/path rules before upgrading.
- Hub removes retired Portal access and built-in database columns, along with
  legacy schema migration code. Existing v0.21.5 entries, rules, sites, enabled
  switches, and field sources are preserved. Older persisted databases must
  first be upgraded with v0.21.5 to complete its migrations. Back up persistent
  Hub databases before upgrading; rollback requires restoring the backup.

### Fixed

- Portal safely replaces Web and Rpc gateways when a site's type changes.
- Dashboard Event and Task debug selectors remain controlled when no value is
  selected, keeping empty selections consistent.

## [0.21.5] - 2026-09-20

### Changed

- Hub Dashboard build output is committed with the source and embedded directly
  in local Go builds, release binaries, and container images. Building Vine no
  longer requires installing frontend dependencies or rebuilding the Dashboard.
- Dashboard sources and assets live together under the admin module. Build output
  is stored without Brotli precompression, with fonts in a separate directory.
  HTTP response compression remains available.
- Dashboard PR checks rebuild with locked dependencies and reject differences
  from committed assets. Tailwind excludes dist from source scanning to keep
  repeated builds consistent.

### Fixed

- Restore `VINE_HUB_DASHBOARD_DEV_PROXY`: a non-empty value enables probing the
  local Vite server and gives it priority while available. Otherwise Hub serves
  embedded assets; Admin API requests always remain on Hub.

## [0.21.4] - 2026-09-19

### Added

- Relational database components automatically call each registered DAO's
  `EnsureSchema` hook after opening the connection and before exposing DAOs.
  The embedded `rdb.Dao[M]` implementation is empty by default, so concrete
  DAOs can own repeatable schema creation and migrations.

### Fixed

- Hub Dashboard Gin runs in release mode in release builds.

## [0.21.3] - 2026-09-18

### Added

- Asset Server supports Brotli negotiation, direct serving of per-file `.br`
  resources, and decoding for clients without Brotli support. Already compressed
  images and fonts are served without additional dynamic compression.

### Changed

- Hub Dashboard splits message queues into **Task Queues** and **Event Queues**,
  each with subject inventory and consumer tabs, tables that fill the available
  height with internal scrolling, and sorting by subject or message counts.
- Dashboard assets are generated from source when building container images and
  release binaries, then embedded as individual files. Text uses Brotli only
  when smaller; images and fonts retain their original bytes. Generated bundles
  are no longer stored in Git.
- A Hub build without an embedded Dashboard entry document automatically probes
  the local Vite server. When unavailable, Dashboard requests return 404 with the
  command to run `bash script/dev-hub-dashboard.sh`. Local builds that retain
  packaged assets continue to serve that embedded Dashboard.
- The unified `THIRD_PARTY_LICENSES.txt` includes bundled Dashboard JavaScript,
  CSS, and font notices. Release archives include the inventory; Hub, Link, and
  Portal images include it with `LICENSE` in `/usr/share/licenses/vine/`.
  Packaging rejects an outdated Dashboard license inventory.

### Removed

- The `/status/message-queue` Dashboard route is replaced by
  `/status/task-queue` and `/status/event-queue` without a redirect.
- `VINE_HUB_DASHBOARD_DEV_PROXY` is no longer needed or read; embedded resource
  detection selects Dashboard serving or local development automatically.

## [0.21.2] - 2026-09-18

### Added

- Hub Dashboard now includes **Status → Message Queues** for Task and Event
  streams on embedded NATS (TCP, mTLS, and inproc) and external NATS. It shows
  stored messages by subject and each consumer's undelivered, unacknowledged,
  redelivered-unacknowledged, and waiting-pull counts, with search, manual
  refresh, and automatic refresh every five seconds while the page is visible.
  Query failures retain the last successful data and show an error. External
  NATS requires provisioned Vine streams and JetStream query permissions.

### Fixed

- Task dispatch reserves a runner's concurrency slot before reading the next
  message, preventing a large backlog from creating an unbounded number of
  waiting goroutines and decoded messages in Link. Running tasks renew their
  acknowledgement deadline, and message reads recover after connection
  replacement and stop when runners drain.

## [0.21.1] - 2026-09-18

### Added

- `web.DevProxyServer` serves a Web from the development server a state file
  names: embed it by value in the Web handler of a development build, set the
  state file in `DIInit`, and delegate `Routes` to it. The server it follows
  outlives the request that reads the file, so a frontend that restarts on another
  port keeps answering, a state file that cannot be read keeps the server already
  followed, and a request the development server does not answer is reported as
  502. The path the Web received reaches the development server with the escaping
  the client sent.

### Removed

- `web.ReverseProxy`, `web.ProxyOption`, and `web.NewReverseProxy` are gone, and
  `internal/core/web/proxy` with them. Only the Dashboard development proxy needed
  the availability answer that decided whether a request was forwarded, so each
  component forwards through `net/http/httputil` and keeps its own check. An
  application whose development Web handler embeds `web.ReverseProxy` must be
  regenerated with a Plot release that embeds `web.DevProxyServer`.

### Changed

- The Hub Dashboard development proxy keeps its own check of the development
  server and reports the changes: the line that enables it carries whether that
  server answers, and each restart of the answer logs one line. An upgraded stream
  no longer has an idle timeout, a percent-encoded path reaches the development
  server as the client sent it instead of being re-encoded from the path the
  handler read, and the per-request `reverse proxy request` debug line is gone.

## [0.21.0] - 2026-09-17

### Removed

- `core/runtime` and `internal/core/runtime` are gone, and the process identity
  no longer takes part in application identity: `Application`, `SetName`,
  `SetVersion`, `SetInstanceId`, `Inspect`, `GitCommit`, `BuiltBy`, `BuiltTime`,
  `GolangVersion`, `GolangCompiler`, `GolangPlatform`, and the `runtime.App`
  interface have no replacement in that package. Read the linked identity from
  `buildinfo`, where `Inspect` now lives and where `GoVersion`, `GoCompiler`, and
  `GoPlatform` report the toolchain. An application identity resolves from the
  declared application name and the linked version, so each instance gets its own
  UUID v7 instead of reusing a process instance ID, and a component that injects
  the application it belongs to declares `CurrentApp meta.CurrentApp`.

### Added

- `buildinfo.IsValidName` and `buildinfo.IsValidVersion` report the rules a build
  must satisfy before linking. The executable name accepts lowercase letters and
  digits in segments separated by dots, with dashes allowed between letters and
  digits, so `user.service`, `user-service`, and `demo.worker-2` are usable while
  `User`, `2app`, `user_service`, and `app-` are not. The version is a full
  semantic version that may carry the Go module `v` prefix. A binary that links a
  name or version the framework cannot use now panics while the process starts,
  instead of serving application metadata no Hub accepts.
- `standalone.Option` and `linked.Option` accept `IgnoredFlags`, the flags the
  binary keeps on its command line but never applies: the parsed value and the
  environment variable that feeds it stay in the flag, so an embedding program can
  own the parameter. Both options also accept `RenamedFlags`, mapping a declared
  flag to the name it registers under together with the environment variable
  derived from it; the declared name and its variable stop being accepted, and a
  flag cannot be both renamed and ignored. The flag and environment names moved to
  the packages that accept them, exported as `standalone.FlagHub*` and
  `standalone.EnvHub*`, and `linked.Flag*` and `linked.Env*`.

### Changed

- An application name accepts digits, matching the Plot domain name that produces
  it: `^[a-z][a-z0-9]*(?:\.[a-z][a-z0-9]*)*$`. `worker2` and `shop.orders` build
  and run where they previously panicked at application construction, and the
  rejection message names the digits it accepts.
- `standalone.Option` and `linked.Option` name their fields after the flags they
  configure: `HubAdminListen`, `HubNoDB`, `HubDBSQLiteFile`, `HubDBPostgresURL`,
  `HubSeedData`, `HubSeedDataFile`, `HubSeedSource`, `HubSeedSourceFile`,
  `HubSeedVarsFile`, and `LinkHubEndpoint`, `LinkIngressListen`,
  `LinkMTLSCAFile`, `LinkMTLSCertFile`, `LinkMTLSKeyFile`.
- `buildinfo.Name`, `Version`, `GitCommit`, `BuiltBy`, and `BuiltTime` return a
  plain string. A commit, builder, or build time that a build did not link is
  empty, and `Inspect` renders it as `NotAvailable` where it used to report the
  value together with a boolean.
- A binary keeps its configuration when a launcher passes arguments it does not
  declare, such as the `-test.*` flags of `go test`. urfave/cli stops at the first
  flag it does not know and reads the environment only after a successful parse,
  so those arguments used to silence every `VINE_*` variable, apply no log rule,
  and skip the `version` and `help` arguments. Unknown arguments are now dropped
  before parsing, together with the value of an unknown flag that does not carry
  it, and declaring an ignored or renamed flag reports a name no declared flag
  carries, two flags that would share a name, and a name that would take over
  `--log-level` or `--log-rule`.

## [0.20.2] - 2026-09-17

### Changed

- In-process Rpc isolation clones arguments and results in the runtime instead
  of calling the clone hooks a generated spec declares. The runtime derives the
  copy from the declared Go types, which covers the generated scalars, lists,
  maps, nullable values and beans that a Skel contract can carry.
  `MethodSpec.CloneArguments` and `MethodSpec.CloneResult` are deprecated and
  ignored, and `MethodInfo.CloneArguments` and `MethodInfo.CloneResult` are
  removed. Generated code needs no regeneration and keeps its isolation
  behavior, and a manually constructed `MethodSpec` no longer needs clone
  hooks. Cloning data-heavy in-process payloads costs slightly more than the
  generated code it replaces.

## [0.20.1] - 2026-09-17

### Added

- `util/vbean.DeepClone` returns a copy of a generated data bean whose exported
  reference fields are isolated from the source value. Pointers are reallocated,
  slices, arrays, maps and nested beans are deep copied, nil pointers, slices,
  maps and interfaces stay nil, and non-nil empty collections stay empty.
  Scalars, enums and beans without reference fields copy as plain values.
  Unexported fields follow Go assignment semantics and stay shared with the
  source, and values with pointer cycles are copied as-is. Clone plans are
  cached per Go type, so repeated clones of the same type pay no type analysis.

## [0.20.0] - 2026-09-17

### Added

- Hub stores a Portal entry, the scheme, host, and port Portal serves, and
  addresses it by `id` the way it addresses a rule and a site: the entry service
  creates an entry, renames it, changes the access it serves or its enable
  switch, and deletes an entry that routes no rule. The entry list keeps an entry
  that routes no rule so it stays selectable while the operator adds the rules
  that use it, and the Dashboard Portal entry page edits the label beside the
  access. Regenerate custom Admin clients and deploy the matching Dashboard
  assets with this release: the entry service replaced `updateAccess` and
  addresses an entry by `id`.
- Seed YAML declares named Portal entries in a `portalEntries` section with
  `name`, `scheme`, `host`, and `port`. Hub applies entries before rules, so a
  rule joins the entry that serves its access and keeps the name the seed gave
  it, and an entry may route no rule yet. Hub derives the name
  `scheme[:host]:port` only for the entry it creates on its own.
- A Portal rule joins an entry either by naming it with `entryName` or by
  declaring `matchScheme`, `matchHost`, and `matchPort`. One seed document uses
  one of the two styles for every rule it declares, and a rule never mixes them.
  A seed that declares `portalEntries` names them, so its rules reference the
  entry with `entryName` instead of declaring an access. A seed is self-contained:
  a rule never references an entry the same document does not declare, so Hub
  never completes the relationship from stored data, and Hub rejects a document
  that breaks any of these rules before it writes anything.
- The Dashboard rule editor selects an entry when it creates a rule, displays the
  entry while editing, and links to the entry page from the rule detail, which
  names the entry instead of repeating its protocol, host, and port. Portal site,
  rule, and certificate details render their values as text instead of
  input-like boxes, so a read-only field no longer looks editable.
- Portal sites, entries, rules, and certificates carry an `enabled` switch that
  the Dashboard edits and a seed declares as `disabled`, so a seed names only
  the entities it turns off. Hub keeps a disabled entity in its database and
  stops publishing it to Watch, so Portal never sees it: a disabled rule, the
  rules of a disabled entry, the SITE rules of a disabled site, and a disabled
  certificate are all removed from the published configuration. An existing
  database keeps its configuration enabled, a seed that omits the switch stays
  enabled, and a Portal seed entry that declares a field Hub does not name
  (`enabled` included) fails before Hub publishes anything.
- Standalone can serve the in-process Hub's Admin API and Dashboard on a listener
  of its own through `--hub-admin-listen` and `standalone.Option.AdminListen`,
  and the Hub keeps the address in inproc mode for this purpose. The address is
  empty by default, so an in-process Hub that declares none serves no Admin API;
  an address another host can reach exposes configuration writes to it, because
  the Admin API carries no authentication. Every other Hub and Link surface
  stays in-process.
- The Dashboard shows the rules that match the same request.
  `PortalRuleApiService.listConflicts` reports the request, the entry, both
  rules, and which of them Hub publishes, and the rule page marks them with a
  conflict badge next to the rule it names, so an operator sees what Portal
  cannot order on its own and resolves it by disabling a rule, moving it to
  another entry, or changing the mount path of its site. Hub answers from the
  schemas it holds, so the list is current whenever a rule, an entry, or a site
  changes. The rules listed under an entry and the entry or site a rule targets
  also show the switch Hub stores, so a rule that a disabled entity keeps out of
  Portal says so where the operator reads it.

### Changed

- Hub serves the Admin API and the Dashboard on the admin module's own listener
  and no longer publishes the Dashboard through Portal: the `admin` module owns
  `--admin-listen`, which defaults to `127.0.0.1:7099`, the port operators
  reached the Dashboard on before, and a Hub application listens on no HTTP port
  of its own. The listener answers the API on `/api/invoke` and every other path
  from the Dashboard build Hub embeds, so the Dashboard reaches the API on one
  origin and a path the build does not carry answers with the entry document.
  `VINE_HUB_DASHBOARD_DEV_PROXY` (any non-empty value) forwards those paths to
  the Vite server `script/dev-hub-dashboard.sh` starts on `localhost:7098`
  instead, and closing the proxy cancels the requests it forwarded, so a
  development server that does not answer cannot hold the listener open past its
  shutdown deadline. Hub provisions no built-in Dashboard entry, sites, or rules,
  and an upgraded database drops the entities an earlier release stored and the
  entry the access migration left at the access those rules served;
  `--dashboard-url` is gone with them. The listener serves
  cleartext HTTP/1.1 whatever Hub's backend mTLS configuration is: it used to
  demand a certificate the mesh CA issued, which no browser holds, so enabling
  backend mTLS left the Dashboard unreachable, and cleartext HTTP/2 buys nothing
  for a browser, which never speaks it. Hub's Control API, Watch, and MQ keep
  requiring mTLS, and a Go client still reaches the Control API over h2c.

- The Hub and Portal images and the stable manifests follow those listeners: Hub
  serves the Admin API and the Dashboard on `7099` in place of `7075` and
  defaults `VINE_WATCH_LISTEN` and `VINE_SEED_DATA_FILE` in place of the
  deprecated inputs, while the Portal image and manifests stop publishing `7099`
  and the probes that watched it, because Portal serves the access of every
  entry Hub publishes and has no port that always exists.

- A Portal rule owns its entry and nothing else: the rule entity, the rows Hub
  reads and writes, and the rule Hub publishes all take the scheme, host, and
  port from the `portal_entry` the rule belongs to, and the Admin API rule
  creation and update payloads carry no access at all. A seed still declares
  `matchScheme`, `matchHost`, and `matchPort` on a rule, and an Admin call still
  names the entry it joins; the layer that reads the declaration resolves the
  entry. Whether two rules match one request depends on the Web mount paths Hub
  reads once the applications register their schemas, so no write decides it: Hub
  stores what a seed or an Admin call declares and publishes one rule per
  request. Hub keeps the rule whose name sorts first, so the choice never depends
  on the order it applied them, and the rule that lost comes back on its own
  when the winner stops serving the request. A rule that leaves `matchPort`
  unset reports the port Portal serves (`80` or `443`) in Admin API responses
  instead of `0`.

- Upgrading a database groups the stored rule access into entries and leaves the
  rule access columns in place: Hub no longer reads them, keeps them filled with
  the entry a rule belongs to, and removes them in a later release, because
  dropping a column of a database Hub does not own cannot be undone. A Hub that
  predates entries still reads and writes such a database: the switch of a row it
  inserts defaults to published, and a rule it inserts without an entry joins one
  again on the next upgrade. Two stored rules that only differed by an unset port
  can now share an entry and a path, so Hub keeps the rule with the explicit port
  on its path and moves the rule that used the default port to a `/migrated`
  path, logging each move instead of refusing to start on stored data.

- The Portal rule Hub publishes drops the deprecated `matchPathPrefix` and
  `routePathPrefix` fields, and Portal reads the resolved prefixes only, so a
  rule no longer carries the configured prefix beside the effective one. Portal
  has read the resolved prefixes since 0.19.0, so a rolling upgrade is
  unrestricted: a 0.19.0 Portal works against a Hub that publishes only the
  resolved fields, and this Portal works against a 0.19.0 Hub, which publishes
  both. A Portal that predates 0.19.0 reads the removed fields and needs the
  matching Hub, which is why it must upgrade with or before this release.

- Hub's CLI drops the deprecated compatibility inputs: `--redis-listen` /
  `VINE_REDIS_LISTEN`, `--mq-embedded-nats` / `VINE_MQ_EMBEDDED_NATS`, and
  `--mq-external-nats-url` / `VINE_MQ_EXTERNAL_NATS_URL` are gone; Hub uses
  `--watch-listen`, `--mq-mode`, and `--mq-nats-endpoint` only. The seed flags
  drop the redundant `hub` from their names, because they belong to Hub's own
  command: `--seed-data-file`, `--seed-source-file`, and `--seed-vars-file`, with
  `VINE_SEED_DATA_FILE`, `VINE_SEED_SOURCE_FILE`, and `VINE_SEED_VARS_FILE`. A
  business binary that runs the runtime in its own process names the component
  its parameters configure, because it has no serve command to scope them:
  standalone accepts `--hub-no-db`, `--hub-db-sqlite-file`,
  `--hub-db-postgres-url`, `--hub-seed-data-file`, `--hub-seed-source-file`, and
  `--hub-seed-vars-file` under `VINE_HUB_*`, and linked accepts
  `--link-hub-endpoint`, `--link-ingress-listen`, `--link-mtls-ca-file`,
  `--link-mtls-cert-file`, and `--link-mtls-key-file` under `VINE_LINK_*`. The
  Hub validation messages no longer name a flag the caller may not have.

- A Web handler reads the path its Web serves: each Web owns a Gin group under
  its name, so the request it handles drops that name and starts at the mount
  the Web declares, while the `*path` parameter keeps its meaning for an assets
  server that resolves files below the mount. `web.AssetsServer.Routes` also
  answers the mount root, so a mounted Web serves its index instead of
  redirecting to the path the application keeps inside. Regenerate a Web handler
  with the matching compiler and rebuild it: the generated handler embeds the
  assets server by value, delegates `Routes` to it, and lets its context arrive
  per execution, so `Serve` must belong to the registered handler type. A
  handler that read the Web name from `Request.URL.Path` must read it again.

- Vine serves cleartext HTTP/2 through `net/http`'s protocol setting instead of
  the deprecated `golang.org/x/net/http2/h2c` handler: the application HTTP
  server, the Hub Control API, and the Link ingress each answer HTTP/1 and
  unencrypted HTTP/2 on the same address, so no endpoint loses a protocol it
  served. The HTTP/1.1 `Upgrade: h2c` handshake is no longer upgraded, because
  `net/http` accepts unencrypted HTTP/2 by prior knowledge only; a Vine client,
  gateway, or proxy reaches these endpoints with prior knowledge today, and
  every TLS listener is unchanged.

### Removed

- The Dashboard no longer imports a seed document. The Admin API service keeps
  only the `readOnly` method the Dashboard shows in its read-only banner, and the
  page that previewed and applied a YAML update is gone with the API methods
  behind it: a deployment applies its configuration from the seed Hub loads, and
  an operator edits a stored database with the entity pages.

- The admin domain declares no actor and no Web. `vine.hub.admin.AdminActor` and
  `vine.hub.admin.DashboardWeb` existed so Portal could route the Dashboard and
  its services, and `noauth` told that path to call them as an anonymous actor;
  the admin listener resolves no actor, so the schema names neither a Web nor an
  audience and the services declare no auth mode. A Portal site that names one of
  them is refused, because the service allows no audience.

- The `vine dev` command is gone. It bundled Hub, Portal, and Link into the CLI
  process for local application development, but it reached Hub over in-process
  transports and therefore served no Admin API and no front-end asset, and its
  default `--no-db` configuration was read-only: changing a value meant editing
  the seed and restarting a runtime the application does not share. Use
  `app/standalone` to run an application with an in-process Hub, Portal, and
  Link, or run `vine hub serve`, `vine portal serve`, and `vine link serve` and
  connect an application with `app.New` for a real App-to-Link boundary.

## [0.19.0] - 2026-09-16

### Added

- Portal uses a Web's declared mount path as both the match and forwarding
  prefix of rules targeting that site, overriding configured rule prefixes.
  Site and schema changes refresh the effective paths automatically. Dashboard
  shows both fields with the Web path, disables editing, and identifies Web as
  their source. Seed rules can omit both prefixes; existing stored values need
  no migration and apply again if the Web has no mount path. Built-in Dashboard
  access and redirect rules are unchanged. During a rolling upgrade, upgrade
  Hub first and verify that it publishes the resolved rule prefixes before
  upgrading Portal; the new Portal depends on those fields.

### Changed

- The Hub admin API returns field sources with the detail of an entity instead
  of through a separate query, and separates the list payload from the detail
  payload for app configs, Portal sites, rules and certificates. An app config
  detail is selected by key rather than by database id, so the Dashboard can
  show a configuration an application declared but Hub has no value for. The app
  config list carries only the identity of the configuration and its schema
  instead of the configuration JSON and the complete schema.
- The Dashboard seed preview compares every field the seed declares. A Portal
  site whose seed changes its CORS mode or origins now reports those fields as
  changed instead of applying them silently.

## [0.18.0] - 2026-09-15

### Fixed

- Keep the Hub image's legacy watch-listener environment default so existing
  `VINE_REDIS_LISTEN` and `--redis-listen` overrides continue to work. Explicit
  `VINE_WATCH_LISTEN` and `--watch-listen` inputs still take precedence.

- Hub, Link, and Portal identify themselves with the Vine runtime version in
  Rpc metadata, including when embedded in a business application. Identity
  headers always carry a plain semantic version such as `0.17.0`, because the
  vRPC identity format rejects the Go module form `v0.17.0`. Peers that still
  send the module form remain accepted, so mixed-version clusters keep working.

- Application versions are validated as full semantic versions with an optional
  leading `v`, so an incomplete version such as `1.2` or `01.2.3` is rejected
  when the application is created instead of producing an identity header that
  other components cannot read. Before upgrading, replace such historical
  versions with full semantic versions, for example `1.2.0` or `1.2.3`.
  The stricter validation also applies to received application identities.

- Link and Portal recover from a Hub restart that advertises different endpoints
  instead of requiring a restart of their own. Link re-reads Hub information
  when a heartbeat reports that Hub no longer knows the application instance,
  and reconnects the watch, MQ and lock clients only when an advertised endpoint
  actually moved. Re-established watch subscriptions are reconciled, so keys
  that changed while the endpoint was stale are reported. Portal re-reads Hub
  information on a timer, so it notices a moved watch endpoint without a
  restart.

### Added

- Hub tracks running Portal daemons. Portal registers its instance ID and Vine
  runtime version on startup, heartbeats every 10 seconds and unregisters on
  shutdown; Hub drops a Portal instance 30 seconds after its last heartbeat, so a
  terminated Portal stops being reported. The Hub Dashboard lists the registered
  Portal instances next to the application instances. Standalone Portal shares
  Hub's process, so it registers without a heartbeat. Hub forgets Portal
  instances when it restarts and each Portal registers again on its next
  heartbeat. During a rolling upgrade, upgrade Hub before Portal; a new Portal
  continues running against an older Hub, but retries the unavailable Portal
  registry service and logs a warning on each 10-second heartbeat.

- Hub connection information includes its Vine runtime `version`.

- Hub provides an embedded in-memory lease lock service by default. Configure
  `--lock-mode=embedded|redis|disable`; Redis mode requires `--lock-redis-endpoint`,
  which Hub advertises through its connection information. Inproc Hub always uses
  embedded locks. Active locks reject repeated acquisition, including the same token.

- Link exposes lease lock operations through its LockService, routing requests to
  Hub or directly to the advertised external Redis endpoint.
- Applications can inject `core/lock.Locker` for application-scoped locks or
  `core/lock.UniversalLocker` to share locks across applications using the same
  lock backend.

### Changed

- Configure Hub MQ using `--mq-mode=embedded|nats` (default: `embedded`) and
  `--mq-nats-endpoint` (environment: `VINE_MQ_MODE`, `VINE_MQ_NATS_ENDPOINT`).
  Embedded mode rejects an endpoint; nats mode requires one. The published
  `mq-embedded-nats` and `mq-external-nats-url` inputs remain accepted at the CLI
  boundary with a deprecation warning; explicit new inputs take precedence.

- Hub MQ information explicitly reports `mqEmbedded`, `mqNatsPort`, and
  `mqNatsEndpoint`. Link prefers these fields while retaining compatibility
  with `natsPort` and `mqEndpoint` from older Hubs.

- Configure the Hub watch listener with `--watch-listen` or `VINE_WATCH_LISTEN`.
  The deprecated `--redis-listen` and `VINE_REDIS_LISTEN` inputs remain accepted
  with a warning; explicit watch inputs take precedence.

- Hub connection information now advertises `watchPort` for configuration and
  service discovery. Link and Portal prefer it and fall back to `redisPort`
  when connecting to older Hubs. Hub retains the deprecated `redisPort` field
  for existing clients.

## [0.17.0] - 2026-09-14

### Fixed

- Prefer Portal TLS certificates within their validity period when selecting
  among matching certificates.

- Accept nil values for nullable Task arguments, including strings, lists, and
  maps, during launch and execution. Preserve null versus empty collections
  while continuing to reject a nil argument object.

### Changed

- Remove Rpc `MethodSpec.ValidateArguments` / `ValidateResult` callbacks and
  their `MethodInfo` methods. Supported skelc versions no longer generate these
  hooks; request decoding and argument/result cloning remain unchanged.

- Require Vine v0.15.7 or later as the database upgrade baseline. Remove old
  Portal rule column renaming, route-path column migration, and Portal site
  CORS column migration. Start older
  databases with v0.15.7 first to complete migration before upgrading.

- Require contracts generated by skelc v0.17.1 or later. Regenerate older
  contracts before upgrading. Remove legacy null-collection encoding, Rpc
  `arg:"n"` tags, `skel.PermissionCode` and `TypeKindSkelPermissionCode`, and
  implicit permission-check parameter names. Manual contracts must use
  `skel:"index(n)"`, string permission codes, and explicit `CodeArgumentName`.

- Hub seed inputs use `SeedHubData`, `SeedHubSource`, and their `File` forms,
  plus `SeedHubVarsFile`. CLI flags and environment variables use
  `seed-hub-{data,source,vars}-file` and `VINE_SEED_HUB_{DATA,SOURCE,VARS}_FILE`.
  All old seed input names are removed, including `--seed-yaml-file`,
  `VINE_SEED_YAML_FILE`, and the `SeedYAMLFile` Go option; update callers to
  the corresponding Hub data names.

- Hub seed is applied only once, as recorded in database metadata. Later starts
  skip seed, variable, and source files entirely. Removed the per-item `override`
  flag; use Hub configuration updates for persistent databases. No-db mode
  continues to seed its fresh in-memory store on every start.

### Added

- Field sources retain the original field template and resolved variable
  bindings, including substitution paths and whether defaults were used. Hub
  exposes these records to Dashboard comments and tooltips; editing a field
  clears its obsolete template and bindings.

- Seed deployment variables and optional field source maps through `--seed-hub-vars-file`
  and `--seed-hub-source-file`. Standalone can embed seed and source maps together;
  variables are always supplied by file. Hub stores
  field origins with configuration records and exposes them in the Dashboard.
  SQLite/PostgreSQL store field sources in a separate `field_source` table keyed by entity kind and ID.
- Nested camelCase variable paths (`${database.port}`) and missing-key defaults
  (`${database.port:5432}`). Registered `app.Vars` schemas validate referenced
  variables, and registered config schemas validate whole-object substitutions.
  Explicit null and zero values do not select defaults; unused variables are
  not required and extra object fields are ignored.

## [0.16.0] - 2026-09-13

### Added

- `--no-db` for Hub, standalone, and `vine dev`: initialize configuration from
  seed without a persistent database. App configs, Portal sites, rules, and
  certificates become read-only, with corresponding Dashboard guidance.
- Unified JSON5/YAML configuration editor with type-aware controls and validation.
- Enum keys and values in configuration maps.
- Structured YAML app config seed values; existing JSON string values remain supported.
- Standalone `Option.SeedYAML` for embedded seed content, mutually exclusive with
  `SeedYAMLFile`.

### Changed

- Hub, standalone, and `vine dev` default to `--no-db` when no database is
  specified and require a seed source. Update that source and restart to apply
  changes; select SQLite/PostgreSQL explicitly to retain writable persistence.
- YAML seeds and editing reject anchors, aliases, merge keys, numeric separators,
  non-decimal bases, scientific notation, and ambiguous leading zeros. Expand
  references and use ordinary decimal numbers when migrating existing seeds.

### Fixed

- Prevent unsafe integer saves and improve configuration validation errors.

## [0.15.8] - 2026-09-13

### Fixed

- Release archives embed the exact tagged Go module version and clean source
  revision, instead of an untagged pseudo-version.

- Embed the IANA timezone database in the Vine binary so cron expressions with
  `CRON_TZ`, such as `CRON_TZ=Asia/Shanghai 0 1 * * *`, and database timestamp
  scanning resolve named locations inside the Hub, Link, and Portal images,
  which do not ship a system tzdata package.

## [0.15.7] - 2026-09-09

### Added

- Add `ApplicationSpec.InitHooks` with injected callbacks for `BeforeAppStart`,
  `AfterAppStart`, `BeforeAppStop`, and `AfterAppStop`, without a dedicated
  module or component. App callbacks surround the component and module lifecycle;
  `BeforeAppStart` may return an error to abort startup.

## [0.15.6] - 2026-09-09

### Added

- Add `rpc.WithDestination(appName)` to route backend Rpc calls only to
  instances of the named application, with independent round-robin selection.
  The name must be non-empty; an unavailable destination returns
  `ServiceUnavailable` without falling back to another application.
- Carry the destination as a private App-to-Link extension in `vrpc-options`.
  Link consumes it and forwards other options; Portal strips unknown options.
  Upgrade Link before using the option, since older versions do not support it.

## [0.15.5] - 2026-09-09

### Changed

- Migrate internal Hub Admin services to explicit API contracts and update the
  bundled Dashboard together. Existing application contracts remain supported.
- Generate Vine contracts with skelc v0.18.1 in strict mode. Application control
  services remain backend public services.
- Show API badges in Hub service lists, details, and debug selectors. Hub Debug
  retains direct invocation with supplied Actor identity and explains that it
  skips Portal authentication and admission checks.
- Upgrade `go.yorun.ai/vrpc` to v0.12.0.

## [0.15.4] - 2026-09-09

### Upgrade notes

- Upgrade Hub, Link, Portal, and application Vine dependencies before deploying
  contracts that mark services as API. Existing generated contracts remain
  supported, including legacy services with client rules.

### Added

- Add `rpc.Client.InvokeAs[T]` for typed results with the existing invocation options and error behavior.

### Changed

- Reuse scalar types from `go.yorun.ai/vrpc/skel` v0.11.0 through the existing Skel API.
- Restrict explicit API services to Portal calls: publish client-facing schemas to Portal and reject backend API calls at Link. Legacy services with client rules retain both paths.
- Reuse the HTTP transport from `go.yorun.ai/vrpc` for request/response envelopes, protocol helpers and round-trip handling while retaining Vine schema encoding and error mapping.
- Refresh generated contracts with skelc v0.17.1 and update the third-party license inventory.

## [0.15.3] - 2026-09-08

### Changed

- Update Go runtime dependencies, including SQLite, PostgreSQL, NATS, Redis,
  CBOR, compression, CLI parsing, and networking libraries, and refresh the
  bundled third-party license inventory.

## [0.15.2] - 2026-09-08

### Upgrade notes

- Upgrade Portal before sending requests that omit optional credential fields.
  Generate nullable credentials with skelc v0.17.1 or later. Required fields
  and explicitly supplied optional fields must be non-empty; requests containing
  an empty credential value are now rejected.
- Hub bundles the matching Dashboard assets. Custom Admin clients should
  regenerate their contracts for display fields changing from nullable strings
  to strings; absent display values are now empty strings.

### Changed

- Hub Admin schema display strings now return an empty string instead of null
  when absent. This includes descriptions, deprecation reasons, examples,
  Actor identifier fields, access methods, and permission codes. Optional update
  and debug-request parameters are unchanged.

### Fixed

- Hub SQLite startup no longer mistakes current Portal rule column names for
  legacy columns during schema migration.

### Added

- Portal authentication accepts omitted nullable credential fields. Required
  fields and any supplied optional fields must contain non-empty values; at
  least one credential value is required. Regenerate actor schemas with
  skelc v0.17.1 or later to use `string?` credential declarations.

- Hub Dashboard Actor details show the authentication realm and Info identifier
  field. Embedded Dashboard assets include the updated Admin contracts.
- `vstring.Optional` converts an empty string to nil and preserves non-empty
  strings, including whitespace, as pointers.

## [0.15.1] - 2026-09-07

### Upgrade notes

- The minimum supported skelc version remains v0.14.0. Using `@identifier`
  requires a matching skelc release and regenerated actor Info types and schemas.
- Upgrade forwarding runtimes together when relying on actor identity
  propagation. Receivers use the transmitted realm and identifier; headers
  without those fields retain empty values.

- Internal App, Link, and Hub contracts are now generated with skelc v0.16.0.
  Nil collections use empty arrays/maps on JSON and CBOR boundaries, and
  generated collection non-null validation is removed. Clients consuming these
  infrastructure APIs must accept the current collection representation.

### Changed

- Regenerate built-in contracts with skelc v0.16.0 while retaining the minimum
  supported business-contract compiler version at v0.14.0.

### Added

- Add `Actor.Realm()` and `Actor.Identifier()`, schema-driven identity extraction in Portal and Hub debug calls, tag-based identity extraction for `NewAuthenticatedActor(info)` without floating-point conversion, and identity propagation.

### Fixed

- Preserve backend error reasons in Portal Rpc responses when authentication,
  actor permission service calls, or resource permission checks fail.

## [0.15.0] - 2026-09-07

### Upgrade notes

- Upgrade Hub and Portal together: Portal rule fields changed in both the Admin
  API and Redis. Update custom Admin clients to the new `match*` / `route*`
  fields. Existing application binaries do not need to be rebuilt for this
  infrastructure upgrade.
- Back up the Hub database before upgrading. Hub automatically renames legacy
  rule columns and adds the route path prefix column; reverting only the Hub
  binary does not reverse this migration. Do not run old and new Hub versions
  against the same database.
- Legacy rule YAML remains accepted with warnings, but a single rule must not
  mix legacy and current field names. Stricter validation may reject previously
  accepted inputs when they are saved or imported again.
- Applications that upgrade their Vine dependency must review configuration
  values that intentionally contain leading or trailing whitespace. Use
  `skel:"noTrim"` on those config fields; `sensitive` alone does not preserve
  whitespace. The `.skel` annotation and generator support are not included.
- Upgrade Portal before publishing schemas with a custom permission code
  argument name. Existing schemas continue to use `code`, and existing
  generated argument tags remain supported.
- Update deployment scripts that reference `examples/k8s` to use `deploy/k8s`.

### Added

- Read comma-separated `skel` struct tag attributes: config fields can use
  `noTrim` to preserve string whitespace, including nullable and collection
  values; Rpc argument fields can use `index(n)` in place of `arg:"n"`.
  Legacy argument tags remain supported, and conflicting or invalid indexes
  fail registration. `sensitive` continues to redact when combined with either
  attribute, including values with custom JSON marshalers. Upgrade Vine before
  generating combined tags; Skel syntax and generator support are separate work.

- Added `skel.PermCheckInvocation.CodeArgumentName` so Portal can inject a
  resource permission code into a schema-selected argument. An omitted or empty
  name retains the legacy `code` argument; custom names allow business arguments
  named `code` without overwriting the injected permission code. Upgrade Portal
  before publishing schemas that use a custom name.

- Add `vstring.TrimSpacePtr` for nil-safe string trimming and
  `vstring.FirstNonBlank` for selecting the first trimmed non-blank value.

- Infer PostgreSQL UUID and SQLite TEXT columns for untagged `uuid.UUID` and
  `*uuid.UUID` fields on RDB connections, preserving explicit type/serializer tags.

- Add `rdb.UModel` and `rdb.UDeletableModel` with automatically generated UUIDv7
  primary keys using Go’s `uuid.UUID` (PostgreSQL `uuid`, SQLite `TEXT`), sharing the existing database, DAO, and query implementation.
  Model constraints use a marker method instead of unused integer ID accessors;
  existing integer-key models and storage remain unchanged.
- Generate UUID primary keys in a GORM create callback before user hooks, without
  requiring models to chain an embedded BeforeCreate method.
- DAO queries normalize UUID primary-key shorthand, map conditions, and UUID
  lists before GORM parses conditions, without mutating caller arguments.
- UUID serialization supports nullable `*uuid.UUID` fields, preserving the
  distinction between SQL NULL and the zero UUID.
- RDB connections automatically bind Go `uuid.UUID` parameters for direct and
  prepared SQL, including transactions and UUID lists expanded by GORM.

- Export `app.ManagedComponent`, `BaseManagedComponent`, `ComponentManager`,
  `BaseComponentManager`, and `ComponentLifecycle` for external component
  implementations. Internal `FrameworkComponent` names are now `ManagedComponent`;
  existing Redis and RDB embedding APIs retain their behavior.

- Public DI bindings support `WithDependencies` to declare additional dependencies
  and run a callback before the constructed instance is returned to consumers.

- Portal SITE entry rules support `routePathPrefix` to replace the matched path
  prefix before forwarding. Empty values retain existing behavior; Hub migrates
  existing rule tables automatically. Upgrade Portal before enabling non-empty
  target paths.

### Changed

- Breaking: configuration reads now trim leading and trailing Unicode whitespace
  from string fields, nullable strings, list elements, and map values for both
  lifecycles. Map keys, JSON contents, and named scalars are preserved. Review
  existing whitespace-sensitive values before upgrading; config fields can opt
  out with `skel:"noTrim"`.

- Upgrade GORM from v1.31.1 to v1.31.2.

- Configuration versions now advance only when values change. Certificate issuer,
  domains, and validity dates are derived from certificate content across the
  Admin API, startup seeds, and Dashboard imports.
- Configuration, site, rule, and certificate inputs are validated consistently
  across the Admin API and YAML imports. Imports validate all supplied items
  before writing and reject replacements of built-in Dashboard sites and rules.

- Portal rules use flat `match*` and `route*` fields across Go, Admin API, Redis, Dashboard, and YAML. Existing database columns are migrated. Legacy YAML fields remain supported with warnings; mixing legacy and new fields in one rule is rejected. Upgrade Hub and Portal together and regenerate Admin clients.

- Moved Kubernetes manifests from `examples/k8s` to `deploy/k8s`, with a
  version-pinned stable default and composable backend mTLS configuration
- Build and publish release binaries and container images in parallel after
  shared release validation
- Consolidated PR and main checks into one required CI gate, with path-selected
  Dashboard, Hub image, and workflow checks; main retains full race/shuffle checks
- Require successful main CI for the exact release commit, verify release
  archives and public multi-platform images before promoting `latest`, and
  support independent binary/image recovery without overwriting binary assets
- Isolate main CI runs by commit, serialize cross-version `latest` promotion,
  and add bounded transient retries and clearer release validation diagnostics
- Delegate dependency vulnerability monitoring and security updates to
  Dependabot instead of running `pnpm audit` and `govulncheck` in CI;
  retain secret scanning and third-party license checks

### Fixed

- Complete managed component manager initialization before injecting the component
  into consumers, including dependencies of other managers. Initialization no longer
  requires dependency-first component registration; lifecycle hook order is unchanged.

- Fixed release image metadata extraction from a detached checkout and added
  image-only publication for existing releases without overwriting binary assets

## [0.14.1] - 2026-09-04

### Changed

- Moved Hub, Link, and Portal image publication to GHCR under `ghcr.io/yorun-ai`.
  Images are published by the Release workflow after release binaries succeed,
  rather than on tag pushes; prereleases and older release rebuilds do not
  replace the `latest` image tag

## [0.14.0] - 2026-09-04

### Added

- `redis.Lock.TryUnlock()` for atomically checking local lock availability and
  attempting a token-checked Redis release, returning `false` for an unavailable
  or no-longer-owned lock while retaining fail-fast Redis command errors
- Added multi-stage Hub, Link, and Portal container image builds together with
  Kubernetes base manifests and an optional mTLS overlay; release tags publish
  all three images for Linux AMD64 and ARM64; Hub deployments must explicitly
  select exactly one of SQLite or PostgreSQL and one of embedded or external
  NATS

### Changed

- Raised the minimum Go version to 1.27.0, configured CI checks to follow the
  latest Go 1.27 patch, and pinned release binaries to Go 1.27.1
- Darwin release binaries now require macOS 13 or later, following Go 1.27's
  raised minimum deployment target for macOS
- Migrated Vine's JSON encoding, decoding, validation, formatting, and redaction
  to Go 1.27's stable `encoding/json/v2` and `encoding/json/jsontext` APIs,
  including their stricter handling of malformed and ambiguous JSON
- Changed the default `vcode` JSON and CBOR profiles to encode nil slices and
  maps as empty arrays and maps; supported schemas generated with skelc v0.14.x
  automatically retain the legacy `null` representation, while schemas
  generated with skelc v0.15.0 or later use the current behavior consistently
  across Rpc, Event, and Task
- Raised the minimum supported skelc version from v0.9.0 to v0.14.0 and
  regenerated Vine's built-in contracts with skelc v0.14.1
- Replaced Vine's direct use of `github.com/google/uuid` with Go 1.27's
  standard-library `uuid` package; `skel.NewUUID` now accepts the
  standard-library UUID type
- Migrated HTTP integration tests to Go 1.27's test-owned
  `httptest.NewTestServer` lifecycle while retaining loopback networking where
  reverse proxies, h2c transports, or connection upgrades require real sockets
- Applied a shared limit of 128 header values to application, Hub control,
  Link ingress, and Portal entry HTTP servers using Go 1.27's
  `http.Server.MaxHeaderValueCount`
- Adopted standard-library helpers available under the Go 1.27 baseline,
  including `strings.CutLast`, `strings.SplitSeq`, typed atomics,
  `sync.WaitGroup.Go`, `maps.Copy`, `min`, `slices.Contains`,
  `slices.Backward`, and `errors.AsType`, where they simplify parsing,
  concurrency lifecycles, collection operations, bounds, error inspection,
  test counters, and reverse-order cleanup;
  reflection code now uses type iterators, `reflect.Pointer`, and
  `reflect.TypeFor` where the type is static, and remaining `interface{}`
  spellings now use `any`; removed the redundant internal `PointerTo` helper
- Adopted Go 1.27 promoted-field composite literals, replaced the remaining
  `golang.org/x/exp/constraints` usage with standard-library `cmp.Ordered`, and
  removed redundant URL copies after `http.Request.Clone`
- Added isolated Go 1.27 `goroutineleak` profile checks for application HTTP,
  in-process Rpc and Web, scheduler, and Redis lock lifecycle tests
- Added low-cardinality application and Skel labels to Rpc, Event, and Task
  execution so Go 1.27 tracebacks and pprof profiles identify active handlers
- Replaced the package-level `testkit.NewClient`, `testkit.NewClientER`, and
  `redis.NewCache` functions with the generic methods `Execution.NewClient`,
  `Execution.NewClientER`, and `Redis.NewCache`, and simplified application
  construction through the generic process guard
- Reworked timer-, cancellation-, scheduler-, lock-, HTTP shutdown-, Link
  dispatch concurrency-, and in-process transport tests around Go 1.27
  `testing/synctest`, replacing wall-clock polling with deterministic
  synchronization, randomized test ordering, and tighter global state and
  in-process endpoint cleanup
- Made the default repository-wide test suite cache-friendly, moved targeted
  order randomization and goroutine lifecycle checks into a parallel CI job,
  and split full vet and module checks into their own parallel static-analysis
  job; added composable affected-area quick-test groups for local iteration,
  while main-branch CI retains full-suite shuffled execution
- Made Rpc, Web, and Link ingress in-process endpoint registries concurrency
  safe and lifecycle-owned through idempotent registration cleanup functions
- Added independently instantiable registries for domain schemas, configuration,
  actors, Rpc, events, tasks, and Web contracts while retaining the existing
  process-wide registration functions as default-registry facades
- Encapsulated the permanent process-wide application type and name creation
  guards with concurrent creation protection and failed-construction rollback

### Removed

- Removed serialization-based in-process Rpc cloning for service specs without
  generated clone hooks; methods with arguments or results must now provide the
  corresponding clone hook

### Fixed

- In-process Web round trips now reject already-canceled requests before
  invoking handlers and prefer cancellation when a response becomes ready at
  the same time
- Hub Dashboard copy actions now fall back to a temporary text area when the
  Clipboard API is unavailable or denied, including when serving the Dashboard
  over plain HTTP
- Removed the duplicate source field from standard-library JSON log records
  exposed by strict JSON v2 decoding
- Bounded encoded Rpc request bodies to 32 MiB and Rpc response bodies to
  128 MiB across application decoding, Link and Portal forwarding, Portal
  access-service calls, and Hub Service Debug, preventing unbounded buffering
  without affecting generic Web, SSE, or WebSocket streaming
- Redis locks now apply the existing infrastructure fail-fast policy when
  `Unlock()` cannot execute its Redis command or finds that its token no longer
  owns the lock; background refresh failures retain their causes on the lock
  context and mark the lock broken without panicking from the refresh goroutine

### Upgrade Notes

- Upgrade the build toolchain to Go 1.27.0 or later. Prebuilt Darwin binaries
  require macOS 13 or later.
- Replace `github.com/google/uuid.UUID` values passed to `skel.NewUUID` with Go's
  standard-library `uuid.UUID` type.
- Replace the removed package-level `testkit.NewClient`, `testkit.NewClientER`,
  and `redis.NewCache` calls with `Execution.NewClient`, `Execution.NewClientER`,
  and `Redis.NewCache` respectively.
- Regenerate Rpc contracts with skelc v0.14.0 or later so methods with arguments
  or results provide the required in-process clone hooks. Manually constructed
  `MethodSpec` values must set `CloneArguments` and `CloneResult` when their
  corresponding types are present.
- Use skelc v0.14.0 or later when regenerating contracts. Existing contracts
  generated with skelc v0.14.x remain wire-compatible through Vine's temporary
  schema-aware JSON and CBOR compatibility profile; regenerate contracts made
  by older skelc versions before upgrading Vine.
- JSON inputs containing duplicate object member names or invalid UTF-8 are now
  rejected by the stricter JSON v2 decoder; update producers that emit either
  form before upgrading.
- Direct users of `vcode` that depend on nil slices or maps encoding as `null`
  must select that behavior explicitly; the default representation is now
  `[]` or `{}`.

## [0.13.2] - 2026-08-20

### Changed

- Clarified that in-process Rpc guarantees request and result value isolation,
  not JSON/CBOR encoding, normalization, custom marshaling, or codec failure
  equivalence with network transports
- Raised the minimum Go toolchain to 1.26.6 to include the latest standard
  library security fixes

### Fixed

- Hub Service Debug now keeps the forwarding context alive until a remote Link
  response body is consumed, preventing independently linked H2C calls from
  failing with `context canceled`
- Link Rpc proxy forwarding now preserves the original response body so callers
  close the network body after buffering its contents
- Portal public entries now bound request-header processing, idle connections,
  and header size without imposing global read or write timeouts on streaming
  Web traffic

## [0.13.1] - 2026-08-14

### Changed

- Reduced successful in-process Rpc allocation and latency overhead by lazily
  building server log metadata and reusing the immutable OK error value
- Added optional generated request and result clone hooks for in-process Rpc,
  while retaining serialization-based cloning for older generated service specs

## [0.13.0] - 2026-08-13

### Changed

- The embedded Hub Dashboard now uses the current Vine branding and visual
  palette, with refreshed audited frontend dependencies
- Embedded NATS now provisions the Event and Task JetStream streams with memory
  storage, while Vine clients no longer select stream or consumer storage and
  require external NATS deployments to pre-provision both streams

### Upgrade notes

- External NATS deployments must create `VINE_EVENTS` for `event.>` with
  interest retention and `VINE_TASKS` for `task.>` with work-queue retention
  before starting Hub or Link; the deployment owns each stream's storage policy

## [0.12.0] - 2026-08-03

### Added

- Backend mTLS for Hub, Link, and Portal using exact SPIFFE X.509-SVID
  identities, including protected Hub Control/Admin APIs, embedded Redis and
  NATS, Link ingress, authenticated Redis role binding, and plaintext downgrade
  rejection for discovered backend endpoints
- Process-local temporary self-signed HTTPS certificates for Portal entries
  without a configured public certificate when backend mTLS is enabled, while
  preserving configured certificate precedence
- `app.NewBundled(...)` for running multiple applications in one lifecycle
  while they connect to an external Link
- `app/linked.Option` certificate fields and matching `--mtls-*-file` flags for
  authenticating an in-process Link to an mTLS-enabled external Hub

### Changed

- Hub now isolates the Link/Portal Control API from Dashboard admin Rpc
  and Web handlers on separate listeners; `--control-listen` defaults to the
  existing `127.0.0.1:7071`, while `--admin-listen` defaults to
  `127.0.0.1:7075`; Hub Redis remains on `127.0.0.1:7072`; the former Hub
  `--api-listen` flag and
  `VINE_API_LISTEN` environment variable have been removed
- Hub Skel contracts are split into the `vine.hub.control` domain for
  Link/Portal traffic and the `vine.hub.admin` domain for Dashboard
  administration; generated Go and TypeScript packages now use matching
  `skeled/control` and `skeled/admin` directories, and Hub Rpc service
  implementations are separated under `impl/control` and `impl/admin`
- Link continues to allow a non-loopback App API listener for unusual
  deployments, but now logs a warning because cross-host App-to-Link traffic is
  unauthenticated h2c and is not the expected sidecar topology
- The English and Simplified Chinese READMEs now provide a complete runtime
  architecture, deployment-mode comparison, CLI guide, public package map,
  ecosystem overview, and production boundary summary
- Release builds now require a dated `CHANGELOG.md` heading matching the
  release tag before producing or uploading binaries

### Fixed

- Redis locks now reject non-positive timeouts, bound refresh commands
  and retries to the remaining lease, and stop immediately after ownership is
  lost
- Redis snapshot subscriptions now hold events behind a publication barrier
  until Link and Portal install the corresponding snapshot, preventing stale
  local state from surviving the initialization window
- Link configuration and RpcProxy state, together with Hub Syncer caches, now
  remain protected from concurrent map access and mutable state escaping its
  lock
- Hub Scheduler jobs now contain background panics and transient NATS errors,
  preserve the last valid schedule after an invalid refresh, and wait for the
  refresh loop and in-flight jobs during shutdown
- HTTP servers now force-close active connections after graceful shutdown times
  out, and failed embedded NATS startup removes its temporary JetStream store
  and shuts down any partially started server

### Upgrade notes

- Hub Skel names have moved from `vine.hub.*` to either
  `vine.hub.control.*` or `vine.hub.admin.*`. Clients using generated Hub
  contracts must regenerate or update their imports and service paths.
- Deployments using the former Hub `--api-listen` flag or `VINE_API_LISTEN`
  variable must configure the Control and Admin listeners separately.
- Linked applications that connect to an mTLS-enabled Hub must configure the
  Link identity through `linked.Option.MTLSCAFile`, `MTLSCertFile`, and
  `MTLSKeyFile`, or through the matching CLI flags and environment variables.
- Applications creating fixed Redis locks must provide a positive timeout;
  zero and negative values are rejected so every lock key has a lease.

## [0.11.0] - 2026-08-02

### Added

- `vine dev` for running Hub and Portal in process while keeping a network Link
  API available to separately running business applications
- Automatic temporary SQLite storage for `vine dev` when no database is
  configured, with cleanup after graceful shutdown

### Changed

- The embedded Hub Redis server now rejects anonymous data commands and uses
  separate `vine.hub`, `vine.link`, and `vine.portal` users with least-privilege
  command, key, scan, and subscription ACLs
- Graceful shutdown now runs on the caller goroutine so lifecycle hook panics
  are visible to the lifecycle owner
- Link unregistration failures are logged while local shutdown cleanup
  continues on a best-effort basis
- Embedded JetStream temporary storage now uses the operating system's selected
  temporary directory instead of a hard-coded `/tmp` base
- The required CI gate now aggregates the full test, race, security, license,
  and Dashboard checks under a stable check name

### Upgrade notes

- Custom clients that connect directly to the embedded Hub Redis endpoint must
  authenticate with an allowed Vine Redis user before issuing data commands.
  Built-in Hub, Link, and Portal clients already follow the new protocol.
- `vine.link` and `vine.portal` currently use empty passwords only to select
  their ACL roles. This does not authenticate the caller, so the Redis endpoint
  must remain on a trusted network until component transport authentication is
  implemented.
- `StopGracefully()` keeps its existing public signature and timeout ownership,
  but a panic raised by a lifecycle hook now propagates on the calling
  goroutine.

## [0.10.1] - 2026-07-29

### Added

- Deprecated status and reason metadata in Vine schemas, Hub APIs, and the Hub
  Dashboard

### Changed

- Documentation links now target the public Vine site and its English and
  Simplified Chinese locale paths
- UUID map keys have explicit JSON and CBOR compatibility coverage for Skel
  code generation

## [0.10.0] - 2026-07-26

### Added

- Structured sensitive-data redaction for Rpc, Event, and Task lifecycle logs,
  including Skel metadata and bounded binary summaries
- Rpc, Event, and Task invocation logs with application and subsystem log-level
  controls

### Changed

- Error and panic stack capture now preserves the most relevant originating
  stack, and framework logger names use consistent `vine:core` and `vine:infra`
  prefixes

### Fixed

- Container methods are resolved on the actual target instance type
- Release binaries are built directly from the checked-out release tag

## [0.9.3] - 2026-07-22

### Fixed

- Invalid credentials now map to an unauthorized response
- Raised system errors preserve their original stacks
- Web errors map to the corresponding HTTP status
- Dependencies with known vulnerabilities were updated

## [0.9.2] - 2026-07-21

### Fixed

- Internal runtime suffixes are no longer exposed in Rpc server identity
  headers

## [0.9.1] - 2026-07-21

### Added

- Automated publication of Vine CLI binaries for macOS and Linux on amd64 and
  arm64

### Changed

- The Go toolchain baseline is Go 1.26.5 or later

### Fixed

- Long-lived Web upgrade streams use traffic-aware idle timeouts

## [0.9.0] - 2026-07-21

Initial public release.

### Included

- Application, component, and module lifecycle management
- Type-based dependency injection and execution scopes
- Rpc, Web, Event, Task, configuration, Redis, and relational database support
- Standalone, linked, and separated Hub, Link, Portal deployment modes
- Skel-powered Go and TypeScript contracts

[Unreleased]: https://github.com/yorun-ai/vine/compare/v0.35.2...HEAD
[0.35.2]: https://github.com/yorun-ai/vine/compare/v0.35.1...v0.35.2
[0.35.1]: https://github.com/yorun-ai/vine/compare/v0.35.0...v0.35.1
[0.35.0]: https://github.com/yorun-ai/vine/compare/v0.34.0...v0.35.0
[0.34.0]: https://github.com/yorun-ai/vine/compare/v0.33.0...v0.34.0
[0.33.0]: https://github.com/yorun-ai/vine/compare/v0.32.6...v0.33.0
[0.32.6]: https://github.com/yorun-ai/vine/compare/v0.32.5...v0.32.6
[0.32.5]: https://github.com/yorun-ai/vine/compare/v0.32.4...v0.32.5
[0.32.4]: https://github.com/yorun-ai/vine/compare/v0.32.3...v0.32.4
[0.32.3]: https://github.com/yorun-ai/vine/compare/v0.32.2...v0.32.3
[0.32.2]: https://github.com/yorun-ai/vine/compare/v0.32.1...v0.32.2
[0.32.1]: https://github.com/yorun-ai/vine/compare/v0.32.0...v0.32.1
[0.32.0]: https://github.com/yorun-ai/vine/compare/v0.31.2...v0.32.0
[0.31.2]: https://github.com/yorun-ai/vine/compare/v0.31.1...v0.31.2
[0.31.1]: https://github.com/yorun-ai/vine/compare/v0.31.0...v0.31.1
[0.31.0]: https://github.com/yorun-ai/vine/compare/v0.30.0...v0.31.0
[0.30.0]: https://github.com/yorun-ai/vine/compare/v0.29.0...v0.30.0
[0.29.0]: https://github.com/yorun-ai/vine/compare/v0.28.1...v0.29.0
[0.28.1]: https://github.com/yorun-ai/vine/compare/v0.28.0...v0.28.1
[0.28.0]: https://github.com/yorun-ai/vine/compare/v0.27.0...v0.28.0
[0.27.0]: https://github.com/yorun-ai/vine/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/yorun-ai/vine/compare/v0.25.1...v0.26.0
[0.25.1]: https://github.com/yorun-ai/vine/compare/v0.25.0...v0.25.1
[0.25.0]: https://github.com/yorun-ai/vine/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/yorun-ai/vine/compare/v0.23.2...v0.24.0
[0.23.2]: https://github.com/yorun-ai/vine/compare/v0.23.1...v0.23.2
[0.23.1]: https://github.com/yorun-ai/vine/compare/v0.23.0...v0.23.1
[0.23.0]: https://github.com/yorun-ai/vine/compare/v0.22.3...v0.23.0
[0.22.3]: https://github.com/yorun-ai/vine/compare/v0.22.2...v0.22.3
[0.22.2]: https://github.com/yorun-ai/vine/compare/v0.22.1...v0.22.2
[0.22.1]: https://github.com/yorun-ai/vine/compare/v0.22.0...v0.22.1
[0.22.0]: https://github.com/yorun-ai/vine/compare/v0.21.5...v0.22.0
[0.21.5]: https://github.com/yorun-ai/vine/compare/v0.21.4...v0.21.5
[0.21.4]: https://github.com/yorun-ai/vine/compare/v0.21.3...v0.21.4
[0.21.3]: https://github.com/yorun-ai/vine/compare/v0.21.2...v0.21.3
[0.21.2]: https://github.com/yorun-ai/vine/compare/v0.21.1...v0.21.2
