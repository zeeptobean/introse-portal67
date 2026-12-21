<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import { terms } from "#lib/academics/data";
  import { selectTerm } from "#lib/academics/calendar";
  import { action, field, result, message, tracks, type Schemas } from "../staff";
  import { fromSection, newSection, type Setup } from "./setup";
  import SectionEditor from "./SectionEditor.svelte";
  import StaffPage from "../StaffPage.svelte";
  import Records from "../Records.svelte";
  let list = $state<Schemas["Section"][]>([]),
    courses = $state<Schemas["CatalogCourse"][]>([]),
    rooms = $state<Schemas["CatalogClassroom"][]>([]),
    semesters = $state<Schemas["Term"][]>([]);
  let assignments = $state<Schemas["SectionLecturer"][]>([]);
  let term = $state(""),
    track = $state(""),
    loading = $state(true),
    error = $state(""),
    success = $state(""),
    highlight = $state(""),
    opening = $state(""),
    editError = $state("");
  let editor = $state<{ id?: string; setup: Setup }>();
  const filtered = $derived(
    list.filter((row) => row.term.id === term && (!track || track === row.program_track)),
  );
  const people = $derived(
    new Map([...list.map((s) => s.lecturer), ...assignments].map((l) => [l.id, l.full_name])),
  );
  async function load() {
    loading = true;
    error = "";
    editError = "";
    try {
      const [t, s, c, r] = await Promise.all([
        terms(),
        api.GET("/api/academic/sections"),
        api.GET("/api/academic/courses"),
        api.GET("/api/academic/classrooms"),
      ]);
      semesters = t;
      if (!t.some((item) => item.id === term)) term = selectTerm(t)?.id ?? "";
      list = result(s, "Could not load sections.");
      courses = result(c, "Could not load courses.");
      rooms = result(r, "Could not load classrooms.");
    } catch (e) {
      error = message(e);
    } finally {
      loading = false;
    }
  }
  onMount(() => {
    void load();
  });
  async function edit(row?: Schemas["Section"]) {
    success = "";
    editError = "";
    assignments = [];
    if (!row) {
      editor = { setup: newSection(term) };
      return;
    }
    opening = row.id;
    try {
      assignments = result(
        await api.GET("/api/academic/sections/{id}/lecturers", {
          params: { path: { id: row.id } },
        }),
        "Could not load assignments. Retry before editing.",
      );
      editor = { id: row.id, setup: fromSection(row, assignments) };
    } catch (e) {
      editError = message(e);
    } finally {
      opening = "";
    }
  }
  function saved(id: string, setup: Setup) {
    editor = undefined;
    highlight = id;
    term = setup.term_id;
    if (track && track !== setup.program_track) track = "";
    success =
      (courses.find((c) => c.id === setup.course_id)?.code ?? "Course") +
      " · Section " +
      setup.section_code +
      " saved.";
    void load();
  }
</script>

<StaffPage
  title="Courses and sections"
  description="Offerings, capacity, rooms and teaching assignments."
  create="New section"
  onclick={() => edit()}
  {loading}
  {error}
  {success}
  retry={load}
  disabled={!term || !!opening || !courses.length || !rooms.length}
>
  <div class="mb-4 flex flex-wrap gap-3">
    <select
      class={field + " max-w-[220px]"}
      aria-label="Semester"
      bind:value={term}
      disabled={!!opening}
    >
      {#each semesters as t}<option value={t.id}>{t.name || t.code}</option>{/each}
    </select>
    <select
      class={field + " max-w-[220px]"}
      aria-label="Track"
      bind:value={track}
      disabled={!!opening}
    >
      <option value="">All tracks</option>
      {#each Object.entries(tracks) as [id, label]}<option value={id}>{label}</option>{/each}
    </select>
  </div>
  {#if !term || !courses.length || !rooms.length}<p class="mb-3">
      A semester, course and classroom are required before creating a section.
    </p>{/if}
  {#if editError}<p role="alert" class="mb-3 text-red-800">{editError}</p>{/if}
  <Records
    headings={["Course", "Track and cohort", "Meetings", "Capacity", "Primary lecturer", "Actions"]}
    empty={filtered.length ? "" : "No sections match these filters."}
  >
    {#each filtered as row (row.id)}
      <tr class:bg-emerald-50={highlight === row.id}>
        <td>
          <span class="font-medium">{row.course.code} {row.course.name}</span>
          <span class="block text-xs text-[#526174]">
            {row.section_code} · {row.publication_status ?? "PUBLISHED"}
          </span>
        </td>
        <td>{tracks[row.program_track ?? "STANDARD"]}, {row.cohort_year ?? "All cohorts"}</td>
        <td>{row.has_lab ? "Theory and practice" : "Theory only"}</td>
        <td>{row.capacity}</td>
        <td>{row.lecturer.full_name}</td>
        <td>
          <button class={action} disabled={!!opening} onclick={() => edit(row)}>
            {opening === row.id ? "Loading…" : "Edit"}
          </button>
        </td>
      </tr>
    {/each}
  </Records>
</StaffPage>
{#if editor}
  <SectionEditor
    initial={editor.setup}
    id={editor.id}
    {people}
    {courses}
    {rooms}
    {semesters}
    onclose={() => (editor = undefined)}
    onsaved={saved}
  />
{/if}
