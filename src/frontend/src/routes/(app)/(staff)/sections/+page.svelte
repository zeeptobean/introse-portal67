<script lang="ts">
  import { page } from "$app/state";
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import { terms } from "#lib/academics/data";
  import { selectTerm } from "#lib/academics/calendar";
  import { action, secondary, field, result, message, tracks, type Schemas } from "../staff";
  import { fromSection, newSection, type Setup } from "./setup";
  import CourseEditor from "./CourseEditor.svelte";
  import RubricEditor from "./RubricEditor.svelte";
  import SectionEditor from "./SectionEditor.svelte";
  import StaffPage from "../StaffPage.svelte";
  import Records from "../Records.svelte";
  let list = $state<Schemas["Section"][]>([]),
    courses = $state<Schemas["CatalogCourse"][]>([]),
    rooms = $state<Schemas["CatalogClassroom"][]>([]),
    semesters = $state<Schemas["Term"][]>([]);
  let term = $state(""),
    track = $state(""),
    loading = $state(true),
    error = $state(""),
    success = $state(""),
    highlight = $state(""),
    opening = $state(""),
    editError = $state("");
  let creatingCourse = $state(false);
  let rubric = $state<{ section: Schemas["Section"]; sheet?: Schemas["GradeSheet"] }>();
  let editor = $state<{ id?: string; setup: Setup; assignments: Schemas["SectionLecturer"][] }>();
  function addCourse(course: Schemas["CatalogCourse"]) {
    courses = [...courses, course].sort((a, b) => a.code.localeCompare(b.code));
    success = course.code + " · " + course.name + " added to the course catalog.";
    creatingCourse = false;
  }
  const filtered = $derived(
    list.filter((row) => row.term.id === term && (!track || track === row.program_track)),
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
    const requested = page.url.searchParams.get("edit");
    void load().then(() => {
      if (!requested || error) return;
      const section = list.find((s) => s.id === requested);
      if (!section) {
        editError = "This section is no longer available.";
        return;
      }
      term = section.term.id;
      highlight = section.id;
      return edit(section);
    });
  });
  async function edit(row?: Schemas["Section"]) {
    success = "";
    editError = "";
    if (!row) {
      editor = { setup: newSection(term), assignments: [] };
      return;
    }
    opening = row.id;
    try {
      const assignments = result(
        await api.GET("/api/academic/sections/{id}/lecturers", {
          params: { path: { id: row.id } },
        }),
        "Could not load assignments. Retry before editing.",
      );
      editor = { id: row.id, setup: fromSection(row, assignments), assignments };
    } catch (e) {
      editError = message(e);
    } finally {
      opening = "";
    }
  }
  async function editRubric(row: Schemas["Section"]) {
    success = "";
    editError = "";
    opening = row.id;
    try {
      const response = await api.GET("/api/grades/sections/{id}/sheet", {
        params: { path: { id: row.id } },
      });
      // A section has no sheet until its rubric or first score is saved.
      const sheet =
        response.response.status === 404
          ? undefined
          : result(response, "Could not load the grading rubric.");
      if (sheet && sheet.status !== "DRAFT")
        editError =
          row.course.code +
          " · " +
          row.section_code +
          " has a " +
          sheet.status.toLowerCase() +
          " grade sheet, so its rubric cannot change.";
      else rubric = { section: row, sheet };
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
  {#snippet extraAction()}
    <button
      class={secondary}
      disabled={loading || !!opening || !!error}
      onclick={() => (creatingCourse = true)}
    >
      New course
    </button>
  {/snippet}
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
          <div class="flex gap-3">
            <button class={action} disabled={!!opening} onclick={() => edit(row)}>
              {opening === row.id ? "Loading…" : "Edit"}
            </button>
            <button class={action} disabled={!!opening} onclick={() => editRubric(row)}>
              Rubric
            </button>
          </div>
        </td>
      </tr>
    {/each}
  </Records>
</StaffPage>
{#if creatingCourse}
  <CourseEditor onclose={() => (creatingCourse = false)} onsaved={addCourse} />
{/if}
{#if rubric}
  {@const { section, sheet } = rubric}
  <RubricEditor
    {section}
    {sheet}
    onclose={() => (rubric = undefined)}
    onsaved={() => {
      highlight = section.id;
      success = section.course.code + " · Section " + section.section_code + " rubric saved.";
      rubric = undefined;
    }}
  />
{/if}
{#if editor}
  <SectionEditor
    assignments={editor.assignments}
    oncourse={addCourse}
    initial={editor.setup}
    id={editor.id}
    {courses}
    {rooms}
    {semesters}
    onclose={() => (editor = undefined)}
    onsaved={saved}
  />
{/if}
