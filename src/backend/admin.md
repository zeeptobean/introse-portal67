# Administration in the split backend

Run the stack from [the backend guide](README.md) and apply the migrations before updating the services. Sign in with the provisioned system administrator account. The seed identifier is `QT0001`. Use the returned bearer token in [the gateway reference](http://127.0.0.1:8080/api/docs). The older single-process API does not expose administration.

## Accounts and credentials

Start with `GET /api/admin/accounts?q=24120001`. Search matches institutional ID, email or full name. Use the last row's decimal `id` as `before` to fetch the next 100 rows. An update requires the current numeric `version`. After a 409, reload the account and review the change before retrying.

| Operation | Behavior |
| --- | --- |
| `POST /api/admin/accounts` | Create an active account with a unique institutional ID and email, full name, date of birth, role and password. |
| `PUT /api/admin/accounts/{id}` | Send the complete editable profile with `version`, `full_name`, `email`, `role` and `is_active`. Deactivation retains business history. |
| `PUT /api/admin/accounts/{id}/password` | Send `version` and a new `password`. Only the hash is stored. |
| `DELETE /api/admin/accounts/{id}/sessions` | End all logins, including refresh tokens. |

Student profiles require `program_track` (STANDARD or PROJECT_BASED) and `cohort` (year). Omit these for all other roles. Institutional IDs stay fixed. Administrators cannot disable or demote themselves. Any account update, password reset or forced logout invalidates outstanding access and refresh tokens. A new account may need a short time to appear in the other services while directory events propagate.

## Access and security

`GET /api/admin/policies` lists current restrictions. For example, to suspend registration writes by students, use `PUT /api/admin/policies` with

```json
{"role":"STUDENT","service":"registration","operation":"write","restricted":true}
```

Send the same rule with `restricted` set to false to restore the default permission. Read covers GET and HEAD. Other methods count as writes. The restriction applies across aliases and also to the dashboard's calls to that service. Identity restrictions cover staff directory reads only. Session controls and administrator access remain available. Fixed role, ownership and teaching-assignment checks still apply.

`GET /api/admin/security` returns the current settings. Replace them with `PUT /api/admin/security`. The defaults are

```json
{"min_password_length":12,"require_digit":false,"identifier_limit":5,"ip_limit":30}
```

The password rules apply to new accounts and resets. Minimum length accepts 12–128 characters. The login limits can be tightened to 1–5 failures per account and 1–30 attempts per IP over 15 minutes. Registered email and institutional ID use the same account counter.

## Audit review

`GET /api/admin/audit?actor_id=1&action=access.denied` returns the most recent matching events. Both filters are optional. Use `before` for older events. The security log includes sign-in attempts, access denials and administrative changes. Each entry records the timestamp, client IP, action, target, status and actor when known. Administrative writes and their log entries commit together. Failed login and denial logging falls back to the service log if storage is unavailable.

Only identity reads this log. Domain service roles can append events and read the restrictions and minimum account versions in the shared `portal67_security` schema. They cannot edit the rules or read the audit trail. Keep the gateway as the only trusted proxy on the service network.
