<script lang="ts">
  import { api, withAuth } from "#lib/api/client";
  import type { CourseGroup, PlannerDraft, Section, TimetableEntry } from "./registration";
  import {
    DAYS,
    PERIODS,
    DAY_NAMES,
    cap,
    campusShort,
    courseColor,
    groupByCourse,
  } from "./registration";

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
  let draftName = $state("My trial plan");
  let picked = $state<Set<string>>(new Set());
  let saveError = $state<string | null>(null);

  const latest = $derived(drafts[0]);
  const draftSections = $derived(
    (latest?.section_ids ?? [])
      .map((id) => sections.find((s) => String(s.id) === String(id)))
      .filter((s): s is Section => Boolean(s)),
  );

  interface Block {
    key: string;
    code: string;
    title: string;
    room: string;
    who: string;
    day: number;
    start: number;
    end: number;
    draft: boolean;
  }

  const blocks = $derived.by<Block[]>(() => {
    const out: Block[] = [];
    const officialSectionIds = new Set(timetable.map((t) => String(t.section_id)));
    for (const t of timetable) {
      out.push({
        key: `t-${t.id}`,
        code: t.course_code,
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
      if (s.enrollment_id || officialSectionIds.has(String(s.id))) continue;
      for (const sc of s.schedules) {
        out.push({
          key: `d-${s.id}-${sc.id}`,
          code: s.course.code,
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

  const days = $derived.by<number[]>(() => {
    const set = new Set<number>(blocks.map((b) => b.day));
    return set.size ? [...set].sort((a, b) => a - b) : [2, 3, 4, 5, 6, 7];
  });

  const pendingGroups = $derived(groupByCourse(draftSections.filter((s) => !s.enrollment_id)));

  function openEditor() {
    draftName = latest?.name ?? "My trial plan";
    picked = new Set(latest?.section_ids.map(String) ?? []);
    saveError = null;
    editorOpen = true;
  }

  async function save() {
    if (!termId || picked.size === 0 || !draftName.trim()) return;
    const res = await api.POST("/api/registration/planner/save", {
      fetch: withAuth(fetch),
      body: { term_id: termId, name: draftName.trim(), section_ids: [...picked] },
    });
    if (res.response.ok) {
      editorOpen = false;
      await onChanged();
    } else {
      saveError = res.error?.error ?? "Could not save the plan.";
    }
  }
</script>

<div class="space-y-4">
  <div
    class="flex flex-wrap items-center justify-between gap-3 rounded border border-blue-200 bg-blue-50 px-4 py-3"
  >
    <div class="text-sm">
      <p class="font-semibold text-blue-900">Draft plan, no seats reserved</p>
      <p class="text-blue-800">
        Candidate courses appear with a dashed label. Register each course to make it official.
      </p>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      {#each pendingGroups as group (group.key)}
        <button
          onclick={() => onRegister(group)}
          disabled={locked || busy}
          class="rounded border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium hover:bg-slate-50 disabled:opacity-50"
        >
          Register {group.code}
        </button>
      {/each}
      <button
        onclick={openEditor}
        class="rounded bg-brand-950 px-3 py-1.5 text-sm font-medium text-white hover:bg-brand-900"
      >
        {latest ? "Edit plan" : "Create plan"}
      </button>
    </div>
  </div>

  {#if latest}
    <p class="text-xs text-slate-500">
      Draft “{latest.name}” · updated {new Date(latest.updated_at).toLocaleString("en-GB")}
    </p>
  {:else}
    <p class="text-sm text-slate-600">No saved trial timetable for this term yet.</p>
  {/if}

  <div class="overflow-x-auto rounded-md border border-slate-300 bg-white">
    <div
      class="grid min-w-[900px] gap-px bg-slate-200 text-xs"
      style="grid-template-columns: 72px repeat(12, minmax(56px, 1fr));"
    >
      <div class="bg-slate-50 p-1"></div>
      {#each PERIODS as p (p)}
        <div class="bg-slate-50 px-1 py-1.5 font-semibold text-slate-600">P{p}</div>
      {/each}

      {#each days as day, di (day)}
        <div class="bg-slate-50 p-1 text-center font-semibold text-slate-700">
          {DAY_NAMES[day]}
          <br />
          <span class="font-normal text-slate-400">row {di + 1}</span>
        </div>
        {#each PERIODS as p (`c-${day}-${p}`)}
          <div class="min-h-14 bg-white"></div>
        {/each}
      {/each}

      {#each blocks as b (b.key)}
        <div
          class="m-0.5 rounded border px-1.5 py-1 leading-tight {b.draft
            ? 'border-dashed border-rose-500 bg-rose-50 text-rose-900'
            : courseColor(b.code)}"
          style="grid-column: {b.start + 1} / span {b.end - b.start + 1}; grid-row: {days.indexOf(
            b.day,
          ) + 2};"
        >
          <p class="font-bold">{b.code}</p>
          <p>{b.title}</p>
          <p class="truncate">{b.room}</p>
          <p class="truncate">{b.who}</p>
        </div>
      {/each}
    </div>
  </div>

  {#if editorOpen}
    <div
      class="fixed inset-0 z-40 flex items-center justify-center bg-slate-900/40 p-4"
      role="dialog"
      aria-modal="true"
      aria-label="Trial plan"
      tabindex="-1"
      onclick={(e) => {
        if (e.currentTarget === e.target) editorOpen = false;
      }}
      onkeydown={(e) => {
        if (e.key === "Escape") editorOpen = false;
      }}
    >
      <div
        class="max-h-[85vh] w-full max-w-lg overflow-y-auto rounded-md border border-slate-300 bg-white shadow-xl"
      >
        <div class="border-b border-slate-200 px-5 py-4">
          <h2 class="text-lg font-bold text-brand-950">Trial plan</h2>
          <input
            type="text"
            bind:value={draftName}
            maxlength={100}
            class="mt-2 w-full rounded border border-slate-300 px-3 py-2 text-sm"
            aria-label="Plan name"
          />
        </div>
        <ul class="max-h-72 divide-y divide-slate-100 overflow-y-auto px-5 text-sm">
          {#each groupByCourse(sections) as group (group.key)}
            {@const groupIds = group.sections.map((s) => String(s.id))}
            <li class="py-2">
              <p class="mb-1 font-medium">{group.code} {group.name}</p>
              {#each group.sections as section (section.id)}
                <label class="flex items-center gap-2 py-0.5">
                  <input
                    type="checkbox"
                    checked={picked.has(String(section.id))}
                    onchange={() => {
                      const next = new Set(picked);
                      if (next.has(String(section.id))) next.delete(String(section.id));
                      else next.add(String(section.id));
                      picked = next;
                    }}
                  />
                  <span>{section.section_code}{section.enrollment_id ? " (registered)" : ""}</span>
                </label>
              {/each}
            </li>
          {/each}
        </ul>
        {#if saveError}<p class="px-5 pt-2 text-sm text-red-700">{saveError}</p>{/if}
        <div class="flex justify-end gap-2 px-5 py-3">
          <button
            onclick={() => (editorOpen = false)}
            class="rounded border border-slate-300 px-4 py-2 text-sm font-medium hover:bg-slate-50"
          >
            Cancel
          </button>
          <button
            onclick={save}
            disabled={busy || picked.size === 0 || !draftName.trim() || !termId}
            class="rounded bg-brand-950 px-4 py-4 text-sm font-medium text-white hover:bg-brand-900 disabled:opacity-50"
          >
            Save plan
          </button>
        </div>
      </div>
    </div>
  {/if}
</div>
