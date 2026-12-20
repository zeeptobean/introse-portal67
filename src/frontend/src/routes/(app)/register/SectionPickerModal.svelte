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
    onConfirm: (picks: Section[]) => void;
  } = $props();

  const firstOpen = (list: Section[]) => list.find((s) => s.seats_available > 0);

  let step = $state<"pick" | "review">("pick");
  let theoryPick = $state(String((firstOpen(group.theory) ?? group.theory[0])?.id ?? ""));
  let practicePick = $state(
    group.practice.length ? String((firstOpen(group.practice) ?? group.practice[0])?.id ?? "") : "",
  );

  const theory = $derived(group.theory.find((s) => String(s.id) === theoryPick));
  const practice = $derived(
    group.practice.length ? group.practice.find((s) => String(s.id) === practicePick) : undefined,
  );
  const picked = $derived([theory, practice].filter((s): s is Section => Boolean(s)));

  const conflicts = $derived.by(() => {
    const seen = new Set<string>();
    const out: string[] = [];
    for (const s of picked) {
      for (const sc of s.schedules) {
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

  const practiceGroups = $derived([
    ...(group.theory.length ? [["Theory class", group.theory, false] as const] : []),
    ...(group.practice.length ? [["Practice group", group.practice, true] as const] : []),
  ]);
</script>

<div
  class="fixed inset-0 z-40 flex items-center justify-center bg-slate-900/40 p-4"
  onclick={onCancel}
>
  <div
    role="dialog"
    aria-modal="true"
    class="max-h-[85vh] w-full max-w-2xl overflow-y-auto rounded-md border border-slate-300 bg-white shadow-xl"
    onclick={(e) => e.stopPropagation()}
  >
    <div class="flex items-start justify-between border-b border-slate-200 px-5 py-4">
      <div>
        <h2 class="text-lg font-bold text-brand-950">{group.code} {group.name}</h2>
        <p class="mt-0.5 text-sm text-slate-600">
          {group.credits} credits. {group.practice.length
            ? "Theory and one practice group register together."
            : "Theory only."}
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
        {#each practiceGroups as [heading, sections, isPractice] (heading)}
          <div>
            <h3 class="mb-1.5 text-sm font-semibold text-slate-700">{heading}</h3>
            <table class="w-full text-left text-sm">
              <thead>
                <tr class="text-xs text-slate-500">
                  <th class="w-10 px-2 py-1.5"></th>
                  <th class="px-2 py-1">Class</th>
                  <th class="px-2 py-">Day and time</th>
                  <th class="px-2 py-">Room</th>
                  <th class="px-2 py-">Lecturer</th>
                  <th class="px-2 py-">Seats</th>
                </tr>
              </thead>
              <tbody>
                {#each sections as section (section.id)}
                  {@const full = section.seats_available <= 0}
                  {@const sc = section.schedules[0]}
                  <tr class="border-t border-slate-200">
                    <td class="px-2 py-2.5">
                      <input
                        type="radio"
                        name={heading}
                        value={String(section.id)}
                        disabled={full}
                        checked={(isPractice ? practicePick : theoryPick) === String(section.id)}
                        onchange={(e) => {
                          const value = (e.currentTarget as HTMLInputElement).value;
                          if (isPractice) practicePick = value;
                          else theoryPick = value;
                        }}
                      />
                    </td>
                    <td class="px-2 py-2.5 font-medium">{section.section_code}</td>
                    <td class="px-2 py-">
                      {sc
                        ? `${DAY_NAMES[sc.day_of_week]}, P${sc.start_period}–P${sc.end_period}`
                        : "—"}
                    </td>
                    <td class="px-2 py-">{sc?.classroom.room_code ?? "—"}</td>
                    <td class="px-2 py-2.5">{section.lecturer.full_name}</td>
                    <td class="px-2 py-">
                      {#if full}
                        <span
                          class="rounded bg-red-50 px-2 py-0.5 text-xs font-semibold text-red-700"
                        >
                          Full
                        </span>
                      {:else}
                        {section.seats_available} of {section.capacity}
                      {/if}
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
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
          disabled={!picked.length}
          class="rounded bg-brand-950 px-4 py-5 text-sm font-medium text-white hover:bg-brand-900 disabled:opacity-50"
        >
          Review registration
        </button>
      </div>
    {:else}
      <div class="space-y-4 px-5 py-4">
        <ul class="divide-y divide-slate-200 rounded border border-slate-20 text-sm">
          {#each picked as section (section.id)}
            <li class="px-4 py-3">
              <p class="font-medium">{section.section_code}</p>
              <p class="text-slate-600">{scheduleSummary(section)}</p>
            </li>
          {/each}
        </ul>
        {#if conflicts.length}
          <div class="rounded border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-900">
            <p class="font-semibold">Advisory warnings</p>
            <p>{conflicts.join(" ")}</p>
          </div>
        {/if}
        <p class="text-sm text-slate-600">
          Registering now claims {picked.length} section(s). Seats are confirmed asynchronously.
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
          onclick={() => onConfirm(picked)}
          class="rounded bg-brand-950 px-4 py-y text-sm font-medium text-white hover:bg-brand-900"
        >
          Register now
        </button>
      </div>
    {/if}
  </div>
</div>
