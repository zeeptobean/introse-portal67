<script lang="ts">
  import type { CourseGroup, Section, TimetableEntry } from "./registration";
  import { DAY_NAMES, overlaps, scheduleSummary } from "./registration";

  let {
    group,
    timetable,
    onCancel,
    onConfirm,
  }: {
    group: CourseGroup;
    timetable: TimetableEntry[];
    onCancel: () => void;
    onConfirm: (section: Section) => void;
  } = $props();

  let step = $state<"pick" | "review">("pick");
  function selectable(section: Section) {
    return (
      section.seats_available > 0 &&
      !section.enrollment_id &&
      (!section.has_lab ||
        (section.schedules.some((s) => s.session_type === "THEORY") &&
          section.schedules.some((s) => s.session_type === "PRACTICE")))
    );
  }
  let choice = $state<string>();
  const picked = $derived(
    group.sections.find((s) => s.id === choice) ?? group.sections.find(selectable),
  );

  const conflicts = $derived.by(() => {
    const seen = new Set<string>();
    const out: string[] = [];
    if (picked) {
      for (const sc of picked.schedules) {
        for (const t of timetable) {
          const key = `${t.section_id}-${t.day_of_week}-${t.start_period}`;
          if (!seen.has(key) && overlaps(sc, t)) {
            seen.add(key);
            out.push(
              `Overlaps ${t.course_code} on ${DAY_NAMES[t.day_of_week]} (P${t.start_period}–P${t.end_period}).`,
            );
          }
        }
      }
    }
    return out;
  });
</script>

<div
  class="fixed inset-0 z-40 flex items-center justify-center bg-slate-900/40 p-4"
  role="dialog"
  aria-modal="true"
  aria-label="Choose section"
  tabindex="-1"
  onclick={(e) => {
    if (e.currentTarget === e.target) onCancel();
  }}
  onkeydown={(e) => {
    if (e.key === "Escape") onCancel();
  }}
>
  <div
    class="max-h-[85vh] w-full max-w-2xl overflow-y-auto rounded-md border border-slate-300 bg-white shadow-xl"
  >
    <div class="flex items-start justify-between border-b border-slate-200 px-5 py-4">
      <div>
        <h2 class="text-lg font-bold text-brand-950">{group.code} {group.name}</h2>
        <p class="mt-0.5 text-sm text-slate-600">
          {group.credits} credits. Choose one section. All its meetings register together.
        </p>
      </div>
      <button
        onclick={onCancel}
        class="rounded p-1 text-slate-500 hover:bg-slate-100"
        aria-label="Close"
      >
        ✕
      </button>
    </div>

    {#if step === "pick"}
      <div class="space-y-5 px-5 py-4">
        {#each group.sections as section (section.id)}
          <label class="flex items-start gap-3 rounded border border-slate-200 p-3 text-sm">
            <input
              type="radio"
              name="section"
              class="mt-1"
              disabled={!selectable(section)}
              checked={picked?.id === section.id}
              onchange={() => (choice = section.id)}
            />
            <span class="grow">
              <strong>{section.section_code}</strong>
              · {section.lecturer.full_name}
              <span class="block text-slate-600">{scheduleSummary(section)}</span>
            </span>
            <span>
              {#if selectable(section)}{section.seats_available} of {section.capacity} seats{:else}Unavailable{/if}
            </span>
          </label>
        {/each}

        {#if conflicts.length}
          <div class="rounded border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-900">
            <p class="font-semibold">Timetable overlap detected</p>
            <p>{conflicts.join(" ")} Overlaps are advisory, so you can still register.</p>
          </div>
        {/if}
      </div>

      <div class="flex justify-end gap-2 border-t border-slate-200 px-5 py-3">
        <button
          onclick={onCancel}
          class="rounded border border-slate-300 px-4 py-2 text-sm font-medium hover:bg-slate-50"
        >
          Cancel
        </button>
        <button
          onclick={() => (step = "review")}
          disabled={!picked}
          class="rounded bg-brand-950 px-4 py-5 text-sm font-medium text-white hover:bg-brand-900 disabled:opacity-50"
        >
          Review registration
        </button>
      </div>
    {:else if picked}
      <div class="space-y-4 px-5 py-4">
        <p class="font-medium">{picked.section_code}</p>
        <p class="text-slate-600">{scheduleSummary(picked)}</p>
        {#if conflicts.length}
          <div class="rounded border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-900">
            <p class="font-semibold">Advisory warnings</p>
            <p>{conflicts.join(" ")}</p>
          </div>
        {/if}
        <p class="text-sm text-slate-600">
          Your seat is reserved only after registration is confirmed.
        </p>
      </div>
      <div class="flex justify-end gap-2 border-t border-slate-200 px-5 py-3">
        <button
          onclick={() => (step = "pick")}
          class="rounded border border-slate-300 px-4 py-2 text-sm font-medium hover:bg-slate-50"
        >
          Back
        </button>
        <button
          onclick={() => picked && onConfirm(picked)}
          class="rounded bg-brand-950 px-4 py-2 text-sm font-medium text-white hover:bg-brand-900"
        >
          Register now
        </button>
      </div>
    {/if}
  </div>
</div>
