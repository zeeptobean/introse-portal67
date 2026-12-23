<script lang="ts">
  import CaretLeftIcon from "phosphor-svelte/lib/CaretLeftIcon";
  import CaretRightIcon from "phosphor-svelte/lib/CaretRightIcon";
  import MagnifyingGlassIcon from "phosphor-svelte/lib/MagnifyingGlassIcon";
  import SparkleIcon from "phosphor-svelte/lib/SparkleIcon";
  import { periods } from "#lib/academics/calendar";
  import { action, badge, primary, secondary } from "../(staff)/staff";
  import type { CourseGroup, Section, TimetableEntry } from "./registration";
  import {
    DAYS,
    DAY_NAMES,
    PERIODS,
    campusShort,
    cap,
    courseColor,
    groupByCourse,
  } from "./registration";
  import {
    generateSchedules,
    isSectionRegisterable,
    isSolveResultStale,
    normalizeText,
    reconcileSelections,
    timetableSignature,
    type SortMode,
    type SolveResult,
  } from "./scheduler";

  let {
    sections,
    timetable,
    timetableError = "",
    onRetryTimetable,
    canRegisterSection = () => true,
    locked = false,
    busy = false,
    onRegister,
  }: {
    sections: Section[];
    timetable: TimetableEntry[];
    timetableError?: string;
    onRetryTimetable?: () => Promise<void>;
    canRegisterSection?: (section: Section) => boolean;
    locked?: boolean;
    busy?: boolean;
    onRegister: (group: CourseGroup) => void;
  } = $props();

  let search = $state("");
  let selectedCourses = $state<Set<string>>(new Set());
  let sectionSelections = $state<Record<string, string[]>>({});
  let modalGroup = $state<CourseGroup | null>(null);
  let modalPicked = $state<Set<string>>(new Set());

  let avoidEnrolled = $state(true);
  let sortBy = $state<SortMode>("days_off_desc");
  let filterDaysOff = $state<number[]>([]);
  let solveResult = $state<SolveResult | null>(null);
  let activeIndex = $state(0);
  let staleNotice = $state(false);
  let solvedWithEnrolled = $state(false);
  let solvedTimetableSig = $state("");

  const registeredCourseCodes = $derived.by(() => {
    const set = new Set<string>(timetable.map((t) => t.course_code));
    for (const s of sections) {
      if (s.enrollment_id) set.add(s.course.code);
    }
    return set;
  });

  const allGroups = $derived(
    avoidEnrolled
      ? groupByCourse(sections).filter((group) => !registeredCourseCodes.has(group.code))
      : groupByCourse(sections),
  );

  // Reconcile stale course/section picks when catalog or enrollments refresh.
  $effect(() => {
    const next = reconcileSelections(allGroups, selectedCourses, sectionSelections);
    if (next.changed) {
      selectedCourses = next.selectedCourses;
      sectionSelections = next.sectionSelections;
      clearResults();
    }
  });

  const filteredGroups = $derived.by(() => {
    const query = normalizeText(search);
    return allGroups
      .filter((group) => {
        if (!query) return true;
        return (
          normalizeText(group.code).includes(query) || normalizeText(group.name).includes(query)
        );
      })
      .sort((a, b) => {
        const aSel = selectedCourses.has(a.code) ? 1 : 0;
        const bSel = selectedCourses.has(b.code) ? 1 : 0;
        if (aSel !== bSel) return bSel - aSel;
        return a.code.localeCompare(b.code);
      });
  });

  const selectedCredits = $derived(
    allGroups.filter((g) => selectedCourses.has(g.code)).reduce((sum, g) => sum + g.credits, 0),
  );

  const liveSectionsById = $derived(new Map(sections.map((s) => [String(s.id), s])));
  const currentTimetableSig = $derived(timetableSignature(timetable));
  const results = $derived(solveResult?.schedules ?? []);
  const activeSchedule = $derived(results[activeIndex]);
  const blockedByTimetableError = $derived(avoidEnrolled && Boolean(timetableError));

  // Invalidate generated options when any referenced section is removed/rescheduled
  // or when conflict-aware results lose sync with the enrolled timetable.
  $effect(() => {
    if (!solveResult) return;
    const sectionStale = isSolveResultStale(solveResult, liveSectionsById);
    const timetableStale =
      solvedWithEnrolled && (Boolean(timetableError) || currentTimetableSig !== solvedTimetableSig);
    if (sectionStale || timetableStale) {
      solveResult = null;
      activeIndex = 0;
      solvedWithEnrolled = false;
      solvedTimetableSig = "";
      staleNotice = true;
    }
  });

  interface GridBlock {
    key: string;
    code: string;
    courseName: string;
    sectionCode: string;
    sessionType: "THEORY" | "PRACTICE";
    room: string;
    who: string;
    day: number;
    start: number;
    end: number;
    enrolled: boolean;
  }

  const gridBlocks = $derived.by<GridBlock[]>(() => {
    const out: GridBlock[] = [];
    if (avoidEnrolled) {
      for (const t of timetable) {
        out.push({
          key: `e-${t.id}`,
          code: t.course_code,
          courseName: t.course_name,
          sectionCode: t.section_code,
          sessionType: t.session_type,
          room: `${t.classroom.room_code}, ${campusShort(t.classroom.campus)}`,
          who: t.lecturer_name,
          day: t.day_of_week,
          start: t.start_period,
          end: t.end_period,
          enrolled: true,
        });
      }
    }
    if (activeSchedule) {
      for (const s of activeSchedule.sections) {
        const live = liveSectionsById.get(String(s.id)) ?? s;
        for (const sc of live.schedules) {
          out.push({
            key: `g-${live.id}-${sc.id}`,
            code: live.course.code,
            courseName: live.course.name,
            sectionCode: live.section_code,
            sessionType: sc.session_type,
            room: `${sc.classroom.room_code}, ${campusShort(sc.classroom.campus)}`,
            who: live.lecturer.full_name,
            day: sc.day_of_week,
            start: sc.start_period,
            end: sc.end_period,
            enrolled: false,
          });
        }
      }
    }
    return out;
  });

  function clearResults() {
    solveResult = null;
    activeIndex = 0;
    solvedWithEnrolled = false;
    solvedTimetableSig = "";
    staleNotice = false;
  }

  function dayGroups(day: number) {
    const groups: { start: number; end: number; entries: GridBlock[] }[] = [];
    const sorted = gridBlocks
      .filter((b) => b.day === day)
      .sort((a, b) => a.start - b.start || a.end - b.end);
    for (const entry of sorted) {
      const last = groups.at(-1);
      if (last && entry.start <= last.end) {
        last.end = Math.max(last.end, entry.end);
        last.entries.push(entry);
      } else {
        groups.push({ start: entry.start, end: entry.end, entries: [entry] });
      }
    }
    return groups;
  }

  function blockClass(block: GridBlock): string {
    if (block.enrolled) return courseColor(block.code);
    return "border-dashed border-emerald-600 bg-emerald-50 text-emerald-950";
  }

  function sectionSummary(group: CourseGroup): string {
    const allowed = sectionSelections[group.code];
    if (!allowed || !allowed.length || allowed.length === group.sections.length) {
      return `All ${group.sections.length} section(s)`;
    }
    const codes = group.sections
      .filter((s) => allowed.includes(String(s.id)))
      .map((s) => s.section_code);
    return `${codes.length}/${group.sections.length}: ${codes.join(", ")}`;
  }

  function toggleCourse(code: string, checked: boolean) {
    const next = new Set(selectedCourses);
    if (checked) next.add(code);
    else next.delete(code);
    selectedCourses = next;
    clearResults();
  }

  function selectAllCourses() {
    selectedCourses = new Set(allGroups.map((g) => g.code));
    clearResults();
  }

  function clearCourses() {
    selectedCourses = new Set();
    sectionSelections = {};
    clearResults();
  }

  function toggleDayOff(day: number) {
    if (filterDaysOff.includes(day)) {
      filterDaysOff = filterDaysOff.filter((d) => d !== day);
    } else {
      filterDaysOff = [...filterDaysOff, day].sort((a, b) => a - b);
    }
    clearResults();
  }

  function openSectionModal(group: CourseGroup) {
    modalGroup = group;
    const existing = sectionSelections[group.code];
    modalPicked =
      existing && existing.length > 0
        ? new Set(existing)
        : new Set(group.sections.map((s) => String(s.id)));
  }

  function toggleModalSection(id: string) {
    const next = new Set(modalPicked);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    modalPicked = next;
  }

  function applySectionModal() {
    if (!modalGroup || modalPicked.size === 0) return;
    const updated = { ...sectionSelections };
    if (modalPicked.size === modalGroup.sections.length) {
      delete updated[modalGroup.code];
    } else {
      updated[modalGroup.code] = [...modalPicked];
    }
    sectionSelections = updated;
    const nextCourses = new Set(selectedCourses);
    nextCourses.add(modalGroup.code);
    selectedCourses = nextCourses;
    modalGroup = null;
    clearResults();
  }

  function runSolver() {
    if (blockedByTimetableError) return;
    staleNotice = false;
    solvedWithEnrolled = avoidEnrolled;
    solvedTimetableSig = avoidEnrolled ? currentTimetableSig : "";
    solveResult = generateSchedules({
      groups: allGroups,
      selectedCourseCodes: [...selectedCourses],
      sectionSelections,
      existingTimetable: avoidEnrolled ? timetable : [],
      filterDaysOff,
      sortBy,
      maxResults: 500,
    });
    activeIndex = 0;
  }

  function prevOption() {
    if (!results.length) return;
    activeIndex = (activeIndex - 1 + results.length) % results.length;
  }

  function nextOption() {
    if (!results.length) return;
    activeIndex = (activeIndex + 1) % results.length;
  }

  function registerSection(sectionId: string) {
    if (blockedByTimetableError) return;
    const live = liveSectionsById.get(String(sectionId));
    if (!live || !isSectionRegisterable(live) || !canRegisterSection(live)) return;
    const group = allGroups.find((g) => g.code === live.course.code);
    if (!group) return;
    onRegister({ ...group, sections: [live] });
  }
