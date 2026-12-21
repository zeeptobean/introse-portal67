<script lang="ts">
  import { Dialog } from "bits-ui";
  import type { components } from "#lib/api";
  import { secondary } from "../(staff)/staff";
  import Records from "../(staff)/Records.svelte";
  import { bands, classification, isPublished, summarize } from "./summary";
  import Report from "./Report.svelte";
  import Trend from "./Trend.svelte";

  let { report }: { report: components["schemas"]["Results"] } = $props();
  const rows = $derived(summarize(report.terms));
  const published = $derived(rows.filter(isPublished));
  const latest = $derived(published.at(-1));
  const band = $derived(classification(latest?.cumulative ?? null));
  const newest = $derived([...rows].reverse());
  let detail = $state(false);
  let selectedId = $state<string>();
  const selected = $derived(newest.find((row) => row.semester.term.id === selectedId) ?? newest[0]);
  const format = (n: number | null | undefined) => n?.toFixed(2) ?? "—";
  const tabs = ["Summary by semester", "Semester detail"];
</script>

<div class="text-sm text-[#172c42]">
  <header class="mb-5 flex flex-wrap items-start justify-between gap-3">
    <div>
      <h1 class="text-[26px] leading-8 font-semibold">Grades</h1>
      <p class="mt-1.5 text-[#526174]">
        Official results only. The 10-point scale is primary, with the 4-point conversion beside it.
      </p>
    </div>
    <Dialog.Root>
      <Dialog.Trigger class={secondary}>Grade scale</Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay class="fixed inset-0 z-40 bg-slate-950/40" />
        <Dialog.Content
          class="fixed top-1/2 left-1/2 z-50 max-h-[90dvh] w-[calc(100%-2rem)] max-w-xl -translate-x-1/2 -translate-y-1/2 overflow-y-auto rounded-xl bg-white p-6 text-sm text-[#172c42] shadow-xl"
        >
          <Dialog.Title class="text-[19px] font-semibold">How grades convert</Dialog.Title>
          <Dialog.Description class="mt-2 text-[#526174]">
            Each course is converted using its semester’s grading scale. See Semester detail for the
            recorded letter and points. A missing conversion withholds the affected 4-point GPA.
          </Dialog.Description>
          <h2 class="my-4 font-semibold">Classification by average on the 10-point scale</h2>
          <table class="mb-4 w-full text-left [&_td]:py-2">
            <thead class="text-xs text-slate-600">
              <tr>
                <th>Average / 10</th>
                <th>Classification</th>
              </tr>
            </thead>
            <tbody>
              {#each bands as b}
                <tr class="border-b border-slate-200">
                  <td>{b.min}.0 to {b.min === 9 ? "10.0" : "under " + (b.min + 1) + ".0"}</td>
                  <td>{b.label}, {b.description}</td>
                </tr>
              {/each}
            </tbody>
          </table>
          <p class="mb-5 text-slate-600">
            These classifications are for reference. Both averages are credit-weighted. Cumulative
            results count the highest scored attempt for each course.
          </p>
          <Dialog.Close class={secondary}>Close</Dialog.Close>
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  </header>

  {#snippet metric(title: string, value: string, unit: string, hint: string)}
    <div class="flex flex-col gap-1 p-5">
      <dt class="text-xs text-[#526174]">{title}</dt>
      <dd
        class="flex min-h-10 items-center gap-2 font-semibold tabular-nums {value.length > 6
          ? 'text-xl'
          : 'text-[28px]'}"
      >
        {value}
        <span class="text-sm font-normal text-[#526174]">{unit}</span>
      </dd>
      <dd class="text-xs text-[#526174]">{hint}</dd>
    </div>
  {/snippet}
  <dl
    class="mb-5 grid divide-y divide-[#cbd3dd] rounded-lg border border-[#cbd3dd] bg-white sm:grid-cols-2 sm:divide-x lg:grid-cols-4 lg:divide-y-0"
  >
    {@render metric(
      "Cumulative GPA, 10-point",
      format(latest?.cumulative),
      "/ 10",
      "Over " + report.graded_credits + " GPA-counted credits",
    )}
    {@render metric(
      "Converted, 4-point",
      format(report.cumulative_gpa),
      "/ 4",
      report.conversion_missing
        ? "Missing course conversion"
        : "Each course converted, then averaged",
    )}
    {@render metric(
      "Classification",
      band?.label ?? "—",
      "",
      band?.description ?? "No classification available",
    )}
    {@render metric("Credits earned", String(report.earned_credits), "", "Across all semesters")}
  </dl>

  <nav class="mb-5 flex gap-6 border-b border-[#cbd3dd]" aria-label="Grade views">
    {#each tabs as label, i}
      <button
        aria-pressed={detail === (i === 1)}
        class="border-b-2 border-transparent pb-3 font-semibold text-[#526174] aria-pressed:border-[#175c59] aria-pressed:text-[#175c59] disabled:opacity-50"
        disabled={!selected && i === 1}
        onclick={() => (detail = i === 1)}
      >
        {label}
      </button>
    {/each}
  </nav>
  {#if detail && selected}
    <label class="mb-4 flex flex-wrap items-center gap-3 font-medium">
      Semester
      <select
        class="rounded-md border border-slate-300 bg-white px-3 py-2"
        value={selected.semester.term.id}
        onchange={(e) => (selectedId = e.currentTarget.value)}
      >
        {#each newest as { semester } (semester.term.id)}<option value={semester.term.id}>
            {semester.term.code} · {semester.term.name}
          </option>{/each}
      </select>
    </label>
    {#key selected.semester.term.id}<Report {report} semester={selected.semester} />{/key}
  {:else}
    <Records
      headings={[
        "Semester",
        "Credits counted",
        "Credits earned",
        "GPA / 10",
        "GPA / 4",
        "Cumulative / 10",
        "Cumulative / 4",
        "Classification",
        "",
      ]}
      empty={rows.length ? "" : "No results available yet."}
    >
      {#each newest as row (row.semester.term.id)}
        {@const semester = row.semester}
        <tr class="tabular-nums">
          <td>
            <strong class="font-semibold">{semester.term.code}</strong>
            <p class="text-xs text-slate-600">{semester.term.name}</p>
          </td>
          <td>{semester.graded_credits}</td>
          <td>{row.average === null ? "—" : semester.earned_credits}</td>
          <td class="font-semibold">{format(row.average)}</td>
          <td>{format(semester.gpa)}</td>
          <td>{format(row.cumulative)}</td>
          <td>{format(row === latest ? report.cumulative_gpa : row.converted)}</td>
          <td>
            {#if row.average === null}In progress, not published{:else if row.band}{row.band.label}, {row
                .band.description}{:else}—{/if}
          </td>
          <td>
            <button
              class="font-semibold text-[#245aa5] hover:underline"
              aria-label={"View " + semester.term.code}
              onclick={() => {
                selectedId = semester.term.id;
                detail = true;
              }}
            >
              View
            </button>
          </td>
        </tr>
      {/each}
    </Records>
    {#if rows.some((r) => r.semester.conversion_missing)}
      <p class="mt-3 text-amber-800">
        Missing grade conversions withhold affected 4-point averages. Earned credits include
        verified passes only.
      </p>
    {/if}
    {#if published.length}<Trend rows={published} />{/if}
    <p class="mt-3 text-xs text-[#526174]">
      10-point averages and classifications are calculated from published scores. Cumulative
      averages count the highest score per course. Ungraded courses are excluded.
    </p>
  {/if}
</div>
