# PressFleet MVP Roadmap

This roadmap breaks the design in [pressfleet_architecture_and_implementation_document.md](pressfleet_architecture_and_implementation_document.md) into milestones and issues.
Live status is tracked in the [PressFleet MVP project](https://github.com/users/rchouinard/projects/3); GitHub is the source of truth, and this file is a snapshot of the original plan (2026-09-26), updated when decisions add or change issues.

## Conventions

- **Milestones** map to the implementation phases in design doc §8. Each ends with an integration-test issue that automates its "done when" criteria.
- **Priority:** P0 = critical path for the milestone, P1 = required for MVP, P2 = optional / nice to have.
- **Size:** S ≈ ≤1 day, M ≈ 2–3 days, L ≈ ~1 week, XL = break down before starting.
- **Labels:** `area:*` for subsystem, `type:feature|chore|decision|test|docs` for kind of work, `post-mvp` for deferred items.
- **Decisions:** `type:decision` issues come from the design doc's open questions (§9). Resolve them before starting the work they block.
- **Dependencies:** each issue lists its prerequisites under "Depends on" and links them as GitHub "blocked by" relationships.

## Milestones

### M1: Core Engine & Compose Driver

Goal: the control plane can provision and tear down isolated WordPress sites through the API using the Compose driver.

Done when: a site can be created in a client group via the API, reached over HTTP on the host, and deleted with no leftover containers, networks, volumes, or database, and two sites cannot reach each other over the network. (Design doc §8 Phase 1)

| # | Issue | Priority | Size | Depends on |
| --- | --- | --- | --- | --- |
| [#1](https://github.com/rchouinard/pressfleet/issues/1) | Scaffold monorepo layout, MIT license, and Go module | P0 | S | — |
| [#2](https://github.com/rchouinard/pressfleet/issues/2) | GitHub Actions CI: lint, test, and build | P0 | S | #1 |
| [#3](https://github.com/rchouinard/pressfleet/issues/3) | Define core adapter interfaces and domain types | P0 | S | #1 |
| [#4](https://github.com/rchouinard/pressfleet/issues/4) | Control plane binary skeleton: CLI commands and configuration | P0 | S | #1 |
| [#5](https://github.com/rchouinard/pressfleet/issues/5) | Control plane database layer (SQLite + PostgreSQL) with migrations | P0 | L | #4, #2 |
| [#6](https://github.com/rchouinard/pressfleet/issues/6) | Secrets encryption with the platform master key | P0 | M | #5 |
| [#7](https://github.com/rchouinard/pressfleet/issues/7) | Platform services Compose project | P0 | M | #4 |
| [#8](https://github.com/rchouinard/pressfleet/issues/8) | `pressfleet init`: install configuration and master key generation | P0 | M | #6, #7 |
| [#9](https://github.com/rchouinard/pressfleet/issues/9) | `pressfleet doctor` host preflight checks | P0 | M | #4 |
| [#10](https://github.com/rchouinard/pressfleet/issues/10) | ~~Decision: user roles beyond full access?~~ Resolved | P1 | S | — |
| [#11](https://github.com/rchouinard/pressfleet/issues/11) | Initial OpenAPI 3.1 spec and Go server code generation | P0 | M | #1, #2 |
| [#12](https://github.com/rchouinard/pressfleet/issues/12) | HTTP API server foundation | P0 | M | #11, #4 |
| [#13](https://github.com/rchouinard/pressfleet/issues/13) | Authentication: users, sessions, and scoped API tokens | P0 | L | #5, #12, #10 |
| [#14](https://github.com/rchouinard/pressfleet/issues/14) | Database-backed job queue and worker pool | P0 | L | #5, #12 |
| [#15](https://github.com/rchouinard/pressfleet/issues/15) | Recurring task scheduler | P1 | M | #14 |
| [#16](https://github.com/rchouinard/pressfleet/issues/16) | Client groups API (CRUD) | P0 | S | #13, #103 |
| [#17](https://github.com/rchouinard/pressfleet/issues/17) | Build `site-php` image (PHP-FPM + WordPress core) | P0 | L | #1 |
| [#18](https://github.com/rchouinard/pressfleet/issues/18) | Build `site-nginx` image | P0 | M | #17 |
| [#19](https://github.com/rchouinard/pressfleet/issues/19) | CI pipeline to build and push images to GHCR | P1 | S | #2, #18 |
| [#20](https://github.com/rchouinard/pressfleet/issues/20) | Site image build matrix and version manifest | P1 | M | #19 |
| [#21](https://github.com/rchouinard/pressfleet/issues/21) | Generate read-only `wp-config.php` from the site record | P0 | M | #6, #3 |
| [#22](https://github.com/rchouinard/pressfleet/issues/22) | Design: driver interface extensions for logs, stats, and volume access | P1 | S | #3 |
| [#23](https://github.com/rchouinard/pressfleet/issues/23) | MariaDBManager: create/drop per-site databases and users | P0 | M | #3, #6, #7 |
| [#24](https://github.com/rchouinard/pressfleet/issues/24) | Site Compose templates and renderer | P0 | M | #3, #21, #18 |
| [#25](https://github.com/rchouinard/pressfleet/issues/25) | ComposeProvisioner: site lifecycle | P0 | L | #24, #23 |
| [#26](https://github.com/rchouinard/pressfleet/issues/26) | ComposeProvisioner: `ExecWPCLI` | P0 | S | #25 |
| [#27](https://github.com/rchouinard/pressfleet/issues/27) | Site provisioning workflow (`POST /api/v1/sites`) | P0 | L | #14, #26, #16 |
| [#28](https://github.com/rchouinard/pressfleet/issues/28) | Sites API: list, get, update, start/stop | P0 | M | #27, #20 |
| [#29](https://github.com/rchouinard/pressfleet/issues/29) | Site deletion workflow | P0 | M | #27 |
| [#30](https://github.com/rchouinard/pressfleet/issues/30) | Control-plane-driven WP-Cron | P1 | S | #15, #26 |
| [#31](https://github.com/rchouinard/pressfleet/issues/31) | Integration test harness (Docker-in-Docker) | P0 | M | #2, #25 |
| [#32](https://github.com/rchouinard/pressfleet/issues/32) | Integration tests: M1 acceptance criteria | P0 | M | #31, #29, #28 |
| [#103](https://github.com/rchouinard/pressfleet/issues/103) | Authorization: roles and permission checks | P0 | M | #13 |
| [#104](https://github.com/rchouinard/pressfleet/issues/104) | Audit log for state-changing actions | P1 | M | #103, #14 |

**Status: complete (2026-09-27).** All issues are closed and the E2E workflow automates the "done when" criteria. Until Traefik lands in M2, "reached over HTTP on the host" means an HTTP client container on the host's Docker engine, attached to the site network (see [testing.md](testing.md)); #36 moved this check to the host itself, through Traefik.

Follow-ups carried out of M1:

- ~~Pass `dashboard_domain` to the control plane container~~ (done in #33) ~~and narrow `NGINX_TRUSTED_PROXIES` to the site subnet~~ (done in #36: site-nginx trusts only its own network by default, `NGINX_TRUSTED_PROXIES=local`).
- ~~Attach Traefik and Redis to site networks alongside MariaDB~~ (done in #37 and #36, through the provisioner's list of shared services).
- Record the actor's email on audit events so they stay readable after a user is deleted (needs a migration).
- Prune expired sessions, job history, and state database backups on a schedule.
- Give `pressfleet user create` a structured "user exists" exit code; `init --force` matches stderr today.
- Move igbinary off its release candidate once 3.2.17 is out.

### M2: Ingress, Caching & Domains

Goal: every site is served over HTTPS with page and object caching, and can go live on its own domain.

Done when: a new site is reachable over HTTPS on its preview domain within seconds of provisioning, go-live switches it to a custom domain with a valid certificate, and one site cannot read or flush another site's object cache. (Design doc §8 Phase 2)

| # | Issue | Priority | Size | Depends on |
| --- | --- | --- | --- | --- |
| [#33](https://github.com/rchouinard/pressfleet/issues/33) | Traefik platform service with read-only Docker socket proxy | P0 | M | #7 |
| [#34](https://github.com/rchouinard/pressfleet/issues/34) | Preview domain TLS: DNS-01 wildcard with HTTP-01 fallback | P0 | M | #33, #8 |
| [#35](https://github.com/rchouinard/pressfleet/issues/35) | ~~Decision: preview domain protection~~ Resolved | P2 | S | — |
| [#36](https://github.com/rchouinard/pressfleet/issues/36) | Traefik routing labels for site stacks | P0 | S | #34, #25, #35 |
| [#37](https://github.com/rchouinard/pressfleet/issues/37) | Shared Redis platform service | P0 | S | #7 |
| [#38](https://github.com/rchouinard/pressfleet/issues/38) | Per-site Redis ACL users | P0 | M | #37, #29 |
| [#39](https://github.com/rchouinard/pressfleet/issues/39) | Configure Redis Object Cache per site | P0 | S | #38, #21 |
| [#40](https://github.com/rchouinard/pressfleet/issues/40) | Nginx `fastcgi_cache` defaults | P0 | M | #18, #24 |
| [#41](https://github.com/rchouinard/pressfleet/issues/41) | Nginx Helper integration and `PurgeCache` | P0 | S | #40, #39, #26 |
| [#42](https://github.com/rchouinard/pressfleet/issues/42) | ~~Decision: default agency security plugin set~~ Resolved | P1 | S | — |
| [#43](https://github.com/rchouinard/pressfleet/issues/43) | Default plugin stack activation during provisioning | P0 | S | #41, #42, #108 |
| [#44](https://github.com/rchouinard/pressfleet/issues/44) | `SetMaintenance`: Traefik-served maintenance page | P1 | M | #36 |
| [#45](https://github.com/rchouinard/pressfleet/issues/45) | Go-live workflow: primary domain switch | P0 | L | #36, #41 |
| [#46](https://github.com/rchouinard/pressfleet/issues/46) | Domain alias management | P1 | S | #45 |
| [#47](https://github.com/rchouinard/pressfleet/issues/47) | Outbound email via configurable SMTP relay | P1 | S | #21, #17 |
| [#48](https://github.com/rchouinard/pressfleet/issues/48) | Integration tests: M2 acceptance criteria | P0 | M | #32, #45, #43, #107, #109 |
| [#107](https://github.com/rchouinard/pressfleet/issues/107) | Preview domain password protection | P1 | M | #36 |
| [#108](https://github.com/rchouinard/pressfleet/issues/108) | WordPress security set: configuration and must-use plugin modules | P1 | M | #21 |
| [#109](https://github.com/rchouinard/pressfleet/issues/109) | site-nginx: login rate limiting and security headers | P1 | S | #108 |

**Status: complete (2026-09-27).** All issues are implemented, and `TestM2Acceptance` automates the "done when" criteria against Pebble (see [testing.md](testing.md)). The shared object cache runs Valkey, which isolates each site in its own ACL user and logical database; that closes the `SCAN` leak listed under the design document gaps below.

Follow-ups carried out of M2:

- Rebuild and publish the site images from main: e2e pulls them from GHCR unless `images/` changed, and the published images predate the bundled plugins (#43).
- Refresh the §4.1 memory budget: Traefik now needs 192 MiB (#98), the socket proxy 24 MiB, the maintenance page 24 MiB, and Valkey 64 MiB of overhead above `maxmemory`; `pressfleet doctor`'s budget doesn't include them yet.
- Watch the Traefik container (like the object cache manager does for Valkey) so a recreated Traefik rejoins site networks without a control plane restart; MariaDB has the same limitation.
- Enforce domain uniqueness across primary domains and aliases in the database (a shared domains table); today it's checked in the application only.
- Let operators change DNS provider credentials and SMTP settings without `pressfleet init --force` (with `pressfleet upgrade`, #95).
- Move preview protection routing to Traefik's file provider so toggling it doesn't recreate nginx.
- Trusted proxies for IPv6 site networks (`NGINX_TRUSTED_PROXIES=local` covers IPv4 only).
- Decide on permalinks for new sites: with plain permalinks, `/wp-json/` and sitemap paths redirect.
- Cover the DNS-01 wildcard path end to end (needs a propagation-check setting and an exec-provider script for challtestsrv).
- Password policy gaps: WP-CLI paths that call `wp_set_password()` directly are caught only after saving, and custom forms (e.g. WooCommerce) aren't covered.

### M3: Backup Engine & File Management

Goal: encrypted, deduplicated backups per client group with safe, automatically rolled-back restores, platform-managed core updates, site import, and developer access to files and databases.

Done when: a site can be backed up, modified, and restored to its earlier state, a failed restore rolls back automatically, an existing site can be imported from an archive and dump, and a developer can deploy code and reach the database only for the site they're working on. (Design doc §8 Phase 3)

| # | Issue | Priority | Size | Depends on |
| --- | --- | --- | --- | --- |
| [#49](https://github.com/rchouinard/pressfleet/issues/49) | MariaDBManager: `Dump` and `Import` | P0 | M | #23 |
| [#50](https://github.com/rchouinard/pressfleet/issues/50) | Backup worker runtime environment | P0 | M | #22, #25 |
| [#51](https://github.com/rchouinard/pressfleet/issues/51) | Per-client-group Restic repository management | P0 | M | #16, #6, #50 |
| [#52](https://github.com/rchouinard/pressfleet/issues/52) | ResticBackupEngine: `Backup` and `ListSnapshots` | P0 | L | #49, #51, #14 |
| [#53](https://github.com/rchouinard/pressfleet/issues/53) | Scheduled backups | P0 | S | #52, #15 |
| [#54](https://github.com/rchouinard/pressfleet/issues/54) | Retention, prune, and integrity checks | P0 | M | #53 |
| [#55](https://github.com/rchouinard/pressfleet/issues/55) | Restore pipeline with pre-restore snapshot and rollback | P0 | XL | #52, #44, #41 |
| [#56](https://github.com/rchouinard/pressfleet/issues/56) | ~~Decision: WordPress core rollout policy~~ Resolved | P1 | S | — |
| [#57](https://github.com/rchouinard/pressfleet/issues/57) | WordPress core update rollout | P1 | L | #55, #20, #56 |
| [#58](https://github.com/rchouinard/pressfleet/issues/58) | Platform image update rollout | P1 | M | #57 |
| [#59](https://github.com/rchouinard/pressfleet/issues/59) | ~~Decision: importing existing sites in MVP?~~ Resolved | P1 | S | — |
| [#60](https://github.com/rchouinard/pressfleet/issues/60) | ~~Decision: developer code deployment~~ Resolved | P1 | S | — |
| [#61](https://github.com/rchouinard/pressfleet/issues/61) | ~~Decision: database access for agencies~~ Resolved | P2 | S | — |
| [#62](https://github.com/rchouinard/pressfleet/issues/62) | SFTP gateway for per-site wp-content access | P1 | L | #60, #50 |
| [#63](https://github.com/rchouinard/pressfleet/issues/63) | Integration tests: M3 acceptance criteria | P0 | M | #55, #48, #112, #113, #114, #115 |
| [#111](https://github.com/rchouinard/pressfleet/issues/111) | Resumable upload API for large files | P1 | M | #12 |
| [#112](https://github.com/rchouinard/pressfleet/issues/112) | Site import: wp-content archive and SQL dump | P1 | L | #59, #111, #49, #55, #43 |
| [#113](https://github.com/rchouinard/pressfleet/issues/113) | Code deployment API: deploy a theme or plugin package | P1 | M | #60, #111, #41 |
| [#114](https://github.com/rchouinard/pressfleet/issues/114) | Database export download | P1 | S | #61, #49 |
| [#115](https://github.com/rchouinard/pressfleet/issues/115) | Temporary database sessions through the SFTP gateway | P1 | M | #61, #62, #23 |

**Status: complete (2026-09-29).** All issues are closed, and the M3 acceptance tests (see [testing.md](testing.md)) pass in CI against both the local and S3 backends (E2E green on 074aacf). The full E2E suite takes about 27 minutes in CI, so the E2E job's timeout is 75 minutes. Decisions made along the way:

Backup and restore:

- Local Restic repositories are shared by a client group's sites through one platform GID (`provisioner.RepositoryGID`, 60000), since each site's backup task runs as the site's own UID.
- A group's repository is created lazily on its first backup; a group with a repository can't be deleted until the repository is exported or deleted (`pressfleet repository export|delete`).
- Restores across client groups are not supported in the MVP (each group has its own key).
- Prune and check (#54) are per-repository jobs (`backup.prune` daily, `backup.check` every `backup.check.interval_days`) with lock key `repo:<group-id>`, scheduled after the backup window; backups and restores hold `site:<id>` and meet them only at Restic's lock, which everyone waits for with `--retry-lock`. Both run `restic unlock` first to clear stale locks.
- A self-hosted S3 service on the same host attaches to the platform's internal backup network (`<project>_backup`), which the control plane and S3 backup/restore tasks join; PressFleet doesn't bundle one.
- Retention applies per site (`restic forget --group-by host`); backups whose snapshots are gone get `expired_at` in the API rather than being deleted.

Updates (#57, #58):

- Core rollout policy is per site, overriding its client group: minor and security releases of the site's branch roll out automatically; a major release waits for an approved branch or `updates.core.major_auto_approve_days` (off by default); a hold keeps the branch. Holds and approvals share one policy endpoint (`core_update.approve`). The old `wp_core_pinned` field became a hold.
- New releases are detected from the control plane's built-in image manifest (or `image_manifest_file`), so a new WordPress release normally reaches sites through a PressFleet release. The manifest keeps the newest release of every branch, with `published`, `insecure`, and `dbVersion`.
- Rollouts go one site at a time, only for running sites, inside the optional maintenance window (`updates.window_*`), and halt after `updates.max_failures` consecutive failures until resumed or the releases change. A release that failed on a site isn't retried automatically; `POST /sites/{id}/core/update` retries it by hand.
- A core update takes a `pre_update` backup and restores it on failure only if the schema changed; the health check (HTTP probe plus WP-CLI core version) times out after 90 s.
- Sites run image builds pinned per site and tag (`site_image_pins`), so a re-render or another site's pull never moves them; only the image rollout does. Image updates take no backup (the schema can't change), and the registry is checked every `updates.images.check_hours` (6).

Import, deployment, and developer access (#111–#115, #62):

- Uploads are authorized by the job they're for (`site.import` on the client group, `site.code.deploy` on the site), are visible only to their creator, and take chunks of up to 32 MiB.
- Import validates the archive and dump as the job's first step, not in the handler (uploads can be 10 GiB); the site row appears only after validation, and a failed import deletes the row. "Too new" compares the dump's `db_version` with the manifest's `dbVersion`. Imported sites keep their own users, and `DEFINER` clauses are stripped.
- Deployments swap directories with `renameat2(RENAME_EXCHANGE)` and reload PHP-FPM (`SIGUSR2`) so the opcode cache doesn't mix versions; site-php images set `process_control_timeout = 10s` so the reload doesn't cut off requests.
- Database export downloads are the only reads recorded in the audit log; any Operator or Admin may download an export, which expires after `database_export.ttl_seconds` (1 h).
- The SFTP gateway runs inside the control plane on its own host port (`sftp.port`, 2222), so audit events see clients' real addresses. Each SSH connection is one audit session; access is rechecked every 10 s. Workers run the control plane image as the site's UID with only `wp-content` mounted and no network.
- Database sessions last 60 s to 8 h per request (no install-wide setting); read-write needs an Admin. The tunnel command uses local port 3307. Operators may end anyone's session on a site. `audit_events.details` carries structured details for these events.

Known gaps to pick up:

- Nothing sweeps `tmp/` at startup, so a crashed backup can leave a dump behind; nothing reaps SFTP session workers left by a control plane crash; old `pin-*` image tags are never removed.
- No list endpoints for uploads or database exports (the dashboard, #116, may want them), no per-site "update images now" or image status endpoint, and no per-user limits on uploads, exports, or SFTP connections.
- Restoring one site's snapshot into another site in the same group doesn't reconcile different table prefixes.
- Major core updates are covered by unit tests only, since the image matrix has one WordPress branch today.
- The published site-php images need a rebuild for `process_control_timeout`.

### M4: Monitoring & Alerting

Goal: built-in metrics, uptime checks, logs, and alerting for every site and the platform.

Done when: every metric in §7.1–7.2 is collected and queryable via the API, and each default alert rule fires and resolves correctly in integration tests. (Design doc §8 Phase 4)

| # | Issue | Priority | Size | Depends on |
| --- | --- | --- | --- | --- |
| [#64](https://github.com/rchouinard/pressfleet/issues/64) | ~~Decision: confirm VictoriaMetrics + built-in collector~~ **Resolved:** confirmed | P0 | S | — |
| [#65](https://github.com/rchouinard/pressfleet/issues/65) | ~~Decision: metrics retention period~~ **Resolved:** configurable, default 90 days | P1 | S | — |
| [#66](https://github.com/rchouinard/pressfleet/issues/66) | VictoriaMetrics platform service | P0 | S | #7, #64, #65 |
| [#67](https://github.com/rchouinard/pressfleet/issues/67) | Metrics collector framework | P0 | M | #66, #22 |
| [#68](https://github.com/rchouinard/pressfleet/issues/68) | Collector: container resource metrics | P0 | S | #67 |
| [#69](https://github.com/rchouinard/pressfleet/issues/69) | Collector: Traefik traffic metrics | P0 | S | #67, #33 |
| [#70](https://github.com/rchouinard/pressfleet/issues/70) | Collector: page cache and PHP-FPM metrics | P0 | M | #67, #40 |
| [#71](https://github.com/rchouinard/pressfleet/issues/71) | Collector: MariaDB and Redis metrics | P0 | M | #67, #37 |
| [#72](https://github.com/rchouinard/pressfleet/issues/72) | Collector: host and storage metrics | P0 | M | #67, #51 |
| [#73](https://github.com/rchouinard/pressfleet/issues/73) | HTTP uptime and TLS expiry checks | P0 | M | #67, #45 |
| [#74](https://github.com/rchouinard/pressfleet/issues/74) | Backup health and job queue metrics | P0 | S | #67, #53 |
| [#75](https://github.com/rchouinard/pressfleet/issues/75) | Alert rules engine with default rules | P0 | L | #66 |
| [#76](https://github.com/rchouinard/pressfleet/issues/76) | Alert channels: SMTP email and webhook | P0 | M | #75 |
| [#77](https://github.com/rchouinard/pressfleet/issues/77) | Metrics query API for the dashboard | P0 | M | #67 |
| [#78](https://github.com/rchouinard/pressfleet/issues/78) | Logs API via the orchestrator driver | P0 | M | #22, #25, #14 |
| [#79](https://github.com/rchouinard/pressfleet/issues/79) | Integration tests: M4 acceptance criteria | P0 | L | #63, #68, #69, #70, #71, #72, #73, #74, #76, #77, #78 |

### M5: Dashboard

Goal: a Nuxt dashboard, embedded in the Go binary, that covers all platform operations.

Done when: every Phase 1–4 operation can be performed from the UI. (Design doc §8 Phase 5)

| # | Issue | Priority | Size | Depends on |
| --- | --- | --- | --- | --- |
| [#80](https://github.com/rchouinard/pressfleet/issues/80) | Nuxt UI scaffold, generated TS client, and embedding in the Go binary | P0 | M | #11, #12 |
| [#81](https://github.com/rchouinard/pressfleet/issues/81) | UI: app shell, navigation, and job progress | P0 | M | #80, #14 |
| [#82](https://github.com/rchouinard/pressfleet/issues/82) | UI: login, session, users, and API tokens | P0 | S | #81, #13 |
| [#83](https://github.com/rchouinard/pressfleet/issues/83) | UI: client groups | P0 | S | #81, #16 |
| [#84](https://github.com/rchouinard/pressfleet/issues/84) | UI: site list, detail, provisioning, and deletion | P0 | L | #83, #28, #29 |
| [#85](https://github.com/rchouinard/pressfleet/issues/85) | UI: site settings | P0 | M | #84, #57, #44, #41, #107 |
| [#86](https://github.com/rchouinard/pressfleet/issues/86) | UI: go-live and domain management | P0 | M | #84, #46 |
| [#87](https://github.com/rchouinard/pressfleet/issues/87) | UI: backups and restore | P0 | M | #84, #55 |
| [#88](https://github.com/rchouinard/pressfleet/issues/88) | UI: site and platform metrics charts | P0 | L | #84, #77 |
| [#89](https://github.com/rchouinard/pressfleet/issues/89) | UI: logs viewer | P1 | M | #84, #78 |
| [#90](https://github.com/rchouinard/pressfleet/issues/90) | UI: alerts, rules, and channels | P0 | M | #81, #76 |
| [#91](https://github.com/rchouinard/pressfleet/issues/91) | UI: platform overview and capacity warnings | P1 | M | #81, #9, #72 |
| [#92](https://github.com/rchouinard/pressfleet/issues/92) | ~~Decision: plugin/theme update visibility~~ Resolved | P2 | S | — |
| [#125](https://github.com/rchouinard/pressfleet/issues/125) | Report pending plugin and theme updates as part of site health | P1 | M | #92, #84 |
| [#93](https://github.com/rchouinard/pressfleet/issues/93) | UI end-to-end tests (Playwright): harness and core flows | P1 | L | #82, #84 |
| [#175](https://github.com/rchouinard/pressfleet/issues/175) | UI e2e: site settings, go-live, one-click login, and plugin updates | P1 | M | #93 |
| [#176](https://github.com/rchouinard/pressfleet/issues/176) | UI e2e: backups, restore, import, deploy, exports, and database access | P1 | M | #93 |
| [#177](https://github.com/rchouinard/pressfleet/issues/177) | UI e2e: metrics, logs, alerts, overview, and audit log | P1 | M | #93 |
| [#105](https://github.com/rchouinard/pressfleet/issues/105) | UI: audit log viewer | P1 | S | #81, #104 |
| [#116](https://github.com/rchouinard/pressfleet/issues/116) | UI: site import, code deployment, SSH keys, and database access | P1 | M | #84, #82, #112, #113, #114, #115, #62 |
| [#126](https://github.com/rchouinard/pressfleet/issues/126) | Design: one-click WordPress admin login from the dashboard | P1 | S | — |
| [#127](https://github.com/rchouinard/pressfleet/issues/127) | Must-use plugin: one-click admin login module | P1 | M | #126 |
| [#128](https://github.com/rchouinard/pressfleet/issues/128) | Platform login signing key and wp-config constants | P1 | S | #126 |
| [#129](https://github.com/rchouinard/pressfleet/issues/129) | API: one-click WordPress admin login | P1 | M | #128 |
| [#130](https://github.com/rchouinard/pressfleet/issues/130) | UI: one-click WordPress admin login button | P1 | S | #129 |
| [#131](https://github.com/rchouinard/pressfleet/issues/131) | Integration tests: one-click admin login | P1 | M | #127, #129 |
| [#133](https://github.com/rchouinard/pressfleet/issues/133) | Site export: wp-content archive and SQL dump | P1 | L | #112, #114 |
| [#134](https://github.com/rchouinard/pressfleet/issues/134) | Export a site from a backup snapshot | P1 | M | #133, #52 |
| [#146](https://github.com/rchouinard/pressfleet/issues/146) | Design: two-factor authentication for dashboard logins | P1 | S | — |
| [#147](https://github.com/rchouinard/pressfleet/issues/147) | Authz: only sessions can create API tokens | P1 | S | — |
| [#148](https://github.com/rchouinard/pressfleet/issues/148) | Config: two-factor settings | P1 | S | #146 |
| [#149](https://github.com/rchouinard/pressfleet/issues/149) | Store: two-factor tables and repositories | P1 | M | #146 |
| [#150](https://github.com/rchouinard/pressfleet/issues/150) | Auth: two-step login and recovery codes | P1 | M | #149 |
| [#151](https://github.com/rchouinard/pressfleet/issues/151) | Auth + API: TOTP enrollment and login | P1 | M | #150 |
| [#152](https://github.com/rchouinard/pressfleet/issues/152) | Auth + API: WebAuthn security keys and passkeys as a second factor | P1 | L | #150 |
| [#153](https://github.com/rchouinard/pressfleet/issues/153) | Authz: required two-factor and forced enrollment | P1 | S | #148, #150 |
| [#154](https://github.com/rchouinard/pressfleet/issues/154) | Authz + API: reauthentication for sensitive actions | P1 | M | #148, #150 |
| [#155](https://github.com/rchouinard/pressfleet/issues/155) | API: Admin reset of a user's second factors | P1 | S | #151 |
| [#156](https://github.com/rchouinard/pressfleet/issues/156) | CLI: `pressfleet user reset-two-factor` | P1 | S | #155 |
| [#157](https://github.com/rchouinard/pressfleet/issues/157) | Doctor: WebAuthn credentials bound to another relying party ID | P1 | S | #152 |
| [#158](https://github.com/rchouinard/pressfleet/issues/158) | UI: login second step and reauthentication dialog | P1 | M | #151, #152, #154 |
| [#159](https://github.com/rchouinard/pressfleet/issues/159) | UI: two-factor settings, forced enrollment, and Admin reset | P1 | M | #151, #152, #153, #155 |
| [#160](https://github.com/rchouinard/pressfleet/issues/160) | Integration and end-to-end tests: dashboard two-factor | P1 | M | #93, #147, #156, #158, #159 |

**Two-factor (2026-10-18):** dashboard logins get TOTP, WebAuthn security keys and passkeys, and recovery codes, with an optional requirement, reauthentication for sensitive actions, and session-only API token creation (design doc §6.2, [#146](https://github.com/rchouinard/pressfleet/issues/146), [plan](dashboard-two-factor-plan.md)). #147 is independent and can land first. The security review (#97) depends on #160. Passwordless passkey sign-in is post-MVP (#161).

**Dashboard end-to-end tests (2026-10-19):** #93 builds the Playwright harness on the e2e platform and covers auth, users, client groups, sites, and jobs. #175, #176, and #177 cover the remaining Phase 1–4 operations, and #160 the two-factor flows; all four build on #93. The M5 done-when is met when #93 and #175–#177 are closed.

### MVP Release Gate

Goal: PressFleet is installable, upgradable, documented, secure, and meets the capacity target.

Done when: 50 sites on an 8 GiB host stay healthy under light traffic (§4.1), and install docs, security review, and the release pipeline are complete.

| # | Issue | Priority | Size | Depends on |
| --- | --- | --- | --- | --- |
| [#94](https://github.com/rchouinard/pressfleet/issues/94) | ~~Decision: platform upgrade process~~ Resolved | P0 | S | — |
| [#95](https://github.com/rchouinard/pressfleet/issues/95) | Platform upgrade command and procedure | P0 | L | #94, #8, #106, #58, #100 |
| [#96](https://github.com/rchouinard/pressfleet/issues/96) | Disaster recovery: restore control plane state on a new host | P1 | M | #52, #94 |
| [#97](https://github.com/rchouinard/pressfleet/issues/97) | Security review: tenant isolation and secrets | P0 | M | #79, #160 |
| [#98](https://github.com/rchouinard/pressfleet/issues/98) | Capacity test: 50 sites on an 8 GiB host | P0 | L | #79 |
| [#99](https://github.com/rchouinard/pressfleet/issues/99) | Installation and operator documentation | P0 | M | #95 |
| [#100](https://github.com/rchouinard/pressfleet/issues/100) | Release pipeline: versioned binaries and images | P0 | M | #19, #80 |
| [#106](https://github.com/rchouinard/pressfleet/issues/106) | Host CLI ↔ control plane admin interface and version skew enforcement | P0 | M | #12 |
| [#140](https://github.com/rchouinard/pressfleet/issues/140) | Update-available check for new PressFleet releases | P1 | M | #100 |
| [#142](https://github.com/rchouinard/pressfleet/issues/142) | E2E: manual recovery from a failed platform upgrade | P0 | M | #95, #100 |

**Progress (2026-10-03):** `pressfleet upgrade` is implemented (#95): forward-only, with the recovery steps printed on failure and shown in [upgrading.md](upgrading.md), site template changes rolled out one site at a time (the `templates` rollout), and renamed config keys accepted with warnings. `TestUpgrade` covers a control-plane-only upgrade in-tree. #95 stays open until an upgrade from the previous published release runs in CI, which needs the release pipeline (#100); #142 then tests the recovery steps.

**Progress (2026-10-04):** Pushing a `v*` tag publishes a release (#100, [releasing.md](releasing.md)): the images, the linux/amd64 CLI, `SHA256SUMS`, SPDX SBOMs, and notes naming the oldest release it upgrades from. `v0.1.0` is the first release and the baseline that #95 and #142 upgrade from; `v1.0.0` will be the first MVP release. The CI version skew matrix moved to #144 (from 1.0), and image signing is deferred while the repository is private.

### Post-MVP: Staging Clones

Goal: an Operator can clone a production site to a linked staging site on a preview domain, refresh it from production, and push tested changes (plugins and themes, all files, or the database) back to production, with a pre-push backup and automatic rollback.

Done when: a staging site created from a live production site serves production's content on its own preview domain, isolated from production and with outbound email off; a plugin deployed to staging can be pushed to production without touching production's database; database pushes and refreshes converge in both directions; and a push that fails rolls production back on its own. (Design doc §1.1, §8)

| # | Issue | Priority | Size | Depends on |
| --- | --- | --- | --- | --- |
| [#101](https://github.com/rchouinard/pressfleet/issues/101) | Staging clones (tracking) | P2 | XL | #55 |
| [#196](https://github.com/rchouinard/pressfleet/issues/196) | Decision: staging site behavior and defaults | P0 | S | — |
| [#197](https://github.com/rchouinard/pressfleet/issues/197) | Jobs: run a job after another job finishes | P0 | M | — |
| [#198](https://github.com/rchouinard/pressfleet/issues/198) | Driver: render a site's environment type and outbound mail switch | P1 | S | #196 |
| [#199](https://github.com/rchouinard/pressfleet/issues/199) | Sites: staging site model, API fields, and guards | P0 | M | #196, #198 |
| [#200](https://github.com/rchouinard/pressfleet/issues/200) | Backup engine: restore part of a snapshot, and the sync backup kind | P0 | M | #196 |
| [#201](https://github.com/rchouinard/pressfleet/issues/201) | Site images: outbound mail switch and environment badge | P1 | S | #196 |
| [#202](https://github.com/rchouinard/pressfleet/issues/202) | Create a staging site from a production site | P0 | L | #197, #199 |
| [#203](https://github.com/rchouinard/pressfleet/issues/203) | Refresh a staging site from production | P0 | M | #202, #200 |
| [#204](https://github.com/rchouinard/pressfleet/issues/204) | Push a staging site to production | P0 | L | #203 |
| [#205](https://github.com/rchouinard/pressfleet/issues/205) | Alerts and metrics: staging sites | P1 | S | #199 |
| [#206](https://github.com/rchouinard/pressfleet/issues/206) | Disaster recovery and rollouts: staging sites | P1 | M | #202 |
| [#207](https://github.com/rchouinard/pressfleet/issues/207) | Dashboard: create and manage staging sites | P0 | M | #202 |
| [#208](https://github.com/rchouinard/pressfleet/issues/208) | Dashboard: refresh and push staging sites | P0 | M | #207, #203, #204 |
| [#209](https://github.com/rchouinard/pressfleet/issues/209) | E2E: staging clones acceptance tests | P0 | L | #201, #204, #208 |
| [#210](https://github.com/rchouinard/pressfleet/issues/210) | Docs: staging sites operator guide and release notes | P1 | S | #204, #208 |

**Plan (2026-10-28):** [staging-clones-plan.md](staging-clones-plan.md). Clones, refreshes, and pushes all go through the backup engine and the restore pipeline (§5.4), so every copy has a pre-restore backup and rolls back on failure. The source is backed up under its own lock key, and the copy job waits for that backup (#197). #196 settles the open decisions before the rest starts; #197 can start now. **Decided 2026-10-29:** every recommendation in #196 was accepted unchanged (design doc §5.11). From 1.0, each issue is worked on its own branch and merged through a pull request.

### Post-MVP: Kubernetes Driver

Goal: PressFleet installs on a Kubernetes cluster with a Helm chart and runs every site operation through a Kubernetes driver, with the same isolation, backups, and dashboard as the Docker Compose target.

Done when: on a kind cluster installed from the chart, a site can be provisioned, reached over HTTPS on its preview domain, taken live on a custom domain, backed up and restored (with automatic rollback on failure), reached over SFTP, and deleted with nothing left behind; two sites cannot reach each other or the cluster's API; the driver passes the same conformance suite as the Compose driver; and an upgrade between two releases and a disaster recovery drill succeed. (Design doc §4.2, §8)

| # | Issue | Priority | Size | Depends on |
| --- | --- | --- | --- | --- |
| [#102](https://github.com/rchouinard/pressfleet/issues/102) | Kubernetes driver (tracking) | P2 | XL | #3 |
| [#212](https://github.com/rchouinard/pressfleet/issues/212) | Decision: Kubernetes deployment model | P0 | S | — |
| [#213](https://github.com/rchouinard/pressfleet/issues/213) | Control plane: build the site driver from configuration | P0 | M | — |
| [#214](https://github.com/rchouinard/pressfleet/issues/214) | Driver conformance test suite | P0 | M | — |
| [#215](https://github.com/rchouinard/pressfleet/issues/215) | Kubernetes driver: configuration, client, and manifest rendering | P0 | M | #212, #213 |
| [#216](https://github.com/rchouinard/pressfleet/issues/216) | Kubernetes driver: site lifecycle | P0 | L | #215 |
| [#217](https://github.com/rchouinard/pressfleet/issues/217) | Kubernetes driver: routing, TLS, and maintenance mode | P0 | M | #216 |
| [#218](https://github.com/rchouinard/pressfleet/issues/218) | Kubernetes driver: WP-CLI and other exec operations | P0 | M | #216 |
| [#219](https://github.com/rchouinard/pressfleet/issues/219) | Kubernetes driver: site and repository tasks | P0 | L | #216 |
| [#220](https://github.com/rchouinard/pressfleet/issues/220) | Kubernetes driver: SFTP sessions | P1 | M | #219 |
| [#221](https://github.com/rchouinard/pressfleet/issues/221) | Kubernetes driver: logs and stats | P1 | M | #216 |
| [#222](https://github.com/rchouinard/pressfleet/issues/222) | Images: run under Kubernetes | P0 | S | #212 |
| [#223](https://github.com/rchouinard/pressfleet/issues/223) | Helm chart: platform services and control plane | P0 | L | #212, #215 |
| [#224](https://github.com/rchouinard/pressfleet/issues/224) | Install, upgrade, and recover on Kubernetes | P0 | L | #223 |
| [#225](https://github.com/rchouinard/pressfleet/issues/225) | Doctor: Kubernetes cluster checks | P0 | M | #212, #215 |
| [#226](https://github.com/rchouinard/pressfleet/issues/226) | Metrics, uptime, and dashboard on Kubernetes | P1 | M | #218, #219, #221 |
| [#227](https://github.com/rchouinard/pressfleet/issues/227) | Release pipeline: publish the Helm chart | P1 | S | #223 |
| [#228](https://github.com/rchouinard/pressfleet/issues/228) | E2E: Kubernetes acceptance tests on kind | P0 | L | #214, #217, #218, #220, #222, #224, #225, #226 |
| [#229](https://github.com/rchouinard/pressfleet/issues/229) | Security review: Kubernetes target | P0 | M | #228 |
| [#230](https://github.com/rchouinard/pressfleet/issues/230) | Docs: Kubernetes installation and operations | P1 | M | #224, #228 |

**Plan (2026-10-28):** [kubernetes-driver-plan.md](kubernetes-driver-plan.md). A Helm chart installs the platform, and a driver behind the existing `provisioner` interfaces runs each site in its own namespace: a single-replica Deployment, a ReadWriteOnce PVC, Traefik IngressRoutes, and default-deny NetworkPolicies. The control plane's data directory is a ReadWriteMany volume, so the task contract doesn't change. #212 settles the open decisions. #213 (driver wiring) and #214 (conformance suite) can start now. **Decided 2026-11-04:** every recommendation in #212 was accepted unchanged (design doc §4.8). From 1.0, each issue is worked on its own branch and merged through a pull request.

### Post-MVP: Upgrade Rollback

Goal: a failed platform upgrade rolls back on its own, without the operator following the manual recovery procedure, and a regretted upgrade can be rolled back on demand.

Done when: an upgrade whose health checks fail restores the previous platform and state automatically; `pressfleet upgrade --rollback` does the same on demand, and refuses (without `--force`) when changes since the upgrade would leave sites broken or orphaned; rollouts are held while an upgrade is unconfirmed; and the manual recovery steps keep working as the fallback (#142). (Design doc §4.7)

| # | Issue | Priority | Size | Depends on |
| --- | --- | --- | --- | --- |
| [#141](https://github.com/rchouinard/pressfleet/issues/141) | Automatic upgrade rollback and `pressfleet upgrade --rollback` | P2 | M | #95 |
| [#245](https://github.com/rchouinard/pressfleet/issues/245) | Decision: upgrade rollback behavior | P0 | S | — |
| [#246](https://github.com/rchouinard/pressfleet/issues/246) | Control plane: record state database migrations in a marker file | P0 | S | #245 |
| [#277](https://github.com/rchouinard/pressfleet/issues/277) | A repository created before a state restore can't be opened after it | P0 | M | — |
| [#247](https://github.com/rchouinard/pressfleet/issues/247) | Control plane: hold rollouts while an upgrade is unconfirmed | P1 | S | #245 |
| [#248](https://github.com/rchouinard/pressfleet/issues/248) | Admin interface: what changed since an upgrade | P1 | S | #245 |
| [#249](https://github.com/rchouinard/pressfleet/issues/249) | Upgrade: roll back a failed upgrade automatically | P0 | L | #245, #246, #277 |
| [#250](https://github.com/rchouinard/pressfleet/issues/250) | Upgrade: `pressfleet upgrade --rollback` | P0 | M | #248, #249 |
| [#251](https://github.com/rchouinard/pressfleet/issues/251) | E2E: automatic and on-demand upgrade rollback | P0 | M | #247, #250 |
| [#252](https://github.com/rchouinard/pressfleet/issues/252) | Docs: upgrade rollback | P1 | S | #250 |

**Plan (2026-10-29):** [upgrade-rollback-plan.md](upgrade-rollback-plan.md). Automatic rollback and `--rollback` run one idempotent sequence: the manual recovery steps, automated. A marker file tells the CLI whether a migration ran, for SQLite and PostgreSQL alike, without it reading the state database. Rollouts are held while an upgrade is unconfirmed. Before `--rollback` restores the state database, the control plane reports what changed since the upgrade, so the rollback can refuse changes that would leave sites broken or orphaned. #245 settles the open decisions. **Decided 2026-11-04:** every recommendation in #245 was accepted, with #277 added as a blocker of automatic rollback and staging sites counted among the changes `--rollback` checks (design doc §4.7). From 1.0, each issue is worked on its own branch and merged through a pull request.

### Post-MVP: MCP Server

Goal: agentic clients (Claude Code, Claude Desktop, IDE and CI agents) can perform the dashboard's operations through a built-in MCP server, with the same authorization, validation, and audit log as the HTTP API.

Done when: with `mcp.enabled`, an MCP client authenticated with an API token lists exactly the tools its scope and role allow; creates a site, backs it up, reads its metrics and logs, and manages alerts through those tools; and follows jobs to completion with progress. Every call goes through the API's single authorization check, state-changing calls are audited as coming through MCP, no tool returns a secret, and CI keeps the tool catalog in step with the OpenAPI spec. (Design doc §1.1, §8)

| # | Issue | Priority | Size | Depends on |
| --- | --- | --- | --- | --- |
| [#132](https://github.com/rchouinard/pressfleet/issues/132) | Built-in MCP server (tracking) | P2 | XL | #11, #103, #104 |
| [#232](https://github.com/rchouinard/pressfleet/issues/232) | Decision: MCP server design | P0 | S | — |
| [#233](https://github.com/rchouinard/pressfleet/issues/233) | MCP: tool catalog generated from the OpenAPI spec | P0 | M | #232 |
| [#234](https://github.com/rchouinard/pressfleet/issues/234) | MCP: Streamable HTTP endpoint, sessions, and configuration | P0 | M | #232 |
| [#235](https://github.com/rchouinard/pressfleet/issues/235) | MCP: tool calls through the API handler | P0 | L | #233, #234 |
| [#236](https://github.com/rchouinard/pressfleet/issues/236) | MCP: wait for jobs with progress notifications | P0 | S | #235 |
| [#237](https://github.com/rchouinard/pressfleet/issues/237) | Dashboard: connect an MCP client | P1 | M | #234 |
| [#238](https://github.com/rchouinard/pressfleet/issues/238) | E2E: MCP server acceptance tests | P0 | M | #235, #236 |
| [#239](https://github.com/rchouinard/pressfleet/issues/239) | Security review: MCP server | P0 | M | #238 |
| [#240](https://github.com/rchouinard/pressfleet/issues/240) | Docs: MCP server guide | P1 | S | #235, #236, #237 |
| [#241](https://github.com/rchouinard/pressfleet/issues/241) | MCP: OAuth 2.1 sign-in for MCP clients | P2 | L | #235, #237 |
| [#242](https://github.com/rchouinard/pressfleet/issues/242) | MCP: irreversible operations behind elicitation | P2 | M | #235 |

**Plan (2026-10-28):** [mcp-server-plan.md](mcp-server-plan.md). Tools are generated from the OpenAPI spec and an overlay file (`api/mcp-tools.yaml`), and every tool call is dispatched in-process through the API handler, so it gets the API's authentication, authorization, validation, and audit. No tool returns a secret, and irreversible deletions and privilege changes are left out of the first release. #232 settles the open decisions, answering #132's questions. #241 (OAuth) and #242 (elicitation) are P2 follow-ups outside the done-when. From 1.0, each issue is worked on its own branch and merged through a pull request.

### Post-MVP: Passwordless Sign-In

Sign in to the dashboard with a passkey alone (§6.2). The MVP two-factor work keeps it open without a migration. Do not implement before MVP ships.

| # | Issue | Priority | Size | Depends on |
| --- | --- | --- | --- | --- |
| [#161](https://github.com/rchouinard/pressfleet/issues/161) | Passwordless passkey sign-in (tracking) | P2 | M | #152, #158 |

### Post-MVP: Tunnels and Edge Proxies

Goal: PressFleet runs first-class behind a tunnel or edge proxy (Cloudflare Tunnel, ngrok, a CDN with proxied DNS, or private-network access such as Tailscale), with no inbound ports required and nothing that silently degrades.

Done when: with the edge settings, the platform needs no publicly published ports; WordPress, the control plane, and the audit log see visitors' real addresses; doctor, go-live, and alias changes verify that each hostname actually reaches this platform through the edge, instead of comparing DNS addresses; certificate-expiry checks report the origin's certificates; the dashboard shows an SFTP address that works through the edge; and direct installs behave exactly as before. (Design doc §4.1, §5.2, §5.8, §6, §7.1)

| # | Issue | Priority | Size | Depends on |
| --- | --- | --- | --- | --- |
| [#405](https://github.com/rchouinard/pressfleet/issues/405) | Decision: tunnel and edge proxy support | P0 | S | — |
| [#406](https://github.com/rchouinard/pressfleet/issues/406) | Docs: running behind a tunnel | P1 | S | — |

**Opened 2026-12-01** after an install behind a locally managed Cloudflare Tunnel answered `503` for everything and its dashboard certificate failed. [tunnels.md](tunnels.md) documents today's behavior and its limitations; #405 proposes a dedicated, loopback-published `edge` entry point that trusts forwarded headers, one trusted-proxy list shared by Traefik, site nginx, and the control plane, a reachability check in place of the DNS address comparison, origin certificate-expiry checks, and a configurable SFTP address. Implementation issues are created once #405 is decided.

## Open decisions

These must be resolved before the work they block.

| # | Decision | Milestone | Priority |
| --- | --- | --- | --- |
| [#10](https://github.com/rchouinard/pressfleet/issues/10) | ~~user roles beyond full access?~~ **Resolved:** fixed Admin/Operator/Viewer roles, audit log in MVP (design doc §4.6) | M1: Core Engine & Compose Driver | P1 |
| [#22](https://github.com/rchouinard/pressfleet/issues/22) | Design: driver interface extensions for logs, stats, and volume access | M1: Core Engine & Compose Driver | P1 |
| [#35](https://github.com/rchouinard/pressfleet/issues/35) | ~~preview domain protection~~ **Resolved:** optional per-site basic auth on the preview domain, off by default (design doc §5.1) | M2: Ingress, Caching & Domains | P2 |
| [#42](https://github.com/rchouinard/pressfleet/issues/42) | ~~default agency security plugin set~~ **Resolved:** install-wide configurable security set of must-use plugin modules, nginx settings, and optional Two Factor; no per-site overrides (design doc §6.1) | M2: Ingress, Caching & Domains | P1 |
| [#56](https://github.com/rchouinard/pressfleet/issues/56) | ~~WordPress core rollout policy~~ **Resolved:** minor and security releases automatic, majors approved per site or client group (optionally after a delay), holds per major branch that keep getting security releases (design doc §5.5) | M3: Backup Engine & File Management | P1 |
| [#59](https://github.com/rchouinard/pressfleet/issues/59) | ~~importing existing sites in MVP?~~ **Resolved:** yes, from a `wp-content` archive and SQL dump; other sources after MVP (design doc §5.7) | M3: Backup Engine & File Management | P1 |
| [#60](https://github.com/rchouinard/pressfleet/issues/60) | ~~developer code deployment~~ **Resolved:** SFTP gateway with platform users' SSH keys, plus a deploy API for CI (design doc §5.8) | M3: Backup Engine & File Management | P1 |
| [#61](https://github.com/rchouinard/pressfleet/issues/61) | ~~database access for agencies~~ **Resolved:** database exports and temporary, read-only-by-default sessions through the SFTP gateway; no web UI (design doc §5.8) | M3: Backup Engine & File Management | P2 |
| [#64](https://github.com/rchouinard/pressfleet/issues/64) | ~~confirm VictoriaMetrics + built-in collector~~ **Resolved:** confirmed (design doc §3, §7) | M4: Monitoring & Alerting | P0 |
| [#65](https://github.com/rchouinard/pressfleet/issues/65) | ~~metrics retention period~~ **Resolved:** configurable, default 90 days (design doc §7) | M4: Monitoring & Alerting | P1 |
| [#92](https://github.com/rchouinard/pressfleet/issues/92) | ~~plugin/theme update visibility~~ **Resolved:** report only; pending plugin and theme updates count towards site health and show in the dashboard, and the platform never runs them or backs up around them (design doc §5.6, §9 Q2). Implemented in M5 ([#125](https://github.com/rchouinard/pressfleet/issues/125)) | M5: Dashboard | P2 |
| [#94](https://github.com/rchouinard/pressfleet/issues/94) | ~~platform upgrade process~~ **Resolved:** forward-only migrations, CLI upgrades control plane to its own version, kubectl-style version skew (design doc §4.7). **Revised 2026-10-03:** MVP upgrades are forward-only with a tested manual recovery procedure (#142); automatic rollback is post-MVP (#141); MariaDB series changes are refused | MVP Release Gate | P0 |
| [#196](https://github.com/rchouinard/pressfleet/issues/196) | ~~staging site behavior and defaults~~ **Resolved (2026-10-29):** the plan's recommendations, unchanged: copies through the backup engine with scoped restores, pre-push backup and rollback, staging defaults (preview domain only, mail off, cron on, no scheduled backups), Operator permissions, staging sites skipped by built-in alerts (design doc §5.11, [plan](staging-clones-plan.md)) | Post-MVP: Staging Clones | P0 |
| [#212](https://github.com/rchouinard/pressfleet/issues/212) | ~~Kubernetes deployment model~~ **Resolved (2026-11-04):** the plan's recommendations, unchanged: `client-go`, a Helm chart, an operator-provided PostgreSQL, a namespace per site with default-deny NetworkPolicies, ReadWriteOnce site PVCs and a ReadWriteMany data volume, Traefik's CRDs, and `metrics.k8s.io` without `nodes/proxy` (design doc §4.8, [plan](kubernetes-driver-plan.md)) | Post-MVP: Kubernetes Driver | P0 |
| [#232](https://github.com/rchouinard/pressfleet/issues/232) | MCP server design: authentication, secrets, destructive operations, uploads, local clients, library, tool shape, jobs, endpoint, audit ([plan](mcp-server-plan.md)) | Post-MVP: MCP Server | P0 |
| [#245](https://github.com/rchouinard/pressfleet/issues/245) | ~~upgrade rollback behavior~~ **Resolved (2026-11-04):** the plan's recommendations: automatic rollback by default (exit `2`), `--no-rollback`, a migration marker, PostgreSQL rolled back only without a migration, `--rollback` once with blocking changes refused unless forced, rollouts held while an upgrade is unconfirmed, no rollback across a MariaDB series, Kubernetes left to Helm (design doc §4.7, [plan](upgrade-rollback-plan.md)) | Post-MVP: Upgrade Rollback | P0 |

| [#405](https://github.com/rchouinard/pressfleet/issues/405) | Tunnel and edge proxy support: scope, `edge` settings, a dedicated trusted entry point, reachability check, origin certificate checks, SFTP address, Kubernetes, tests | Post-MVP: Tunnels and Edge Proxies | P0 |

## Gaps in the design document

Planning surfaced these items, which the design document doesn't yet cover. Each has an issue:

- **Driver interface extensions ([#22](https://github.com/rchouinard/pressfleet/issues/22)):** the `Provisioner` interface (§4.4) has no methods for container logs (§7.4), resource stats (§7.1), or read-only volume access for backups (§5.3). §4.2 forbids Docker calls outside the driver, so the interface must grow in a Kubernetes-compatible way.
- **Redis `SCAN` leakage ([#38](https://github.com/rchouinard/pressfleet/issues/38)):** `SCAN` takes no key argument, so a key-prefix ACL alone likely doesn't stop one site from listing another site's key names. Check what the Redis Object Cache plugin's selective flush requires. **Resolved:** the plugin's selective and group flushes are an `EVAL` script looping over `SCAN MATCH <prefix>*`, and script commands are checked against the caller's ACL, so `SCAN` can't simply be denied. Each site gets its own logical database as well as its key prefix (Valkey 9 `db=` ACL rules), which confines `SCAN`, `DBSIZE`, `RANDOMKEY`, and `FLUSHDB` to the site's own keys (design doc §6).
- **Disaster recovery ([#96](https://github.com/rchouinard/pressfleet/issues/96)):** the design never covers restoring control plane state (site records, secrets) on a new host. Restic repositories plus the master key aren't enough on their own to rebuild the platform.
- **Unphased features:** WordPress core rollout (§5.5) is placed in M3 ([#57](https://github.com/rchouinard/pressfleet/issues/57)) because it needs backups. WP-Cron triggering (§5.6) is in M1 ([#30](https://github.com/rchouinard/pressfleet/issues/30)) and SMTP relay setup is in M2 ([#47](https://github.com/rchouinard/pressfleet/issues/47)).

## Where to start

M1, M2, and M3 are complete, and M4 is complete with the optional authenticated metrics endpoint for Grafana (#117). M4's platform and API work landed as: VictoriaMetrics (#66), the collector framework (#67), the alert engine and channels (#75, #76), the metrics query API (#77), and the logs API (#78), which is what the dashboard issues #88–#91 consume. The collectors (#68–#74) are written against the metric catalog in `control-plane/internal/metricsapi/doc.go`, and the M4 integration tests are #79. Original guidance:

Begin with [#1](https://github.com/rchouinard/pressfleet/issues/1) (repo scaffolding). After it lands, CI ([#2](https://github.com/rchouinard/pressfleet/issues/2)), core interfaces ([#3](https://github.com/rchouinard/pressfleet/issues/3)), the CLI skeleton ([#4](https://github.com/rchouinard/pressfleet/issues/4)), and the `site-php` image ([#17](https://github.com/rchouinard/pressfleet/issues/17)) can proceed in parallel.
