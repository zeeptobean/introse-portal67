<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import { action, field, result, message } from "../(staff)/staff";
  import { teachingConflicts, teachingGroups } from "./sections";
  import { TEACHING_ROLE_LABELS, formatSchedule, type Section } from "./lecturer";

  let sections = $state<Section[]>([]);
  let loading = $state(true);
  let error = $state("");

  let semester = $state("");
  let course = $state("");
  let query = $state("");
  const terms = $derived(
    [...new Map(sections.map((s) => [s.term.id, s.term])).values()].sort((a, b) =>
      b.starts_on.localeCompare(a.starts_on),
    ),
  );
  const courses = $derived(
    [
      ...new Map(
        sections
          .filter((s) => !semester || s.term.id === semester)
          .map((s) => [s.course.id, s.course]),
      ).values(),
    ].sort((a, b) => a.code.localeCompare(b.code)),
  );
  const conflicts = $derived(teachingConflicts(sections));
  const groups = $derived(teachingGroups(sections, semester, course, query));
  const count = $derived(groups.reduce((n, g) => n + g.sections.length, 0));
  function clearFilters() {
    semester = "";
    course = "";
    query = "";
  }

  async function load() {
    loading = true;
    error = "";
    try {
      sections = result(
        await api.GET("/api/academic/lecturer/sections"),
        "Could not load your sections.",
      );
    } catch (e) {
      error = message(e);
    } finally {
      loading = false;
    }
  }

  onMount(load);
</script>

<svelte:head>
  <title>Teaching sections | Portal67</title>
</svelte:head>

<div class="py-3 text-slate-900">
  <div class="mx-auto max-w-6xl">
    <header class="flex flex-wrap items-baseline justify-between gap-3">
      <div>
        <h1 class="text-3xl font-bold tracking-tight select-none">Teaching sections</h1>
      </div>
      <a class={action} href="/schedule">View teaching schedule</a>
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
      <div
        class="mt-5 grid gap-3 rounded-xl border border-slate-200 bg-white p-4 text-sm font-medium sm:grid-cols-2 lg:grid-cols-[1fr_1.4fr_1fr_auto] lg:items-end"
      >
        <label class="min-w-0">
          Semester
          <select
            class={field}
            value={semester}
            onchange={(e) => {
              semester = e.currentTarget.value;
              if (!courses.some((c) => c.id === course)) course = "";
            }}
          >
            <option value="">All semesters</option>
            {#each terms as term (term.id)}<option value={term.id}>
                {term.name} · {term.code}
              </option>{/each}
          </select>
        </label>
        <label class="min-w-0">
          Course
          <select class={field} bind:value={course}>
            <option value="">All courses</option>
            {#each courses as item (item.id)}<option value={item.id}>
                {item.code} · {item.name}
              </option>{/each}
          </select>
        </label>
        <label class="min-w-0">
          Section code
          <input class={field} type="search" placeholder="e.g. 01 or 24CTT" bind:value={query} />
        </label>
        <button class={action + " h-10"} onclick={clearFilters}>Clear filters</button>
      </div>
      <p role="status" class="mt-3 text-sm text-slate-600">
        Showing {count} of {sections.length} assigned {sections.length === 1
          ? "section"
          : "sections"}
      </p>
      {#each groups as group (group.term.id + "/" + group.course.id)}
        <section class="mt-6">
          <h2 class="font-semibold text-brand-950">{group.course.code} · {group.course.name}</h2>
          <p class="mt-1 text-sm text-slate-600">
            {group.term.name} · {group.term.code} · {group.sections.length}
            {group.sections.length === 1 ? "section" : "sections"}
          </p>
          <ul class="mt-3 grid gap-4 md:grid-cols-2">
            {#each group.sections as section (section.id)}
              <li
                class="flex flex-col rounded-xl border border-slate-200 bg-white p-5 shadow-sm transition hover:border-slate-300 hover:shadow"
              >
                <div class="flex flex-wrap items-start justify-between gap-3">
                  <h3 class="text-lg leading-snug font-semibold wrap-anywhere">
                    <a
                      href="/lecturer/sections/{section.id}"
                      class="text-slate-900 hover:text-blue-700"
                    >
                      Section {section.section_code}
                    </a>
                  </h3>
                  {#if section.teaching_role}
                    <span
                      class="shrink-0 rounded-full bg-emerald-100 px-2.5 py-0.5 text-xs font-medium text-emerald-800 select-none"
                    >
                      {TEACHING_ROLE_LABELS[section.teaching_role]}
                    </span>
                  {/if}
                </div>

                <p class="mt-1 text-sm text-slate-600">
                  {section.cohort_year ? "Entry year " + section.cohort_year : "All cohorts"} ·
                  <span class="font-medium text-slate-600">
                    {section.enrolled_count}/{section.capacity}
                  </span>
                  enrolled
                </p>

                {#if section.schedules.length}
                  <ul class="mt-3 space-y-1 border-t border-slate-100 pt-3 text-sm text-slate-600">
                    {#each section.schedules as schedule (schedule.id)}
                      <li>
                        <div class="flex items-center gap-2">
                          <span class="size-1.5 shrink-0 rounded-full bg-blue-400"></span>
                          {formatSchedule(schedule)}
                        </div>
                        {#each conflicts.get(schedule.id) ?? [] as warning}
                          <p
                            class="mt-1 rounded-md bg-amber-50 px-3 py-2 font-medium text-amber-950"
                          >
                            {warning}
                          </p>
                        {/each}
                      </li>
                    {/each}
                  </ul>
                {/if}

                <div class="mt-auto pt-4">
                  <a
                    href="/lecturer/sections/{section.id}"
                    aria-label={"Open gradebook for " +
                      section.course.code +
                      " section " +
                      section.section_code +
                      " · " +
                      section.term.code}
                    class="inline-flex items-center gap-1 rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-slate-800"
                  >
                    Open gradebook <span aria-hidden="true">→</span>
                  </a>
                </div>
              </li>
            {/each}
          </ul>
        </section>
      {:else}
        <p class="mt-4 rounded-lg bg-white p-5 text-sm text-slate-700">
          No sections match these filters. Try a different semester or section code.
        </p>
      {/each}
    {/if}

    <p class="mt-8 text-xs text-slate-600 select-none">
      You can only view and grade sections you are officially assigned to.
    </p>
  </div>
</div>
