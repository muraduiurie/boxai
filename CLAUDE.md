# SparMetric

**Legio is the brand; SparMetric is internal** (decided). Customers only ever see **Legio** (written LEGIO in the logo), the boxing club in Chișinău. SparMetric is the name of the product behind it and must never appear in anything customer-facing: page text, titles, metadata, emails, SMS, push notifications, app store listings, public API responses or error messages. It is fine in code, package names, infrastructure names and internal docs. The repository and Go module are still named `boxai`; do not rename them unless asked.

A web and mobile platform for a boxing (English boxing) club. Its distinguishing feature is video-based progress reports: training is recorded from several camera angles, the system works out who is who, measures what each member did, and reports their progress against previous sessions. Around that sit the ordinary club functions.

Status: phase A0 (project skeleton) is built; see `docs/implementation-plan.md` for the phases and what comes next. Everything else below is the agreed design, not yet implemented. If you deviate from it, update this file in the same change.

## Commands

| Command | What it does |
|---|---|
| `make dev` | Starts Postgres and MinIO in Docker, applies migrations, runs the API (`:8080`), web app (`:5173`) and landing site (`:4321`) together |
| `make site` | Runs only the landing site (the form needs the API running) |
| `make up` / `make down` | Start / stop the local containers only |
| `make migrate` | Apply pending migrations |
| `make generate` | Regenerate Go server stubs and the TypeScript client from `api/openapi.yaml` |
| `make check-generated` | Fail if generated code differs from what is committed |
| `make vision-setup` | Create `vision/.venv` and install the vision package with dev tools (needed once before `make test` / `make lint`) |
| `make test` | Go, TypeScript and Python tests |
| `make lint` | gofmt, go vet, ESLint, TypeScript typecheck, ruff |
| `make build` | Build Go binaries into `bin/` and the web bundle |

How the skeleton is put together:

- **API change workflow**: edit `api/openapi.yaml`, run `make generate`, then implement the new method on `internal/httpserver.Server` (it must satisfy `api.StrictServerInterface`, so a missing handler is a compile error). Never edit `internal/api/gen.go` or `packages/api-client/src/schema.d.ts` by hand.
- **Go**: module `github.com/muraduiurie/boxai`, standard library `net/http` router, `pgx` pool, `goose` migrations embedded in the binary (`migrations/*.sql`, applied by `cmd/migrate`), `oapi-codegen` run through `go tool`. Config comes from environment variables (`internal/config`); `.env` is loaded by the Makefile and `scripts/dev.sh`, not by the binary.
- **TypeScript**: npm workspaces (not pnpm). `packages/api-client` wraps `openapi-fetch` with types from `openapi-typescript` and is consumed as source, with no build step. The web app is Vite + React and proxies `/api` to the Go API in development, so there is no CORS configuration.
- **Health**: `/healthz` is a dependency-free liveness probe; `/api/v1/health` reports dependency status and returns 503 when the database is down (used as the readiness probe).
- **Deploy** (decided): DigitalOcean Kubernetes (`fra1`), namespace `legio`, one Helm release from `deploy/helm/legio` (Helm, not Kustomize). `Dockerfile` builds the API image (`api` and `migrate` binaries); `apps/site/Dockerfile` builds the landing site served by nginx. Images go to `docker.io/muraduiurie/legio-api` and `legio-site`. Migrations run as a Helm pre-install/pre-upgrade Job. One Ingress host: `/api/` to the API, the rest to the site. The cluster's ingress controller is the NGINX Inc. one (`nginx.org/` annotations, one Ingress per host), with cert-manager issuer `letsencrypt-prod`. PostgreSQL is a DigitalOcean managed database; its URL comes from the Secret `legio-api`. The `publish` and `deploy` CI jobs run on `main` only when the repository variable `DEPLOY_ENABLED` is `true`. See `deploy/README.md`.
- **Metrics**: Prometheus metrics on a separate listener (`METRICS_ADDR`, default `:9090`), never on the public port; scraped through a ServiceMonitor, with a Grafana dashboard in the chart. Labels must stay fixed, small sets: never a visitor's input, a raw path or anything identifying a person.

