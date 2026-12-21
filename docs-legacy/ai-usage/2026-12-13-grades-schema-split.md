# AI Usage Log for the Grades Schema and Event Split

- **Date** December 13, 2026
- **Phase gate** PA5 implementation and testing
- **Tool** Claude Code
- **Input prompt** “yeah split the schemas and the event too then commit the changes”
- **Objective** Give grades-service its own schema and event stream, so it no longer reads or writes the academic schema.

## Output

Claude added migration `00006_grades_schema.sql`. It moves the grade, grade revision, grading scale, and grade band tables from `academic` to a new `grades` schema. It seeds grades projections of users, terms, courses, sections, and enrollments, and gives grades its own outbox and inbox. Grade events are now published as `grades.grade.recorded`, `grades.grade.orphaned`, and `grades.grade.snapshot` on the `grades` stream by `grades-service`. Grades consumes the identity, academic, and registration streams and flags orphaned grades. Academic keeps only its enrollment count projection. Registration and notification consume the new stream and still accept the old `academic.grade.*` events for replay. The event contract, republish command, integration test, and README were updated.

## Verification and review

On a disposable PostgreSQL 18.3 cluster, the split integration test passed. It covers the moved tables, role isolation in both directions, the absence of cross-schema foreign keys, catalog and roster projection into grades, grade saves and history, orphaned-grade alerts, the registration grade block, the grades snapshot, and the v1 event contract. A temporary test applied the migration, rolled it back, and reapplied it on seeded data. Grade rows were preserved each time, and grade writes emitted academic events after rollback and grades events after reapplying. `go build`, `go vet`, and the unit tests passed. The Redis Streams tests and a full Compose run were not repeated. Team review and shared deployment validation are pending.
