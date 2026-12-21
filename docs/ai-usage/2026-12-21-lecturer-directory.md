# AI usage log for the section lecturer directory

- **Date** 2026-12-21
- **Phase** Construction
- **Role** Frontend and backend development and testing
- **Tool** OpenAI Codex
- **Objective and prompt** Investigate a tester report about a newly created lecturer missing from the section editor.

## AI output

The original suggestions came from existing teaching assignments. Added an Academic Affairs directory of active lecturer accounts, updated the gateway and OpenAPI contract, and connected the section editor to it. The form resolves the displayed institutional ID to the numeric account ID. Refreshing the directory preserves the draft.

## Human review and modifications

Team review is pending. Check the deployed gateway and the delay between creating a lecturer in Identity and the account appearing in Academic. Test accounts were synthetic. The tester’s environment was not accessed.

## Verification

- [x] Run the Go suite with the split integration database on isolated PostgreSQL 18. Check directory permissions, first assignment and deactivation.
- [x] Run 72 frontend tests, Svelte diagnostics, source lint and the production build.
- [x] Exercise refresh, first assignment and editing in Chromium against the Academic and Registration handlers. The temporary harness simulated a delayed directory entry and applied projection events directly.
- [ ] Confirm the workflow with the deployed services and asynchronous event delivery.
