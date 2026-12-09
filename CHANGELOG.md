# Changelog

All notable changes to GSBS are documented here. Format based on [Keep a Changelog](https://keepachangelog.com/).

## [7.1.1] - 2026-12-09

This patch improves Activity and Settings, fixes stale browser assets after updates, and refreshes security dependencies. Existing clients and servers remain compatible.

### Security

- Updated the Go compression and networking dependencies to address [GO-2026-6865](https://pkg.go.dev/vuln/GO-2026-6865) and related module advisories. Updated the bundled SQLite to 3.54.1 and the server image to Alpine 3.25.0.
- Pinned GitHub Actions to commit SHAs and validated the release input.

### Changed

- **Admin → Activity is split into tabs** — Jobs, Audit log, Manifest fetches and Snapshots — and each loads only its own table. The Jobs tab opens on a strip of catalog figures, then the controls as one row per action (what it does, then its button): routine syncs and the manifest bundle up front, Maintenance, Import and export and the Danger zone folded away (and they stay open across the live refresh while a sync runs).
- **Admin → Settings** drops the one-option "Sync source" picker and the "API schedule" section (the direct-API schedule was retired in 6.0 and never ran, yet showed as "Active"). Catalog updates holds the bundle schedule with presets, the next check time and the first-start fetch; alert events have readable names; instant tools (HTTPS, test alert, backup, cover cache) sit under their own heading after the saved form.
- **Settings → Sessions** name the browser ("Firefox on Windows") instead of printing the raw user-agent string, and fold sessions past the first five. Turning end-to-end encryption on or off saves straight away.
- The audit log names every action it records (PCGW jobs, settings saves, imports and exports used to show as raw keys).

### Packaging

- Flatpak builds use Freedesktop 26.08. macOS builds use the GitHub-hosted macOS 15 runner.

### Fixed

- **Stale styles after an upgrade.** Stylesheets and scripts were cached for a day under fixed URLs, so for up to 24 hours after an upgrade a browser could pair the new pages with the old stylesheet and show broken formatting. Asset URLs now carry a content hash, so a new release is fetched at once. Because some browsers may still hold the old files, a one-time note after each UI change says that a hard reload (Ctrl+Shift+R) or clearing the site's cache fixes odd formatting.
- Admin → Analytics: the PCGW catalog health bar ran past the right edge of its panel.
- On phones, Insights and Admin → Users scrolled sideways (hidden table captions escaped the table's scroller), and the figure strips on Overview, Insights and Activity started outside the page margin.
- The Phosphor and Foundry appearance previews cut the sample title short.
- An empty password-strength bar showed under the new-password field before anything was typed.
- Contrast of the "failed" badge in dark mode, and labels on the Analytics filter menus, for screen readers.

## [7.1.0] - 2026-10-23

The 7.0 design reaches every page of the server and the client. No API, sync, schema or data changes.

### Changed — the v7 look on every page

- **Admin** joins the shared top bar: the separate "GSBS Admin" sidebar is gone, and its eight sections (Overview, Users, Manifest, PCGW, Analytics, Activity, Logs, Settings) are a tab strip under it. Every admin page opens with a title and a one-line summary of what needs attention; totals are one strip of figures; Overview's setup checks are a checklist with a fix beside each open item, and the purge-a-game tool moved to a danger zone at the foot.
- **Settings** (account and server) are laid out as rows: what a setting does on the left, its controls on the right. Checkboxes are real on/off switches, and destructive actions sit last.
- **Appearance previews are live.** The six design tiles were identical screenshots; each is now a miniature Continue screen drawn in that design's own colours, corners and title lettering, named after one of your games. Picking a design or spacing applies it to the page at once so you can try it before saving.
- **Insights** leads with what matters: a one-line health finding, the totals, then a protection checklist (device backups, two-factor, encryption, server backup, integrity) with a link to fix each, then the activity charts. The admin's per-user view uses the same page.
- **Sign-in pages** (sign in, create account, two-factor, first-run setup, error pages) share a split screen: the game-screen panel on the left, the form on the right.
- **Conflicts, two-factor setup and recovery codes** get the same page titles and layout as the rest of the app.
- **Client pages**: Status opens on the same dark game-screen panel as Continue; Actions is a list instead of icon tiles; Settings, Add a game, Help, About, Insights and Logs follow the server's layout.
- The search palette and notifications panel lost their blur and accent outline; empty states, figures and key/value rows share one style everywhere.

### Fixed

- The admin Integrity panel said "Healthy" for a server that had never run the check.
- The PCGW page pointed to "Quick Actions" and "Advanced Maintenance", which only exist on the Activity page.
- Several checkboxes (Settings, the setup wizard) rendered as large empty squares.
- Settings no longer suggests a password change keeps devices signed in: it signs out every device and every other browser, and now says so.
- **Client:** games added by hand on "Add a game" were watched and synced but never listed under Status, and the game count stayed at 0. Status now lists them after the discovered games, each once.
- **Client:** after a sync restart (adding a game, saving settings) Status could stay on "Watcher recovering" for good: the replaced run's shutdown report overwrote the new run's health. Only the current run reports now.

### Removed

- The pre-rendered appearance preview images and `script/gen-appearance-previews.py` (the previews are drawn live now).

## [7.0.0] - 2026-10-22

Major release: a new web app built around your games. No API, sync, schema or data changes — 6.x clients and servers remain compatible. **Upgrade note:** the Top-nav, Library and Custom (widgets) layouts were removed; accounts that chose one now see Standard (Compact remains). Every URL is unchanged.

### Changed — v7 "Continue" redesign (server + client WebUI; see `docs/design/ui-overhaul/10-CONTINUE.md`)

- **A new look built around games.** The dashboard is now **Continue**: your latest save fills the screen with its art and title, beside a ledger of what's backed up (games, versions kept, devices online) and anything that needs you. Below it, every game is a **save slot** with when, on which device, and which version.
- **New shell.** One top bar (Continue · Library · Devices · Insights) with an account menu for Settings, Conflicts, Admin and Log out; a conflict chip appears only when one is waiting; phones get a bottom tab bar. All URLs are unchanged.
- **Library** gains a **Browser** view (save blocks with the selected game's newest versions beside them) next to Grid and List. **Game** pages get an artwork header. Version history is now **Load a save**, and its dialog states exactly what happens: the chosen version becomes a new latest version and the current one stays in history.
- **Devices** shows the last 14 days as **lanes** — one mark per save each device sent — so a device that has gone quiet is visible at a glance.
- **Artwork:** besides the portrait cover, the server now fetches Steam's wide library hero and title logo (same CDN, same cache and limits) for the Continue and game headers, falling back to the portrait and then the generated monogram.
- **Type:** Archivo (variable width, SIL OFL) replaces DM Sans; the six designs each set their own title voice as well as colours. Light theme reworked; WCAG AA checked in both themes.
- **Layouts:** Standard and Compact. The Top-nav, Library and Custom (widgets) layouts were removed; saved preferences for them now show Standard.
- README and docs screenshots refreshed.

### Fixed

- The client status page said "All synced" while its save watcher was restarting (the tray already showed "recovering"); it now says so. With watch folders but no auto-discovered games it reports the folders watched instead of "0 games protected".
- README: removed the retired PCGamingWiki API-sync option and the outdated v5 banner; first-sync steps now match how clients sign in.

## [6.0.0] - 2026-09-21

Major release: a full-project audit of the server, the clients, and the shared PCGamingWiki packages — 67 fixes spanning authentication, data integrity, path containment, concurrency, resource exhaustion, and observability. One sync source is retired, and two behavior changes need operator attention (see **Upgrade notes** below). Migrations 34 and 35 run automatically on first start.

### Removed

- **The direct PCGamingWiki API sync source (`pcgw_sync_source=api`) is retired — every server now syncs save locations from the manifest bundle.** PCGamingWiki withdrew the `runcargoqueries` right from anonymous users, so the Cargo queries that mode's catalog scan depends on return `permissiondenied` for every install; it could no longer succeed anywhere. The setup wizard also defaulted every server that already had crawled data to `api` — most pre-S3 installs — so those servers were failing *every* scheduled sync. Migration 35 moves stored `api` values to `s3`; a stored or env value of `api` (or the legacy `github`) resolves to the bundle source even before the migration runs; the admin Settings radio no longer offers the mode and the form normalizer refuses it, so a stale tab cannot put an install back into it; the cron scheduler only schedules the bundle fetch; and the bundle-fetch failure path no longer falls back to an API sync, which could only turn one failure into two.

### Security

- **The IP rate limiter was bypassable behind a proxy.** With `GSBS_TRUST_PROXY` set, the client IP came from the *first* `X-Forwarded-For` entry — the attacker-written end of the chain. Sending a random XFF per request minted a fresh limiter bucket every time, leaving register, login, and TOTP effectively unthrottled (unthrottled password spraying across accounts) and poisoning logged IPs. The chain is now walked from the right. **`GSBS_TRUST_PROXY` changes meaning — see Upgrade notes.**
- **A transient database error could skip two-factor authentication.** Both login paths did `enabled, _ := IsTOTPEnabled(...)`, so a routine `SQLITE_BUSY` during the login of a TOTP-enabled account issued a full device token (API) or created a session (WebUI) on the password alone. Both now refuse the login and say so.
- **Login response timing revealed which usernames exist.** An unknown username returned before any bcrypt work while a real one paid a full ~50–250 ms compare, cleanly separating real accounts from fake ones despite deliberately identical error bodies. Both paths now compare against a static dummy hash, so an unknown username costs the same as a wrong password; the disabled-account path is equalized too.
- **Three unauthenticated paths could be driven without bound.** Manifest-fetch logging spawned one detached goroutine per request, each making up to three SQLite round trips through the single writer (now capped at 8 concurrent loggers, dropping records rather than queueing — it is best-effort telemetry). The unauthenticated, unthrottled cover endpoint created a permanent `.miss` file and a permanent lock entry for any all-digit id, so a scanner walking ids produced unbounded inode and memory growth plus outbound CDN fetches (unknown ids now 404 before anything is written). Metrics counted every request under its raw path, growing both the counter map and the Prometheus series set without limit (404 paths fold into one `/other` series, and each metric map is capped at 512 label sets).
- Failed token validations are now throttled, so a garbage-token flood no longer reaches SQLite 1:1. `/api/health?ready=1` caches its database check for a second. CSV exports neutralize leading `=`, `+`, `-`, `@` (and tab/CR) so wiki-sourced titles and client-supplied log context cannot execute as formulas in an admin's spreadsheet. Cargo where-clauses escape operator input (reachable via `pcgw-fetch -steam-appid`) instead of interpolating it, and Steam App IDs are validated as digits. Two side-effecting client GETs — open-log, which launches a native application, and diagnostics-export, which writes a zip per hit — now require same-origin on every method, not just mutating ones; any web page could previously reach them on the loopback port.
- **Relative-path validation accepted Windows traversal on Linux.** Validation only rejected the `/`-separated forms, so a `..\` or drive-rooted path supplied by a client passed the Linux check and was joined into storage. Both separator conventions are now checked, and storage joins reject user and game IDs that carry a directory component.
- **A symlink could redirect a downloaded save outside the watched folder.** The client only checked that a write path was lexically contained in the watch root, which a symlinked ancestor defeats. It now resolves existing symlink ancestors and refuses paths that escape the root before it creates directories or writes a backup.

### Fixed — data integrity

- **Restoring a version of an end-to-end-encrypted save corrupted it.** `save_versions` had no `encrypted` column and the restore passed empty metadata, so the restored row got `encrypted=0` and a hash of the ciphertext where a plaintext hash was expected. The next pull delivered a corrupted save, and dedup stayed broken until the next push. Migration 34 adds the column, populated on every version insert, with a conservative backfill (V2 ciphertext is self-identifying; prefix-less legacy ciphertext is only inferred for slots whose current save is encrypted and whose bytes are entirely base64).
- **A failed migration could permanently delete save bytes.** Step 16 renamed and deleted on-disk blobs inside its own uncommitted transaction, so a later group's error rolled the rows back while the filesystem changes stood — leaving rows pointing at missing files and the losers' current bytes gone for good. Steps now queue filesystem work and apply it only after the commit, so a rollback leaves the disk exactly as it found it.
- **"Use server version" silently did nothing.** The resolver routed through the `keep_server` policy, which writes nothing when the local file is definitively newer — but the conflict was cleared regardless. A user who kept playing before picking "use server" in the tray or WebUI watched the conflict disappear while the local file was never touched, believing the server save had been restored. Resolution now uses an explicit per-slot `ForceApply` (automatic sync paths leave it off, so newer local saves are still never clobbered on their own), backs the discarded local copy up first, and clears the conflict only when the write actually landed. The same call site hardcoded `encrypted=false` and an empty expected hash, so resolving a conflict on an encrypted account wrote ciphertext to disk as the save and skipped pull integrity verification; both now come from the pulled item.
- **An unreadable local save could be overwritten with no backup.** Pull treated any read failure as "file absent", skipping the conflict check, the skew window, and backup-before-overwrite — so a transiently locked local save that was *newer* than the server copy was overwritten silently. Absent, readable, and present-but-unreadable are now distinguished, and the last one skips the slot.
- **A save queued while a push was in flight was erased.** The deferred cleanup deleted the pending entry unconditionally, so the queued save vanished and the flush paths could no longer see it; if the process exited in that window and the mtime sat inside the 2-minute skew window, startup reconcile skipped it too. Queued pushes now carry a sequence number and the cleanup only clears the entry it was scheduled for.
- **A stored device token could be destroyed by a keyring read failure.** A read error was indistinguishable from "no secret stored", so a client autostarted on Linux while the Secret Service was still coming up loaded a blank token — and a later silent config save then deleted the real stored token, force-logging the user out. Read failures are now reported separately, and saving never deletes a secret it was merely unable to see.
- **The client's manifest delta merge kept retired save locations forever.** The v2 delta merge was upsert-only, so a rule changed or removed upstream left its old entry cached and the client kept watching and pushing a retired location. A delta is per-game authoritative, so a game the delta mentions is now replaced wholesale. On the server side, a re-ingested page that parses cleanly but yields no save locations now clears the game's manifest entries instead of leaving the old rows in place.
- **Concurrent uploads could bypass conflict protection.** Upload preconditions were evaluated before the store transaction opened, so two clients racing on the same expected version both passed the check and the loser's bytes overwrote the winner's. Preconditions are now checked inside the write transaction, ahead of deduplication and filesystem staging, and the losing request gets a 409.
- **Distinct save slots sharing a filename shared one physical file.** Two slots whose saves had the same relative filename resolved to the same stored path, so writing one changed the other. New writes use slot-specific hashed filenames; storage paths already recorded stay readable, and a shared legacy file is retained while anything still references it.

### Fixed — server

- **A canceled job wedged the scheduler until restart.** Terminal `job_runs` writes were issued on the job's own context, so a job that ended via its own timeout or via cancel-all carried a canceled context, the write was rejected, and the row stayed `running` forever. With no staleness window, every later cron and manual run failed with "job already running" until the server restarted. Terminal status is now written on a detached context, and the two bundle-fetch fallback syncs are detached too — their deferred cancel fired milliseconds after the goroutine spawned, so the server silently never refreshed save-location data when the bundle was unreachable.
- **Setup-wizard choices needed a restart to take effect.** `allow_register` and `max_storage_bytes` were read once at process start, but the wizard — their only writer — runs after that. An operator who unchecked "allow registration" during setup found registration still open, with nothing saying a restart was needed. Both are now updated in place; environment variables still win.
- The PCGW sync cancellation paths checkpointed through the just-canceled context, so up to a full page budget of resume progress was lost on every cancel — the code's stated intent never ran. "Fetch bundle (full)" sent the stored index ETag, so a 304 left it parsing a nil body and failing with "unexpected end of JSON input" instead of re-importing. `restore` left the previous database's `-wal`/`-shm` beside the restored file, which SQLite would then recover against a WAL that is not its own — corruption risk in the disaster-recovery tool itself.
- Token refresh reported a hardcoded 90-day `expires_in`, so a shortened `GSBS_TOKEN_MAX_AGE` had clients schedule refresh after expiry (hard logout). Change-password omitted the 72-byte bcrypt ceiling that register and login enforce, turning a long password into a misleading 500. A swallowed size-lookup error mispriced the quota delta and produced false 413s the client outbox retried forever. `RunBackup` refuses a backup directory inside a directory it archives, which made each run archive its predecessors. Saves that fail to read are recorded in the export manifest, an `INCOMPLETE.txt`, and the audit entry rather than silently dropped from a "backup". The admin single-page PCGW refresh runs through the job runner instead of an untracked goroutine that bypassed dedup and the shutdown drain. `--env-file` no longer overrides already-set process environment, restoring the dotenv convention. The audit-log cursor paginates on `(at, id)` instead of comparing random hex ids while ordering by time. The save preview shows the version's real size instead of always "0 B". Alert and last-seen throttle maps prune expired entries instead of growing for the process lifetime.

### Fixed — client

- **An auto-update could leave the machine with no running client.** The update helper relaunched without waiting for the old process to exit, and the tray quit permanently — no retry — when the single-instance lock was already held. After a "successful" update the new instance could see "already running" and exit, leaving no watching and no pushes until the user noticed. The helper now waits for the outgoing instance to release the lock, and the relaunched process waits the old one out. Three further defects in the same lock: releasing no longer unlinks the lock file (which let two later instances each lock a different inode and both believe they held it); an acquisition error that is not "already running" now refuses to start instead of failing open into a no-op release; and `--console` mode takes the lock, which it never did.
- **The shared path resolver was replaced by a non-atomic struct copy** while the watcher supervisor, startup reconcile, and the tray rescan read it concurrently — torn slice/string reads could resolve saves to the wrong directory mid-sync, or crash. Reads now take a lock-free snapshot and replacement swaps the data fields under a write lock, with a reflection test that fails if a newly added field is left out.
- **A game disabled during a discovery scan silently resumed uploading.** Discovery held a minutes-long read-modify-write of `discovery.json` — launcher scans plus network lookups — racing the tray's toggle. User-owned fields are now re-read under the cache lock at write time, and the fixed temp-file name is unique so concurrent savers cannot tear each other's file.
- Two concurrent update-applies could write the same `.part` file and swap the running binary at once (the tray never checked the in-progress flag and the web guard was a check-then-act across two lock sections); both now go through one atomic claim. The tray's pause toggle and a WebUI settings save did an unsynchronized load-modify-save of `config.json`, so the last writer silently discarded the other's change.
- `debug-sync` returned after the first match but descended subdirectories first, so a non-recursive multi-file rule could push a single file out of an excluded subdirectory under the wrong path key; it also never enabled the conflict guard, so it could blind-overwrite a server slot without the 409 that protects another machine's newer save. `debug-sync` and `export` both skipped the account-settings call on error, which fails open — a transient failure left encryption disabled and `debug-sync` then uploaded plaintext for an encrypted account; both now share a helper that retries, caches, and assumes encryption is on when a passphrase is configured.
- The discovered-list cleanup condition was inverted, so games that started syncing stuck in the 8-slot list and uninstalled ones were kept forever. The stale-hash-cache eviction cleared the package-level cache and file but not the sync client's own snapshot, which the next push re-persisted in full — the path-key-migration heal it exists for never happened.
- The temp-file artifact filter looked for a pattern no real temp file matched, so a rescan racing a pull could upload one as a junk server slot; the crash-safety primitive also gained its first test and a sweeper for temps a crash left behind (nothing ever removed them). The auto-update throttle is stamped at the start of a check, so 24-hour checks no longer ran every ~48 hours. A malformed update URL is reported instead of panicking the client, and the apply helper re-verifies the staged binary against the digest recorded at download. Headless mode waits for the sync loop to drain rather than killing its 10 s shutdown flush mid-write. The manifest delta cursor is derived from the entries' own server-stamped timestamps, so a fast client clock no longer permanently misses deltas. The outbox retry re-read has the same write-stability gate as the watcher, so it cannot upload a torn snapshot. Downloads verify the server-advertised content hash, so export cannot archive corrupted bytes. Tray labels are truncated by rune, not byte index, which rendered non-ASCII game titles as mojibake in five places. Game-watch no longer panics on a nil map, CLI login trims only the line terminator, and a WebUI update check now refreshes the tray's install item.

### Fixed — PCGamingWiki and shared packages

- **Epic, Ubisoft, HowLongToBeat, and IGDB IDs were never populated.** The catalog read response keys the Cargo query never requested, and the wikitext fallback looked up uppercase infobox keys where PCGamingWiki writes lowercase ones. Every path yielded empty IDs, so the persisted catalog built permanently empty lookup maps and Epic/Heroic/Ubisoft installs could only ever match by title — with no error anywhere to show for it. Infobox lookups are now case- and spacing-insensitive, and Epic/Ubisoft IDs are read from the availability rows, which is also the only source still reachable. (These are PCGamingWiki's store IDs while a local install reports a different identifier, so title matching remains the fallback.)
- **Colliding wiki sections silently dropped save paths.** Section splitting keyed by normalized name and overwrote on collision, so a page with both "Game data" and "Save game data location", or any two unknown sections, kept only the last section's wikitext — dropping legacy table-format save paths outright. Colliding sections are now concatenated.
- **A truncated bundle index reset the manifest version.** The export ignored a JSON unmarshal error, so a truncated index parsed as the zero value and the next export republished version 1, breaking every consumer that gates on a monotonic version. It now refuses instead, and all three artifacts are written atomically so a crash mid-export cannot leave a half-written bundle beside a valid index.
- A missing wiki page went undetected — under `formatversion=1` the API emits an empty-string `missing` value, so redirect resolution reported success for a nonexistent page. Redirect-by-Steam-App-ID read a `Location` header from a response fetched through a redirect-*following* client, where it can no longer exist: a 100% failure rate for any caller; it now returns the final URL of the chain. An honored `Retry-After` is capped at 15 minutes, so a hostile or misconfigured 429 can no longer park the sync for the job's full 24 h deadline, and the rate-limit sleep no longer holds the mutex, so waiting callers can observe their own cancellation. The parse status "failed" was unreachable whenever the page fetch succeeded, contradicting the documented contract.

### Fixed — packaging and operations

- The AppStream release list stopped at 5.4.0, so a 5.7.1 build shipped a history that jumped straight to 5.4.0 and 5.5.0–5.7.0 never appeared in GNOME Software. The wiki changelog has a staleness gate; this file had none, and the missing releases are added.
- **Production compose ran `dendlomm/gsbs-server:latest`**, so a routine `pull && up -d` could silently jump major versions and run their migrations. The tag is now pinned and bumped deliberately each release.
- The container entrypoint chowned only the volume root and the database, so a root-owned `gamesaves/` subtree — from an older root-running image or a host-side copy — was never repaired and every save write failed with `EACCES`, with nothing in the container output to explain it. A depth-limited scan now repairs it once, keeping the fast path for healthy volumes.
- The Go Report Card badge pointed at the module path rather than the repository, so it never rendered.
- **A release build could ship a server without working SQLite support.** Building the Windows client left `CGO_ENABLED=0` set for the Linux server build that followed in the same run, producing a server binary whose SQLite driver was inert. Linux builds now enable CGO explicitly, and a release-script regression test covers the compiler settings.

### Changed

- **`GSBS_TRUST_PROXY` is now the *number* of trusted proxies in front of the server** rather than a boolean. Any non-integer value keeps meaning one, so existing `true`-style settings continue to work. See **Upgrade notes**.
- The live PCGamingWiki API test requires `GSBS_LIVE_PCGW_TESTS=1` in addition to not being `-short`. CI runs the suite without `-short`, so PCGamingWiki's policy change turned every push red; an upstream availability change should never fail an unrelated PR.

### Upgrade notes

- **Migrations 34 and 35 run automatically on first start. Back up your database before upgrading** (see [DOCKER.md](docs/DOCKER.md#data-backup)).
- **`GSBS_TRUST_PROXY` now counts proxy hops.** If you run exactly one reverse proxy, the existing value needs no change. If you run *two or more* (for example a CDN in front of your own nginx), set it to the number of proxies you control — `GSBS_TRUST_PROXY=2` — or the limiter will key on your own edge proxy's address and rate-limit all users as one. If you do not terminate through a proxy at all, leave it unset. This is a security fix: the previous behavior let anyone bypass the login limiter entirely.
- **Servers on the direct PCGamingWiki API sync source are moved to the bundle automatically.** No action is needed; the mode was already failing on every install. Admin → PCGW no longer offers it.
- **If you pinned `dendlomm/gsbs-server` in your compose file, update the tag to `6.0.0`.** The shipped `docker-compose.yml` pins it rather than tracking `latest`, so a major upgrade is always a deliberate edit.
- Clients update themselves; no manual step is required. A client older than 6.0.0 keeps working against a 6.0.0 server.

## [5.7.1] - 2026-07-18

### Changed
- Settings → Appearance now previews every choice with a real dashboard
  screenshot rendered in that scheme's palette or that layout's arrangement
  (generated from demo data — no third-party artwork ships in the binary),
  replacing the abstract mini-thumbnails.

### Fixed
- The Settings encryption-format status no longer renders as broken text
  columns (flex layout was splitting the prose into separate items).

## [5.7.0] - 2026-07-18

### Added
- **Visual previews in Settings → Appearance.** Every color scheme and layout
  option now shows a miniature dashboard drawn in that choice's own palette
  and arrangement, so picking a look is a glance instead of a guess.
- **Custom dashboard layout (widgets).** A fifth layout in Settings →
  Appearance: arrange the dashboard yourself. "Customize layout" turns every
  panel into a movable widget — reorder with keyboard-friendly buttons or
  drag and drop, hide the panels you don't use, save or reset. The
  arrangement is stored on your account like the rest of your appearance.

## [5.6.0] - 2026-07-18

### Added
- **Appearance settings, synced to every device.** Settings → Appearance picks
  a color scheme (Mint Vault, Night Ops, Phosphor, Hearth, Arcade, Foundry —
  each with dark and light themes) and a layout (Sidebar, Top nav, Dense,
  Library). The choice is stored on your account (migration 33 auto-runs) and
  the client's local pages follow it automatically after their next sync; the
  dark/light toggle stays per-browser. Admins can set a server-wide default
  with `GSBS_DESIGN`, and any look can be previewed with `?design=` /
  `?layout=` URL parameters. `docker-compose.designs.yml` runs all six color
  schemes side by side for comparison.
- Layouts genuinely rearrange the UI: Top nav turns the sidebar into a
  horizontal strip (user and admin shells), Dense compresses spacing for
  power-admin screens, and Library makes the dashboard a full-width shelf of
  cover art.

### Fixed
- Tailwind's CSS purge only scanned templates, so styles for classes emitted
  by Go code or runtime JS were silently stripped: the admin Trends line
  charts have rendered invisible since v5.4.0 and toast notifications lost
  their styling entirely. Both restored; chart marks now also carry inline
  colors so purging can never blank them again.
- Chart overhaul: bar charts get gaps, peak emphasis, honest zero-day stubs,
  per-column tooltips and hover highlighting; trend lines get an area fill
  and endpoint dot; the garbled Play-rhythm axis labels, the raw
  `71.42857142857143%` in Job reliability, orphaned Setup-health Fix buttons,
  and ragged Version-history rows are all fixed.

## [5.5.0] - 2026-07-18

Two passes: a security/safety/performance/hygiene pass from a full-project
audit, and a WebUI deep-dive (server + client) that followed it.

### WebUI — Fixed
- **Live updates work again.** The vendored SSE extension was the htmx 1.x
  version and silently broke under htmx 2 — every v5.1/v5.2 live feature
  (Live activity pulse, inbox/conflict badges, admin job progress,
  save-updated panel refreshes) had degraded to load-only with console
  errors. A small EventSource bridge now re-dispatches server events as DOM
  events, restoring all of it; panel refreshes are throttled so a bulk sync
  can't stampede the dashboard, and the stats card uses count queries instead
  of full-table scans on every event. Verified live end-to-end.
- The admin jobs panel's idle "Backlog estimate" no longer vanishes on the
  first partial refresh (the refresh handler omitted those fields); the jobs
  view-model is now passed whole so the full page and the refresh can't drift.
- Sporadic "Invalid security token" form failures are gone: CSRF tokens are
  reused and re-signed instead of re-minted on every render, so an inbox-bell
  click or background panel refresh no longer invalidates open forms.
- A template error mid-render now returns a clean 500 instead of a 200 with
  half a page (which HTMX would swap into the DOM).
- Scrolling away from the My Games grid no longer risks poisoning a game's
  cover with a 7-day "no cover" marker (aborted image loads wrote the
  negative-cache entry).
- `backup_cron` is validated on save; missing flash messages added (empty
  export, backup/integrity started, admin purges, invalid settings values)
  and the corrupt-save purge no longer flashes the PCGW wikitext message.

### WebUI — Performance
- Static assets are served with content-hash ETags, `Cache-Control`, and
  precompressed gzip (app.css: 87KB → 16KB on the wire; conditional requests
  get 304s). Previously every navigation re-downloaded ~190KB of JS/CSS plus
  fonts with no validators at all, on both the server and the client UI.
- ~900KB of image bloat removed: the client binary embedded a 413KB 512px
  icon for a 24px topbar slot (now the 35KB wordmark the branding pipeline
  intended), the server About card embedded the 501KB primary-logo master
  (now the 8.7KB favicon), and dev runs no longer serve half-megabyte
  branding masters as the topbar logo.
- Client `/status` polling no longer hits the OS keyring twice, re-reads
  discovery.json, and re-parses the full manifest every 5 seconds — all three
  are cached (mtime/in-memory), and the manifest age moved out of the tray
  lock. With the new `/events` SSE stream from the local daemon, the
  dashboard updates instantly and the fallback poll stretches to 60s —
  a real battery win on Steam Deck with the UI open.
- WebUI session auth dropped from 3 serial queries per request to one JOINed
  lookup; game detail/preview/version pages use point queries instead of
  scanning the whole library; duplicate admin-overview queries removed.
- htmx upgraded 2.0.4 → 2.0.10.

### WebUI — Improved
- The client UI reached parity on several server-UI conveniences: logs get
  Newer/Older pagination, Quick Actions gains a secret-safe "Export
  diagnostics" download, settings/encryption saves respond instantly
  (Post-Redirect-Get; the sync restart happens in the background instead of
  freezing the page up to 12s), and "Sync now" / "Open folder" report honest
  failures instead of always claiming success.
- Table ⚙ menus (columns/compact/zebra) extended to 15 more tables across
  admin users/clients, manifest, PCGW, analytics, settings, versions, and
  devices.
- Accessibility: cmdk results are a real listbox (arrow-key selection is
  announced), sortable headers work by keyboard, the inbox bell exposes its
  unread count to screen readers, and the client dashboard no longer
  re-announces the whole games list on every poll.
- Theme/token drift fixed: cmdk's theme toggle now works on admin pages,
  `.u-warn` uses the palette error color, OS badges are theme-aware, the
  Tailwind config no longer carries the retired indigo palette, and ~2KB of
  dead pre-redesign CSS was removed.
- A "data voice" typography pass: machine values (stat figures, sizes,
  timestamps, audit detail) now render in the embedded JetBrains Mono with
  tabular figures, giving numbers a consistent register across both UIs.
  Game-card titles clamp to two lines instead of cutting mid-word, the
  devices rail reads as a quiet glance summary (full controls live on the
  Devices page), the dashboard stat tile says "Devices" to match the rest of
  the product, and the client drops "4.0h"-style timestamps.
- Cover-art-forward game cards: My Games shows Steam library art full-bleed
  at its native 2:3 portrait (was a padded square crop), with the sync
  status as a haloed dot on the artwork; dashboard rows and the game-detail
  header use matching portrait thumbnails. The file-count ring overlay was
  retired — the art carries the card, the meta line carries the numbers.
- The admin area gets the standard topbar: search, notification bell, theme
  toggle, and log out now work on admin pages instead of only on the user
  dashboard.

### Security
- **SSRF blocked on notification sinks.** Webhook / Discord / ntfy URLs are now
  delivered through a guarded HTTP client that refuses loopback, private,
  link-local, ULA, CGNAT, and cloud-metadata addresses at connect time
  (DNS-rebinding-safe); user-set URLs are also validated when saved. Admin sinks
  can opt back into private targets with `GSBS_NOTIFY_ALLOW_PRIVATE=1` (self-hosted
  LAN ntfy). Previously any signed-in user could point a webhook at an internal host.
- **Storage accounting can no longer be spoofed.** The server counts actual stored
  bytes; a client-declared `X-Content-Size` is ignored, so a device can't
  under-report to evade its quota or the global limit.
- **The client's local control server resists CSRF and DNS-rebinding.** The
  loopback setup/dashboard server now enforces a loopback-only Host allow-list on
  every request and a same-origin check on state-changing requests, so a web page
  you visit can't drive `/settings`, `/api/apply-update`, `/versions/restore`, etc.
- **Per-account login lockout.** Password and 2FA steps now apply a short,
  progressive per-account lockout on top of the IP rate limit, keyed so it never
  reveals whether an account exists.
- **More endpoints rate-limited** — version download/restore, account, change
  password (strict), enable-encryption, list-clients.
- **Client secrets are encrypted at rest** when the OS keyring is unavailable
  (headless / sandboxed / `GSBS_TOKEN_STORE=file`): the device token and E2E
  passphrase are AES-GCM-wrapped with a machine key instead of left cleartext in
  `config.json`.

### Fixed
- Save deletion removes rows in a transaction before touching files, and staged
  saves are promoted before commit — no more row-pointing-at-missing-blob or a
  committed hash over stale bytes; reads hash-verify unencrypted saves and fail closed.
- `config.json` writes are fully serialized and use unique temp files, and the
  device token is published safely across goroutines during monthly rotation.
- Oversized saves (default > 256 MiB, `max_save_mb`) are skipped with a clear
  error instead of being read into memory and risking an OOM.

### Changed
- Bulk pulls no longer fsync the activity log once per applied save (coalesced writes).
- Rate limiter, `last_seen` writes, dashboard save-summary queries, and Prometheus
  metric cardinality were all made O(1)/bounded on their hot paths.
- **Admins can purge bad uploaded save data** — a per-finding "Purge slot" action
  and a "purge one game across all users" tool on the Data Integrity panel.

### Housekeeping
- CI runs the test suite on macOS and over `./cmd/...`; a gofmt gate was added;
  the Go toolchain version was aligned; Dependabot now watches Docker base images.
  README/CONTRIBUTING corrected (v5, working lint command).

## [5.4.0] - 2026-07-15

Client deep-dive release: every desktop client (Windows, macOS, Linux, Flatpak/Steam Deck)
audited, hardened, and extended with twelve requested features.

### Fixed
- **Quota, conflict, and auth errors no longer retry-storm.** A 413 push made three attempts
  (three quota toasts) and was then parked in the offline outbox for up to 7 days of 2-minute
  retries; 409 conflicts double-reported; 401s were retried as transport errors. All three now
  classify correctly, make exactly one request, and never enter the outbox. Stale entries queued
  by older clients clean themselves up on the first retry tick after upgrading.
- **Monthly token rotation no longer wedges long-running clients.** The one-shot reload latch is
  gone, the rotation ticker updates the live sync client, and pull paths reload a rotated token
  on 401 — previously a pull-only device broke after its first rotation and every device after
  its second, requiring a manual re-login.
- **Encryption fails closed.** A transient `/api/account` error at startup used to silently
  disable E2E encryption for the whole session (plaintext uploads for an encrypted account);
  the client now retries, falls back to a persisted per-server cache, and otherwise assumes
  encryption whenever a passphrase is configured.
- A local save whose failed upload aged out of the offline outbox (7+ days offline) now uploads
  on the next start when it is definitively newer than the server copy (safe compare-and-swap;
  concurrent changes surface as a normal conflict).
- `config.json` writes are atomic — a crash mid-write can no longer blank the client config.
- Desktop notifications are branded **GSBS** (previously the literal "DefaultAppName" on every
  OS; on Windows such toasts could be dropped entirely — the installer now registers a matching
  AppUserModelID on its shortcuts).
- **Heroic games are now discovered on Windows** (`%APPDATA%\heroic`) and under Flatpak Heroic;
  Lutris/Bottles/Prism scanning covers both native and Flatpak installs; the launcher-folder
  settings finally affect discovery; launcher detection on macOS probes real macOS paths
  instead of Linux ones.
- Windows: a second user on the same machine (RDP/fast user switching) can run their own
  client — the single-instance mutex is per-session; re-running the installer over a running
  tray now closes it cleanly instead of half-upgrading.
- Linux: AppImage "Run at startup" survives reboots (it recorded the temporary mount path);
  tray "Edit config" no longer hangs on a terminal `$EDITOR`; failed tray actions toast
  instead of dying silently in the log.
- Flatpak: autostart uses the Background portal (with fallback), and the tray claims its
  StatusNotifier bus name cleanly.
- The local dashboard now tells the truth: paused/metered state gets its own banner (it showed
  "All synced" with a dead Sync-now button), Insights "Saves synced (7d)" and completion toasts
  report real numbers (they were hardcoded to zero), "folders watched" counts actual folders,
  and a device whose uploads keep failing shows the error on the game row.

### Added
- **Restore from the client**: a local version-history page for every synced save with
  one-click restore — no more bouncing to the server WebUI (which remains the fallback).
- **Per-conflict resolution in the client UI**: Keep local / Use server buttons per row on
  Insights (was tray-only, all-or-nothing).
- **Recent activity feed** on Insights: a persisted timeline of this device's uploads,
  downloads, and queued saves with error details.
- **Server storage panel**: per-game synced sizes and a usage/quota meter (`GET /api/account`
  now reports `usage_bytes`/`quota_bytes`; quota was previously only visible as an error).
- **Notification levels**: All / Problems only / Silent, plus a per-upload toast toggle.
- **Quiet hours**: defer syncing inside a daily window (midnight wrap supported) with automatic
  catch-up when the window ends; **Snooze 1 hour / until tomorrow** in the tray (auto-resume,
  never persisted — a crash can't leave you permanently paused).
- **Per-game tray controls**: Sync now, Snooze 1 hour, Open save folder, and Version history
  under each synced game; a matching per-game Sync-now button on Insights.
- **Steam Deck: game-aware sync works under Flatpak again** for Steam games via Steam's own
  state file (the sandbox blocks the process scan used elsewhere); non-Steam games under
  Flatpak sync immediately (documented limitation).
- **"Folders that need access" panel** on the dashboard: every sandbox-blocked save folder
  listed with the exact `flatpak override` fix command, plus games skipped by the unsafe-root
  safety guard; docs gained a Steam Deck quick start.
- **Guided E2E-encryption setup** in the client Settings (passphrase stored via the OS keyring,
  never rendered; enabling is possible from the client, disabling deliberately stays a server
  WebUI action — new enable-only `POST /api/account/encryption`).
- **Test connection** button on the setup form — checks the server before you submit
  credentials.

## [5.3.0] - 2026-07-14

Full-project fix & polish release: client data safety, update pipeline, resilience, and WebUI consistency.

### Changed
- **`keep_local` now keeps both versions.** With the `keep_local` conflict policy, a definitively
  newer server copy no longer overwrites your local file — it surfaces as a conflict (tray +
  Dashboard → Conflicts) so you choose. Both versions survive: yours on disk, the server's in
  version history. Resolving "keep local" also no longer loops forever on cross-machine conflicts
  (it now confirms against exactly the server version you reviewed).
- Update fallback is honest: when a release has no verified manifest entry for your platform, the
  tray offers **Get update from GitHub** instead of an Install button whose download would be
  refused for lacking a checksum.
- "Skip syncing on metered connections" is disabled with an explanatory hint on macOS/Linux
  (detection is Windows-only); saving settings there no longer clears the stored value.

### Fixed
- **Clients no longer sync GSBS's own backup files.** With "Backup before overwrite" enabled
  (the default), `.gsbs.bak` files written next to your saves were uploaded back to the server
  as bogus save slots — and restored onto other devices. They (and `.gsbs.tmp` temps) are now
  excluded everywhere: watcher, startup reconcile, offline outbox, and restore. Existing
  `*.gsbs.bak` slots on the server can be deleted from the game page.
- **Pull integrity**: downloaded saves are verified against the server-recorded content hash
  end-to-end before anything is written (the server now sends the hash on the full-pull path too).
- Pull path safety: the watch-root escape guard runs before any directory or backup is created,
  and it now covers `<game-install-folder>` saves anchored to discovered install roots (they
  previously bypassed the check). The watcher and reconcile also reject home/XDG/system roots
  directly as a last line of defense, covering legacy `path_templates` configs.
- A failed pre-overwrite backup now aborts the overwrite; empty server content never clobbers
  an existing local file.
- **linux/arm64 auto-update**: `latest-client.json` now includes `linux-arm64` (releases enforce
  all 5 platforms), and the updater picks the right asset per architecture — arm64 Linux clients
  previously could never self-update.
- Windows update apply: retries while the old binary is still locked and rolls back to the
  previous binary on a failed swap (was: silent failure). macOS re-sign drops the deprecated
  `codesign --deep`, guards for a missing `codesign`, and a failed apply now relaunches the
  previous version with a tray notification instead of dying silently.
- Settings changes / adding a game no longer briefly run two sync loops in parallel; the tray
  state file can no longer be torn by concurrent writers.
- Client SSE listener: detects dead connections (idle watchdog), reloads a rotated token instead
  of reconnecting forever with a stale one, backs off to 5-minute retries after repeated 401s,
  and tolerates large events.
- WebUI: import failures now show a message on My Games (they were silently dropped); the
  Activity page's audit table refreshes live instead of toasting a promise it didn't keep;
  "Activity log updated" toasts no longer fire for every logged-in user on any account's action.
- WebUI security hardening: `?error=` codes map to fixed messages (raw query text was rendered
  inside trusted alert banners), import authenticates before parsing the upload body, and the
  dashboard event stream is capped per user like the API's.
- Broken GitHub repository links across the WebUI, README badge, and docs (404s).
- Save-rule parsing no longer discards legitimate paths containing consecutive dots
  (e.g. `saves..backup`) — only real `..` traversal components are rejected.
- Retry logic stops retrying permanent local errors (missing file, permission denied, corrupt data).

### Added
- **Admin tables unified on the shared pager**: Manifest, PCGW catalog, and Analytics → PCGW now
  use the same prev/next + rows-per-page control as the rest of the admin (htmx partial swap,
  filters preserved) instead of two bespoke full-page-reload paginations.
- Settings → Encryption Center warns about legacy-only devices unseen for 30+ days: they're
  excluded from fleet readiness and won't be able to read newly encrypted saves until updated
  (stale devices are also tagged in the device list).
- Keyboard shortcuts dialog documents "g then c" (Conflicts); error/warning toasts announce
  assertively to screen readers (and no longer announce twice).
- SECURITY.md and ARCHITECTURE.md document the legacy PBKDF2 envelope's limits and the
  stale-device encryption caveat.

## [5.2.4] - 2026-07-07

### Added
- **Native HTTPS**: set `GSBS_TLS_CERT` and `GSBS_TLS_KEY` (PEM paths) and the server serves TLS
  directly — for proxy-less LAN setups with self-signed or internal-CA certificates. The bundled
  Caddy reverse proxy remains the recommended path for public deployments.
- **Admin → Settings → HTTPS**: a new section shows whether your connection is encrypted and
  walks through both setup options (reverse proxy and native TLS, with a self-signed cert
  recipe). The Setup Health checklist's HTTPS "Fix" link now lands there instead of a dead end.

## [5.2.3] - 2026-07-07

### Fixed — noisy, slow client restarts
- **The client no longer re-downloads the full manifest on every startup.** A v2 delta merged
  over a v1-era cache mislabeled the cache as "v2", which the completeness check then judged by
  game bookkeeping it never had — forcing a full re-download forever after. Delta merges now keep
  the cache's true shape, already-mislabeled caches heal in place, and a v1 delta fetch no longer
  overwrites the cached catalog with just the changed entries.
- **Restarts are quiet.** The safety guard that refuses to watch home/system-root save paths
  (~120 games with over-broad upstream paths) logged a warning per game on every watch-path
  rebuild — every restart and every 15-minute refresh. It's now one summary line
  ("N manifest save paths … not watched"), with per-game detail at debug level.

## [5.2.2] - 2026-07-07

### Changed
- **The green gradient frame around the WebUI is gone** — the app shell now fills the window
  edge-to-edge on both the server dashboard and the client's local pages. The mint→teal
  gradient remains only on the login and setup screens.

## [5.2.1] - 2026-07-06

### Added
- **Install updates from the client's Status page**: the update card now has an "Install now"
  button driving the same verified download-and-restart flow as the tray (Flatpak and
  manual-download platforms get honest answers instead).

### Fixed — accessibility (axe-core audit: 0 violations on all audited pages)
- Muted text (timestamps, labels, hints) now meets WCAG AA 4.5:1 contrast in both themes; the
  palette gate enforces the stricter bar going forward.
- Every page has a proper level-one heading for screen readers; action columns are labelled;
  empty-state and notification-panel heading levels corrected.

## [5.2.0] - 2026-07-06

### Added — connected features (v5 overhaul, phase 3; migrations 30–32)
- **Web Conflict Center** (`/dashboard/conflicts`, chord `g c`): push conflicts are now recorded
  server-side and visible across all devices — plain-language cards explain who collided on what,
  with "Keep server version", a version-history escape hatch, and guidance for keeping the
  device's copy from the tray. Outbox retries collapse into one entry; a successful push
  auto-resolves the slot's conflicts. New API: `GET /api/conflicts`, `POST /api/conflicts/resolve`.
- **In-app Notification Inbox**: the topbar bell. Every notification event (conflicts, quota,
  new devices, logins, backups, stale devices) lands in a per-user inbox with live unread badge
  and deep links — no webhook required. Global events fan out to admins. New API:
  `GET /api/inbox`, `POST /api/inbox/read`.
- **Encryption Center** (Settings): see whether your fleet has switched to modern Argon2id
  encryption — and which device by name is holding it back — plus per-device capability and
  per-game encrypted coverage.
- **Play-session markers**: game-aware clients report play sessions (`POST /api/sessions`);
  the version timeline annotates saves — "during a 1h34m session on Steam-Deck".
- **Per-game conflict policies get a UI**: edit, remove, and add per-game overrides in the
  client's Settings (previously config.json only).
- **PCGW guided status**: the admin PCGW page opens with one plain-language recommendation and
  the single button that fixes it (empty catalog / failed pages / backlog / bundle errors).

### Changed
- First database schema change since 4.1 (migrations 30–32: conflicts, inbox, sessions).
  Migrations run automatically on first start; back up before upgrading as always.

## [5.1.0] - 2026-07-06

### Added — live insight & self-care features (v5 overhaul, phase 2)
- **Live Sync Pulse**: the dashboard's right rail now streams sync activity in real time —
  "<device> synced <game>" entries appear the moment a push lands, and device rows flash a
  "syncing now" pulse. The `client-activity` SSE event now carries device, game title, size,
  and timestamp (old clients are unaffected).
- **Device Health**: the Devices page shows each client's app version, a "hasn't synced in
  N days" callout for stale devices, and a truthful token-expiry countdown. The client now
  **rotates its device token automatically every month** (against the 90-day server expiry),
  so long-lived installs never silently expire into a forced re-login.
- **Setup Health**: the admin overview's static getting-started list is now a live checklist —
  HTTPS detected, backup health, first device, first sync, notifications tested, admin 2FA —
  each with a fix link.
- **Restore confidence**: Insights shows every user the server-backup and integrity-check
  status (last run, success/failure, or "not configured") — proof your saves are recoverable.
- **Storage breakdown**: Insights lists each game's live-save vs version-history footprint and
  its retention policy, with a one-click **Prune** that trims history down to policy (audited;
  newest versions always kept).

## [5.0.0] - 2026-07-06

### Changed — full UI redesign (v5 visual overhaul, phase 1: parity)
- **New design language across the entire WebUI** (server and client), locked against the v5
  dashboard mockup: dark charcoal app shell floating on a mint→teal gradient backdrop, one
  disciplined teal accent, green/amber/red/cyan reserved for status meaning. Light theme derives
  from the same tokens (the gradient backdrop is the signature look in both themes).
- **New app shell**: user pages get a left sidebar with icon nav pills (Dashboard, My Games,
  **Devices** — now in primary navigation, Insights, Settings, Admin); the topbar becomes a
  rounded search pill (command palette), theme toggle, and account controls. On phones the
  sidebar is an off-canvas drawer.
- **Dashboard redesign**: a "Recent games" card grid (cover art, sync-status glyph, green health
  check badge, teal "View Versions" pill) with the Devices panel in a contextual right rail;
  quick-access tiles retired in favor of the sidebar.
- **Accessibility**: every filled teal element uses dark text (WCAG AA ≥6:1 — the mockup's
  white-on-teal fails contrast and was deliberately corrected); new `prefers-reduced-motion`
  support collapses all animation; new `script/check-contrast.py` validates 24 token pairings in
  both themes.
- **Tray icons** re-tinted from a single palette table that mirrors the web design tokens.
- Design blueprint (parity inventory, per-screen specs, flows, architecture, roadmap) lives in
  `docs/design/ui-overhaul/`.

### Fixed
- Client local WebUI: the logs page "Export CSV" button now works (`/logs/export.csv` was never
  registered as a route).
- `/api/openapi.json` now reports the running server's version instead of a stale hardcoded
  string.

## [4.3.0] - 2026-07-05

Login fix for admin-created accounts, a full table overhaul across the WebUI, security dependency bumps, and saner sync-schedule defaults.

### Fixed

- **Users created from Admin → Users can now log in from the desktop client.** That form was the only account-creation path without password rules, while both login endpoints rejected passwords under 8 characters before even checking them — so admin-created accounts with short passwords could never sign in anywhere (it looked like "only admins can log in"). The create-user form now enforces the same 8–72 character rule as the setup wizard, and login itself no longer applies a minimum length (only the bcrypt 72-byte ceiling), so **existing short-password accounts start working immediately — no reset needed**.
- **The client no longer trims whitespace off passwords**, which made passwords with leading/trailing spaces work on the web but silently fail in the client. Login failures now show the server's actual reason ("bad credentials", …) instead of a bare HTTP status.
- **SSE connection-cap eviction is deterministic.** Eviction ordered connections by wall-clock time; on Windows, back-to-back connections could tie and a random one was evicted. A monotonic sequence number now decides.

### Added

- **Every WebUI table grew up.** Activity & Jobs, Server Logs, and dashboard Recent Activity now paginate instead of truncating: shared Prev/Next pager with per-page selector (10/25/50/100), header count badges, and sortable columns. The Jobs table shows *all* job types (not just PCGW sync) with job and status filters that survive live refreshes; the audit log gets an action filter, debounced search, and a filtered CSV export; Server Logs page back through history with Newer/Older and a total-match count; Recent Activity gets a Load more button that respects the category tabs.
- **Per-table customization.** Each table has a "Table ⚙" menu: show/hide individual columns, compact row density, zebra stripes — remembered per table in your browser.

### Changed

- **Default schedules moved to weekly Monday 03:00** for both the S3 bundle fetch (was daily 04:00) and the PCGW API sync (was Sunday 03:00), timed after the public manifest publisher's Sunday run so a fetch always picks up a finished publish. Existing saved settings are untouched.
- **The client's default pull interval is now 6 hours** (was 5 minutes). File changes still push immediately; the interval only bounds how stale a pull-only client can get. Existing client configs keep their value.

### Security

- **Fixed CVE-2026-39821 (9.6 critical) and five medium CVEs** by bumping `golang.org/x/net` to v0.56.0 (plus patch releases of x/crypto, x/sys, x/mod, x/time). `govulncheck` is clean.
- **Docker image moves to Alpine 3.24.1**, picking up sqlite-libs 3.53.2 and busybox 1.37.0-r31 — clearing CVE-2026-11822/11824 and CVE-2025-60876, which remain unpatched on the 3.23 branch.

## [4.2.0] - 2026-07-05

macOS correctness release: the Mac client now understands it's a Mac, and can update itself.

### Fixed

- **The macOS client no longer treats itself as Linux.** Path resolution gained a real `macos` platform: the client now matches the manifest's macOS save rules (previously it applied *Linux* rules on the Mac), resolves against `~/Library/Application Support`/`~/Library/Caches`, and discovery scans the Mac locations for Steam, Epic, and Heroic — so installed games are actually detected. This fixes a serious bug where a mislabeled catalog entry ("12 Orbits") resolved to `~/Library/Preferences` on every Mac and synced hundreds of unrelated system `.plist` files to the server as game saves. If you ran the 4.0–4.1 macOS client, delete that game's saves on your server (My Games → per-game delete).
- **The watch-safety guard now covers macOS.** `~/Library` and its key subfolders (Preferences, Application Support, Containers, Caches, …) join the home/XDG/Windows roots that GSBS refuses to watch wholesale, so bad catalog data can never again sweep up system files — regardless of what the manifest says.
- **Catalog ingest no longer widens single-file save locations into whole-directory rules.** A PCGW path ending in a specific file (e.g. a `.plist`) previously lost its filename during normalization and became a sync-everything rule on the parent folder. Templates now keep the file/glob component. Run a full PCGW resync after upgrading the server so existing catalog entries regain their filenames; until then the new safety guard blocks the over-broad ones.
- **Fixed a client deadlock that froze the tray and the local WebUI.** The first synced save for a game the tray hadn't seen before locked the tray state forever — the local dashboard then hung on "Checking status… Connecting to the local client.", the tray menu stopped updating, and watcher uploads stalled until restart.

### Added

- **macOS client auto-update.** Releases now ship raw `gsbs-client-darwin-arm64/amd64` binaries alongside the DMGs, and `latest-client.json` covers all four platforms (checksummed, enforced at release time). The Mac tray's "Install update" downloads the verified binary, swaps it inside `GSBS.app`, re-signs the bundle ad-hoc, and relaunches — the same one-click update Windows and Linux already had. If a release has no Mac binary (anything before 4.2.0) or a self-update ever fails, the tray opens the GitHub releases page instead so the DMG route is one click away.

## [4.1.1] - 2026-07-04

Critical macOS fix plus tray polish.

### Fixed

- **macOS client now shows its menu-bar icon.** The tray was only started on Windows and Linux, so the 4.1.0 macOS `.app` launched as an invisible background process with no Dock icon and no menu-bar icon — there was no way to log in or interact with it. macOS now runs the same menu-bar tray as the other platforms (new `tray_darwin.go`; game-aware sync, autostart, and browser login all work). **macOS users on 4.1.0 should update.**
- **Fixed a data race in the tray.** The synced/discovered game slot IDs were written by the refresh loop while the menu click handlers read them without synchronization; clicking a game row could occasionally open the wrong game's history. Refreshes are now serialized and the slot IDs are read under a lock.

### Changed

- **Cleaner system-tray menu.** Conflict controls no longer occupy three permanently greyed-out rows — they collapse into a single "⚠ Resolve N conflicts" submenu that appears only when a game changed on two devices (with clearer "overwrite server / overwrite local" labels and a new "Review each in browser…" option). The pending-uploads and error rows stay hidden until they apply, and a redundant separator was removed, so the healthy-state menu is compact.
- **macOS DMG bundle is now ad-hoc code-signed.** A completely unsigned bundle triggered the dead-end "GSBS is damaged and can't be opened" dialog; ad-hoc signing (still free, no Apple Developer account) gives the softer "can't verify the developer → Open Anyway" flow instead. First launch still needs a one-time approval (right-click → Open, or `xattr -cr /Applications/GSBS.app`); full notarization remains out of scope.

## [4.1.0] - 2026-07-04

### Added

- **Analytics deep-dive across both UIs.** The server Insights page grew from 5 panels to a full picture: 7/30/90-day window selector, data-synced-per-day chart, per-device activity attribution, play-rhythm charts (weekday/hour), most-active games, version-history depth, a save-vs-config storage split, and a "Protection at a glance" row (backups, 2FA, encryption coverage, devices online) — with live refresh on sync events. Admin analytics gained a **Fleet Activity** tab (fleet-wide sync volume, data synced, active users/day, manifest downloads, audit-action charts — the first admin view of real save-sync activity), adoption panels (client version + OS distribution, 2FA/encryption adoption, signups-over-time, job reliability), and a 30/90/365-day trends selector over the full two years of retained snapshots. New indexes (migration 29) keep the fleet-wide aggregations fast.
- **Client "Sync insights" page.** The tray client's local UI now has an Insights page: persisted sync-cycle history (survives restarts — previously this data evaporated), success rate, per-day activity, a per-game state table with one-click "Reveal folder", a full conflicts panel (what happened, which policy won), and the offline upload queue with retry ages. Plus tray menu shortcuts for Settings and Insights.
- **2FA recovery codes.** Enabling two-factor authentication now issues 10 one-time recovery codes (shown once, with copy/download; stored only as hashes). The login page accepts them when your authenticator is lost, Settings shows how many remain and can regenerate a fresh set, and a notification warns when you're running low.
- **Client 2FA logins.** `gsbs-client login`, the tray login, and the setup page now support accounts with two-factor authentication (previously the client could not complete the TOTP step at all).
- **Branded error pages** (404/403) replace the plain-text ones, keyboard shortcuts (`g` chords + `?` help overlay), a command-palette "Recent pages" section, client-side sortable admin tables, password show/hide toggles with a strength meter on every password form, and a real multi-step setup wizard (Account → Access → Storage → Extras → Review).

### Changed

- **Client WebUI rebuilt to server quality.** The tray client's local pages were rewritten on the server UI's foundation: shared layout, light/dark theme with a topbar toggle (follows your OS preference and the same saved choice as the server UI), a sync-status hero ("All synced / Attention needed / In game — sync deferred") with a re-login button when access expires, real "Sync now" completion feedback, a next-sync countdown, catalog search with result badges and keyboard-friendly rows, persisted log filters, and real quick actions (check for updates, reveal folders). All ~15 inline scripts and ~141 inline styles are gone; the loopback server now sends the same strict Content-Security-Policy as the server WebUI, locked by a new template test.
- **WebUI polish pass.** Fixed the admin "Verify now", "Backup now", and "Send test notification" buttons (a CSRF field-name mismatch made all three fail with "Invalid security token"), un-styled admin buttons/radios, and the toast system (info styling, duration, positioning). Removed the Google Fonts CDN from login/register — the CSP now allows no external hosts at all. Auth pages honor the theme, the 2FA-code login page got branding and a recovery-code path, admin settings gained a section anchor nav and a sticky unsaved-changes save bar, quotas are entered in GB instead of raw bytes, the PCGW game detail page renders parsed save locations as readable tables instead of Go struct dumps, log tables tint error/warn rows, times show relative with exact-on-hover, empty states and loading skeletons are consistent everywhere, and every emoji icon was replaced with a crisp SVG set.
- macOS fixes: devices now report `darwin` instead of `linux`, and "open log/folder" uses the native `open` command.
- New `script/ui-smoke.sh` boots a throwaway server and sweeps every WebUI route (wizard → login → all pages, strict-CSP assertion) — run it before releases.
- **macOS client now ships as a `.dmg`.** Instead of a raw binary tarball, the macOS client is delivered as a drag-to-Applications disk image containing a proper `GSBS.app` bundle (menu-bar app, custom icon). The app is still unsigned/un-notarized (no paid Apple Developer account), so first launch needs `xattr -cr /Applications/GSBS.app` — documented in INSTALL.md. Both DMGs (Apple Silicon + Intel) are checksummed in `SHA256SUMS`. The macOS **server** continues to ship as a tarball.

## [4.0.0] - 2026-07-04

Major release: full-project security & reliability audit fixes plus new flagship features. One startup behavior change (see **Upgrade note** below).

### Added

- **Zero-configuration first run + web setup wizard.** The server now starts with **no required environment variables**: it generates its own session secret into the data volume (`gsbs-keys/session.secret`) and, while no user exists, opens a browser setup wizard to create the admin account (the first user is the administrator) and choose registration, storage-limit, and backup options. Operational settings are now resolved `environment variable > database setting > default`, so container/GitOps users keep full env control while everyone else can configure entirely through the UI. The wizard deactivates once any account exists and locks 60 minutes after startup for safety.
- **Game-aware sync.** The client now detects running games (a lightweight process scan matched against known install folders, every 15s) and defers that game's pushes *and* pulls until it exits — no more half-written saves uploading mid-session or the server overwriting a save the game has open. On exit, pending saves flush immediately and a pull runs. The tray shows "In game — sync deferred". On by default (`game_aware_sync: false` disables; `game_scan_interval` tunes). Not available under Flatpak (the sandbox hides host processes) — sync simply behaves as before there.
- **Built-in server backups with one-command restore.** A scheduled job (Admin → Settings → Backups, or `GSBS_BACKUP_DIR`) snapshots the database (`VACUUM INTO`), the encryption key files, and all stored saves into a `tar.zst` archive, keeps the newest N locally, and optionally uploads to any S3-compatible bucket (`GSBS_BACKUP_S3_*`, credentials env-only). Restore with `gsbs-server restore <archive>` — full runbook in the new docs/RESTORE.md. "Backup now" button included.
- **Notifications.** Webhook (JSON), Discord, and ntfy alerts — server-wide (admin settings, with per-event toggles and a test button) and per-user (own Settings page): sync conflicts, quota at 80%/exceeded, new device connections, new web logins, backup results, and devices that stop syncing for N days.
- **Save archive export & import.** Download real save files as a zip — per game (with optional version history) from the game page, or the whole account from My Games — each with a manifest that lets any GSBS server re-import it (validated exactly like client pushes: path checks, size caps, quota). New `gsbs-client export` command downloads and locally **decrypts** your saves into the same importable format.
- **Per-game controls.** Per-game version-retention overrides on the server (admin settings) and per-game conflict-policy overrides on the client (`conflict_policy_overrides` in the config).
- **Localization framework.** A message catalog (`pkg/i18n`) with English as the complete source of truth; translators add a language by dropping a JSON file, missing keys fall back to English, and users pick their language in Settings. English-only this release — see CONTRIBUTING for how to translate.
- The Devices page now shows each device's app version.
- **Weekly data-integrity verification.** A new `integrity_check` job re-hashes every stored save against its recorded checksum and reports problems (hash mismatch, missing file, unreadable file) on the admin overview, with a "Verify now" button. Client-encrypted saves are skipped — the server cannot read them by design. Findings clear automatically once a slot verifies clean again.
- **History pruning.** The audit log, manifest-fetch log, and stats snapshots are now pruned on a daily schedule (defaults: 180 / 30 / 730 days; `GSBS_AUDIT_RETENTION_DAYS`, `GSBS_MANIFEST_FETCH_RETENTION_DAYS`, `GSBS_STATS_RETENTION_DAYS`, `0` = keep forever). Optional age-based save-version pruning via `GSBS_SAVE_VERSION_MAX_AGE_DAYS` (off by default; always keeps the newest 3 versions per file).
- **Server log rotation.** File logging (`GSBS_LOG_FILE`/`GSBS_SERVICE_LOG_PATH`) now rotates by size — 20 MiB × 3 backups by default, tunable via `GSBS_LOG_MAX_BYTES` / `GSBS_LOG_MAX_BACKUPS` (`GSBS_LOG_MAX_BYTES=0` restores unbounded append).
- **Disk-full protection.** Pushes are refused with HTTP 507 *before* any bytes are written when the storage volume is nearly full (free space < 2× payload + 256 MiB). Clients queue the save in their offline outbox and retry automatically.
- Dashboard: the storage gauge now reflects total stored bytes **including version history** (what the quota actually enforces), with a warning banner at 80% and when over quota.

### Security

- **Two-factor secrets are now encrypted at rest.** TOTP seeds are sealed with AES-256-GCM under a key file stored *outside* the database (`gsbs-keys/totp.key`, auto-created beside it; `GSBS_TOTP_KEY_FILE` overrides). Existing secrets are re-encrypted on upgrade. **Back up the `gsbs-keys/` directory together with your database** — a restore without it fails closed (recovery runbook in TROUBLESHOOTING).
- **Save encryption upgrades to Argon2id automatically.** A new `gsbs2:` format replaces PBKDF2 with Argon2id (64 MiB, t=3). Clients report their version to the server, and an account switches to writing the new format only once **every device seen in the last 30 days** can read it — mixed fleets keep working with zero coordination. `crypto_v2: true/false` in the client config forces or pins the format; all clients read both formats forever.
- **Changing your password now logs out everything else.** The API endpoint revokes all other devices' tokens and all browser sessions (it previously revoked nothing); the WebUI now also drops other browser sessions. Enabling 2FA revokes existing client tokens so every device proves the second factor. TOTP codes are single-use — replaying a just-used code within its 30-second window is rejected.
- **HTTP hardening:** the server now sets read/header/idle timeouts and per-request write deadlines (Slowloris/slow-reader protection) with rolling deadlines that keep SSE streams alive; the gzip push path caps the raw compressed body; the server verifies the client-declared content hash on unencrypted pushes (mismatch → 400) instead of trusting it.
- **Optional strict protection for old clients:** a new admin setting (*Settings → Sync Safety*) rejects precondition-less overwrites from pre-4.0 clients when the save was last written by a different device. Off by default.
- **Storage quotas are now real limits.** Enforcement moved inside the database write transaction (concurrent pushes can no longer race past the limit) and usage now counts version history — previously only current saves counted, so real disk use could reach ~8× the configured quota. Users already over the new accounting are grandfathered: their saves keep syncing as long as usage does not grow; only growth is blocked.
- **Supply chain:** releases now ship a signed build-provenance attestation (verify with `gh attestation verify`) and an SPDX SBOM; CodeQL and Dependabot run on the repository; the linter gained `errcheck` and `gosec`; builds moved to Go 1.26.
- **WebUI two-factor (TOTP) verification and registration are now rate-limited** with the same per-IP limiter as password login. Previously an attacker who knew the password could brute-force the 6-digit code without throttling, and open registration could be spammed.
- **`GSBS_SESSION_SECRET` strength is now enforced at startup**: the server refuses to start with a secret shorter than 32 characters or a known placeholder value. For local development only, set `GSBS_INSECURE_DEV_SECRET=1` to bypass (the dev compose file does this automatically).
- The auto-generated `/metrics` bearer token is no longer written to the log in cleartext — only a SHA-256 fingerprint prefix is logged. Set `GSBS_METRICS_TOKEN` explicitly to scrape metrics.
- Version-download filenames are fully sanitized before being placed in the `Content-Disposition` header.
- `docker-compose.yml` now sets `no-new-privileges`, a memory limit, and a PID limit on the server container.

### Fixed

- **A new device's first sync can no longer overwrite another machine's save.** The first-push safety precondition is now always on (previously it was disabled under the default `last_write_wins` policy): if the server already holds a different save for a file this device has never pushed, the push surfaces a conflict in the tray instead of silently clobbering. `last_write_wins` still governs all subsequent pushes and pulls.
- **Clock differences between machines can no longer decide sync winners.** The client estimates the server's clock offset from response headers and treats timestamps within a 2-minute window as simultaneous: under `last_write_wins` that now surfaces a conflict instead of letting whichever machine's clock runs fast silently win; `keep_local`/`keep_server` resolve the window per their policy.
- **Startup reconciliation no longer uploads blindly after a network hiccup.** If the server's save list cannot be fetched, reconcile now skips entirely (previously it pushed *every* local file unguarded, which could overwrite newer server saves) — the watcher keeps syncing real changes safely and reconcile retries on the next start.
- **Slow in-place save writes are detected before pushing.** The client re-checks the file after reading; if the game is still writing (size/mtime moved) the push is re-queued instead of uploading a torn snapshot, with a cap so hot files still sync.
- **A failed database transaction can no longer destroy a save file** (filesystem storage mode). New content is staged beside the canonical file and only renamed into place after the transaction commits; previously the old save was overwritten first and then deleted on rollback, losing the last good copy. Orphaned staging files are swept at startup.
- **Client save writes are now crash/power-loss durable**: pulled saves, conflict records, the offline outbox, and the push hash cache are fsynced before the atomic rename. Previously a power cut at the wrong moment could leave a truncated or empty file.
- **Locked-file detection on Windows now checks the OS error code** (`ERROR_SHARING_VIOLATION`/`ERROR_LOCK_VIOLATION`) instead of matching English error text, so saves locked by a running game are correctly queued to the outbox on localized Windows installs.
- Pulls for legacy server rows that lack a content hash now respect the configured conflict policy instead of silently overwriting the local file.

### Changed

- **The `.deb` package no longer depends on `libayatana-appindicator3`** — the tray has been pure-Go D-Bus (StatusNotifierItem) since the systray upgrade, so the library was never linked. On GNOME, install the [AppIndicator extension](https://extensions.gnome.org/extension/615/appindicator-support/) to see the tray icon (this was already required; it is now documented).
- CI: Windows tests now run with the race detector; a `CGO_ENABLED=0` client build check guards the Flatpak (pure-Go tray) configuration on every push; release tooling versions are pinned.
- Docs: Flatpak install and troubleshooting coverage added to README/wiki; wiki changelog now has a freshness gate; SECURITY.md gained a deployment-hardening section.

### Upgrade note

- Deployments using a `GSBS_SESSION_SECRET` shorter than 32 characters will not start after upgrading until the secret is replaced (`openssl rand -base64 32`). Rotating the secret logs out active WebUI sessions; API clients are unaffected.
- **Storage usage will appear higher after upgrading** — quotas now count version history (up to `GSBS_SAVE_VERSION_RETENTION` ≈ 8 copies per file), which better reflects real disk use. Nobody loses data and existing over-quota users keep syncing (shrink/replace allowed, growth blocked); raise quotas or lower version retention if users hit limits unexpectedly.
- History tables are pruned by default from this release (audit 180 days, manifest fetches 30, stats snapshots 730). Set the corresponding `GSBS_*_RETENTION_DAYS` variable to `0` to keep records forever.
- **Back up the new `gsbs-keys/` directory together with your database.** It holds the at-rest encryption key for 2FA secrets; a database restored without it has 2FA fail closed (see the TROUBLESHOOTING runbook to recover).
- **Changing a password now logs out other devices and browsers** on both the API and WebUI — this is the intended behavior; affected clients show their normal re-login prompt.
- Encrypted saves migrate to the stronger Argon2id format automatically once every device on the account runs ≥ 4.0.0 — no action needed. Keep any device you still use updated, or pin `crypto_v2: false` in its config if it must stay on 3.x.

## [3.2.3] - 2026-06-26

### Fixed

- **Cover art now resolves for games whose Steam App ID lives only in the PCGW infobox** (e.g. *The Witcher 3*). The cover proxy read only the Cargo `steam_appids` column, which PCGW frequently leaves empty even for Steam games; it now falls back to the infobox-derived ID the same way the save-path manifest does.
- Cover "no art" results are no longer cached permanently — the negative-cache marker now expires after 7 days and is removed on a successful fetch, so covers self-heal once a manifest sync supplies a missing Steam App ID. (To refresh immediately, use **Settings → Cover Art Cache → Clear cover cache**.)

## [3.2.2] - 2026-06-26

### Added

- **Game cover art on My Games.** Game cards and the game detail header now show real Steam cover art. The server fetches a game's `library_600x900.jpg` from Steam's public CDN on demand (using the Steam App ID already in the manifest), caches it to disk, and serves it locally at `/covers/{game_id}` — so browsers never call Steam directly. Games without Steam art fall back to the existing generated icon tile.
  - Cache directory is `GSBS_COVER_ROOT` (default `/app/data/covers`). Covers are cached effectively indefinitely; an admin **Settings → Cover Art Cache → Clear cover cache** control forces a re-fetch. Missing/absent covers are negatively cached so the server doesn't re-poll Steam on every view.

### Notes

- No new dependencies, no database schema changes, and no external image pipeline — covers are sourced directly from Steam's CDN per game on demand.

## [3.2.1] - 2026-06-25

### Changed

- **Dashboard:** the Recent Activity feed is now a tabbed section (All / Saves / Devices / Security), and the redundant Synced Saves panel at the bottom was removed — synced saves now live on the dedicated My Games page.
- **Admin overview** now opens with a branded About card (logo, version, and quick links).

### Fixed

- **Admin Users:** the row "Actions" dropdown was being painted underneath the next row's sticky cell, making it hard to read. The open row's cell is now raised above its siblings.
- **S3 sync history:** S3 bundle syncs are now recorded in the PCGW Sync History (mode `bundle`) with success/failure status and the per-sync change count, and the "Latest sync run" timestamp reflects them. Previously the Sync History was empty when using the S3 bundle source.
- Steam App IDs extracted from a PCGW infobox are now returned in a stable order (main edition before the "side" alternate edition) instead of relying on map iteration order.

## [3.2.0] - 2026-06-25

### Added

- **Dedicated "My Games" page** (`/dashboard/games`) — a grid/list browser of your synced games with generated cover-tile icons, per-game health status (healthy/stale), search, status filtering, and sorting (recent/name/size/files). Includes CSV/JSON export of save metadata and bulk-delete of multiple games from the list view.
- **Game detail page** (`/dashboard/games/{id}`) — sticky header, metric cards (files, total size, last sync, encryption), a per-category save-file explorer with inline text preview, and an insights sidebar that highlights the largest recorded change and the device that made it.
- **Insights page** (`/dashboard/analytics`) — a per-day sync-volume chart, top games by storage, connected-device list, and backup-health alerts (e.g. "device X hasn't synced in N days").
- **Devices page** (`/dashboard/clients`) — manage connected devices with live online/offline status, rename, and revoke.
- **Command palette** (`Ctrl`/`⌘`+`K`) — global search across pages and games with full keyboard navigation.
- **Admin per-user drill-down** — a read-only view of any user's insights, linked from the Users page.
- **Dashboard refresh** — a storage-usage gauge, quick-access tiles, and an activity feed with status-coloured events.

### Changed

- Refreshed the admin sidebar with icons and collapsible sections (persisted per browser).
- Save version history now records and displays the per-version byte change and the device that wrote each version.

### Backend

- Schema migration (v21): `save_versions` now stores `client_id` and `change_bytes` per version.
- Added per-user sync-volume and largest-change aggregation queries, a per-user device rename, and a `client-activity` SSE event broadcast on push.

## [3.1.7] - 2026-06-25

### Fixed

- **Linux/Proton: saves now actually upload.** Discovered Steam games resolved their Proton `compatdata` save path for the readiness check, but the watch path then stored the raw *Windows* template (e.g. `%LOCALAPPDATA%\\...`) instead of the resolved path. The watcher and reconcile re-resolve that template with a non-Proton resolver — on Linux `%LOCALAPPDATA%` maps to `~/.local/share/...`, which doesn't exist — so the watcher registered `0` paths and nothing synced ("3 active watch paths" but `watcher_paths count=0`). The watch path now stores the resolved compatdata path for Proton candidates, so both the watcher and reconcile use the real save folder.

## [3.1.6] - 2026-06-24

### Fixed

- **Nested save files now upload (reconcile regression from 3.1.4).** Making the initial scan honor non-recursive rules was too broad: plain game-folder rules default to non-recursive, so the scan stopped descending into subfolders and nested saves weren't pushed to the server. The scan now recurses for normal game folders and only restricts to the top level for named-file rules anchored at a broad root (the home-folder safety case).
- **Accurate Linux/Proton readiness.** The tray "Discovered games" status (and `debug-sync`) didn't account for Proton candidates, so Steam Windows games on Linux always showed "no saves for this OS" even when they resolve via the compatdata prefix. `DiagnoseGameSync` now mirrors the real watch logic (Proton-aware) and reports the true reason (ready to sync / save folder not found).

## [3.1.5] - 2026-06-24

### Fixed

- **Linux/Proton: Steam games now show up and resolve.** On Linux, Windows-platform PCGW games (e.g. *Ori and the Will of the Wisps*, *The Witcher 3*) didn't appear in the add-game search and showed "no saves for this OS" in the tray. Root cause: the manifest entries served to the client had empty `steam_app_ids` (PCGW's Cargo field is often empty and bundle-imported catalogs store null), so the client never treated them as Proton candidates. The server now fills `steam_app_ids` from the game's PCGW infobox **at serve time for the v1 manifest too** (v2 already did) — robust against manifest-bundle re-imports — and the client's add-game search now includes Proton-eligible Windows games on Linux (resolving to the `compatdata` save path).

## [3.1.4] - 2026-06-24

### Added

- **Sync games that save directly in the home/user folder.** A top-level root (home, `%USERPROFILE%`, `~/.config`, etc.) may now be watched for **specific named files, non-recursively** — so a game that drops a known save file straight in `$HOME` syncs cleanly, while broad/wildcard/recursive rules on such roots stay blocked. Applies to manifest entries and manual adds (which are watched non-recursively when anchored at a root).

### Fixed

- **Reconcile honors non-recursive rules.** The initial scan previously walked the *entire* directory tree regardless of a rule's recursive flag (only filtering which files to upload). It now skips subdirectories for non-recursive rules, so a named-file-in-home rule no longer traverses all of home.
- The home/root safety guard is confirmed to cover **Windows and macOS** as well as Linux (it's derived from the resolver's `%USERPROFILE%`/`%APPDATA%`/`%LOCALAPPDATA%`/`Documents` etc.), exercised by the cross-platform test on the Windows CI runner.

## [3.1.3] - 2026-06-24

### Fixed

- **Critical — never watch your whole home folder.** A save rule that resolved to the home directory or a top-level root (e.g. a game whose Linux save path resolved to `$HOME` with no game-specific subfolder) made the client recursively watch and upload *everything* under it — dotfiles, shell history, caches, other apps' data. The client now refuses any watch directory that is the home dir or a top-level XDG/system root (`~/.config`, `~/.local/share`, `~/.cache`, `~/.var/app`, `~/Documents`, `%APPDATA%`, etc.). This applies to discovered games, manually-added folders, and any previously-saved watch path. Only game-specific subfolders are watched.

### Added

- **Dashboard: "Delete all" per game.** Removes every synced save (and its versions) for a game in one action — useful for purging files uploaded before the fix above. Per-file Delete is unchanged.

## [3.1.2] - 2026-06-24

### Changed

- **Flatpak tray icon now renders in the sandbox**: switched the system tray from `getlantern/systray` to `fyne.io/systray`, whose Linux backend is a pure-Go StatusNotifierItem implementation that sends the icon as a D-Bus pixmap. The old library wrote the icon to the sandbox's `/tmp` and asked the host panel to load it by that path — invisible outside the sandbox, so the Flatpak tray showed no icon. As a result the client is now pure Go on Linux/Windows (no CGO), and the Flatpak no longer builds the libayatana-appindicator/libdbusmenu stack.
- **Flatpak runtime**: moved from the end-of-life GNOME 47 runtime to the Freedesktop 24.08 runtime (GTK is no longer needed). Clears the software center's "stopped receiving core updates" warning.

### Fixed

- **Flatpak store listing**: app-stream screenshots pointed at old-branding placeholder images; they now reference real client screenshots.

## [3.1.1] - 2026-06-24

### Added

- **Dashboard "Synced Saves" redesign**: the flat one-row-per-file table is now a collapsible **Game → category (Saves/Config) → files** tree. Files show their real name and folder (from the stored relative path) instead of a path hash, with per-group counts, total size, last-synced time, and an encrypted badge. Games with many files collapse to a single row; search matches filenames and expands matches.

### Fixed

- **Steam/Proton save paths on Linux**: Steam App IDs are now read from the PCGW infobox (`steam appid`) when the Cargo `Steam_AppID` field is empty (e.g. *Ori and the Will of the Wisps*). Without the App ID, Linux clients could not translate a Windows save template (e.g. `%LOCALAPPDATA%\…`) into the Proton `steamapps/compatdata/<appid>/pfx/drive_c/…` location, so only the raw Windows path was shown. Applied at manifest serve-time (fixes existing/bundle-imported data with no re-sync) and at projection-time (correct at rest for future syncs).

## [3.0.3] - 2026-06-18

### Fixed

- **Dashboard stats crash**: save summary queries used `LENGTH(content)` for `size_bytes`; filesystem-backed saves (`GSBS_SAVE_ROOT`) store NULL `content` and size in `content_size`, causing `sql: Scan error … converting NULL to int64`. Queries now use `COALESCE(content_size, LENGTH(content), 0)`.
- **Client revoke in WebUI**: explicit revoke (admin, user dashboard, `POST /api/clients/revoke`) only rotated the API token and left the `clients` row, so revoked devices still appeared in the UI. Revoke now deletes the client registration; bulk token rotation on password/2FA change is unchanged.

## [3.0.2] - 2026-06-18

### Fixed

- **Server manifest v2 catalog (critical)**: `GET /api/manifest/v2` listed games from `pcgw_games` (~581 Windows titles on typical installs) instead of the full `game_save_locations` catalog shown in Admin. v2 now pages distinct games from `game_save_locations`, matching v1 completeness for save paths while keeping grouped metadata.
- **Client manifest cache completeness**: on-disk cache tracks a `complete` flag after a full paginated v2 download. Incomplete caches no longer accept **304 Not Modified** (which could freeze a partial catalog forever). Manual refresh forces a full re-download; delta `since=` is only used when the cache is complete.

## [3.0.1] - 2026-06-18

### Fixed

- **Client manifest v2 pagination (critical)**: clients previously downloaded only the first page of `GET /api/manifest/v2` (server default 10,000 games), so titles late in the alphabet — e.g. *The Witcher 3* — were missing from search, discovery, and the on-disk cache. Clients now fetch the catalog in 5,000-game chunks until complete, auto-detect and re-download truncated caches from older clients, and store `games_total` locally. Server v2 responses now include `games_total` for reliable pagination.

## [3.0.0] - 2026-06-18

### Added

- **Manifest bundle sync (GitHub mode)**: Servers can fetch pre-built PCGW manifest bundles from [gsbs-manifest](https://github.com/dlommm/gsbs-manifest) instead of live API sync. ETag 304 skip, smart merge import (`merge_skip_unchanged` / `delta`), delta bundles for seeded servers, admin sync-source toggle, bundle cron, and **Fetch bundle now** on Admin → PCGW. Fresh installs default to `github`; existing installs with PCGW data stay on `api`.
- **Bundle schema v2**: Catalog export, lite profile (omit heavy wikitext), `deleted_game_ids` for deltas, manifest version bump only when rows change.
- **CLI**: `cmd/pcgw-bundle-export` (`--full`, `--delta`, `--since`, `--lite`) for optional CLI export.
- **PCGW sync logging**: Structured `phase1_reason`, rev-check decision/progress, catalog scan progress, and Phase 2 skip/progress events so slow runs show why Phase 1 ran or pages were not updated immediately.
- **Docs**: [docs/MANIFEST_BUNDLE.md](docs/MANIFEST_BUNDLE.md).
- **First-push overwrite guard (M2)**: when a client has no last-pushed hash for a slot (fresh client or cleared cache) it sends `X-GSBS-If-Absent: 1`; the server rejects with 409 if a *different* save already exists, surfacing a conflict instead of silently clobbering another machine's save. Identical content is allowed. Enabled for `keep_local`/`keep_server` policies; `last_write_wins` keeps blind overwrite by design. Backward compatible with old servers and clients.
- **Paginated full-pull fallback**: the full-pull path (used when the summaries-first sync is unavailable) now fetches and applies saves in bounded pages so neither the server nor the client holds an entire library in memory at once.

### Fixed

- **Encrypted saves now dedup (sync correctness)**: change-detection keyed off the encrypted wire bytes, but AES-GCM uses a fresh random salt+nonce per encryption, so identical content hashed differently every cycle. Encrypted users re-uploaded the full save and minted a new server version on every sync. Change-detection (push-skip cache, `X-Content-Hash`, optimistic-concurrency, watcher echo-suppression, reconcile) now keys off the **plaintext** content hash, so unchanged encrypted saves are detected and skipped. Unencrypted behavior is unchanged (wire == plaintext). One-time: existing encrypted saves re-upload once after upgrade, then converge.
- **Crash-safe server saves**: disk-backed canonical writes (`GSBS_SAVE_ROOT`) now use temp-file + `fsync` + atomic rename + parent-dir `fsync` instead of a direct `os.WriteFile`. A crash or power loss can no longer leave a truncated/torn canonical save.

### Changed

- **Cron**: `pcgw_sync_source=github` schedules `pcgw_bundle_fetch`; `api` keeps incremental PCGW sync cron. First start runs bundle fetch in GitHub mode.
- **CI**: `govulncheck` is now blocking (fails on a reachable/"called" vulnerability) and pinned to `v1.1.4` for reproducible runs. Keep the Go toolchain on its latest patch (CI tracks the latest `1.25.x`) so stdlib advisories stay resolved.

## [2.1.7] - 2026-06-10

### Fixed

- **PCGW sync (critical)**: **Parse Missing Only** previously invoked the same incremental sync as the main Sync button (Phase 1 probe + full backlog queue). It now skips Phase 1 (`catalog_scan_mode=skipped`) and processes only catalog IDs not yet in `pcgw_games`.
- **PCGW sync**: **Retry Failed Pages** now skips Phase 1 as documented — Phase 2 only for `failed`/`partial` rows.
- **WebUI**: Advanced Maintenance help text corrected for **Rebuild Save Locations** (manifest version bump only) and **Full Reparse** (full catalog rescan + backlog/changed pages, not every unchanged OK page).

### Added

- **PCGW sync**: `SkipCatalogPhase` and `MissingOnly` options on `PCGWSyncOptions`; `RunPCGWSyncMissingLocal` runner entry point.
- **Tests**: `TestTargetedModes_SkipCatalogPhase` verifies missing-only and retry-failed skip catalog API calls and queue filtering.

## [2.1.6] - 2026-06-10

### Fixed

- **PCGW sync (critical)**: Routine incremental sync no longer runs a full Phase 1 catalog scan (~4 hours for ~40k games). Incremental sync uses a single-call catalog probe and tail scan when new IDs exist; full scan only on first run, incomplete catalog, Refresh New Games, Full Reparse, or periodic interval (`GSBS_PCGW_FULL_CATALOG_DAYS`, default 7).
- **PCGW sync**: `buildChangedQueue` (per-page rev-check) is deferred when the probe finds no new IDs and the rev-check interval has not elapsed (default 7 days), so no-op incremental runs exit in seconds.
- **WebUI**: PCGW job status now shows a dynamic ETA during Phase 1 and Phase 2 via `formatETASec` (e.g. `~4h 12m`), using live runner throughput instead of minute-only estimates hidden when total was unknown.

### Added

- **PCGW sync**: `ProbeCatalogGrowth` and `ScanCatalogTail` in the catalog job; `runCatalogPhase` gates full vs fast Phase 1.
- **PCGW sync**: `catalog_scan_mode` on sync runs (`full`, `fast_probe`, `tail`, `skipped`, `resumed`) surfaced in analytics.
- **Server**: `GSBS_PCGW_FULL_CRON` now schedules periodic full catalog rescans; `GSBS_PCGW_FULL_CATALOG_DAYS` env var documented.
- **Store**: Migration step 18 (`catalog_scan_mode`, `last_rev_check_at`); `GetLastSuccessfulPhase1Stats`, `SetLastRevCheckAt`, `UpdateLastFullSyncAt`.
- **Runner**: `ProgressTotal()` and `ProgressETASec()` getters; EMA throughput resets on phase change.

## [2.1.5] - 2026-06-09

### Fixed

- **PCGW sync (critical)**: Phase 2 ingest was discarding the partial result when `IngestPage` returned an error. This caused failed pages to accumulate retries without ever being written to `pcgw_games`, eventually becoming `dead_letter=1`. Because both the "missing" and "failed/partial" queues exclude dead-lettered pages, every subsequent Phase 2 run (Auto Catch-Up, Parse Missing Only, Retry Failed Pages) saw an empty queue and exited immediately — leaving Local count frozen at 3,945 indefinitely. Fixed by persisting the stub `parse_status="failed"` row to `pcgw_games` before returning the error, so failed pages move to the retryable failed-partial queue instead of silent limbo.

### Added

- **Server/WebUI**: `ResetPCGWDeadLetter` store method + `POST /admin/pcgw/reset-dead-letter` handler — clears `dead_letter=1` and `retry_count` on all blocked catalog entries so they re-enter Phase 2 queues on the next run.
- **Server/WebUI**: "Reset Dead Letter" button in Advanced Maintenance (always visible). When blocked pages exist, a prominent warning banner with count appears above the maintenance actions.
- **Server/WebUI**: Success/error flash messages for the reset action on the Activity page.

## [2.1.4] - 2026-06-09

### Added

- **Server/WebUI**: Jobs panel shows a **backlog progress bar and ETA** when idle — ingested %, remaining pages, estimated total time, runs needed, and time per run (based on historical rate from last 3 successful runs).
- **Server/WebUI**: Admin logs **Export CSV** button — downloads current filtered log entries as a `.csv` file (time, app, level, event, summary, context, raw).
- **Client/WebUI**: Same Export CSV button on the client `/logs` page.

### Fixed

- **Server/WebUI**: Changing any log filter (Application, Level, search text, limit, Show routine HTTP) now **immediately refreshes the table** — the JS `change` handler now calls `refreshLogs()` for all controls except the auto-refresh interval selector.
- **Server/WebUI**: SSE log events no longer have a leading dot (e.g. `sse.client.subscribed` instead of `.client.subscribed`).
- **Server/WebUI**: APP column in the log table no longer wraps ("ss e", "ht tp") — added `white-space: nowrap` and removed `word-break: break-all` override for component badges.
- **Server/WebUI**: Context column truncates with ellipsis at 14rem and shows full text on hover (`title` attribute).
- **Server/WebUI**: Log table hides Context column on screens ≤900px and Event column on screens ≤640px for better mobile readability; table remains horizontally scrollable.

## [2.1.3] - 2026-06-09

### Added

- **Server/WebUI**: Admin logs **App** column and application filter (pcgw, job, sse, http, store, cron, etc.); **Hide routine HTTP** by default (health checks, static assets, log/jobs partial polling, SSE dashboard).
- **Client/WebUI**: Same application filter and App column on `/logs` (sync, auth, tray, setup, client).
- **pkg/logview**: Component-aware filtering, HTTP noise detection, enriched PCGW/job summaries (run_id, queue, ok/partial/failed), and stable event ids (`pcgw.sync`, `job.lifecycle`, etc.).

### Fixed

- **PCGW sync**: Incremental sync no longer reports success with 0 pages when the catalog is incomplete — Phase 1 rescan runs when local catalog count is below remote total; resume stats load from the resumed run id.
- **PCGW sync**: Cancel now marks the DB run and job as canceled immediately and aborts in-flight HTTP/rate-limit waits via context cancellation.
- **PCGW sync**: Refresh-new uses force-full ingest; canceled runs are no longer picked up as resumable.

### Changed

- **pkg/pcgw**: All PCGW HTTP and rate-limit sleeps honor `context.Context` so job cancel stops network activity promptly.
- **Server**: HTTP request logs include `component=http` for filtering.

## [2.1.2] - 2026-06-09

### Added

- **Server/WebUI**: Admin logs page now parses structured zerolog JSON into Event, Summary, Context, and expandable raw Details columns; level badges, richer search (method, path, status, user_id, request_id), and improved HTTP request messages.
- **Client/WebUI**: New `/logs` page on the local setup server with the same filter/search/auto-refresh table UX as server admin logs; linked from topbar, Help, and Quick actions.
- **pkg/logview**: Shared log tail/filter/parse helpers for server zerolog JSON and client slog/plain text lines.

### Changed

- **Server**: Migrated SSE hub, PCGW jobs, store migrations/reconcile, and PCGW cron from stdlib `log` to `logx` so all operational logs appear in the unified service log file the WebUI reads.

## [2.1.1] - 2026-06-09

### Fixed

- **Server/WebUI**: PCGW sync controls (Quick Actions, Advanced Maintenance, Import/Export, Destructive Actions) removed from the PCGW page — they now appear exclusively on Activity & Jobs where they belong.
- **Server/WebUI**: Fixed runtime template error on Activity & Jobs page caused by `admin_pcgw_actions.html` referencing `.ResumableSyncRun`, a field that was missing from `jobsViewData`; field is now populated from `GetResumablePCGWSyncRun`.
- **Client/WebUI**: Setup page now shows the real GSBS icon (`gsbs-icon.png`) embedded in the binary instead of the SVG fallback; `handleClientLogo` falls back to the embedded logo.png.
- **Client/WebUI**: Setup page wizard step pills and discovery panel replaced all inline styles with proper CSS classes (`.wizard-steps`, `.discovery-*`).

### Changed

- **Server/WebUI**: Sync status now shows a human-readable phase label ("Phase 1: Listing game catalog" / "Phase 2: Parsing game data"), a progress bar with ARIA attributes, elapsed run time, and estimated time remaining computed from current throughput and historical average of the last 3 successful runs.
- **Build**: `script/build-webui.sh` now copies `docs/images/gsbs-icon.png` (not the server logo) to `client/webui/static/logo.png` on each CSS rebuild.

## [2.1.0] - 2026-06-09

### Added

- **Unified WebUI design system**: Server and client browser UIs now share one compiled dark theme (indigo accent, DM Sans / JetBrains Mono), vendored woff2 fonts (no CDN), and semantic component classes (`.panel`, `.stat-card`, `.btn-primary`, `.topbar`, etc.).
- **Client WebUI package** (`client/webui/`): Embedded Go templates replace inline HTML in `setup_server.go`; pages for Setup, Dashboard, Games, Quick Actions, Help, About, and Open Log; `/static/` served from embedded assets (works offline).
- **Shared toast notifications**: `toast.js` on server and client for success/error/info/warn feedback; server wires `audit-updated` SSE events to toasts.
- **PCGW admin polish**: Six-card stats summary (total games, save locations, last sync, status), breadcrumb, improved action cards with `aria-describedby`, idle job state, and table caption for accessibility.
- **Client WebUI tests**: `client/webui/template_names_test.go` — parse and render tests for all client pages.

### Changed

- **Build**: `script/build-webui.sh` compiles Tailwind once and syncs `app.css`, fonts, favicon, and logo to both `server/webui/static/` and `client/webui/static/`.
- **Server WebUI**: Removed Google Fonts CDN; self-hosted fonts; `scope="col"` on table headers; improved empty states, ARIA labels, and mobile responsive rules for admin timeline and PCGW controls.
- **Client local UI**: Dropped Tailwind CDN; unified topbar nav (About included); form validation uses toasts instead of `alert()`.
- **Documentation**: `docs/ARCHITECTURE.md` and `docs/CLIENT.md` updated for shared WebUI architecture.

### Fixed

- **Server/job**: PCGW incremental sync no-op gate now accounts for missing backlog entries so Phase 2 ingest is not skipped when pages remain unprocessed.

## [2.0.6] - 2026-06-08

### Fixed

- CI/tests: normalized Windows path separator handling in log source tests so cross-platform test assertions are stable on `windows-latest`.

## [2.0.5] - 2026-06-08

### Fixed

- Admin/WebUI logs: `/admin/logs` now resolves file sources in a robust order (`GSBS_SERVICE_LOG_PATH`, then legacy `GSBS_LOG_FILE`, then Windows default path) and shows clearer guidance when no readable log file exists yet.
- Server logging init: console mode now honors `GSBS_SERVICE_LOG_PATH` / `GSBS_LOG_FILE` for file-backed logging when configured, with safe fallback to stdout if file initialization fails.

## [2.0.4] - 2026-06-08

### Added

- Admin/WebUI: new `/admin/logs` page with level filtering, text search, line limit control, and optional auto-refresh polling.
- Admin/WebUI: new `Auto Catch-Up Missing Backlog` action that repeatedly runs budgeted Phase 2 ingest cycles until backlog clears (with cancel support).
- Server/job: explicit `MaxPagesPerRunWithSource()` parsing to report effective Phase 2 cap source/value in admin UI.

### Changed

- Admin/WebUI: PCGW sync action labels now explicitly describe Phase 1 vs Phase 2 behavior (IDs refresh vs parse/store backlog) to reduce operator confusion.
- Admin/WebUI: jobs/status messaging now clearly distinguishes catalog scan completion from budgeted ingest progress and cap-reached resume behavior.

### Fixed

- Server/job: resume ingest no longer reuses stale queue cursor indexes against rebuilt queues, preventing skipped or stalled backlog progress after interrupted runs.
- Admin/WebUI: destructive PCGW wipe flow now uses clean confirmation prompts (removed typed `WIPE PCGW` modal and stale loading state).

## [2.0.3] - 2026-06-08

### Added

- Admin/WebUI: new `Sync Missing Local` action on Activity & Jobs to explicitly process remote catalog entries that are missing locally.
- Admin/WebUI: action-specific flash feedback for `Retry Failed Items` and `Sync Missing Local`, plus tests for the new messaging paths.

### Changed

- Admin/WebUI: moved PCGW sync/import/export/maintenance/destructive controls from the PCGW page to Activity & Jobs, with cleaner card-based formatting and a dedicated wipe confirmation modal.

### Fixed

- Server/store: `limit=0` in PCGW catalog list queries now means unbounded (instead of silently capping to 500), which prevented large missing backlogs from being enqueued for ingest.
- Admin/WebUI: `Retry Failed Items` now reports accurate start failures (`job_already_running` vs generic start failure) instead of appearing as a no-op.

## [2.0.2] - 2026-06-07

### Added

- Windows server: native Service Control Manager support in `gsbs-server` (`--service`, `--install-service`, `--uninstall-service`, `--start-service`, `--stop-service`) with shared startup/shutdown lifecycle for console and service modes.
- Windows server: `--env-file` support and default ProgramData env loading, so service installs can reliably boot with installer-generated configuration.
- Windows server: service-mode file logging via `GSBS_SERVICE_LOG_PATH` (default `C:\ProgramData\GSBS\logs\server.log`).
- Release: Windows server installer artifact `gsbs-server-setup-X.Y.Z-windows-amd64.exe` added to release workflow and checksums.

### Changed

- Windows installer: server deployment is now service-first (recommended) instead of scheduled task startup.
- Windows installer: generated config now includes ProgramData-based service log path defaults and service management shortcuts.
- Documentation: installation/server configuration/release docs now cover Windows service deployment and log locations.

## [2.0.1] - 2026-06-07

### Added

- Admin/WebUI: first-run onboarding guidance in login/register screens and a "Getting Started" panel on Admin Overview when the instance is empty.

### Changed

- Admin/WebUI: consolidated PCGW controls into clearer sections (status, jobs, import/export, maintenance, destructive actions) with improved layout and helper text.
- Client tray: status icons now use tinted GSBS logo variants and add a distinct "recovering watcher" icon when watcher health is degraded.
- Build: Windows server release binary now builds with `CGO_ENABLED=1` to support sqlite in release artifacts, while client remains `CGO_ENABLED=0`.

## [2.0.0] - 2026-06-07

### Fixed

- Server: `GET /api/saves?summaries=1` 500 errors — enriched error logs (user_id, limit, offset, request_id, error_class), 503 returned for db_locked errors, quota checks now fail-closed (storage byte errors return 503 instead of silently bypassing quota).
- Client: updater silently broken due to missing `json:"tag_name"` struct tag on `ghRelease` — version comparison never ran in production.
- Client: manual "Check for updates" showed "latest" on all failures including network errors, API errors, and metered skips.
- Windows: fsnotify overflow events silently dropped watched file changes — now triggers a directory rescan to catch missed events.
- Windows: locked files after push retries were silently dropped — now enqueued to the persistent outbox.

### Added

- Server: panic recovery middleware with structured log and request-id correlation.
- Server: HTTP security headers baseline (X-Content-Type-Options, X-Frame-Options, Referrer-Policy, CSP, HSTS) via `securityHeaders` middleware.
- Server: dashboard partial error states with inline HTMX retry notice on `StoreError`.
- Server: disabled-user session cutoff — `requireSession` checks `IsUserDisabled` and revokes the session immediately.
- Server: `RevokeAllClientTokens` — password change and 2FA disable now revoke all active client tokens.
- Client: typed `UpdateCheckResult` with explicit statuses: `available`, `up_to_date`, `disabled`, `metered_skip`, `network_error`, `api_error`, `manifest_mismatch`, `unsupported_arch`.
- Client: in-progress tray state during update checks; distinct messages per check outcome (no more silent "latest" on failure).
- Client: `ErrUnauthorized` sentinel — outbox stops hammering on 401, surfaces re-login message in local dashboard and tray tooltip.
- Client: local dashboard `/status` exposes updater last-check status and `auth_failed` state.
- CI: Windows test job (`windows-latest`), `govulncheck` step, `latest-client.json` completeness guard in `release-assets.sh`.

### Removed

- Server: `PCGWSyncLegacy`, `PCGWSyncFull` unused wrapper functions; `GetPCGWGameByPageName`, `UpdatePCGWGameSyncState` unused store methods.
- Server: orphan template partials (`stat_card.html`, `quota_bar.html`, `chart_svg.html`); stale `/admin/pcgw/sync/resume` form action.
- Client: unused dead functions `minimizedMode()`, `parseDurationFlex()`, `RecordConflictSimple()`.

## [1.6.0] - 2026-06-07

### Added

- **Startup reconciliation upload**: Client scans local save files at startup and uploads any that are missing on the server, independent of file-change events. Ensures saves are seeded even on first run or after server resets. Logs `reconcile_upload` / `reconcile_skip_unchanged` per file.
- **Local status dashboard**: New local web page at `http://127.0.0.1:41234/dashboard` (also available via tray **Advanced → Local status page**) shows live sync status, watched games, pending uploads, conflicts, and last sync result. Auto-refreshes every 5 seconds.
- **Tray "Local status page"** item in **Advanced** submenu opens the local dashboard in the system browser.
- **Sync Now** button on local dashboard triggers an immediate sync.

### Changed

- **Tray "Login..." now opens the browser-based setup page by default** on Windows. The Walk native dialog is retained as a fallback only when the local setup server fails to bind a port. This provides a modern, consistent login experience matching the server WebUI.
- **Windows watcher path matching** is now case-insensitive — avoids missed uploads when fsnotify returns a differently-cased path than the registered watch directory.
- **Watcher file-lock retry**: debounce push retries stat/read up to 3 times (300ms apart) when a Windows sharing-violation or file-lock error is detected, reducing missed uploads caused by games holding exclusive write locks during save.
- **Modernized setup/login HTML**: Setup and add-game pages now use Tailwind CSS (loaded via CDN), dark-mode support, and a clean card layout matching the server WebUI style.

### Fixed

- **Push diagnostics**: `watcher_event_unmapped` log op identifies fsnotify events that arrive for a path not registered in the watcher (useful for diagnosing watch root mismatches on Windows).
- Push hash cache I/O errors are now surfaced as `push_cache_load_error` / `push_cache_write_error` structured log ops instead of being silently swallowed.
- Non-specific push HTTP errors now log the first 512 bytes of the response body as `push_http_error` for easier server-side triage.

## [1.5.0] - 2026-06-06

### Added

- **Cross-OS save sync**: `path_key` is now OS-independent for PCGW-sourced games — Windows and Linux/Steam Deck saves for the same game converge to a single server slot.
- **Proton/compatdata path resolution**: client synthesizes `compatdata/<appid>/pfx/...` paths for Windows-template games running under Proton/Steam on Linux; multi-library and multi-account detection with ModTime-based fallback.
- **Versioned DB migrations**: `PRAGMA user_version`-based transactional migrations with a 3-second backup warning on destructive steps; `GSBS_DRY_RUN_MIGRATION=1` dry-run mode.
- **Migration step 16**: merge-aware collapse of per-OS save slots into OS-neutral keys; loser preserved in version history.
- **Optimistic-concurrency push**: `X-GSBS-If-Hash` request header enables conflict detection; server returns HTTP 409 with the current hash and version on mismatch.
- **SSE reliability**: 30-second heartbeat keeps connections alive; per-user connection cap of 5 prevents ghost accumulation; 64 KB line buffer with appropriately sized `bufio.Scanner`.
- **Manifest `schema_version`** field in manifest v2 responses for forward-compatibility signaling.
- `xdgcachehome` placeholder resolves to `$XDG_CACHE_HOME` / `~/.cache` on Linux.
- Client: **per-game sync-readiness diagnostics** — each discovered game is classified (`ready`, `no_manifest_entry`, `wrong_platform`, `save_dir_missing`, `malformed_rules`, `disabled`); shown inline in the tray, tooltips, `debug-sync` output, and `game_sync_readiness` structured logs.
- Client tray: **"Add a game manually…"** item opens a local browser page to search the manifest or add a save folder by path; writes a `watch_paths` entry and restarts sync.
- Client tray: grouped items into **Account & Setup** and **Advanced** submenus for a cleaner top-level menu.
- Client: structured sync logging via `client/logx` (`GSBS_LOG_LEVEL=debug|info|warn|error`) with `game_id`, `path_key`, `relative_path`, and error fields on watcher, outbox, and push paths.
- Client CLI: **`gsbs-client debug-sync <game_id> [--dry-run]`** — inspect resolved watch paths and optionally force-push saves for a single game.
- Client: persisted push-dedup cache (`push_hash_cache.json`) survives restarts; bounded to 4 concurrent pushes; graceful shutdown flushes the watcher debounce and drains the outbox.
- Client tray: push-failure and auth-error toasts (`OnPushError`, `OnAuthError`).
- Server manifest v2: `deleted_game_ids` on delta responses when games are removed from the PCGW catalog.
- `pkg/saverule`: `ValidateRule` / `FilterValidRules` for save-rules sanity checks.

### Changed

- **`GSBS_SESSION_SECRET` is required**: server exits with a clear error on startup if the env var is unset.
- `backup_on_pull` defaults to `true` for new installs.
- Docker release pipeline: platform builds must all succeed before the image is pushed to Docker Hub.
- golangci-lint upgraded to v2.12.2; explicit `.golangci.yml` config committed.
- Manifest ETag is now content-derived (stable across identical responses; eliminates spurious re-downloads).
- Redundant token re-validation on push eliminated; `clientID` is passed via request context.
- `docker-entrypoint.sh` volume chown is conditional (top-level only, not recursive) to avoid delays on large mounts.
- `-trimpath -s -w` added to all release builds.
- Client outbox: stores `relative_path` and file references (re-read at send time) instead of base64 blobs; dedupes pending entries per `(game_id, path_key)`; mutex prevents concurrent drains.
- Client watcher: exclude patterns support relative-path globs (e.g. `cache/*`); debounced pushes are cancelled when their watch root is removed.
- Client manifest v2: a successful empty v2 response is now authoritative (no spurious v1 fallback); delta merge keys include save-rule identity.
- Client `resolveSavePath`: uses discovered/config install roots from `BuildInstallRootsByGame` (Proton/Steam libs/launchers).
- Client push: reloads token from config once on HTTP 401 before surfacing an auth error.
- Discovery: Steam/PCGW lookups use shared `pkg/pcgw` rate limiting; lookup failures are logged.

### Fixed

- Pulled saves, `.gsbs.bak` backups, and `conflicts.json` are now written atomically (tmp + rename), eliminating torn-file corruption on crash or power loss.
- Shutdown flush uses a fresh context so saves in flight at SIGTERM are not dropped.
- Manifest cache slice was mutated and shared across goroutines; fixed with a copy-before-filter.
- `handleRestoreSaveVersion` now respects read-only mode.
- `UpsertSaveWithMeta` is wrapped in a transaction, eliminating version conflicts under concurrent pushes.
- `migrateTokenHashes` and `migrateBlobsToFS` deadlock on upgrade fixed (collect all rows, then update).
- `DeleteUser` is now fully transactional.
- `Client.token` / `authRetried` and `discoveryState` data races eliminated.
- Pull→push echo suppressed via `markPushed` after applying a pulled save.
- Outbox: backoff reset per entry; lock released across network I/O; stale entries are re-pushed instead of dropped.
- PCGW client retries on 5xx and transient network errors; MediaWiki `error`-field-on-200 responses are detected and surfaced.
- `<br>`-separated multi-paths in PCGW wikitext templates are now split correctly.
- Registry templates (`{{p|hkcu}}` etc.) excluded from the client manifest projection.
- Path templates containing `..` traversal are rejected at ingest.
- `ExtractAllTemplates` recovers from malformed `{{` instead of halting.
- Auto-update refuses to apply a binary when the SHA256 checksum is absent from `latest-client.json`.
- `GSBS_METRICS_TOKEN` is required when metrics are enabled; comparison uses constant-time equality.
- SQLite `_busy_timeout=5000` added; `MaxOpenConns` raised from 1 to 5 for WAL-mode concurrency.
- PCGW background job is drained on graceful shutdown; `last_seen` update moved inline.
- Client watcher: `<game-install-folder>` save templates now resolve correctly (install roots were used for path building but not attached to the watcher).
- Outbox replay no longer drops `X-Relative-Path` for multi-file save slots (was routing retries to the wrong server slot).
- `MergeManifestDelta` collision when multiple save_rules shared the same directory.

## [1.2.3] - 2026-05-30

### Added

- Client: auto-detect Steam user ID from `loginusers.vdf` (saved to `launcher_user_id` when empty).
- Client config: `steam_library_folders` for extra Steam library roots; `game_install_paths` per-game install folder overrides for `<game-install-folder>`.
- Client discovery: record Steam install path from `appmanifest` `installdir` and merge with PCGW hints when resolving save paths.
- PCGW placeholder map: `%USERPROFILE%`, `%APPDATA%`, `%LOCALAPPDATA%`, `%PROGRAMFILES(x86)%`, Saved Games, Documents, launcher/XDG paths; `{{p|game}}` → `<game-install-folder>`.
- Admin analytics: expanded Overview/PCGW/Sync tabs, HTMX PCGW catalog search, richer breakdowns and partial table.
- Tests: PCGW path splitting, placeholder normalization, Steam loginusers parsing, analytics store queries.

### Changed

- Client path resolution: split save rules on `|` only outside `{{...}}` templates; `ResolveAllForGame` for install-folder placeholders.
- Admin Settings and Users pages: form layout, dark-theme inputs, compact action menus (fixed dropdown clipping).
- Docs: `CLIENT.md` and `EXAMPLE_CONFIG.md` document new path override options.

### Fixed

- PCGW manifest paths corrupted by splitting inside `{{p|key}}` placeholders (e.g. `{{p`, `steam}}/userdata/...`).
- Admin WebUI Settings (PCGW sync schedule/filters) and Users (create dialog, actions menu) broken styling/layout.

## [1.2.2] - 2026-05-30

### Added

- `pkg/ico`: shared Windows `.ico` encoder (multi-size, XOR + AND mask); used by client tray icons and `cmd/write-ico`.
- Admin analytics: PCGW sync run history tab and parse-failure count; store `ListPCGWSyncRuns` and `CountPCGWParseFailures`.

### Changed

- Client tray: embed `client/icon.ico` (16×16 + 32×32); state icons generated via `pkg/ico`.
- Admin analytics and users pages: layout and styling polish.

### Fixed

- CI lint job: install Linux systray build deps so `client/` typechecks on Ubuntu runners.

## [1.2.1] - 2026-05-25

### Fixed

- Admin PCGW page: fix "Template error" while a sync is running (missing job progress fields on full page render).
- Unraid compose example: add `GSBS_SAVE_ROOT`, optional BLOB-to-filesystem migration env, and updated docs.

## [1.2.0] - 2026-05-25

### Added

- Docker Scout remediation: upgrade `golang.org/x/crypto` and `golang.org/x/sys`; non-root server container (`gsbs` UID 1000) with entrypoint volume ownership fix; Dockerfile `HEALTHCHECK`.
- File-backed save storage (`GSBS_SAVE_ROOT`), save-path safety rules (`pkg/savepath`, `pkg/saverule`), and sync path hardening.
- Admin analytics and settings UI; PCGW job filters, status, and configurable cron via DB/env.
- PCGW bundle export/import; admin settings persistence.
- Docs: [DOCKERHUB.md](docs/DOCKERHUB.md), [SYNC_REFACTOR.md](docs/SYNC_REFACTOR.md).

### Changed

- Client sync: improved watcher, manifest matching, and pull/push path resolution.
- PCGW sync runner: progress ETA, filters, and admin job status badges.
- Docker runtime: Alpine 3.23.4 base with `apk upgrade`; expanded `.dockerignore`.

### Fixed

- CI lint: errcheck on row close, gofmt, errorlint, and related staticcheck issues.

## [1.1.0] - 2026-05-25

### Added

- Client manifest v2 cache: ETag/`If-None-Match`, `deleted_game_ids`, persisted v2 game metadata, OS `platform` filter.
- Discovery v2 index: `other_ids`, match reasons, tray toggle to enable/disable discovered games.
- Config keys: `bottles_folder`, `prism_folder`, `flatpak_steam_folder`.
- `POST /api/clients/revoke` for programmatic client token revocation.
- Session GC on startup and periodic purge of expired web sessions.
- Docs: [TROUBLESHOOTING.md](docs/TROUBLESHOOTING.md), [UPGRADE.md](docs/UPGRADE.md).
- Tests: manifest v1/v2 API, client manifest fetch, store versions/clients, watcher debounce, launchers detect.

### Changed

- Client `discovered` watch mode watches nothing until games are matched (except explicit `watch_paths`).
- Tray: richer discovered game rows, manifest age and watcher health in tooltip, quota errors surfaced on push.
- WebUI: admin PCGW polish, loading skeletons, fixed admin overview SSE hooks, zerolog in critical handlers.
- CI: `-race` and coverage artifact upload; lint job on release workflow.

## [1.0.16] - 2026-05-24

### Fixed

- WebUI template naming and layout block collisions: admin pages, dashboard, and settings render correctly when templates are embedded in production builds.

## [1.0.17] - 2026-05-24

### Added

- Full PCGamingWiki mirror: structured SQLite schema for games, sections, system requirements, metadata, sync runs, and parse failures.
- `GET /api/manifest/v2` with ETag/304; clients try v2 first and fall back to v1.
- Admin WebUI at `/admin/pcgw`: search, filters, sync controls, per-game detail, JSON export.
- CLI tools: `cmd/pcgw-sync`, `cmd/pcgw-fetch`.
- Path resolver: `%PUBLIC%` placeholder support.

### Changed

- PCGW sync: incremental updates via `last_rev_id` and content hash; section-level partial writes.
- `pkg/pcgw`: full page ingest, wikitext parsers, placeholder tokens, zstd compression, rate limiting and 429 retry.

## [1.0.15] - 2026-05-24

### Fixed

- WebUI login and all top-level pages broken in Docker: embed now includes `templates/*.html` (not only partials).
- Unraid compose example: inline config, no `.env` required ([compose-unraid.yml](docs/examples/compose-unraid.yml)).

### Added

- [docs/examples/UNRAID.md](docs/examples/UNRAID.md) — Unraid deployment guide.

## [1.0.14] - 2026-05-24

### Added

- Windows Inno Setup installer (`gsbs-client-setup-X.Y.Z-windows-amd64.exe`).
- Linux `.deb` and AppImage packages.
- Client auto-update from GitHub Releases (`latest-client.json`, SHA256 verification, tray UI).
- GitHub Actions release workflow (tag → build → GitHub Release + Docker Hub).
- Shared build scripts: `script/build.sh`, `script/release-assets.sh`.
- Docker Compose health checks, `docker-compose.dev.yml`, `.env.example`.
- Reverse proxy examples: Caddy, nginx, Traefik in `docs/examples/`.
- Documentation: [INSTALL.md](docs/INSTALL.md), [RELEASE.md](docs/RELEASE.md), [SECURITY.md](SECURITY.md).

### Changed

- README restructured for end-user install first; badges and screenshot strip.
- Production `docker-compose.yml` exposes server only to Caddy (not host port 8080).

## [1.0.13] — previous release

See [GitHub Releases](https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/releases) for earlier history.

[Unreleased]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/compare/v2.0.0...HEAD
[2.0.0]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/compare/v1.6.0...v2.0.0
[1.6.0]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/compare/v1.5.0...v1.6.0
[1.2.3]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/compare/v1.2.2...v1.2.3
[1.5.0]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/compare/v1.2.1...v1.5.0
[1.2.1]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/compare/v1.0.17...v1.1.0
[1.0.17]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/compare/v1.0.16...v1.0.17
[1.0.16]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/compare/v1.0.15...v1.0.16
[1.0.15]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/compare/v1.0.14...v1.0.15
[1.0.14]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/releases/tag/v1.0.14
[1.0.13]: https://github.com/dlommm/GSBS-Game-Sync-Backup-Service/releases/tag/v1.0.13
