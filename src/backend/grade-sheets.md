# Component grade sheets

Academic Affairs creates a rubric with `PUT /api/grades/sections/{id}/rubric`.
Use version zero when creating the sheet and the current sheet version
when editing it. Weights are integer basis points, so 100% is 10,000.
For a section without a rubric or published totals, the original
`PUT /api/grades/sections/{id}/grades` payload creates a draft with one
`Total` component worth 100%. It follows the same submission and staff
review steps. Previously published legacy totals stay visible and read-only.
Each changed component creates a history entry. Saving unchanged scores
preserves both the sheet version and the original editor.

Assigned lecturers and teaching assistants can save draft component
scores. The primary lecturer submits the sheet. Submission requires
every active enrollment to have a score in every component and weights
that sum to 10,000. Academic Affairs returns a submitted sheet with a
reason or finalizes it. A returned sheet becomes editable again.

Finalizing publishes the component scores and rounded weighted total in
one transaction. Semester GPA includes attempts from that term. Cumulative
GPA uses each course's highest graded attempt. Failed attempts count in
`graded_credits` for GPA. Only results with positive grade points add to
`earned_credits`. Cumulative results count each course once.
After finalization only
Academic Affairs can record a correction, which preserves the previous
and new component score, reason and approving officer.

The split Grades service owns sheets, rubric components, draft scores,
sheet audit events, correction history and appeal windows. It also owns
the appeal records so an approved appeal and its correction can commit
together. PA3 shows the gradebook tables under Academic and appeals under
Affairs.

Academic Affairs opens a term's appeal window before students can appeal
a finalized component. Academic Affairs records each review decision.
Passing an approved appeal's UUID as `appeal_id` when recording the correction
completes the appeal in the same transaction.
