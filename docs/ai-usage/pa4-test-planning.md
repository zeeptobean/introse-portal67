# AI usage log: Portal67 test planning

- **Member name:**
- **Student ID:**
- **Role:** QA / Tester
- **Phase:** PA4 test planning
- **Date:** 2026-12-05
- **Tool:** Codex / ChatGPT

## How I used the tool

I used Codex to support the drafting and organization of test documentation. I provided PA2 and PA3 as the requirements and design baselines and asked for a test plan covering scope, levels, types, techniques, and environment. I then asked for scenarios, alternative flows, test cases by level, test-design tables, synthetic data, and an execution-record template. Codex generated initial text and Markdown files.

## My review and direction

I reviewed the drafts during the conversation and requested these changes:

- Explain how scenarios and cases relate to acceptance testing, and separate unit, integration, system, and acceptance cases.
- Add alternative flows and show which test case checks each branch.
- Follow the course example: each test case uses a two-column table with context, input data, expected output, and test steps. Unit cases also name the method under test.
- Put the diagrams directly in Markdown with Mermaid instead of creating draw.io files.
- Add the missing planning documents and use English for the files intended for the documentation branch.

Those directions changed the generated structure and presentation. Codex also corrected an alternative-flow mapping that had linked a persistence failure to a final-seat contention case; the dedicated integration case is `IT-02`.

## Result and verification status

The current drafts start with the [test plan](../test/test-plan.md). Codex compared requirement IDs and business rules with PA2 and PA3, checked local Markdown links, and checked that the Must-have traceability table lists 19 requirements. I supplied review feedback on the scope and format described above. I have not recorded executed test results, independently validated every expected outcome against a running prototype, or approved final acceptance; those steps remain for PA5 and team review.

The repository did not contain runnable application tests when these documents were drafted. Function names, seed IDs, API routes, and NFR measurements in the plans therefore remain provisional until implementation and execution.
