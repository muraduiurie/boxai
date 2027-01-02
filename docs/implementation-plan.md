# Implementation plan

Companion to `CLAUDE.md`, which holds the architecture and the decisions. This file holds the order of work. Two tracks run in parallel from the start: the **platform** (Go API, web, mobile) and the **vision pipeline** (Python, offline). They meet at phase 5.

Each phase ends with an exit check. Do not start the next phase of a track until the check passes.

## Track A – Platform

### A0. Project skeleton
**Status: done**, except deploying to a staging cluster from CI (manifests and image build exist; no cluster or registry is configured yet) and a first CI run on GitHub (nothing is pushed yet).

- Monorepo layout from `CLAUDE.md`; `.gitignore` covering `data/`, `.idea/`, env files.
- Go module, API entrypoint with health check, config from environment.
- `docker compose` for local Postgres and MinIO.
- Container images and Kubernetes manifests (Helm or Kustomize) for the API and worker, deployed to a staging namespace from CI.
- Migration tool and first empty migration.
- OpenAPI spec file, codegen for Go server stubs and the TypeScript client.
- TypeScript workspace with `apps/web` (React) and `packages/api-client`.
- CI: lint, test, codegen-is-up-to-date check for Go, TypeScript and Python.

**Exit:** `docker compose up` plus one command starts API and web; web calls the health endpoint through the generated client; CI is green.

### AL. Public landing page
Spec: `LEGIO-Landing-Page-Handover.pdf`. Independent of the other phases except where noted.

- **AL1 Prelaunch page — built, not published.** Static Legio site in `apps/site`, Romanian and Russian (Russian still a draft to review) with a header switch, the owner's promo video and logo, a form that takes a phone number or an email address backed by `opening_alerts`, anonymous view counter, privacy notice.
- **Before publishing AL1:** owner and coach approve the offer and copy; replace every bracketed placeholder (path stages, contact, deletion period, data controller); native review of Russian; choose domain and hosting for the static site; the five-person mobile acceptance test and device QA from the handover (iOS Safari, Android Chrome, VoiceOver, TalkBack).
- **AL2 Opening message.** Choose an SMS provider when the opening date is known, and send the emails through the `Mailer`; send-once job using `notified_at`; deletion job for numbers and addresses after the stated period; admin view or export of requests.
- **AL3 Live booking page.** After A3: first-session time picker for guests (first name and phone, no account), atomic capacity check, idempotent request ID, confirmation with reference, calendar export, private cancellation link, SMS confirmation. Funnel events `slot_selected` → `booking_confirmed` → `attended` → `membership_paid`.
- **AL4 Fight Nights page.** Separate page for event traffic, linked below the FAQ once an event is confirmed.

**Exit (AL1):** form saves a normalised number once per visitor, shows success only after the server confirms, and invalid, duplicate, double-tap and server-failure cases behave as the handover specifies.

### A1. Accounts, roles and privacy foundation
- Clerk on web; Go middleware verifying Clerk session tokens.
- Clerk webhook endpoint (signature-verified) syncing users into `members`.
- Tables: `clubs`, `members`, `roles`, `guardian_links`, `consents` (purpose, granted_by, policy version, granted/withdrawn timestamps), `audit_log`.
- Authorisation layer: role checks plus "is this my data / my ward's data" checks, used by every later endpoint.
- Web: sign-up, profile, guardian adds a minor, consent screen per purpose, admin member list.
- Data export job (member downloads their data).
- Erasure job skeleton: tracked job with steps and a completion record; deletes account data and the Clerk user now, gains steps as later modules add data.

**Exit:** a member, a guardian with a minor, a coach and an admin can each sign in and see only what they should; withdrawing consent is recorded; unregistering removes the member and the Clerk user; authorisation tests cover every endpoint.

### A2. Media and jobs
- Job queue (River) with a worker process, retries and a dead-letter view for admins.
- Transactional outbox table and dispatcher.
- Media service behind a `media.Store` interface on the S3 API: presigned multipart upload and download, `media` table (owner, kind, storage key, checksum, status), private encrypted buckets, key layout from `CLAUDE.md`.
- Thumbnail/transcode job using ffmpeg.

**Exit:** a large video uploads from the browser straight to storage, a thumbnail job runs, and download is refused to a user without access.

### A3. Scheduling, attendance and notifications
- Tables: class templates (recurring), sessions, bookings, waitlist, attendance.
- Coach/admin: create and edit schedule, cancel a session, mark attendance.
- Member: browse schedule, book, cancel, join waitlist.
- Notifications service: events from the outbox, per-user preferences, channels in-app and email (Gmail via Google Workspace, behind a `Mailer` interface) first; templates for booking confirmed, session cancelled, waitlist promoted, reminder.

**Exit:** the full booking lifecycle works for a recurring class, including cancellation and waitlist promotion, and each step produces the right notification exactly once.

### A4. Mobile app
- Expo app in `apps/mobile` with Clerk, sharing the API client.
- Screens: sign-in, schedule and booking, notifications, profile and consent.
- Push notifications through Firebase Cloud Messaging as a third channel in the notifications service.

**Exit:** a member can book a class and receive a push notification on a real iOS and Android device.

