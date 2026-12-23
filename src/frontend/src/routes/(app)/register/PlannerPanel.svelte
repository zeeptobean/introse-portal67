<script lang="ts">
  import MagnifyingGlassIcon from "phosphor-svelte/lib/MagnifyingGlassIcon";
  import { api, withAuth } from "#lib/api/client";
  import { periods } from "#lib/academics/calendar";
  import { action, badge, primary, secondary } from "../(staff)/staff";
  import type { CourseGroup, PlannerDraft, Section, TimetableEntry } from "./registration";
  import {
    DAYS,
    PERIODS,
    DAY_NAMES,
    cap,
    campusShort,
    courseColor,
    groupByCourse,
    overlaps,
  } from "./registration";
  import {
    MAX_PLAN_SECTIONS,
    applySingleSectionSelection,
    groupForSection,
    toggleCourseSingle,
  } from "./planner";

  let {
    sections,
    timetable,
    drafts,
    termId,
    locked = false,
    busy = false,
    onRegister,
    onChanged,
  }: {
    sections: Section[];
    timetable: TimetableEntry[];
    drafts: PlannerDraft[];
    termId: string | undefined;
    locked?: boolean;
    busy?: boolean;
    onRegister: (group: CourseGroup) => void;
    onChanged: () => Promise<void>;
  } = $props();

  let editorOpen = $state(false);
  let sectionModalGroup = $state<CourseGroup | null>(null);
  let sectionModalChoice = $state<string | null>(null);
  let sectionModalExisting = $state<string[]>([]);
  let sectionModalDirty = $state(false);
  let draftName = $state("My trial plan");
  let picked = $state<Set<string>>(new Set());
  let search = $state("");
  let saveError = $state<string | null>(null);
  let selectionError = $state<string | null>(null);
  let sectionModalError = $state<string | null>(null);

  let selectedName = $state("");
  let saving = $state(false);
  let creating = $state(false);
  const activePlan = $derived(drafts.find((d) => d.name === selectedName) ?? drafts[0]);
  const available = $derived(new Set(sections.map((s) => s.id)));
  const unavailable = $derived([...picked].filter((id) => !available.has(id)));
  const duplicate = $derived(
    drafts.some((d) => d.name === draftName.trim() && (creating || d !== activePlan)),
  );
  const canSave = $derived(
    !busy &&
      !saving &&
      !duplicate &&
      !unavailable.length &&
      picked.size <= 50 &&
      !!draftName.trim() &&
      !!termId,
  );
  const draftSections = $derived(
    (activePlan?.section_ids ?? [])
      .map((id) => sections.find((s) => String(s.id) === String(id)))
      .filter((s): s is Section => Boolean(s)),
  );

  interface Block {
    key: string;
    sectionId: string;
    code: string;
    courseName: string;
    sectionCode: string;
    sessionType: "THEORY" | "PRACTICE";
    title: string;
    room: string;
    who: string;
    day: number;
    start: number;
    end: number;
    draft: boolean;
  }

  const registeredCourseCodes = $derived.by(() => {
    const set = new Set<string>(timetable.map((t) => t.course_code));
    for (const s of sections) {
      if (s.enrollment_id) set.add(s.course.code);
    }
    return set;
  });

  const blocks = $derived.by<Block[]>(() => {
    const out: Block[] = [];
    const officialSectionIds = new Set(timetable.map((t) => String(t.section_id)));
    for (const t of timetable) {
      out.push({
        key: `t-${t.id}`,
        sectionId: String(t.section_id),
        code: t.course_code,
        courseName: t.course_name,
        sectionCode: t.section_code,
        sessionType: t.session_type,
        title: `${cap(t.session_type)} [${t.section_code}]`,
        room: `${t.classroom.room_code}, ${campusShort(t.classroom.campus)}`,
        who: t.lecturer_name,
        day: t.day_of_week,
        start: t.start_period,
        end: t.end_period,
        draft: false,
      });
    }
    for (const s of draftSections) {
      if (
        s.enrollment_id ||
        officialSectionIds.has(String(s.id)) ||
        registeredCourseCodes.has(s.course.code)
      ) {
        continue;
      }
      for (const sc of s.schedules) {
        out.push({
          key: `d-${s.id}-${sc.id}`,
          sectionId: String(s.id),
          code: s.course.code,
          courseName: s.course.name,
          sectionCode: s.section_code,
          sessionType: sc.session_type,
          title: `${cap(sc.session_type)} [${s.section_code}] · draft`,
          room: `${sc.classroom.room_code}, ${campusShort(sc.classroom.campus)}`,
          who: s.lecturer.full_name,
          day: sc.day_of_week,
          start: sc.start_period,
          end: sc.end_period,
          draft: true,
        });
      }
    }
    return out;
  });

  const sortedBlocks = $derived(
    [...blocks].sort(
      (a, b) =>
        a.day - b.day ||
        a.start - b.start ||
        a.end - b.end ||
        a.code.localeCompare(b.code) ||
        a.sectionCode.localeCompare(b.sectionCode),
    ),
  );

  const days = DAYS;

  function hasConflict(block: Block): boolean {
    return blocks.some(
      (other) =>
        other.key !== block.key &&
        overlaps(
          { day_of_week: block.day, start_period: block.start, end_period: block.end },
          { day_of_week: other.day, start_period: other.start, end_period: other.end },
        ),
    );
  }

  function blockClass(block: Block, conflict: boolean): string {
    if (conflict) return "border-red-500 bg-red-50 text-red-900";
    if (block.draft) return "border-dashed border-rose-500 bg-rose-50 text-rose-900";
    return courseColor(block.code);
  }

  function dayGroups(day: number) {
    const groups: { start: number; end: number; entries: Block[] }[] = [];
    const sorted = blocks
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

  function normalizeText(value: string): string {
    return value
      .toLowerCase()
      .normalize("NFD")
      .replace(/[\u0300-\u036f]/g, "")
      .replace(/đ/g, "d")
      .trim();
  }

  const allGroups = $derived(
    groupByCourse(sections).filter((group) => !registeredCourseCodes.has(group.code)),
  );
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
        const aSelected = a.sections.some((s) => picked.has(String(s.id))) ? 1 : 0;
        const bSelected = b.sections.some((s) => picked.has(String(s.id))) ? 1 : 0;
        if (aSelected !== bSelected) return bSelected - aSelected;
        return a.code.localeCompare(b.code);
      });
  });

  const pickedCredits = $derived.by(() => {
    const seen = new Set<string>();
    let total = 0;
    for (const id of picked) {
      const s = sections.find((item) => String(item.id) === String(id));
      if (!s || seen.has(s.course.code)) continue;
      seen.add(s.course.code);
      total += s.course.credits;
    }
    return total;
  });

  const pendingGroups = $derived(
    groupByCourse(
      draftSections.filter((s) => !s.enrollment_id && !registeredCourseCodes.has(s.course.code)),
    ),
  );

  function toggleCourseAll(group: CourseGroup, checked: boolean, input?: HTMLInputElement) {
    const result = toggleCourseSingle(
      picked,
      group.sections.map((s) => String(s.id)),
      checked,
      MAX_PLAN_SECTIONS,
    );
    if (!result.ok) {
      if (input) input.checked = group.sections.some((s) => picked.has(String(s.id)));
      selectionError = result.message;
      return;
    }
    selectionError = null;
    picked = result.next;
  }

  const hiddenEnrolledIds = $derived(
    [...picked].filter((id) => {
      const s = sections.find((item) => String(item.id) === String(id));
      return Boolean(s && registeredCourseCodes.has(s.course.code));
    }),
  );

  function courseSummaryText(group: CourseGroup): string {
    const chosen = group.sections.filter((s) => picked.has(String(s.id)));
    if (chosen.length === 0) return `${group.sections.length} section(s) available`;
    if (chosen.length === 1) return `Selected: Section ${chosen[0].section_code}`;
    return `Selected: Sections ${chosen.map((s) => s.section_code).join(", ")}`;
  }

  function openSectionModal(group: CourseGroup) {
    sectionModalGroup = group;
    sectionModalError = null;
    const existing = group.sections.filter((s) => picked.has(String(s.id)));
    sectionModalExisting = existing.map((s) => s.section_code);
    sectionModalDirty = existing.length <= 1;
    sectionModalChoice = existing.length === 1 ? String(existing[0].id) : null;
  }

  function applySectionModal() {
    if (!sectionModalGroup) return;
    if (sectionModalExisting.length > 1 && !sectionModalDirty) return;
    const result = applySingleSectionSelection(
      picked,
      sectionModalGroup.sections.map((s) => String(s.id)),
      sectionModalChoice,
      MAX_PLAN_SECTIONS,
    );
    if (!result.ok) {
      sectionModalError = result.message;
      return;
    }
    selectionError = null;
    sectionModalError = null;
    picked = result.next;
    sectionModalGroup = null;
  }

  function openEditor(plan?: PlannerDraft) {
    creating = !plan;
    draftName = plan?.name ?? (drafts.length ? "" : "My trial plan");
    picked = new Set((plan?.section_ids ?? []).map(String));
    search = "";
    sectionModalGroup = null;
    selectionError = null;
    sectionModalError = null;
    saveError = null;
    editorOpen = true;
  }

  async function save() {
    if (!canSave || !termId) return;
    saving = true;
    saveError = null;
    const name = draftName.trim();
    try {
      const res = await api.POST("/api/registration/planner/save", {
        fetch: withAuth(fetch),
        body: { term_id: termId, name, section_ids: [...picked] },
      });
      if (!res.response.ok) {
        saveError = res.error?.error ?? "Could not save the plan.";
        return;
      }
      selectedName = name;
      editorOpen = false;
      await onChanged();
    } catch {
      saveError = editorOpen
        ? "Could not save the plan."
        : "Plan saved. Reload to see the changes.";
    } finally {
      saving = false;
    }
  }
