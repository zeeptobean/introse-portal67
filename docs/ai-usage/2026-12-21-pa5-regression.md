# PA5 regression testing

- Member name
- Student ID
- Role — Tester
- Tool — OpenAI Codex
- Prompt summary — Expand regression tests, document teammate setup and publish only on the testing branch.
- Assistance — Added grade submission, enrollment, API and browser checks and an isolated Go runner. Wrote the reproduction guide.
- Verification — Node grade tests and PostgreSQL enrollment checks passed locally. The browser launched and Compose configuration validated. Integrated Docker execution remains pending.
- Human review — Review fixture assumptions and compare actual results with PA04 before acceptance.

## Follow-up

The tester requested a Markdown version of PA5 sections 3.1–3.6. Codex added four Playwright scenarios, ran the local suites and k6 read profiles, verified PR #22 CI evidence and tested the section-code fix after merging main. The tester should review the proposed defect priorities, partial verdicts and acceptance evidence before copying the report into Google Docs.

The tester requested Docker-free execution and publication on the existing testing branch. Codex implemented the temporary local stack and ran the Windows suite. The team should review TC-30 and TC-34 evidence and independently reproduce the Linux checks.

The tester requested missing workflow checks and evidence packaging on the testing branch. Codex added isolated database cases, gateway workflows, browser checks, runners and a manual matrix. The local Go run exposed D04. The quick wrapper generated a report, CSV and archive. The team still needs to review test data, verify the Docker run and complete acceptance sign-off.

## 22 December regression update

- Tool — OpenAI Codex
- Task — Merge the PA4 planning branch and main into the test branch, rerun PA5 tests and prepare a draft PR.
- Assistance — Updated both dependency wrappers, ran the local suites, compared browser evidence and documented retest results.
- Human review pending — Check the TC-34 findings, the dashboard timing discrepancy and acceptance verdicts before approval.
