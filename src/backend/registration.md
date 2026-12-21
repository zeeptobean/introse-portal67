# Registration seat recovery

An add returns HTTP 202 with an `operation_id` and a `Location` header.
Poll that URL for the committed enrollment or rejection. Reuse the same
idempotency key for retries of the same student and section.

Send `Idempotency-Key` on `DELETE /api/registration/sections/{id}`.
Use one nonblank key of at most 100 characters per drop. A retry with
the same key returns the original cancellation, even after re-enrollment.
Reusing that key for another section returns HTTP 409.

A drop commits the cancellation, its event and a pending seat-release
marker in PostgreSQL. The API tries the release once after commit. The
registration worker retries remaining markers. Each retry holds the same
section lock as add/drop and refreshes the committed holders from PostgreSQL.
Lua merges that snapshot with current Redis claims. A replay of an older
add can settle only the pending holder with its own operation ID.

The catalog's availability includes pending claims. PostgreSQL still checks
capacity when it writes the enrollment. The worker also refreshes open
sections every 30 seconds to repair stale Redis counts and holders.

## Academic Affairs settings

Read `GET /api/registration/windows` before editing a term, track and cohort.
Pass the current `version` to `PUT /api/registration/windows`. Omit it or use
zero on creation. A stale version or illegal transition returns HTTP 409.
Only open windows can be suspended. Close a window before rescheduling it.
An explicit transition to `OPEN` queues a notification for the matching group.
Add and drop require an `OPEN` window matching the student's track and
cohort. The close time for adds and the separate drop deadline are
exclusive. Configure windows before enabling registration after upgrade.
The seeded demo has a Standard 2024 window for term 2026-2.

After a drop, register again with a new idempotency key. The enrollment
keeps its ID and UUID. Each add and drop has its own operation receipt.
Earlier draft scores and delayed grade events stay with the earlier attempt.

A section can be restricted to a single cohort. The optional `department_id`,
`campus` and `cohort_year` catalog filters narrow the student's authorized
list. Sections without a cohort restriction apply to all years. Only
`PUBLISHED` sections can be added to a plan or registered.

The catalog defaults existing offerings to Standard. Academic owns
`sections.program_track`, `sections.is_cross_enrollment_allowed` and
`courses.has_lab` and publishes changes to Registration. Standard students
see Standard sections. Project-Based students see their own track and
Standard sections marked for cross-registration. Standard enrollment by
a Project-Based student requires an approved petition. An approval
confers eligibility and the student submits a separate seat claim.

Courses marked `has_lab` require both Theory and Practice schedules on the
section. `GET /api/registration/sections/{id}/eligibility` runs the current
rules and returns any advisory timetable overlap. Preview never claims a seat.

## Upgrade and recover

- Stop old registration and grade writers before applying the migrations.
  Both services use a private database guard keyed by enrollment and attempt.
  It blocks a drop after publication even when the grade event is delayed.
  Deploy the matching gateway, services and notification worker together.
  Keep the Redis volume. On startup the service indexes unprocessed legacy stream
  commands and refreshes committed seats before accepting requests.
- An accepted operation with neither a claim hash nor a PostgreSQL receipt
  remains in the consumer group's pending list. Investigate the message and
  restore its claim from Redis persistence before replay. A known durable
  receipt allows the worker to reconcile and acknowledge a replay.
- Redis persists the command stream and pending claims with AOF. Compose
  uses `appendfsync always` so successful reservations are flushed before
  Redis replies. Use the same setting with external Redis deployments.
  A missing Redis volume can still lose claims awaiting a PostgreSQL receipt.
  After a database point-in-time restore, restore its matching Redis state
  or rebuild from the recovered database after resolving pending commands.

## Reproduce the registration benchmark

From the repository root, run `bash tests/k6/run-registration.sh` against
a disposable, seeded stack with k6 and Python 3 installed. The performance
workflow boots that stack and configures proxy trust for its local runner.
Setup logs in each synthetic student from a distinct test address to keep
login throttling separate from the measured writes.

Each invocation creates a new term and sections. The cases race 50 students
for the last seat, send 50 students to a section with no seats left, and
send 100 students to 100 available seats. The script polls operation
receipts, checks the final PostgreSQL counts and measures Lua execution
from Redis's slow log. The HTTP threshold applies to the write response.
Time through the worker's committed receipt is reported separately.
