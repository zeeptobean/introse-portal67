# Public identifiers

Identity issues account UUIDs, Academic issues section UUIDs, Registration
issues enrollment UUIDs, and Affairs issues request UUIDs. PostgreSQL 18
generates them on insert. Each owner also backfills existing rows and
copies the same UUID to its matching projections during migration.

PA3 models several primary and foreign keys as UUIDs. This implementation
uses BIGINT for those keys and for internal service lookups, with a unique
UUID alongside the internal key for public use.

Section URLs, registration's `section_id`, grade input's `enrollment_id` and
request URLs accept both identifier forms. Existing numeric response fields
retain their decimal-string encoding. Responses expose the UUID through
`public_id` or an explicit field such as `enrollment_public_id`.

JWTs keep the numeric `sub` used by authorization and revocation checks.
New tokens also carry `account_public_id`. Backfilling the account UUID
preserves the account version used to verify tokens already issued.

Version 1 events retain their numeric aggregate IDs. Owner events carry
an additive `data.public_id`. Consumers accept retained events that predate
the UUID and preserve known UUIDs when applying them. Migration emits
updated owner snapshots. A projection that only has older events can
temporarily omit the UUID until it receives a current owner event.

The term, course, exam, schedule, tuition and notification APIs
still use their original identifiers.
