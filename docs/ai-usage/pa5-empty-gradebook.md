# AI Usage Log

* **Member Name:**
* **Student ID:**
* **Role:** Tester
* **Phase Gate:** PA5

## Session Details

### Task: Handle an empty lecturer gradebook

* **Tool Used:** Codex
* **Objective:** Address issue #70 on PR #87.
* **Input Prompt:** Fix the empty gradebook state and prevent saving when the section has no students.
* **AI Output Summary:** Added an empty-state message and disabled Save scores for an empty roster.
* **Human Review & Modifications:** Pending human review.
* **Verification Steps:** Open an empty section and confirm the message and disabled button. Open a populated, editable section and verify that scores can still be saved. Review the CI results on PR #87.
