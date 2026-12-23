<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import { action, field, message, result, type Schemas } from "../../staff";
  import CourseEditor from "../CourseEditor.svelte";
  import Records from "../../Records.svelte";
  import StaffPage from "../../StaffPage.svelte";
  type Course = Schemas["CatalogCourse"];
  let courses = $state<Course[]>([]),
    departments = $state<Map<string, string>>(new Map());
  let loading = $state(true),
    error = $state(""),
    success = $state(""),
    highlight = $state(""),
    query = $state("");
  let editor = $state<{ course?: Course }>();
  const filtered = $derived.by(() => {
    const text = query.trim().toLowerCase();
    return courses.filter((c) => (c.code + " " + c.name).toLowerCase().includes(text));
  });
  async function load() {
    loading = true;
    error = "";
    try {
      const [c, d] = await Promise.all([
        api.GET("/api/academic/courses"),
        api.GET("/api/academic/departments"),
      ]);
      courses = result(c, "Could not load courses.");
      departments = new Map(
        result(d, "Could not load departments.").map((x) => [x.id, x.department_name]),
      );
    } catch (e) {
      error = message(e);
    } finally {
      loading = false;
    }
  }
  onMount(() => {
    void load();
  });
  function open(course?: Course) {
    success = "";
    editor = { course };
  }
  function saved(course: Course) {
    editor = undefined;
    highlight = course.id;
    query = "";
    courses = [...courses.filter((c) => c.id !== course.id), course].sort((a, b) =>
      a.code.localeCompare(b.code),
    );
    success = course.code + " · " + course.name + " saved.";
  }
</script>

<StaffPage
  title="Courses"
  description="Catalog entries that can be offered as sections in any semester."
  create="New course"
  onclick={() => open()}
  {loading}
  {error}
  {success}
  retry={load}
>
  <input
    type="search"
    class={field + " mb-4 max-w-xs"}
    aria-label="Search courses"
    placeholder="Search code or name"
    bind:value={query}
  />
  <Records
    headings={["Course", "Department", "Type", "Credits", "Meeting format", "Actions"]}
    empty={filtered.length ? "" : "No courses found."}
  >
    {#each filtered as row (row.id)}
      <tr class:bg-emerald-50={highlight === row.id}>
        <td>
          <span class="font-medium">{row.code}</span>
          {row.name}
        </td>
        <td>{departments.get(row.department_id ?? "") ?? "—"}</td>
        <td>{row.kind === "course" ? "Course" : "Specialized topic"}</td>
        <td>{row.credits}</td>
        <td>{row.has_lab ? "Theory and practice" : "Theory only"}</td>
        <td>
          <button class={action} aria-label={"Edit " + row.code} onclick={() => open(row)}>
            Edit
          </button>
        </td>
      </tr>
    {/each}
  </Records>
</StaffPage>
{#if editor}
  <CourseEditor course={editor.course} onclose={() => (editor = undefined)} onsaved={saved} />
{/if}