## Public landing page (`apps/site`)

The Legio landing page is a separate static site (Astro), not part of the logged-in web app. Its design, copy and acceptance criteria come from the design handover `LEGIO-Landing-Page-Handover.pdf` (repository root); read it before changing the page.

- **Two releases, one primary action.** *Prelaunch* (built): collects a phone number or an email address (the visitor picks one) for one message when sign-ups open. *Live* (not built; depends on scheduling, phase A3): replaces the SMS action with a first-session time picker. Never show both as equal offers.
- **Languages**: Romanian is the default at `/`, Russian at `/ru/`, with an RO/RU switch in the header corner (owner's decision; the Russian copy in `src/i18n/ru.ts` is a draft that still needs a native speaker's review before publishing). A Romanian page redirects to its Russian twin when the browser's primary language is Russian, unless the visitor has chosen a language with the switch (stored in `localStorage` as `legio.lang`). `PUBLIC_RU_ENABLED=false` builds Romanian only.
- **Logo**: the yellow chevron from the owner's `logo.jpg`, as `public/media/logo.png` (transparent) beside the LEGIO wordmark, and as the favicon.
- **Publish switch** (build-time env, default off): `PUBLIC_SITE_PUBLISHED=true` removes the draft banner and the `noindex` tag, to be set only after the owner has approved the copy and every `[bracketed]` placeholder in `src/i18n/ro.ts` is replaced.
- **Positioning** (owner's decision, overrides the handover's beginner-first strategy): Legio is presented as the club that turns every member into a real fighter, not as a gentle introduction. Copy is direct and challenging, aimed at drive, daring and confidence. Concretely:
  - No price anywhere on the page.
  - No reassurance that fighting or sparring can be avoided: nothing like "sparring is optional", "non-contact", "beginners welcome" or "no compulsory sparring". Sparring is named plainly as a stage of training. Do not claim it is compulsory either.
  - The promises the page makes: a personal level assessment at the first session, a personal progression program for each fighter, and coach feedback at every session for as long as they are a member. The club must actually deliver these.
  - The "path" section (Fundament → Tehnică → Sparring → Luptător confirmat) explains the route from beginner to confirmed fighter. The stages are a draft to confirm with the coach.
  - The form states explicitly that the number or address is not used for spam, only for the one opening message.
- **Hero video**: `public/media/hero.{webm,mp4}` is the owner's promo clip, trimmed to drop its "LEGIA" end card, muted, with a poster image. The script loads and plays it only when the visitor has not asked for reduced motion or reduced data, and shows a pause button while it plays. Text sits over it on a dark scrim (this overrides the handover's "no copy on photos" and "no autoplay" rules, by the owner's choice).
- **Unconfirmed content stays in brackets.** Contact, deletion period, data controller and the path stages are proposals or unknown. Do not invent them; never publish with bracketed placeholders.
- **No coach section** (owner's decision): the page does not present the coach by name, portrait or qualification.
- **Backend** (`internal/landing`): `POST /api/v1/opening-alerts` takes exactly one of `phone` and `email`. A phone number is normalised to E.164 (default region MD). An email is validated (`landing.NormalizeEmail`: syntax, length limits, a dotted domain with a real-looking TLD; no DNS lookup) and stored lower-cased. Both are deduplicated per campaign, and the answer is the same for new and existing contacts. `POST /api/v1/landing-events` increments anonymous daily counters (`landing_view`); `alert_saved` is the row count of `opening_alerts`. Both are unauthenticated and rate-limited per client (`internal/httpserver/ratelimit.go`, in memory, per replica).
- **No message is sent yet.** Contacts are stored; an SMS provider is chosen when the opening date is known, and the emails go through the `Mailer` (Gmail) once it exists. `opening_alerts.notified_at` is there for the send-once job and the deletion policy.
- **Page rules from the handover that are easy to break**: success is shown only after the server confirms the save; the form asks for one contact only, a phone number or an email (no name, account or marketing opt-in; owner's decision to add email to the handover's phone-only form); analytics carry no phone numbers, email addresses, names or raw input; no AI features, rankings or reviews on the page; one H1; WCAG 2.2 AA; at most 100 KB compressed initial JavaScript.
- **Visual direction** (owner's decision, overrides the handover's type spec): bold club-site look modelled on TITLE Boxing Club, UFC Gym and Rumble — condensed uppercase display type (Oswald) for headings and buttons, full-bleed dark panels, accent blocks in the logo's yellow (`#F7D649`, the `--brass` variable; it replaces the handover's brass), a ticker strip, oversized numerals. The rest of the handover's palette, its layout grid, accessibility rules and interaction contract still apply. Headline line-height is deliberately loose so Romanian diacritics (Ț, Ș, Î, Ă) do not collide between lines.
- **Gotcha**: do not set `trailingSlash: "always"` in `astro.config.mjs`; in dev it answers `/api/...` with a 404 before the proxy to the Go API runs.

