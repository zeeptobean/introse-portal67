<script lang="ts">
  import ClockIcon from "phosphor-svelte/lib/ClockIcon";
  import MapPinIcon from "phosphor-svelte/lib/MapPinIcon";
  import WarningIcon from "phosphor-svelte/lib/WarningIcon";
  import { byDay, examDay, examTime, roomLabel, conflictNames, type Exam } from "./exams";
  let { entries }: { entries: Exam[] } = $props();
  const groups = $derived(byDay(entries));
</script>

{#each groups as items}
  <section class="mb-6">
    <h2 class="mb-2 text-sm font-semibold text-brand-900">{examDay(items[0].starts_at)}</h2>
    <ul
      class="divide-y divide-slate-200 overflow-hidden rounded-lg border border-slate-200 bg-white shadow-sm"
    >
      {#each items as entry (entry.id)}
        {@const conflicts = conflictNames(entry, entries)}
        <li class="grid gap-3 p-4 text-sm sm:grid-cols-[11rem_1fr] lg:grid-cols-[12rem_1fr_12rem]">
          <div class="flex items-start gap-2 font-semibold tabular-nums">
            <ClockIcon size={18} />{examTime(entry.starts_at, entry.ends_at)}
          </div>
          <div class="min-w-0 break-words">
            <p class="font-bold text-brand-950">{entry.course_name}</p>
            <p class="mt-1 text-slate-600">
              {entry.course_code} · {entry.section_code} · {entry.label}
            </p>
            {#if conflicts.length}
              <p
                class="mt-2 flex items-start gap-2 rounded-md bg-rose-50 p-2 font-medium text-rose-800"
              >
                <WarningIcon size={18} class="shrink-0" />Conflicts with {conflicts.join(", ")}
              </p>
            {/if}
          </div>
          <div class="flex items-start gap-2 text-slate-700">
            <MapPinIcon size={18} class="shrink-0" />{roomLabel(entry.room)}
          </div>
        </li>
      {/each}
    </ul>
  </section>
{:else}
  <p class="rounded-lg border border-slate-200 bg-white p-6 text-sm text-slate-600">
    No exams scheduled for this semester.
  </p>
{/each}
