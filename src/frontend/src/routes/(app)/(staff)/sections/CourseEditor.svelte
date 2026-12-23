<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { api } from "#lib/api/client";
  import Editor from "../Editor.svelte";
  import { action, field, message, result, type Schemas } from "../staff";

  let {
    course: existing,
    onclose,
    onsaved,
  }: {
    course?: Schemas["CatalogCourse"];
    onclose: () => void;
    onsaved: (course: Schemas["CatalogCourse"]) => void;
  } = $props();

  let course = $state<Schemas["CourseSetup"]>(
    untrack(() => ({
      code: existing?.code ?? "",
      name: existing?.name ?? "",
      credits: existing?.credits ?? 3,
      kind: existing?.kind ?? "course",
      department_id: existing?.department_id ?? "",
      has_lab: existing?.has_lab ?? false,
    })),
  );
  let departments = $state<{ id: string; department_code: string; department_name: string }[]>([]);
  let loading = $state(true);
  let busy = $state(false);
  let error = $state("");

  async function loadDepartments() {
    loading = true;
    error = "";
    try {
      departments = result(
        await api.GET("/api/academic/departments"),
        "Could not load departments.",
      );
      if (!departments.length) error = "A department is required before you can create a course.";
    } catch (e) {
      error = message(e);
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    void loadDepartments();
  });

  async function save() {
    if (busy || loading || !departments.length) return;
    const body = { ...course, code: course.code.trim(), name: course.name.trim() };
    if (!body.code || !body.name) {
      error = "Enter a course code and name.";
      return;
    }
    busy = true;
    error = "";
    try {
      const response = existing
        ? await api.PUT("/api/academic/courses/{id}", {
            params: { path: { id: Number(existing.id) } },
            body,
          })
        : await api.POST("/api/academic/courses", { body });
      if (response.response.status === 409) {
        error = existing
          ? "This course code is already in use, or existing sections prevent changing the lab setting."
          : "This course code is already in use. Choose another code.";
        return;
      }
      const { id } = result(response, "Could not save the course.");
      onsaved({ ...body, id });
    } catch (e) {
      error = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<Editor
  title={existing ? "Edit " + existing.code : "New course"}
  description="Save a catalog entry that can be offered in multiple semesters."
  submit="Save course"
  {onclose}
  onsave={save}
  {busy}
  {error}
>
  <div class="grid gap-3 sm:grid-cols-3">
    <label>
      Course code
      <input class={field} required maxlength="20" bind:value={course.code} />
    </label>
    <label class="sm:col-span-2">
      Course name
      <input class={field} required maxlength="200" bind:value={course.name} />
    </label>
    <label class="sm:col-span-3">
      Department
      <select class={field} required bind:value={course.department_id}>
        <option disabled value="">
          {loading ? "Loading departments…" : "Choose a department"}
        </option>
        {#each departments as dept (dept.id)}
          <option value={dept.id}>{dept.department_code} · {dept.department_name}</option>
        {/each}
      </select>
    </label>
    {#if !loading && !departments.length}
      <button class={action} type="button" onclick={loadDepartments}>Retry departments</button>
    {/if}
    <label class="sm:col-span-2">
      Course type
      <select class={field} bind:value={course.kind}>
        <option value="course">Course</option>
        <option value="specialized_topic">Specialized topic</option>
      </select>
    </label>
    <label>
      Credits
      <input
        class={field}
        required
        type="number"
        min="1"
        max="32767"
        step="1"
        bind:value={course.credits}
      />
    </label>
  </div>
  <fieldset>
    <legend class="font-semibold">Meeting format</legend>
    <div class="mt-2 grid gap-3 sm:grid-cols-2">
      {#each [false, true] as practice}
        <label
          class="cursor-pointer rounded-lg border border-slate-300 p-3 has-checked:border-emerald-700 has-checked:bg-emerald-50"
        >
          <input
            type="radio"
            name="format"
            class="mr-1 accent-emerald-800"
            bind:group={course.has_lab}
            value={practice}
          />
          {practice ? "Theory and practice" : "Theory only"}
          <span class="mt-1 block text-xs font-normal text-slate-600">
            {practice
              ? "Each section needs a theory meeting and a practice session in a computer lab."
              : "Each section needs at least one theory meeting."}
          </span>
        </label>
      {/each}
    </div>
    <p class="mt-2 text-xs text-slate-600">
      Choose rooms and times for each section. The format is fixed once a section exists.
    </p>
  </fieldset>
</Editor>