</script>

<div class="grid grid-cols-1 items-start gap-4 lg:grid-cols-12">
  <!-- Left column: Course selection -->
  <section
    class="space-y-3 rounded-lg border border-slate-200 bg-white p-4 shadow-sm lg:col-span-4"
  >
    <div class="flex items-center justify-between gap-2">
      <h2 class="text-sm font-semibold text-brand-950">Select courses</h2>
      <div class="flex items-center gap-2 text-xs font-semibold">
        <button type="button" class="text-blue-800 hover:underline" onclick={selectAllCourses}>
          All
        </button>
        <span class="text-slate-300">|</span>
        <button type="button" class="text-slate-600 hover:underline" onclick={clearCourses}>
          Clear
        </button>
      </div>
    </div>

    <div class="relative">
      <span
        class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-slate-400"
        aria-hidden="true"
      >
        <MagnifyingGlassIcon size={15} />
      </span>
      <input
        type="search"
        bind:value={search}
        placeholder="Search course code or name..."
        aria-label="Search courses for auto-schedule"
        class="w-full rounded border border-slate-300 bg-slate-50 py-2 pr-3 pl-9 text-sm focus:border-brand-900 focus:bg-white focus:outline-none"
      />
    </div>

    <label class="flex cursor-pointer items-center gap-2 text-xs font-medium text-slate-700">
      <input
        type="checkbox"
        class="h-4 w-4 shrink-0 cursor-pointer accent-brand-950"
        bind:checked={avoidEnrolled}
        onchange={clearResults}
      />
      <span>Avoid conflicts with enrolled classes</span>
    </label>

    {#if avoidEnrolled && registeredCourseCodes.size}
      <p class="text-xs text-slate-500">
        {registeredCourseCodes.size} already-enrolled course(s) hidden from the selection list.
      </p>
    {/if}

    <ul class="max-h-[420px] space-y-2 overflow-y-auto pr-1 text-sm">
      {#each filteredGroups as group (group.key)}
        {@const checked = selectedCourses.has(group.code)}
        <li
          class="rounded-md border p-3 transition {checked
            ? 'border-blue-400 bg-blue-50/50'
            : 'border-slate-200 bg-white'}"
        >
          <div class="flex items-start gap-2.5">
            <input
              type="checkbox"
              class="mt-1 h-4 w-4 shrink-0 cursor-pointer accent-brand-950"
              {checked}
              aria-label={"Include " + group.code}
              onchange={(e) => toggleCourse(group.code, e.currentTarget.checked)}
            />
            <div class="min-w-0 flex-1">
              <div class="flex items-center justify-between gap-2">
                <span class="font-mono text-xs font-bold text-blue-800">{group.code}</span>
                <span
                  class="shrink-0 rounded border border-slate-200 bg-white px-1.5 py-0.5 text-[11px] font-semibold text-slate-700"
                >
                  {group.credits} cr
                </span>
              </div>
              <p class="mt-0.5 text-sm font-semibold leading-snug text-brand-950">{group.name}</p>
              <div
                class="mt-2 flex flex-wrap items-center justify-between gap-2 border-t border-dashed border-slate-200 pt-2 text-xs"
              >
                <span class={checked ? "font-semibold text-blue-800" : "text-slate-600"}>
                  {sectionSummary(group)}
                </span>
                <button
                  type="button"
                  class={action + " shrink-0 text-xs"}
                  onclick={() => openSectionModal(group)}
                >
                  Choose sections
                </button>
              </div>
            </div>
          </div>
        </li>
      {:else}
        <li class="py-6 text-center text-xs text-slate-500">No matching available courses.</li>
      {/each}
    </ul>

    {#if blockedByTimetableError}
      <p
        role="alert"
        class="rounded border border-amber-300 bg-amber-50 px-3 py-2 text-xs text-amber-900"
      >
        {timetableError} Uncheck conflict avoidance for an independent preview, or
        {#if onRetryTimetable}
          <button type="button" class="font-semibold underline" onclick={() => onRetryTimetable()}>
            retry
          </button>
          .
        {:else}
          try again later.
        {/if}
      </p>
    {/if}

    <div class="space-y-2.5 rounded-md border border-slate-200 bg-slate-50 p-3">
      <p class="text-xs font-medium text-slate-700">
        Selected: <strong class="text-brand-950">{selectedCourses.size}</strong>
        course(s) ·
        <strong class="text-brand-950">{selectedCredits}</strong>
        credits
      </p>
      <button
        type="button"
        disabled={selectedCourses.size === 0 || blockedByTimetableError}
        class={primary + " inline-flex w-full items-center justify-center gap-2"}
        onclick={runSolver}
      >
        <span class="inline-flex shrink-0" aria-hidden="true">
          <SparkleIcon size={16} />
        </span>
        Generate schedules
      </button>
    </div>
  </section>

  <!-- Right column: Filters, navigator, timetable, and section list -->
  <section class="space-y-4 lg:col-span-8">
    <div class="space-y-3 rounded-lg border border-slate-200 bg-white p-4 shadow-sm">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <label class="flex items-center gap-2 text-xs font-semibold text-slate-700">
          Sort by
          <select
            class="rounded border border-slate-300 bg-white px-2.5 py-1.5 text-sm font-medium text-slate-800"
            bind:value={sortBy}
            onchange={clearResults}
          >
            <option value="days_off_desc">Most days off</option>
            <option value="days_off_asc">Fewest days off</option>
            <option value="study_days_asc">Fewest study days</option>
            <option value="study_days_desc">Most study days</option>
          </select>
        </label>

        <div class="flex flex-wrap items-center gap-1.5">
          <span class="mr-1 text-xs font-semibold text-slate-700">Days off:</span>
          {#each DAYS as day (day)}
            {@const off = filterDaysOff.includes(day)}
            <button
              type="button"
              aria-pressed={off}
              onclick={() => toggleDayOff(day)}
              class="rounded border px-2.5 py-1 text-xs font-semibold transition {off
                ? 'border-emerald-700 bg-emerald-700 text-white'
                : 'border-slate-300 bg-white text-slate-700 hover:bg-slate-50'}"
            >
              {DAY_NAMES[day]}
            </button>
          {/each}
        </div>
      </div>

      {#if solveResult && results.length > 0 && activeSchedule}
        <div
          class="flex flex-wrap items-center justify-between gap-3 border-t border-slate-200 pt-3"
        >
          <div class="flex items-center gap-2">
            <button
              type="button"
              aria-label="Previous option"
              class={secondary + " px-2.5"}
              onclick={prevOption}
            >
              <CaretLeftIcon size={16} />
            </button>
            <span class="min-w-28 text-center text-sm font-semibold text-brand-950 tabular-nums">
              Option {activeIndex + 1} / {results.length}
            </span>
            <button
              type="button"
              aria-label="Next option"
              class={secondary + " px-2.5"}
              onclick={nextOption}
            >
              <CaretRightIcon size={16} />
            </button>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <span class={badge}>
              {activeSchedule.daysOff.length} day(s) off
            </span>
            <span class="rounded-full bg-slate-100 px-2.5 py-1 text-xs font-medium text-slate-700">
              {activeSchedule.studyDays.length} study day(s) · {activeSchedule.totalCredits} cr
            </span>
          </div>
        </div>
        {#if solveResult.truncated}
          <p class="text-xs text-amber-800" role="status">
            Ranking covers the first 500 valid combinations. Narrow your candidate sections to
            explore more options.
          </p>
        {/if}
        {#if solveResult.timedOut}
          <p class="text-xs text-amber-800" role="status">
            Search stopped early — ranking covers only the combinations found before the time/node
            limit. Narrow your selected courses or sections for a complete search.
          </p>
        {/if}
        {#if solveResult.conflictedDaysOff.length > 0}
          <p class="text-xs text-amber-800" role="status">
            Note: your enrolled timetable already has classes on
            {solveResult.conflictedDaysOff.map((d) => DAY_NAMES[d]).join(", ")}.
          </p>
        {/if}
      {:else if solveResult && solveResult.timedOut}
        <p class="border-t border-slate-200 pt-3 text-sm text-amber-800" role="status">
          Search stopped early because there are too many combinations to check. Narrow your
          selected courses or candidate sections and click Generate schedules again.
        </p>
      {:else if solveResult && results.length === 0}
        <p class="border-t border-slate-200 pt-3 text-sm text-amber-800" role="status">
          No conflict-free schedule matches your selected courses and required days off. Try
          clearing a day-off filter or allowing more sections.
        </p>
      {:else if staleNotice}
        <p class="border-t border-slate-200 pt-3 text-sm text-amber-800" role="status">
          The course catalog changed since your last search. Click Generate schedules to refresh
          options.
        </p>
      {/if}
    </div>

    <div class="overflow-x-auto rounded-lg border border-slate-200 bg-white">
      <table
        aria-label="Generated timetable"
        class="w-full min-w-[760px] table-fixed border-collapse text-sm"
      >
        <thead class="bg-brand-900 text-white">
          <tr>
            <th class="w-16 py-3 text-xs">Period</th>
            {#each DAYS as day (day)}
              <th class="py-2.5 text-sm font-semibold">{DAY_NAMES[day]}</th>
            {/each}
          </tr>
        </thead>
        <tbody>
          {#each PERIODS as p (p)}
            <tr>
              <th class="h-10 border border-slate-200 bg-slate-50 px-1 py-1 text-xs text-slate-600">
                {p}
                {#if periods[p - 1]?.[0]}
                  <span class="block text-[11px] font-normal tabular-nums text-slate-600">
                    {periods[p - 1][0]}
                  </span>
                {/if}
              </th>
              {#each DAYS as day (day)}
                {@const group = dayGroups(day).find((g) => g.start <= p && p <= g.end)}
                {#if !group}
                  <td class="border border-slate-200"></td>
                {:else if group.start === p}
                  <td
                    rowspan={group.end - group.start + 1}
                    class="h-px border border-slate-200 p-1 align-top"
                  >
                    <div class="flex h-full flex-col gap-1">
                      {#each group.entries as b (b.key)}
                        <div
                          class="flex-1 rounded-md border border-l-4 p-2 text-xs leading-5 [overflow-wrap:anywhere] {blockClass(
                            b,
                          )}"
                        >
                          <p class="font-bold">{b.code}</p>
                          <p>
                            {cap(b.sessionType)} [{b.sectionCode}]
                            {#if b.enrolled}· enrolled{/if}
                          </p>
                          <p class="mt-1 font-semibold">{b.room}</p>
                          <p>{b.who}</p>
                        </div>
                      {/each}
                    </div>
                  </td>
                {/if}
              {/each}
            </tr>
          {/each}
        </tbody>
      </table>
    </div>

    {#if activeSchedule}
      <section class="overflow-hidden rounded-lg border border-slate-200 bg-white">
        <div class="border-b border-slate-200 px-4 py-3">
          <h3 class="text-sm font-semibold text-brand-950">
            Classes in option {activeIndex + 1} · {activeSchedule.sections.length}
          </h3>
        </div>
        <div class="overflow-x-auto">
          <table class="w-full min-w-[680px] border-collapse text-sm">
            <thead class="bg-brand-900 text-left text-xs font-semibold text-white">
              <tr>
                <th class="w-12 px-4 py-3 text-center">#</th>
                <th class="px-4 py-3">Class / Course</th>
                <th class="px-4 py-3">Schedule</th>
                <th class="px-4 py-3">Lecturer</th>
                <th class="w-28 px-4 py-3 text-right">Action</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-200">
              {#each activeSchedule.sections as section, i (section.id)}
                {@const live = liveSectionsById.get(String(section.id))}
                {@const enrolled = live ? registeredCourseCodes.has(live.course.code) : false}
                {@const eligible = live ? canRegisterSection(live) : false}
                {@const registerable = Boolean(
                  live &&
                  !blockedByTimetableError &&
                  !enrolled &&
                  eligible &&
                  isSectionRegisterable(live),
                )}
                {@const shown = live ?? section}
                <tr class="hover:bg-slate-50">
                  <td class="px-4 py-3 text-center tabular-nums text-slate-500">{i + 1}</td>
                  <td class="px-4 py-3">
                    <span class="block font-semibold text-brand-950">
                      {shown.course.code} · {shown.section_code}
                      {#if !live}
                        <span
                          class="ml-1 rounded bg-slate-200 px-1.5 py-0.5 text-[11px] font-semibold text-slate-700"
                        >
                          Removed
                        </span>
                      {:else if enrolled}
                        <span
                          class="ml-1 rounded bg-emerald-100 px-1.5 py-0.5 text-[11px] font-semibold text-emerald-800"
                        >
                          Enrolled
                        </span>
                      {:else if live.seats_available <= 0}
                        <span
                          class="ml-1 rounded bg-rose-100 px-1.5 py-0.5 text-[11px] font-semibold text-rose-800"
                        >
                          Full
                        </span>
                      {:else if !eligible}
                        <span
                          class="ml-1 rounded bg-amber-100 px-1.5 py-0.5 text-[11px] font-semibold text-amber-900"
                        >
                          Petition required
                        </span>
                      {:else if !isSectionRegisterable(live)}
                        <span
                          class="ml-1 rounded bg-slate-100 px-1.5 py-0.5 text-[11px] font-semibold text-slate-700"
                        >
                          Unavailable
                        </span>
                      {/if}
                    </span>
                    <span class="block text-xs text-slate-600">
                      {shown.course.name} ({shown.course.credits} cr)
                    </span>
                  </td>
                  <td class="px-4 py-3 text-xs text-slate-700">
                    {#each shown.schedules as sc (sc.id)}
                      <span class="block tabular-nums">
                        {cap(sc.session_type)}: {DAY_NAMES[sc.day_of_week]}, P{sc.start_period}–{sc.end_period}
                        · {sc.classroom.room_code}, {campusShort(sc.classroom.campus)}
                      </span>
                    {:else}
                      <span class="text-slate-400">Schedule not assigned</span>
                    {/each}
                  </td>
                  <td class="px-4 py-3 text-slate-800">{shown.lecturer.full_name}</td>
                  <td class="px-4 py-3 text-right">
                    <button
                      type="button"
                      disabled={locked || busy || !registerable}
                      class={action + " text-xs"}
                      onclick={() => registerSection(section.id)}
                    >
                      Register
                    </button>
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </section>
    {/if}
  </section>
</div>

{#if modalGroup}
  <div
    class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/50 p-4"
    role="dialog"
    aria-modal="true"
    aria-label={"Candidate sections for " + modalGroup.code}
    tabindex="-1"
    onclick={(e) => {
      if (e.currentTarget === e.target) modalGroup = null;
    }}
    onkeydown={(e) => {
      if (e.key === "Escape") modalGroup = null;
    }}
  >
    <div
      class="flex max-h-[85vh] w-full max-w-lg flex-col overflow-hidden rounded-md border border-slate-300 bg-white shadow-xl"
    >
      <div class="shrink-0 border-b border-slate-200 px-5 py-4">
        <div class="flex items-center gap-2">
          <span class="font-mono text-xs font-bold text-blue-800">{modalGroup.code}</span>
          <span class="text-xs text-slate-500">{modalGroup.credits} credits</span>
        </div>
        <h3 class="mt-1 text-base font-bold text-brand-950">{modalGroup.name}</h3>
        <div class="mt-3 flex items-center justify-between text-xs">
          <span class="font-medium text-slate-600">
            {modalPicked.size} / {modalGroup.sections.length} candidate sections selected
          </span>
          <div class="flex items-center gap-2 font-semibold">
            <button
              type="button"
              class="text-blue-800 hover:underline"
              onclick={() =>
                (modalPicked = new Set(modalGroup?.sections.map((s) => String(s.id)) ?? []))}
            >
              Select all
            </button>
            <span class="text-slate-300">|</span>
            <button
              type="button"
              class="text-slate-600 hover:underline"
              onclick={() => (modalPicked = new Set())}
            >
              Clear all
            </button>
          </div>
        </div>
      </div>
      <div class="min-h-0 flex-1 space-y-2 overflow-y-auto px-5 py-3">
        {#each modalGroup.sections as section (section.id)}
          {@const checked = modalPicked.has(String(section.id))}
          <label
            class="flex cursor-pointer items-start gap-2.5 rounded-md border p-3 text-xs transition {checked
              ? 'border-blue-400 bg-blue-50/60'
              : 'border-slate-200 bg-white hover:bg-slate-50'}"
          >
            <input
              type="checkbox"
              class="mt-0.5 h-4 w-4 shrink-0 cursor-pointer accent-brand-950"
              {checked}
              onchange={() => toggleModalSection(String(section.id))}
            />
            <span class="min-w-0 flex-1 space-y-1">
              <span class="flex flex-wrap items-center justify-between gap-2">
                <span class="font-mono text-sm font-bold text-brand-950">
                  {section.section_code}
                  {#if section.seats_available <= 0}
                    <span
                      class="ml-1 rounded bg-rose-100 px-1.5 py-0.5 font-sans text-[10px] font-semibold text-rose-800"
                    >
                      Full
                    </span>
                  {/if}
                </span>
                <span class="tabular-nums text-slate-500">
                  {section.seats_available}/{section.capacity} seats · {section.lecturer.full_name}
                </span>
              </span>
              {#if section.schedules.length}
                <span class="block space-y-0.5 text-slate-600">
                  {#each section.schedules as sc (sc.id)}
                    <span class="flex flex-wrap items-center gap-1.5">
                      <span
                        class="rounded px-1.5 py-0.5 text-[10px] font-bold {sc.session_type ===
                        'PRACTICE'
                          ? 'bg-emerald-100 text-emerald-800'
                          : 'bg-blue-100 text-blue-800'}"
                      >
                        {cap(sc.session_type)}
                      </span>
                      <span class="tabular-nums">
                        {DAY_NAMES[sc.day_of_week]}, P{sc.start_period}–{sc.end_period}
                        ({periods[sc.start_period - 1]?.[0]}–{periods[sc.end_period - 1]?.[1]})
                      </span>
                      <span>· {sc.classroom.room_code}, {campusShort(sc.classroom.campus)}</span>
                    </span>
                  {/each}
                </span>
              {:else}
                <span class="block text-slate-400">Schedule not assigned</span>
              {/if}
            </span>
          </label>
        {/each}
      </div>
      {#if modalPicked.size === 0}
        <p role="alert" class="shrink-0 bg-amber-50 px-5 py-2 text-xs text-amber-900">
          Select at least one candidate section for this course.
        </p>
      {/if}
      <div
        class="flex shrink-0 items-center justify-end gap-2 border-t border-slate-200 bg-white px-5 py-3"
      >
        <button type="button" class={secondary} onclick={() => (modalGroup = null)}>Cancel</button>
        <button
          type="button"
          disabled={modalPicked.size === 0}
          class={primary}
          onclick={applySectionModal}
        >
          Apply
        </button>
      </div>
    </div>
  </div>
{/if}
