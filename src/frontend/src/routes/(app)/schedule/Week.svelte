<script lang="ts">
  import CaretLeftIcon from "phosphor-svelte/lib/CaretLeftIcon";
  import CaretRightIcon from "phosphor-svelte/lib/CaretRightIcon";
  import Panel from "#lib/Panel.svelte";
  import { periods, activeWeek, dateKey, weeks, type Term } from "#lib/academics/calendar";
  import {
    DAYS,
    CAMPUS_LABELS,
    DAY_NAMES,
    PERIODS,
    courseColor,
    campusShort,
  } from "../register/registration";
  import { TEACHING_ROLE_LABELS } from "../lecturer/lecturer";
  import { blocks, daysForWeek, pairOverlap, type ClassEntry } from "./schedule";
  let {
    term,
    entries,
    staff = false,
    conflicts = entries,
  }: { term: Term; entries: ClassEntry[]; staff?: boolean; conflicts?: ClassEntry[] } = $props();
  const names = $derived(
    new Map(conflicts.map((e) => [e.id, e.course_code + " · " + e.section_code])),
  );
  function overlapNames(entry: ClassEntry) {
    return entry.conflicts_with.map((id) => names.get(id) ?? "another class").join(", ");
  }
  const today = dateKey(new Date());
  const mondays = $derived(weeks(term));
  let selected = $state<ClassEntry>();
  let chosen = $state<number>();
  let filter = $state(0);
  const index = $derived(chosen ?? activeWeek(mondays, today));
  const days = $derived(
    daysForWeek(term, mondays[index], filter).map((d) => ({
      ...d,
      groups: blocks(entries.filter((e) => e.day_of_week === d.day)),
    })),
  );
  const button =
    "rounded-md bg-white p-2 ring-1 ring-slate-300 hover:bg-slate-100 disabled:opacity-40";
</script>

