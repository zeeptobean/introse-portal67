<script lang="ts">
  import { Dialog } from "bits-ui";
  import { onMount } from "svelte";
  import { secondary, action } from "../(staff)/staff";
  import { examGroup, postpone } from "./exams";
  import ClockIcon from "phosphor-svelte/lib/ClockIcon";
  import MapPinIcon from "phosphor-svelte/lib/MapPinIcon";
  import WarningIcon from "phosphor-svelte/lib/WarningIcon";
  import { byDay, examDay, examTime, roomLabel, conflictNames, type Exam } from "./exams";
  let { entries }: { entries: Exam[] } = $props();

  let selected = $state<string>();
  let now = $state(Date.now());
  onMount(() => {
    const timer = setInterval(() => (now = Date.now()), 30000);
    return () => clearInterval(timer);
  });
  const tabs = $derived([
    "Midterm",
    "Final",
    "Deferred and retake",
    ...(entries.some((e) => examGroup(e.label) === "Other") ? ["Other"] : []),
  ]);
  const active = $derived(
    selected ?? tabs.find((t) => entries.some((e) => examGroup(e.label) === t)) ?? "Midterm",
  );
  const groups = $derived(byDay(entries.filter((e) => examGroup(e.label) === active)));
  function status(entry: Exam) {
    if (Date.parse(entry.ends_at) <= now) return "Completed";
    if (Date.parse(entry.starts_at) <= now) return "In progress";
    return "Scheduled";
  }
</script>

<nav
  class="mb-5 flex flex-wrap items-center gap-4 border-b border-slate-300"
  aria-label="Exam periods"
>
  {#each tabs as tab}
    <button
      class="border-b-2 border-transparent pb-3 text-sm font-semibold text-slate-600 aria-pressed:border-[#175c59] aria-pressed:text-[#175c59]"
      aria-pressed={active === tab}
      onclick={() => (selected = tab)}
    >
      {tab}
    </button>
  {/each}
  <a
    class="ml-auto pb-3 text-sm font-semibold text-blue-800 hover:underline"
    href="/requests?type=EXAM_POSTPONEMENT"
  >
    Request postponement
  </a>
</nav>
{#if active === "Deferred and retake"}
  <p class="mb-4 rounded-lg border border-blue-200 bg-blue-50 p-4 text-sm text-blue-950">
    Deferred exams are for postponed sittings. Retakes are for a second attempt. These dates apply
    to your sections and do not confirm your eligibility.
    <a class="font-semibold underline" href="/requests">Check postponement requests</a>
  </p>
{/if}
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
            <span class="inline-flex shrink-0" aria-hidden="true">
              <ClockIcon size={18} />
            </span>
            {examTime(entry.starts_at, entry.ends_at)}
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
                <span class="inline-flex shrink-0" aria-hidden="true">
                  <WarningIcon size={18} />
                </span>
                Conflicts with {conflicts.join(", ")}
              </p>
            {/if}
          </div>
          <div class="space-y-2">
            <div class="flex items-start gap-2 text-slate-700">
              <span class="inline-flex shrink-0" aria-hidden="true">
                <MapPinIcon size={18} />
              </span>
              {roomLabel(entry.room)}
            </div>
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs text-slate-600">{status(entry)}</span>
              <Dialog.Root>
                <Dialog.Trigger class={action}>Details</Dialog.Trigger>
                <Dialog.Portal>
                  <Dialog.Overlay class="fixed inset-0 z-40 bg-slate-950/40" />
                  <Dialog.Content
                    class="fixed top-1/2 left-1/2 z-50 max-h-[90dvh] w-[calc(100%-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 space-y-4 overflow-y-auto rounded-xl bg-white p-6 text-sm text-[#172c42]"
                  >
                    <Dialog.Title class="text-lg font-semibold">
                      {entry.course_code} · {entry.label}
                    </Dialog.Title>
                    <Dialog.Description>
                      {entry.course_name} · {entry.section_code}
                    </Dialog.Description>
                    <dl class="grid grid-cols-[auto_1fr] gap-3">
                      <dt>Date and time</dt>
                      <dd>
                        {examDay(entry.starts_at)}
                        <br />
                        {examTime(entry.starts_at, entry.ends_at)} (UTC+7)
                      </dd>
                      <dt>Room</dt>
                      <dd>{roomLabel(entry.room)}</dd>
                      <dt>Status</dt>
                      <dd>{status(entry)}</dd>
                    </dl>
                    {#if conflicts.length}<p class="text-red-800">
                        Conflicts with {conflicts.join(", ")}
                      </p>{/if}
                    <div class="flex items-center gap-4">
                      <Dialog.Close class={secondary}>Close</Dialog.Close>
                      {#if status(entry) === "Scheduled"}<a href={postpone(entry)} class={action}>
                          Request postponement
                        </a>{:else if status(entry) === "Completed"}<a
                          class={action}
                          href="/grades"
                        >
                          View grades
                        </a>{/if}
                    </div>
                  </Dialog.Content>
                </Dialog.Portal>
              </Dialog.Root>
            </div>
          </div>
        </li>
      {/each}
    </ul>
  </section>
{:else}
  <p class="rounded-lg border border-slate-200 bg-white p-6 text-sm text-slate-600">
    {#if active === "Deferred and retake"}
      No deferred exams or retakes have been scheduled for your sections this semester.
    {:else}
      No {active.toLowerCase()} exams this semester.
    {/if}
  </p>
{/each}