## Product modules

| Module | What it covers |
|---|---|
| Accounts & privacy | Register, unregister, profile, roles (member, guardian, coach, admin), consent management, data export, erasure |
| Scheduling | Classes and sessions, bookings, waitlists, attendance |
| Progress reports | Multi-camera video analysis and per-member reports (the vision pipeline below) |
| Messaging | Internal member-coach and group conversations |
| Notifications | In-app, push and email, with per-user preferences |
| Gallery | Club photos and video clips, with consent-aware visibility |

The modules are not independent; these links are deliberate and should be preserved:

- **Attendance feeds identification.** The roster of who attended a session is the candidate list for identifying people in its video. Identification picks among a dozen known attendees, never among all members.
- **Consent gates everything downstream.** Video analysis, report generation, gallery visibility and any third-party processing check the member's consent record first.
- **Notifications is a service the other modules call**, not something each module implements. Scheduling, reports and messaging emit events; notifications decides channel and delivery.
- **Gallery and reports share media storage** and the same access-control path.

## Architecture

- **Backend: Go modular monolith.** One deployable, one package per module under `internal/`, modules talk through explicit interfaces, not each other's tables. Do not split into microservices.
- **Database: PostgreSQL.** Single source of truth, migrations in the repo.
- **Hosting: Kubernetes** (decided) for the API, job workers and the vision worker.
- **Media: Amazon S3** (decided), MinIO locally. All access goes through one Go `media.Store` interface that speaks the S3 API, so any S3-compatible store works; nothing else in the code knows the provider. Clients and the club recorder upload and download through short-lived presigned URLs (multipart for video); the API never proxies video bytes. Buckets are private and encrypted at rest. See "Video storage" below.
- **Jobs: a Postgres-backed queue** (e.g. River) for report generation, thumbnails, notification delivery and for launching analysis. Side effects are written with the transactional outbox pattern so an event is never lost or sent for a rolled-back change.
- **Vision worker: Python, run as a Kubernetes Job per session**, launched by a Go queue job. It reads media from S3, writes stage outputs back to S3, and reports completion to the API. Go never imports model code; Python never touches the application tables directly. The contract is the job manifest plus the stage output schemas in `schemas/`.
- **Model inference sits behind an interface** (decided). Detection, pose and re-ID are specialised vision models, not a general chat/vision LLM. They start in-process inside the vision worker, which then needs a GPU. They move to a separate model server on GPU nodes (e.g. Triton or KServe, scaled to zero when idle) only if several sessions must run at once or GPU idle cost becomes a problem; the interface keeps that a contained change. The LLM endpoint (Claude API) is used only for writing the report text. An endpoint outside our cluster may only receive video if the privacy rules below allow it.
- **Email: Gmail** via a Google Workspace account (SMTP relay or Gmail API), behind a `Mailer` interface. Daily sending limits apply, so this is for transactional mail of one club, not bulk. **Push: Firebase Cloud Messaging** for Android and iOS (Gmail cannot send push; FCM is the Google service for it).
- **API: OpenAPI-first.** The spec is the source; Go server stubs and the TypeScript client are generated from it. Realtime (messaging, live notifications) over WebSocket or SSE.
- **Clients: TypeScript.** React for web, React Native (Expo) for iOS/Android, sharing the generated API client, types and validation in one workspace.
- **Auth: Clerk** (decided). Clerk handles sign-up, sign-in and sessions on web and mobile; the Go API verifies Clerk session tokens. Our `members` table is keyed by the Clerk user ID and kept in sync through Clerk webhooks (user created/updated/deleted). Roles, guardian links and consent live in our database, not in Clerk metadata. Unregistering deletes the Clerk user as part of the erasure job.
- **Video analysis is asynchronous** (decided). A session is recorded, uploaded, queued and processed afterwards; the report appears when the job finishes and the member is notified. No live or real-time analysis.

