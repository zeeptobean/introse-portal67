# AI Usage Log for the Grades Service Split

- **Date** December 11, 2026
- **Phase gate** PA5 implementation and testing
- **Tool** Codex
- **Input prompt** “can you start spliting academic-service into grades-service and academic-service”
- **Objective** Run the existing grade API in its own process while preserving API paths, historical grades, and grade events.

## Output

Codex added the `grades-service` process, transferred grade routes at the gateway, configured Compose and a dedicated PostgreSQL role, and documented the cutover and rollback. Academic still applies registration updates to its roster projection and publishes grade events from the shared outbox.

## Verification and review

The gateway test passed for routing and signed identities for both services. Integration tests on disposable PostgreSQL 18 passed for grade saves, duplicate submissions, revision history, student results, database permissions, and the grade and cancellation workflow. The role migration applied, rolled back, and reapplied on a seeded prototype-v2 database. Compose configuration validation passed. Team review and shared deployment validation are pending.
