# PA backend corrections after PR #17

- **Date** 19 December 2026
- **Phase** PA5 implementation and testing
- **Tool** OpenAI Codex
- **Prompt summary** Use the PA documents as the source of truth. Address all backend P0 and P1 findings on a new branch from the updated `prototype-v2` after PR #17, committing each step.
- **Base** `f5abdf1` on `prototype-v2`

## Changes and verification

| PA requirement | Implementation commits | Evidence |
| --- | --- | --- |
| UC-04, TC-17 | `d07244a`, `9785c0f` | Upgrade from the merged schema, lock contention in both orders and delayed event delivery |
| UC-09 E2 | `1bf7c5b` | Missing grade conversions and highest retake selection |
| SM-01 | `249f779`, `edcbee9` | Replayed drops after re-enrollment, rejection of missing keys and gateway preflight |
| FR-18 and FR-19 | `f679fbc` | Submitted queue permissions, returned comments and resubmission |
| FR-25 | `d79426c` | Scoped window reads, invalid transitions and stale writes |
| FR-28 | `c056145`, `0baa2bc` | Recipient selection, replay, publication and subsequent corrections |
| FR-29 | `ecf2b15`, `e5910d2` | Staff-only target listing and publishing, Markdown preservation and authenticated audience filtering |
| FR-06 | `d765201` | Department, campus and cohort filtering with direct eligibility and planner checks |
| FR-26 | `816c655` | Transactional setup, rollback on invalid assignments and schedule visibility during projection |

## Design decisions for review

- The grade and registration services share a PostgreSQL cluster. Triggers coordinate on a private attempt record, which neither service role can query directly. Separate database servers would require another coordination mechanism.
- Affairs staff can publish to all three audience types. Two read-only views supply current academic membership and group labels. No member roster is exposed by the announcement routes.
- Existing sections remain published and unrestricted by cohort. The migration infers a course department only when the known primary lecturers agree.
- Enrollment drops require a client-generated `Idempotency-Key`. Window edits require the current version. The frontend was outside this change.

## Verification and human review

Automated checks used disposable PostgreSQL 18.4 and Redis 7.4.11 instances on Windows. The full Go suite with the race detector passed all 152 tests and subtests with no skips. Statement coverage was 74.0% across the five packages measured by the backend CI workflow. `go vet ./...`, the gateway route comparison and OpenAPI validation passed. Deployment, load testing and human review remain pending. Reviewers should check the database coordination and role assumptions, the client changes in `src/backend/registration.md` and compatibility with the deployment environment.