Intended layout:

```
cmd/              Go entrypoints (api, migrate; later worker dispatcher, recorder-agent)
internal/         Go modules: accounts, privacy, scheduling, reports, messaging, notifications, gallery, media
api/              OpenAPI spec
migrations/       SQL migrations
vision/           Python vision worker (ingest, sync, track, pose, identify, fuse, actions, metrics)
schemas/          JSON schemas for vision stage outputs
deploy/           Helm chart (deploy/helm/legio) and CI access manifest
scripts/          Development scripts
apps/site/        Public Legio landing page (Astro, static)
apps/web/         React web app (logged-in)
apps/mobile/      Expo app
packages/         Shared TypeScript (API client, types, UI primitives)
data/             Local videos, stage outputs, models – git-ignored
docs/             Camera setup, calibration procedure, metric definitions, privacy notes
```

## Video storage

- **Capture path**: cameras stream to an on-site recorder at the club. A small uploader agent on that machine (Go, `cmd/recorder-agent`) cuts recordings per scheduled session, asks the API for presigned multipart URLs and uploads in the background with resume and checksum verification. The browser upload path exists too, for ad-hoc clips and the gallery, but nine camera files per session are not uploaded by hand.
- **Layout**: `clubs/{club_id}/sessions/{session_id}/cameras/{camera_id}/raw.mp4` for originals; `.../derived/` for normalised video, thumbnails, keyframes and overlay clips; `.../analysis/{pipeline_version}/` for stage outputs. Gallery media lives under `clubs/{club_id}/gallery/`.
- **Metadata** is in Postgres (`media` table: owner, kind, key, size, checksum, codec, duration, status, camera, session). S3 holds bytes only; nothing is discovered by listing buckets.
- **Encoding**: H.265, 1080p, 60 fps where the camera supports it. Budget roughly 3–5 GB per camera per hour, so a nine-camera hour is in the region of 30–45 GB. This drives the club's upload bandwidth and the retention policy.
- **Lifecycle**: raw video is deleted after the retention period by an application job that also updates the `media` rows (an S3 lifecycle rule is the backstop, not the mechanism). Short clips referenced by a report and all metrics are kept. Infrequent-access storage class for raw video once analysis has completed.

## Privacy and data protection

This system holds video of identifiable people, some of them minors, plus private messages. Treat privacy as a module with its own data model, not a checkbox.

- **Consent is a record, not a boolean**: purpose (recording, analysis, gallery visibility, third-party AI processing), who gave it (member or guardian), when, and which policy version. Withdrawals are recorded too. Minors require a linked guardian account that holds the consent.
- **Unregister means erasure**: account data, reports, embeddings, enrolment images, gallery items featuring the member, and their identity in stored stage outputs. Shared session video cannot simply be deleted, so the member is de-identified in it. Erasure is a tracked job with a completion record, not a best-effort cascade.
- **Export**: a member can download their data.
- **Retention**: raw session video has a defined retention period after which it is deleted and only metrics and reports remain.
- **Audit log** for access to video, reports and member data by staff.
- **Third parties**: send an external AI API only the metrics and, if needed, minimal cropped keyframes of the consenting member. Never full session video.
- Never commit videos, frames, embeddings, reports or real member data. Use member IDs, not names, in logs and stage outputs. Seed data is synthetic.

