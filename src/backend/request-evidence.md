# Request evidence and tracking

Each request has a stable tracking code returned alongside its public UUID
and numeric ID. Any of the three works in the request detail route.
Clients can send an `idempotency_key` when submitting. An exact retry
returns the same request. Reusing the key with different content returns
HTTP 409.

Affairs can configure `request_types.required_evidence` with `fields`,
an array of required field names, and `attachment`, a boolean. The existing
demo templates have no mandatory evidence configured. When supplied,
`issue_date` and `expiry_date` use YYYY-MM-DD and the expiry must be later.

Each submitted revision stores its own fields and files. Upload PDF, JPEG
or PNG as `content_base64`, up to 5 MiB per file and 15 MiB total. Request
detail returns file metadata and the file UUID. The request owner and
Student Affairs staff can download that file through the request's
attachment route.

The prototype stores file bytes with the revision in PostgreSQL. PA3
specifies an object store. The database transaction keeps the revision
and evidence together while the team has no configured object storage.
