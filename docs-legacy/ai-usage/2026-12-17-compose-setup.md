# AI usage log for local development setup

- **Date** December 17, 2026
- **Phase gate** PA5 implementation and testing
- **Tool** OpenAI Codex
- **Prompt summary** Make the README reproducible, run the backend independently, and keep environment settings with each component.
- **Objective** Support a full demo and an API-only stack without editing a shared environment file.

## Output

Codex split the Compose definitions, moved the configuration examples into the component folders and updated the three READMEs and CI workflows. The migration job generates local signing keys on first use. The gateway and the six services read separate volumes. The services receive only public verification keys.

On follow-up, the team requested a guide focused on starting the prototype backend. Codex shortened the root and backend guides, kept only the optional host ports in the backend environment example and moved web demo instructions to the frontend guide.

## Verification and human review

- Compose 2.24.7 and 2.40.3 resolved both stacks with no environment files, the example files and custom overrides. Compose 2.20.0 ignored component overrides at the root.
- The entrypoint test used the real key generator with stand-ins for migration and service execution. It checked key reuse, public-key isolation and manual overrides.
- Go tests, vet, Linux compilation, the frontend production build and 25 frontend tests passed. The production Node server returned HTTP 200 for the sign-in page.
- Human review is pending. Docker Engine was unavailable locally. Container startup, volume permissions, database-backed sign-in and browser workflows still need verification on a Docker host.