## Vision pipeline

### Core principle

**Computer vision measures, the LLM narrates.** Every number in a report comes from the deterministic pipeline and is stored. The LLM only turns stored metrics and a few keyframes into prose and coaching notes. Never ask an LLM to count or time anything from video, and never let a report contain a number that is not in the database.

### Stages

1. **Ingest** – normalise each camera's video (constant frame rate, known resolution), extract metadata.
2. **Synchronise** – align all cameras of a session to one timeline.
3. **Per-camera detect, track, pose** – person boxes, within-camera track IDs, 2D keypoints.
4. **Cross-view association** – decide which tracks in different cameras are the same person, giving one session-wide person ID.
5. **Identify** – map session persons to members, using the attendance roster.
6. **Fuse** – combine views per person per moment (see levels below).
7. **Recognise actions** – punch events (jab, cross, lead/rear hook, lead/rear uppercut), stance, guard up/down, footwork.
8. **Metrics** – per member, per round, per drill.
9. **Report** – compare with the member's earlier sessions of the same drill type; LLM writes it up.

Each stage reads the previous stage's output and writes its own, so any stage can be re-run alone. Outputs carry a pipeline version; metrics from different versions are not compared without re-processing.

### Multi-camera

Multiple angles are there to solve occlusion and identity, and later to give true 3D measurements. They only help if the rig is disciplined:

- **Target rig: nine cameras** (decided) – in each of the four corners one at ceiling height and one at floor level, plus one overhead camera looking straight down. Fixed mounts, same model for the eight corner cameras, same frame rate and resolution, 60 fps if possible, fast shutter, even lighting. Network (PoE/RTSP) cameras on one on-site recorder so they share a clock.
- **Roles of the views**: the overhead camera is the position anchor – floor position, footwork and who-is-where come from it, since it has almost no occlusion. Pose models are trained on side views and are unreliable from directly above, so it is used for detection and tracking, not for skeletons. The ceiling-corner cameras are the main pose views. The floor-level cameras add low-angle detail (hands, hips, feet) but are the most occluded in a busy room; treat them as supplementary.
- **Camera-count agnostic**: the pipeline takes the list of cameras and their roles from the rig calibration record. It is developed with fewer cameras first (overhead plus ceiling corners), must run with any subset, and must not hard-code nine.
- **Time sync**: shared clock where available; otherwise align by audio cross-correlation (round bell, a clap) and verify. Sync error must be within a frame or two for punch-level fusion.
- **Calibration**: intrinsics per camera and extrinsics for the rig using a ChArUco board (OpenCV), plus a floor-plane homography per camera. Calibration is stored per rig with a date and re-done whenever a camera is moved. A session records which calibration it used.

Fusion is built in two levels, in order:

1. **Ground-plane fusion (first).** Project each person's feet to the floor plane via the homography; people at the same floor position at the same time in different cameras are the same person. For each person and moment, take measurements from the camera with the best view (least occluded, most confident keypoints). This needs only floor homographies and sync, and already fixes most occlusion and track-swap problems.
2. **3D reconstruction (later).** Triangulate keypoints across calibrated views into 3D skeletons. This yields real distances and speeds (punch velocity, reach, stance width in centimetres). Evaluate existing multi-camera markerless tools (e.g. Pose2Sim, FreeMoCap, EasyMocap) before writing triangulation from scratch.

The pipeline must still work with one camera (degraded confidence, more unresolved moments), because cameras fail.

### Identifying members

Face recognition is unreliable here (headgear, gloves, blur, distance) and is the most sensitive kind of biometric data. It is not the primary mechanism. In order:

1. **Attendance roster** narrows candidates to who was booked and checked in.
2. **Visual markers** – numbered or coloured bibs/shirts, glove colour, recorded per session against the roster.
3. **Enrolment at session start** – each member stands on a marked spot; that fixes their session person ID.
4. **Appearance re-ID embeddings** – to re-join broken tracks and help cross-view association within a session only. Never across sessions; clothes change.
5. **Coach confirmation** in the app – one thumbnail per person, low-confidence ones always shown, never guessed. Unconfirmed persons produce no report.