### A5. Progress reports in the app
Depends on vision phase V4 (see below).
- Rigs and cameras: admin registers a rig, its cameras and their roles (overhead, ceiling corner, floor corner) and calibrations.
- Recorder agent (`cmd/recorder-agent`) at the club: cuts recordings per scheduled session and uploads every camera file to S3 in the background with resume and checksums.
- Recording sessions: camera files linked to a scheduled session and a rig calibration; coach sets the drill type and marker roster.
- Analysis launch: a queue job starts a Kubernetes Job for the vision worker; status visible to the coach.
- Coach identity-confirmation screen: one thumbnail per detected person, candidates from the attendance roster, confirm or correct.
- Report generation: comparison against previous sessions of the same drill type, LLM write-up via the Claude API, stored report.
- Dashboards on web and mobile, rendered from stored metrics: session review (headline tiles with change vs previous, per-round charts, floor heatmap, event timeline linked to clips) and progression (trends per metric, period comparison); coach group view; guardian sees a minor's reports.
- Consent check before analysis and before any external API call; erasure job gains report, embedding and de-identification steps; retention job for raw video.

**Exit:** a real recorded session goes from upload to a confirmed, published report that a member reads on their phone, with a notification, and a non-consenting attendee gets none.

### A6. Messaging
- Direct and group conversations, membership rules (members message coaches; coaches message groups and classes; guardians included for minors).
- Realtime delivery over WebSocket, unread counts, notifications when offline.
- Block/report and admin moderation; messages included in export and erasure.

**Exit:** two users on different devices exchange messages in real time, an offline user gets a push, and a minor's conversations are visible to their guardian.

### A7. Gallery
- Albums, photo and clip upload by coaches/admins, thumbnails.
- Tag members in items; visibility respects each tagged member's gallery consent.
- A member can ask for removal of an item they appear in; erasure job gains a gallery step.

**Exit:** an item tagging a member without gallery consent is hidden from everyone but staff, and withdrawing consent hides existing items.

### A8. Hardening and launch
- Privacy review against the list in `CLAUDE.md`; audit-log coverage check.
- Backups and restore test, error tracking, basic metrics and alerts on the job queue.
- Load check on uploads and the analysis queue; app-store submissions.

## Track B – Vision pipeline

Runs as an offline CLI over files in `data/` until phase V4. Starts on day one, because it carries the most technical risk and needs real footage early.

### V0. Footage and ground truth
- Record sample sessions with consenting adults: solo bag and shadow work first, one camera, then the planned multi-camera layout.
- Write the camera setup guide (`docs/`).
- Stand up a labelling tool and label a first evaluation set: punch events with time, type and hand; true identities.

**Exit:** an evaluation set of labelled clips exists and is stored outside git.

### V1. Single camera, solo drills
- Ingest and normalise with ffmpeg.
- Detection, tracking and pose behind a model interface.
- Overlay renderer (boxes, IDs, skeletons, events).
- Rule-based punch detection (count and hand), guard-up and stance.
- Metrics and a JSON output matching `schemas/`.
- Evaluation script reporting precision and recall against the labelled set.

**Exit:** punch count and hand reach an agreed accuracy on solo clips (suggested target: at least 90% precision and recall for punch detection), with the number written down.

### V2. Identification and multiple people
- Marker-based identification (bib colour/number) and start-of-session enrolment.
- Re-ID embeddings to re-join broken tracks.
- Output of per-person thumbnails and confidences for the coach confirmation screen.
- Several people in one frame doing solo work.

**Exit:** on a multi-person solo session, every person is either correctly identified or flagged as uncertain; no confident wrong identity in the evaluation set.

### V3. Multi-camera, ground-plane fusion
- Calibration procedure and tool (intrinsics, floor homography per camera), stored per rig.
- Time synchronisation by shared clock or audio, with a verification step.
- Cross-view association by floor position; best-view selection per person per moment.
- Start with the overhead camera plus ceiling corners, then add the floor-level cameras up to the nine-camera rig; camera roles come from the rig record, nothing hard-codes nine.
- Overhead view used for position and tracking only, not pose.
- Graceful fallback to any subset of cameras.

**Exit:** on the same session, multi-camera results beat the best single camera on the evaluation set for both identity continuity and punch detection.

### V4. Worker integration
- Package the CLI as a container run as a Kubernetes Job per session: takes a job manifest, reads media from S3, writes stage outputs and a result summary, reports completion to the API.
- Inference stays in-process in the worker (GPU pod) behind the model interface. Split it into a separate model server only if sessions must run concurrently or GPU idle cost is a problem.
- Pipeline versioning and re-processing command.
- Punch type classification (jab, cross, hook, uppercut), published only if its measured accuracy is acceptable.

**Exit:** a job queued by the Go API is processed end to end and the results are readable by the reports module. This unblocks A5.

### V5. Harder drills
- Pad work and partner drills, then sparring.
- Small temporal model for actions trained on our own labelled clips, replacing rules where it measures better.

### V6. 3D reconstruction
- Full extrinsic calibration and keypoint triangulation; evaluate existing tools before writing our own.
- New metrics in real units: punch speed, reach, stance width.

## Dependencies at a glance

- A1 before everything on track A; A2 before A3 (outbox) and A5 (media).
- V0 needs consent on paper for the first recordings, before A1 exists.
- A5 needs A3 (attendance roster), A2 (media, jobs) and V4.
- A6 and A7 are independent of the vision track and of each other; they can be reordered or pulled forward.
- The AGPL question (Ultralytics vs RTMPose) must be settled before V4, when the pipeline becomes part of the deployed product.

## Open decisions

- GPU node budget for the vision worker, and where the Kubernetes cluster and container registry live.
- Camera model, recorder hardware and the club's upload bandwidth for roughly 30-45 GB per nine-camera hour.
- Raw video retention period.
- Legal basis and policy text for consent, especially for minors, under the law that applies to the club.

Decided so far: SparMetric as the app name, Clerk for sign-in, Kubernetes hosting, S3 for media, asynchronous analysis, nine-camera target rig, Gmail for email and Firebase Cloud Messaging for push, no payments, no live analysis.
