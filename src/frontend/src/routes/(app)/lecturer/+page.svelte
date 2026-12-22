<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import { apiErrorMessage } from "#lib/util";
  import { TEACHING_ROLE_LABELS, formatSchedule, type Section } from "./lecturer";

  let sections = $state<Section[]>([]);
  let loading = $state(true);
  let error = $state("");

  async function load() {
    loading = true;
    error = "";
    const { data, error: err } = await api.GET("/api/academic/lecturer/sections");
    if (err) error = apiErrorMessage(err, "Could not load your sections.");
    else sections = data ?? [];
    loading = false;
  }

  onMount(load);
</script>

<svelte:head>
  <title>Teaching sections | Portal67</title>
</svelte:head>

<div class="min-h-screen bg-slate-50 px-8 py-8 text-slate-900">
  <div class="mx-auto max-w-6xl">
    <header class="flex flex-wrap items-baseline justify-between gap-3">
      <div>
        <h1 class="text-3xl font-bold tracking-tight select-none">Teaching sections</h1>
      </div>
    </header>

    {#if loading}
      <p class="mt-8 text-slate-500">Loading…</p>
    {:else if error}
      <div class="mt-6 rounded-xl border border-red-200 bg-red-50 p-6" role="alert">
        <p class="text-red-700">{error}</p>
        <button
          onclick={load}
          class="mt-3 cursor-pointer rounded-lg border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:bg-slate-50"
        >
          Retry
        </button>
      </div>
    {:else if sections.length === 0}
      <section
        class="mt-6 rounded-xl border border-dashed border-slate-300 bg-white p-10 text-center"
      >
        <p class="font-medium text-slate-600">You are not assigned to any section.</p>
        <p class="mt-1 text-sm text-slate-600">
          Sections appear here once the department assigns them to you.
        </p>
      </section>
    {:else}
      <ul class="mt-6 grid gap-4 sm:grid-cols-2">
        {#each sections as section (section.id)}
          <li
            class="flex flex-col rounded-xl border border-slate-200 bg-white p-5 shadow-sm transition hover:border-slate-300 hover:shadow"
          >
            <div class="flex items-start justify-between gap-3">
              <h2 class="text-lg leading-snug font-semibold">
                <a
                  href="/lecturer/sections/{section.id}"
                  class="text-slate-900 hover:text-blue-700"
                >
                  {section.course.code} · {section.section_code}
                </a>
              </h2>
              {#if section.teaching_role}
                <span
                  class="shrink-0 rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-medium text-emerald-800 select-none"
                >
                  {TEACHING_ROLE_LABELS[section.teaching_role]}
                </span>
              {/if}
            </div>

            <p class="mt-1 text-sm text-slate-500">
              {section.course.name} · {section.term.code} ·
              <span class="font-medium text-slate-600">
                {section.enrolled_count}/{section.capacity}
              </span>
              enrolled
            </p>

            {#if section.schedules.length}
              <ul class="mt-3 space-y-1 border-t border-slate-100 pt-3 text-sm text-slate-600">
                {#each section.schedules as schedule (schedule.id)}
                  <li class="flex items-center gap-2">
                    <span class="inline-block size-1.5 shrink-0 rounded-full bg-blue-400"></span>
                    {formatSchedule(schedule)}
                  </li>
                {/each}
              </ul>
            {/if}

            <div class="mt-auto pt-4">
              <a
                href="/lecturer/sections/{section.id}"
                class="inline-flex items-center gap-1 rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-slate-800"
              >
                Open gradebook <span aria-hidden="true">→</span>
              </a>
            </div>
          </li>
        {/each}
      </ul>
    {/if}

    <p class="mt-8 text-xs text-slate-600 select-none">
      You can only view and grade sections you are officially assigned to.
    </p>
  </div>
</div>
