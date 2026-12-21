# Backend requirements and system administration

- **Date** 21 December 2026
- **Phase** PA5 construction and testing
- **Tool** OpenAI Codex
- **Prompt summary** Address the remaining PA backend findings except OAuth and SSO, add administration, retire the local audit and open a staged PR against `prototype-v2`.
- **Base** `5c0c7dc`

## Changes for review

- `71e349f` and `f3761a6` cover immutable institutional IDs, drop authorization, result publication, request evidence and pickup dates, service health and student dashboard aggregation.
- `d328dfa` adds administrator APIs, registered-email login, shared restrictions and revocation checks, and security logging. `530e92b` documents the contracts.
- `cc43b1c` and `524c37b` exercise ownership, failed publication, administrative authorization and failed audit writes. `1873acf` updates the performance and deployment checks.

## Local verification

The Windows run used isolated PostgreSQL 18.3 and Redis 7.4.11. All 75 top-level Go tests passed with the race detector, 155 including subtests and no skips. Core statement coverage was 74.8%. Go vet, OpenAPI validation and the gateway route check passed.

Native builds of the six services and gateway ran on loopback. The dashboard returned all blocks. A student denial included the forwarded client IP in the audit log, and forced logout invalidated the previous grades token. The demo transcript linked to a finalized two-component sheet.

| Workload | Observed result |
| --- | --- |
| 1,000 reads per endpoint, 100 virtual users | Sections p95/p99 203/254 ms and grades 148/242 ms. All 2,000 reads succeeded. |
| Concurrent three-minute HTTP and Redis workloads | 19,800 reads at 109.9/s with zero errors or dropped iterations. 99,000 isolated seat claims at 548.9/s. |
| Last seat and full section | 50 contenders each, one and zero new commitments respectively. Database counts agreed. |
| Repeated 100-student registration run | All 100 committed. HTTP acceptance p95 65.83 ms and max 67.53 ms. Longest of 100 Lua calls 373 µs. Asynchronous commit p95 1.47 s. |
| Health checks | All 21 probes succeeded across seven processes. Maximum 3.7 ms. |
| Registration pressure | 195 grade reads and 195 document submissions succeeded. Registration used 12.36 CPU seconds in 15.03 seconds on one logical CPU. |

The native run used k6 1.4.2, the repository fixtures and a temporary Python adapter for local PostgreSQL and Redis. Docker was unavailable. Cached Compose boot time and isolation at full CPU saturation remain unverified. Native Redis timings do not establish performance with Compose persistence settings.

## Human review

Pending. Review the three example request evidence policies, the seeded synthetic component breakdown and the shared authorization metadata. Administrators can restrict or restore existing role permissions. Role and record ownership checks remain in force. Frontend integration and OAuth/SSO are outside this backend change.