</script>

<div class="space-y-4">
  <div
    class="flex flex-col gap-3 rounded-lg border border-slate-200 bg-white px-4 py-3.5 shadow-sm sm:flex-row sm:items-center sm:justify-between"
  >
    <div class="min-w-0">
      <div class="flex flex-wrap items-center gap-2">
        <p class="text-sm font-semibold text-brand-950">Trial planner</p>
        <span
          class="rounded-full border border-dashed border-rose-400 bg-rose-50 px-2 py-0.5 text-[11px] font-medium text-rose-800"
        >
          Draft · no seats reserved
        </span>
      </div>
      <p class="mt-0.5 text-xs text-slate-600">
        {#if activePlan}
          “{activePlan.name}” · updated {new Date(activePlan.updated_at).toLocaleString("en-GB")}
        {:else}
          No saved trial timetable for this term yet.
        {/if}
      </p>
    </div>
    <div class="flex shrink-0 flex-wrap items-center gap-2">
      {#if drafts.length}
        <select
          aria-label="Saved plan"
          class="min-h-10 rounded-md border border-[#7f8b99] bg-white px-3 text-sm font-medium"
          value={activePlan?.name}
          disabled={saving}
          onchange={(e) => (selectedName = e.currentTarget.value)}
        >
          {#each drafts as plan (plan.public_id)}<option value={plan.name}>
              {plan.name}
            </option>{/each}
        </select>
        <button
          type="button"
          class={secondary}
          disabled={busy || saving}
          onclick={() => openEditor()}
        >
          New plan
        </button>
      {/if}
      <button
        type="button"
        disabled={busy || saving}
        onclick={() => openEditor(activePlan)}
        class={primary}
      >
        {activePlan ? "Edit plan" : "Create plan"}
      </button>
    </div>
  </div>

  {#if !editorOpen && saveError}<p role="alert" class="text-sm text-red-700">{saveError}</p>{/if}
  {#if activePlan && activePlan.section_ids.length > draftSections.length}
    <p class="text-sm text-amber-800">
      Some saved sections are no longer available. Edit the plan to review them.
    </p>
  {/if}

  <div class="overflow-x-auto rounded-lg border border-slate-200 bg-white">
    <table
      aria-label="Trial timetable"
      class="w-full min-w-[780px] table-fixed border-collapse text-sm"
    >
      <thead class="bg-brand-900 text-white">
        <tr>
          <th class="w-16 py-3 text-xs">Period</th>
          {#each days as day (day)}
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
            {#each days as day (day)}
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
                      {@const conflict = hasConflict(b)}
                      <div
                        class="flex-1 rounded-md border border-l-4 p-2 text-xs leading-5 [overflow-wrap:anywhere] {blockClass(
                          b,
                          conflict,
                        )}"
                      >
                        <p class="font-bold">
                          {b.code}
                          {#if conflict}<span class="ml-1 font-semibold">· Overlap</span>{/if}
                        </p>
                        <p>{b.title}</p>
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

  {#if sortedBlocks.length}
    <section class="overflow-hidden rounded-lg border border-slate-200 bg-white">
      <div class="flex items-center justify-between border-b border-slate-200 px-4 py-3">
        <h3 class="text-sm font-semibold text-brand-950">
          Classes in plan & enrolled · {sortedBlocks.length}
        </h3>
      </div>
      <div class="overflow-x-auto">
        <table
          aria-label="Planned and enrolled classes"
          class="w-full min-w-[700px] border-collapse text-sm"
        >
          <thead class="bg-brand-900 text-left text-xs font-semibold text-white">
            <tr>
              <th class="w-12 px-4 py-3 text-center">#</th>
              <th class="px-4 py-3">Class / Course</th>
              <th class="w-28 px-4 py-3">Type</th>
              <th class="px-4 py-3">Schedule / Time</th>
              <th class="px-4 py-3">Lecturer</th>
              <th class="w-32 px-4 py-3">Status</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-200">
            {#each sortedBlocks as b, i (b.key)}
              {@const conflict = hasConflict(b)}
              {@const group = b.draft
                ? groupForSection(pendingGroups, b.code, b.sectionId)
                : undefined}
              <tr class="hover:bg-slate-50">
                <td class="px-4 py-3 text-center tabular-nums text-slate-500">{i + 1}</td>
                <td class="px-4 py-3">
                  <span class="block font-semibold text-brand-950">
                    {b.code} · {b.sectionCode}
                  </span>
                  <span class="block text-xs text-slate-600">{b.courseName}</span>
                </td>
                <td class="px-4 py-3 whitespace-nowrap">
                  {#if b.sessionType === "PRACTICE"}
                    <span
                      class="inline-flex items-center rounded bg-emerald-50 px-2 py-0.5 text-xs font-medium text-emerald-800"
                    >
                      Practice
                    </span>
                  {:else}
                    <span
                      class="inline-flex items-center rounded bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-700"
                    >
                      Theory
                    </span>
                  {/if}
                </td>
                <td class="px-4 py-3">
                  <span class="block font-medium text-slate-900">
                    {DAY_NAMES[b.day]}, P{b.start}–{b.end} · {periods[b.start - 1]?.[0]}–{periods[
                      b.end - 1
                    ]?.[1]}
                  </span>
                  <span class="block text-xs text-slate-500">{b.room}</span>
                  {#if conflict}
                    <span
                      class="mt-1 inline-block rounded bg-red-100 px-2 py-0.5 text-xs font-semibold text-red-900"
                    >
                      Overlaps another class
                    </span>
                  {/if}
                </td>
                <td class="px-4 py-3 text-slate-800">{b.who}</td>
                <td class="px-4 py-3 whitespace-nowrap">
                  {#if b.draft}
                    <span
                      class="inline-block rounded-full border border-dashed border-rose-400 bg-rose-50 px-2.5 py-0.5 text-xs font-medium text-rose-800"
                    >
                      Draft
                    </span>
                    {#if group && !locked}
                      <button
                        type="button"
                        disabled={busy}
                        class={action + " mt-1 block text-xs"}
                        onclick={() => onRegister(group)}
                      >
                        Register
                      </button>
                    {/if}
                  {:else}
                    <span class={badge}>Enrolled</span>
                  {/if}
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </section>
  {/if}

  {#if editorOpen}
    <div
      class="fixed inset-0 z-40 flex items-center justify-center bg-slate-900/40 p-4"
      role="dialog"
      aria-modal="true"
      aria-label="Trial plan"
      tabindex="-1"
      onclick={(e) => {
        if (!saving && !sectionModalGroup && e.currentTarget === e.target) editorOpen = false;
      }}
      onkeydown={(e) => {
        if (!saving && !sectionModalGroup && e.key === "Escape") editorOpen = false;
      }}
    >
      <div
        class="flex max-h-[85vh] w-full max-w-2xl flex-col overflow-hidden rounded-md border border-slate-300 bg-white shadow-xl"
      >
        <div class="shrink-0 space-y-2 border-b border-slate-200 px-5 py-4">
          <h2 class="text-lg font-bold text-brand-950">Trial plan</h2>
          <input
            type="text"
            bind:value={draftName}
            disabled={saving}
            maxlength={100}
            class="w-full rounded border border-slate-300 px-3 py-2 text-sm"
            aria-label="Plan name"
          />
          {#if duplicate}
            <p class="text-sm text-red-700">That name belongs to another saved plan.</p>
          {:else if !creating && draftName.trim() !== activePlan?.name}
            <p class="text-sm text-slate-600">Changing the name saves a separate copy.</p>
          {/if}
          <div class="relative pt-1">
            <span
              class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 pt-1 text-slate-400"
              aria-hidden="true"
            >
              <MagnifyingGlassIcon size={16} />
            </span>
            <input
              type="search"
              bind:value={search}
              placeholder="Search by course code or name..."
              aria-label="Search courses"
              class="w-full rounded border border-slate-300 bg-slate-50 py-2 pr-3 pl-9 text-sm focus:border-brand-900 focus:bg-white focus:outline-none"
            />
          </div>
          <p class="text-xs text-slate-600">
            {picked.size} of {MAX_PLAN_SECTIONS} sections selected · {pickedCredits} credits
            {#if registeredCourseCodes.size}
              · {registeredCourseCodes.size} enrolled course(s) hidden
            {/if}
          </p>
          {#if !picked.size && !creating && activePlan?.section_ids.length && draftName.trim() === activePlan.name}
            <p class="text-sm text-amber-800" role="status">
              Saving will clear the sections from this plan. Your registrations will stay unchanged.
            </p>
          {/if}
          {#if hiddenEnrolledIds.length}
            <p class="text-sm text-amber-800" role="status">
              {hiddenEnrolledIds.length} saved section(s) from enrolled courses remain kept in this plan.
              <button
                type="button"
                class="ml-1 font-semibold underline"
                onclick={() => {
                  const hidden = new Set(hiddenEnrolledIds);
                  picked = new Set([...picked].filter((id) => !hidden.has(id)));
                }}
              >
                Remove enrolled sections
              </button>
            </p>
          {/if}
          {#if unavailable.length}
            <p class="text-sm text-amber-800">
              Unavailable section IDs: {unavailable.join(", ")}
              <button
                class="underline"
                onclick={() => (picked = new Set([...picked].filter((id) => available.has(id))))}
              >
                Remove unavailable sections
              </button>
            </p>
          {/if}
        </div>
        <ul class="min-h-0 flex-1 space-y-2.5 overflow-y-auto px-5 py-3 text-sm">
          {#each filteredGroups as group (group.key)}
            {@const isSelected = group.sections.some((s) => picked.has(String(s.id)))}
            <li
              class="rounded-md border p-3.5 transition {isSelected
                ? 'border-blue-400 bg-blue-50/50'
                : 'border-slate-200 bg-white'}"
            >
              <div class="flex items-start gap-3">
                <input
                  type="checkbox"
                  class="mt-1 h-4 w-4 shrink-0 cursor-pointer accent-brand-950"
                  disabled={saving}
                  checked={isSelected}
                  aria-label={"Include " + group.code + " in plan"}
                  onchange={(e) => toggleCourseAll(group, e.currentTarget.checked, e.currentTarget)}
                />
                <div class="min-w-0 flex-1">
                  <div class="flex items-center justify-between gap-2">
                    <span class="font-mono text-xs font-bold text-blue-800">{group.code}</span>
                    <span
                      class="shrink-0 rounded border border-slate-200 bg-white px-2 py-0.5 text-xs font-semibold text-slate-700"
                    >
                      {group.credits} cr
                    </span>
                  </div>
                  <p class="mt-1 font-semibold leading-snug text-brand-950">{group.name}</p>
                  <div
                    class="mt-2 flex flex-wrap items-center justify-between gap-2 border-t border-dashed border-slate-200 pt-2 text-xs"
                  >
                    <span class={isSelected ? "font-semibold text-blue-800" : "text-slate-600"}>
                      {courseSummaryText(group)}
                    </span>
                    <button
                      type="button"
                      class={action + " shrink-0 text-xs"}
                      disabled={saving}
                      onclick={() => openSectionModal(group)}
                    >
                      Choose section
                    </button>
                  </div>
                </div>
              </div>
            </li>
          {:else}
            <li class="py-8 text-center text-sm text-slate-500">No matching courses found.</li>
          {/each}
        </ul>
        {#if selectionError}
          <p role="alert" class="shrink-0 bg-red-50 px-5 py-2 text-sm text-red-700">
            {selectionError}
          </p>
        {/if}
        {#if saveError}<p class="shrink-0 px-5 pt-2 text-sm text-red-700">{saveError}</p>{/if}
        <div
          class="flex shrink-0 items-center justify-end gap-2 border-t border-slate-200 bg-white px-5 py-3"
        >
          <button
            type="button"
            disabled={saving}
            onclick={() => (editorOpen = false)}
            class={secondary}
          >
            Cancel
          </button>
          <button type="button" onclick={save} disabled={!canSave} class={primary}>
            Save plan
          </button>
        </div>
      </div>
    </div>
  {/if}

  {#if sectionModalGroup}
    <div
      class="fixed inset-0 z-50 flex items-center justify-center bg-slate-950/50 p-4"
      role="dialog"
      aria-modal="true"
      aria-label={"Sections for " + sectionModalGroup.code}
      tabindex="-1"
      onclick={(e) => {
        if (e.currentTarget === e.target) sectionModalGroup = null;
      }}
      onkeydown={(e) => {
        if (e.key === "Escape") sectionModalGroup = null;
      }}
    >
      <div
        class="flex max-h-[85vh] w-full max-w-lg flex-col overflow-hidden rounded-md border border-slate-300 bg-white shadow-xl"
      >
        <div class="shrink-0 border-b border-slate-200 px-5 py-4">
          <div class="flex items-center gap-2">
            <span class="font-mono text-xs font-bold text-blue-800">{sectionModalGroup.code}</span>
            <span class="text-xs text-slate-500">{sectionModalGroup.credits} credits</span>
          </div>
          <h3 class="mt-1 text-base font-bold text-brand-950">{sectionModalGroup.name}</h3>
          <div class="mt-3 flex items-center justify-between text-xs">
            <span class="font-medium text-slate-600">Select one section for this course</span>
            {#if sectionModalChoice || sectionModalExisting.length > 1}
              <button
                type="button"
                class="font-semibold text-slate-600 hover:underline"
                onclick={() => {
                  sectionModalChoice = null;
                  sectionModalDirty = true;
                  sectionModalError = null;
                }}
              >
                Clear selection
              </button>
            {/if}
          </div>
          {#if sectionModalExisting.length > 1 && !sectionModalDirty}
            <p class="mt-2 rounded bg-amber-50 px-3 py-2 text-xs text-amber-900" role="status">
              This saved plan currently keeps sections {sectionModalExisting.join(", ")} for this course.
              Choose one below and click Apply to replace them, or Cancel to keep them.
            </p>
          {/if}
        </div>
        <div class="min-h-0 flex-1 space-y-2 overflow-y-auto px-5 py-3">
          {#each sectionModalGroup.sections as section (section.id)}
            {@const checked = sectionModalChoice === String(section.id)}
            <label
              class="flex cursor-pointer items-start gap-2.5 rounded-md border p-3 text-xs transition {checked
                ? 'border-blue-400 bg-blue-50/60'
                : 'border-slate-200 bg-white hover:bg-slate-50'}"
            >
              <input
                type="radio"
                name={"section-" + sectionModalGroup.key}
                class="mt-0.5 h-4 w-4 shrink-0 cursor-pointer accent-brand-950"
                {checked}
                onchange={() => {
                  sectionModalChoice = String(section.id);
                  sectionModalDirty = true;
                  sectionModalError = null;
                }}
              />
              <span class="min-w-0 flex-1 space-y-1">
                <span class="flex flex-wrap items-center justify-between gap-2">
                  <span class="font-mono text-sm font-bold text-brand-950">
                    {section.section_code}
                    {#if section.enrollment_id}
                      <span
                        class="ml-1 rounded bg-emerald-100 px-1.5 py-0.5 font-sans text-[11px] font-semibold text-emerald-800"
                      >
                        Registered
                      </span>
                    {/if}
                  </span>
                  <span class="tabular-nums text-slate-500">
                    {section.seats_available}/{section.capacity} seats · {section.lecturer
                      .full_name}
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
        {#if sectionModalError}
          <p role="alert" class="shrink-0 bg-red-50 px-5 py-2 text-sm text-red-700">
            {sectionModalError}
          </p>
        {/if}
        <div
          class="flex shrink-0 items-center justify-end gap-2 border-t border-slate-200 bg-white px-5 py-3"
        >
          <button type="button" class={secondary} onclick={() => (sectionModalGroup = null)}>
            Cancel
          </button>
          <button
            type="button"
            class={primary}
            disabled={sectionModalExisting.length > 1 && !sectionModalDirty}
            onclick={applySectionModal}
          >
            Apply
          </button>
        </div>
      </div>
    </div>
  {/if}
</div>