{#snippet card(entry: ClassEntry, sharedWarning: boolean)}
  <div
    class={"relative rounded-md border-l-4 p-2 text-xs [overflow-wrap:anywhere] " +
      courseColor(entry.course_code)}
  >
    <div class="font-semibold">
      {entry.session_type === "PRACTICE" ? "Practice" : "Theory"}
      · P{entry.start_period}–{entry.end_period}
    </div>
    <button
      class="my-1 block text-left text-sm leading-tight font-bold hover:underline after:absolute after:inset-0 after:rounded-md focus-visible:after:ring-2"
      onclick={() => (selected = entry)}
    >
      {entry.course_name}
      <span class="sr-only">Class details for {entry.course_code} {entry.section_code}</span>
    </button>
    <p>{entry.course_code} · {entry.section_code}</p>
    <p class="mt-1 font-semibold">
      {entry.classroom.room_code} · {entry.classroom.building} · {campusShort(
        entry.classroom.campus,
      )}
    </p>
    <p>{entry.teaching_role ? TEACHING_ROLE_LABELS[entry.teaching_role] : entry.lecturer_name}</p>
    {#if entry.publication_status && entry.publication_status !== "PUBLISHED"}
      <p class="font-semibold">{entry.publication_status}</p>
    {/if}
    {#if !sharedWarning && entry.conflicts_with?.length}
      <p class="mt-2 rounded bg-red-100 px-2 py-1 font-semibold text-red-900">
        Overlaps {overlapNames(entry)}
      </p>
    {/if}
  </div>
{/snippet}

{#snippet meetingGroup(meetings: ClassEntry[])}
  {@const overlap = pairOverlap(meetings)}
  <div class="space-y-1">
    {#if overlap}
      <p class="rounded-md bg-red-100 px-1 py-1 text-center text-xs font-semibold text-red-900">
        Overlap · {overlap}
      </p>
    {/if}
    {#each meetings as entry (entry.id)}
      {@render card(entry, !!overlap)}
    {/each}
  </div>
{/snippet}

<div class="mb-4 flex flex-wrap items-center gap-2 text-sm">
  <button
    class={button}
    aria-label="Previous week"
    disabled={index === 0}
    onclick={() => (chosen = index - 1)}
  >
    <span class="inline-flex shrink-0" aria-hidden="true">
      <CaretLeftIcon />
    </span>
  </button>
  <select
    aria-label="Week"
    class={button}
    value={index}
    onchange={(e) => (chosen = Number(e.currentTarget.value))}
  >
    {#each mondays as day, i}<option value={i}>
        Week {i + 1} · {day.slice(5).replace("-", "/")}
      </option>{/each}
  </select>
  <button
    class={button}
    aria-label="Next week"
    disabled={index === mondays.length - 1}
    onclick={() => (chosen = index + 1)}
  >
    <span class="inline-flex shrink-0" aria-hidden="true">
      <CaretRightIcon />
    </span>
  </button>
  {#if today >= term.starts_on && today <= term.ends_on}
    <button
      class={button}
      onclick={() => {
        chosen = undefined;
        filter = 0;
      }}
    >
      This week
    </button>
  {/if}
  <select class={button + " ml-auto"} aria-label="Day of week" bind:value={filter}>
    <option value={0}>All days</option>
    {#each DAYS as day}<option value={day}>{DAY_NAMES[day]}</option>{/each}
  </select>
</div>
{#if !days.some((d) => d.groups.length)}
  <p class="rounded-lg border border-slate-200 bg-white p-6 text-sm text-slate-600">
    No classes scheduled for this selection.
  </p>
{:else}
  <div class="hidden overflow-hidden rounded-lg border border-slate-200 bg-white lg:block">
    <table aria-label="Weekly timetable" class="w-full table-fixed border-collapse text-sm">
      <thead class="bg-brand-900 text-white">
        <tr>
          <th class="w-16 py-3 text-xs">Period</th>
          {#each days as d}
            <th class={d.date === today ? "bg-blue-700" : ""}>
              {DAY_NAMES[d.day]}
              <span class="text-xs font-normal">{d.date.slice(5)}</span>
            </th>
          {/each}
        </tr>
      </thead>
      <tbody>
        {#each PERIODS as period}
          <tr>
            <th class="h-10 border border-slate-200 bg-slate-50 px-1 py-1 text-xs text-slate-600">
              {period}
              {#if periods[period - 1]?.[0]}
                <span class="block text-[11px] font-normal tabular-nums text-slate-600">
                  {periods[period - 1][0]}
                </span>
              {/if}
            </th>
            {#each days as d}
              {@const group = d.groups.find((g) => g.start <= period && period <= g.end)}
              {#if !group}<td class="border border-slate-200"></td>
              {:else if group.start === period}
                <td
                  rowspan={group.end - group.start + 1}
                  class="border border-slate-200 p-1 align-top"
                >
                  {@render meetingGroup(group.entries)}
                </td>
              {/if}
            {/each}
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
  <div class="space-y-4 lg:hidden">
    {#each days as d}
      {#if d.groups.length}
        <section class="space-y-2">
          <h2 class="font-semibold">{DAY_NAMES[d.day]} · {d.date}</h2>
          {#each d.groups as group}{@render meetingGroup(group.entries)}{/each}
        </section>
      {/if}
    {/each}
  </div>
{/if}

{#if selected}
  {@const room = selected.classroom}
  <Panel
    title={selected.course_code}
    description={selected.course_name}
    onclose={() => (selected = undefined)}
  >
    <dl class="grid grid-cols-[auto_1fr] gap-x-5 gap-y-4 [&_dt]:text-slate-600 [&_dd]:font-medium">
      <dt>Class</dt>
      <dd>
        {selected.session_type === "PRACTICE" ? "Practice" : "Theory"}
        {selected.section_code}
      </dd>
      <dt>Primary lecturer</dt>
      <dd>{selected.lecturer_name}</dd>
      {#if selected.teaching_role}
        <dt>Your role</dt>
        <dd>{TEACHING_ROLE_LABELS[selected.teaching_role]}</dd>
      {/if}
      <dt>Day and time</dt>
      <dd>
        {DAY_NAMES[selected.day_of_week]}, P{selected.start_period}–{selected.end_period} · {periods[
          selected.start_period - 1
        ]?.[0]}–{periods[selected.end_period - 1]?.[1]}
      </dd>
      <dt>Location</dt>
      <dd>{room.room_code} · {room.building} · {CAMPUS_LABELS[room.campus] ?? room.campus}</dd>
      <dt>Weeks</dt>
      <dd>1–{mondays.length} · {term.name}</dd>
    </dl>
    {#if selected.conflicts_with?.length}
      <p class="mt-4 rounded bg-red-50 p-3 text-red-900">
        Overlaps {overlapNames(selected)}
      </p>
    {/if}
    {#if staff}
      <a
        class="mt-4 inline-block font-semibold text-blue-800 hover:underline"
        href={"/sections?edit=" + encodeURIComponent(selected.section_id)}
      >
        Edit section schedule
      </a>
    {:else if selected.teaching_role}
      <a
        class="mt-4 inline-block font-semibold text-blue-800 hover:underline"
        href="/lecturer/sections/{selected.section_id}"
      >
        Open gradebook
      </a>
    {/if}
  </Panel>
{/if}
