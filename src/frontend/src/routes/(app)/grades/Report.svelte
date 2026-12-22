<script lang="ts">
  import { api } from "#lib/api/client";
  import type { components } from "#lib/api";
  import { unwrap } from "#lib/academics/data";
  import { gpaText, scoreText, sectionFor } from "./grades";
  import Breakdown from "./Breakdown.svelte";
  type Schemas = components["schemas"];
  let { report, semester }: { report: Schemas["Results"]; semester: Schemas["TermResults"] } =
    $props();
  // Share one enrollment lookup across all expanded courses in this keyed semester.
  let enrollments: Promise<Schemas["Enrollment"][]> | undefined;
  async function section(id: string) {
    enrollments ??= api
      .GET("/api/registration/me/enrollments", {
        params: { query: { term_id: Number(semester.term.id) } },
      })
      .then((r) => unwrap(r))
      .catch((error) => {
        enrollments = undefined;
        throw error;
      });
    return sectionFor(id, await enrollments);
  }
</script>

{#snippet summary(
  title: string,
  gpa: number | null,
  credits: number,
  graded: number,
  missing = false,
)}
  <div class="rounded-lg border border-slate-200 bg-white p-4 shadow-sm">
    <h2 class="text-sm font-medium text-slate-600">{title}</h2>
    <p class="mt-1 text-2xl font-bold tabular-nums text-brand-950">
      {gpaText(gpa, missing)}
      {#if gpa !== null && !missing}<span class="text-sm font-medium text-slate-500">
          / 4.00
        </span>{/if}
    </p>
    <p class="mt-2 text-sm text-slate-700">{credits} earned credits · {graded} graded</p>
    {#if missing}<p class="mt-2 text-sm text-amber-800">
        GPA withheld because a grade conversion is missing.
      </p>{/if}
  </div>
{/snippet}
<div class="mb-5 grid gap-3 sm:grid-cols-2">
  {@render summary(
    "Semester GPA",
    semester.gpa,
    semester.earned_credits,
    semester.graded_credits,
    semester.conversion_missing,
  )}
  {@render summary(
    "Cumulative GPA (all terms)",
    report.cumulative_gpa,
    report.earned_credits,
    report.graded_credits,
    report.conversion_missing,
  )}
</div>
<section class="overflow-hidden rounded-lg border border-slate-200 bg-white shadow-sm">
  <h2 class="bg-brand-900 px-4 py-3 font-semibold text-white">
    Course results · {semester.courses.length}
  </h2>
  <ul class="divide-y divide-slate-200">
    {#each semester.courses as row (row.enrollment_id)}
      <li class="p-4">
        <div class="flex flex-wrap items-center justify-between gap-4 sm:flex-nowrap">
          <div class="min-w-0 flex-1">
            <h3 class="font-semibold text-brand-950">{row.course.name}</h3>
            <p class="text-sm text-slate-600">
              {row.course.code} · {row.section_code} · {row.course.credits} credits
            </p>
          </div>
          <dl
            class="grid w-full grid-cols-[minmax(6rem,1fr)_minmax(3.5rem,1fr)_minmax(4.5rem,1fr)] gap-3 text-center text-xs text-slate-600 sm:w-auto sm:shrink-0 sm:grid-cols-[6.25rem_4rem_4.75rem] sm:gap-4"
          >
            <div>
              <dt class="whitespace-nowrap">Score / 10</dt>
              <dd class="mt-1 text-sm font-semibold tabular-nums whitespace-nowrap text-brand-950">
                {scoreText(row.score)}
              </dd>
            </div>
            <div>
              <dt class="whitespace-nowrap">Letter</dt>
              <dd class="mt-1 text-sm font-semibold whitespace-nowrap text-brand-950">
                {row.letter_grade ?? "—"}
              </dd>
            </div>
            <div>
              <dt class="whitespace-nowrap">Points / 4</dt>
              <dd class="mt-1 text-sm font-semibold tabular-nums whitespace-nowrap text-brand-950">
                {row.grade_points?.toFixed(2) ?? "—"}
              </dd>
            </div>
          </dl>
        </div>
        {#if row.conversion_missing}<p class="text-sm text-amber-800">
            Grade conversion unavailable
          </p>{/if}
        {#if row.score != null}<Breakdown
            {row}
            term={semester.term}
            section={async () => row.section_id ?? section(row.enrollment_id)}
          />{/if}
      </li>
    {:else}<li class="p-4 text-sm text-slate-600">No results for this semester.</li>
    {/each}
  </ul>
</section>
<p class="mt-3 text-xs text-slate-600">
  Cumulative GPA uses the highest scored attempt for each course. Ungraded courses do not count
  toward GPA.
</p>