### Vision tooling

| Concern | Tool | Notes |
|---|---|---|
| Video I/O | `ffmpeg`, PyAV/OpenCV | |
| Detection, tracking, pose | Ultralytics YOLO pose with BoT-SORT/ByteTrack | Fastest prototype. **AGPL-3.0** – this is a commercial-style product, so plan to move to RTMDet + RTMPose (`rtmlib`, Apache-2.0) with `supervision`'s ByteTrack (MIT), or buy a licence. Keep models behind an interface. |
| Calibration, homography, triangulation | OpenCV | |
| Re-ID | OSNet-style embeddings | Within-session only |
| Action recognition | Rule-based on keypoint kinematics first; small temporal model (TCN or ST-GCN over keypoint windows) once labelled clips exist | Needs our own labelled data |
| Labelling | CVAT or Label Studio | |
| Reports | Claude API (`claude-sonnet-5-6` default, `claude-opus-5-6` for deeper analysis) | Input is structured metrics plus a few keyframes |

### Report dashboards

Reports and session reviews are visual first, text second. A member should grasp their progress from the dashboard without reading the write-up.

- Charts are rendered in the web and mobile clients from stored metrics through the API. The LLM never produces chart data; its text sits beside the charts and may only cite numbers present in them.
- Per-session review: headline tiles (total punches, punches per minute, guard-up %) with change against the previous comparable session; punches per round by type; output drop-off across rounds; a floor-position heatmap from the overhead camera; a timeline of the session with punch events, linked to short video clips.
- Progression: trend lines per metric across sessions of the same drill type; a profile chart comparing the latest period with an earlier one; coach view comparing members of a group.
- Every chart states the drill type and date range, and metrics whose accuracy is not yet validated are not charted.
- Use one charting approach per client, shared chart definitions in `packages/`, and a consistent colour meaning (e.g. one colour per punch type everywhere).

### Scope order for analysis

1. Solo work (shadow boxing, heavy bag), 2. pad work and partner drills, 3. sparring. Do not start a later one before the earlier one is measured and acceptable. Every session has a drill type; comparisons are only within the same drill type, normalised per minute of work.

### Metrics (first set)

Punch count by type and hand, punches per minute per round, output drop-off across rounds, combination length distribution, guard-up percentage, hand return time, stance and stance-width consistency, distance covered. Each metric has a written definition in `docs/` before it is implemented.

### Evaluation

- Keep a hand-labelled set of clips (punch events with timestamps and types, true identities, multi-camera where possible). No change to tracking, association, identification or action recognition is done without running against it and reporting precision/recall.
- A report states a metric only when its measured accuracy is known. If punch-type accuracy is poor, reports leave punch types out rather than present them as fact.

## Build order

1. Foundation: accounts, roles, guardian links, consent records, media storage, job queue.
2. Scheduling and attendance, with notifications as its first consumer.
3. Vision pipeline, developed in parallel as an offline CLI against recorded clips from the start (single camera, solo drills first, then ground-plane multi-camera).
4. Progress reports in the app, including the coach's identity-confirmation screen.
5. Messaging.
6. Gallery.

Web first; the mobile app follows once the API for a module is stable.

## Working conventions

- Vertical slices: one small feature end to end (migration, API, client screen, test) rather than layers in bulk.
- Every endpoint enforces authorisation and, where it touches a member's media or reports, consent. Write the authorisation test with the endpoint.
- For vision work, check results visually with an overlay video (boxes, person IDs, skeletons, detected punches). Build the overlay renderer early; it is the main debugging tool.
- Out of scope by decision: live analysis and payments. Also do not add end-to-end encrypted messaging or multi-club tenancy unless asked; but keep a `club_id` on top-level tables so tenancy is not a rewrite later.
- Verify library APIs and model names against current docs before using them; this field moves quickly.
