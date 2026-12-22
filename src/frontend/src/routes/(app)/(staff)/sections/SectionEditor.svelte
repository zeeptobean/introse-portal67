<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { api } from "#lib/api/client";
  import CourseEditor from "./CourseEditor.svelte";
  import Editor from "../Editor.svelte";
  import { field, action, secondary, message, tracks, result, type Schemas } from "../staff";
  import { findLecturer, meeting, validate, type Setup } from "./setup";
  import { DAY_NAMES, CAMPUS_LABELS } from "../../register/registration";
  let {
    initial,
    assignments,
    oncourse,
    id,
    courses,
    rooms,
    semesters,
    onclose,
    onsaved,
  }: {
    initial: Setup;
    assignments: Schemas["SectionLecturer"][];
    oncourse: (course: Schemas["CatalogCourse"]) => void;
    id?: string;
    courses: Schemas["CatalogCourse"][];
    rooms: Schemas["CatalogClassroom"][];
    semesters: Schemas["Term"][];
    onclose: () => void;
    onsaved: (id: string, setup: Setup) => void;
  } = $props();
  const listId = $props.id();
  let creatingCourse = $state(false);
  let draft = $state(untrack(() => $state.snapshot(initial)));
  let busy = $state(false),
    problem = $state("");
  let people = $state<Schemas["CatalogLecturer"][]>([]);
  let loading = $state(true),
    directoryError = $state("");
  let staff = $state(
    untrack(() =>
      initial.lecturers.map((person) => ({ ...person, query: undefined as string | undefined })),
    ),
  );
  async function loadLecturers() {
    loading = true;
    directoryError = "";
    try {
      people = result(await api.GET("/api/academic/lecturers"), "Could not load active lecturers.");
    } catch (e) {
      directoryError = message(e);
    } finally {
      loading = false;
    }
  }
  onMount(() => {
    void loadLecturers();
  });
  const selected = $derived(
    staff.map((person) =>
      person.query === undefined
        ? people.find((p) => p.id === person.lecturer_id)
        : findLecturer(people, person.query),
    ),
  );
  const course = $derived(courses.find((c) => c.id === draft.course_id));
  const lab = $derived(course?.has_lab ?? false);
  function chooseCourse(
    courseId: string,
    hasLab = courses.find((c) => c.id === courseId)?.has_lab,
  ) {
    draft.course_id = courseId;
    if (!hasLab) draft.schedules = draft.schedules.filter((m) => m.session_type === "THEORY");
    else if (!draft.schedules.some((m) => m.session_type === "PRACTICE"))
      draft.schedules.push(meeting("PRACTICE"));
  }
  async function save() {
    if (busy) return;
    if (loading || directoryError) {
      problem = "Load the lecturer directory before saving.";
      return;
    }
    draft.lecturers = staff.map((person, i) => ({
      lecturer_id: selected[i]?.id ?? "",
      role: person.role,
    }));
    problem = validate(draft, lab, rooms);
    if (problem) return;
    busy = true;
    const body = {
      ...draft,
      section_code: draft.section_code.trim(),
      cohort_year: draft.cohort_year ?? null,
      is_cross_enrollment_allowed:
        draft.program_track === "STANDARD" && draft.is_cross_enrollment_allowed,
    };
    try {
      if (id && !Number.isSafeInteger(Number(id)))
        throw new Error("Section ID is outside the supported range.");
      const response = id
        ? await api.PUT("/api/academic/sections/{id}", {
            params: { path: { id: Number(id) } },
            body,
          })
        : await api.POST("/api/academic/sections", { body });
      const saved = result(response, "Could not save the section. Check for booking conflicts.");
      onsaved(saved.id, body);
    } catch (e) {
      problem = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<Editor
  wide
  title={id ? (course?.code ?? "Course") + " section" : "New section"}
  description={lab
    ? "Theory and practice meetings share one enrollment and capacity."
    : "Choose a course, meeting room and teaching staff."}
  submit="Save section"
  {onclose}
  onsave={save}
  {busy}
  error={problem}
>
  <div class="grid gap-3 sm:grid-cols-4">
    <div class="sm:col-span-2">
      <div class="flex justify-between">
        <label for={listId + "-course"}>Course</label>
        {#if !id}
          <button class={action} type="button" onclick={() => (creatingCourse = true)}>
            New course
          </button>
        {/if}
      </div>
      <select
        required
        class={field}
        disabled={!!id}
        id={listId + "-course"}
        value={draft.course_id}
        onchange={(e) => chooseCourse(e.currentTarget.value)}
      >
        <option value="" disabled>Choose a course</option>
        {#each courses as c}<option value={c.id}>{c.code} · {c.name}</option>{/each}
      </select>
    </div>
    <label>
      Semester
      <select required class={field} disabled={!!id} bind:value={draft.term_id}>
        {#each semesters as t}<option value={t.id}>{t.name || t.code}</option>{/each}
      </select>
    </label>
    <label>
      Section code
      <input class={field} required maxlength="30" bind:value={draft.section_code} />
    </label>
    <label>
      Track
      <select class={field} bind:value={draft.program_track}>
        {#each Object.entries(tracks) as [value, name]}<option {value}>{name}</option>{/each}
      </select>
    </label>
    <label>
      Cohort
      <input
        class={field}
        type="number"
        min="2000"
        max="2100"
        placeholder="All cohorts"
        bind:value={draft.cohort_year}
      />
    </label>
    <label>
      Capacity
      <input
        class={field}
        type="number"
        min="1"
        max="2147483647"
        required
        bind:value={draft.capacity}
      />
    </label>
    <label>
      Publication
      <select class={field} bind:value={draft.publication_status}>
        <option value="PUBLISHED">Published</option>
        <option value="DRAFT">Draft</option>
        <option value="CLOSED">Closed</option>
      </select>
    </label>
  </div>
  {#if draft.program_track === "STANDARD"}<label>
      <input type="checkbox" class="mr-2" bind:checked={draft.is_cross_enrollment_allowed} />
      Allow cross-registration by petition
    </label>{/if}
  <section class="space-y-3 border-t border-slate-200 pt-3">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h3 class="font-semibold">Meetings</h3>
      <div class="flex gap-2">
        <button
          class={secondary}
          type="button"
          onclick={() => draft.schedules.push(meeting("THEORY"))}
        >
          Add theory
        </button>
        {#if lab}<button
            class={secondary}
            type="button"
            onclick={() => draft.schedules.push(meeting("PRACTICE"))}
          >
            Add practice
          </button>{/if}
      </div>
    </div>
    {#each draft.schedules as m, i}
      <div class="grid grid-cols-2 items-end gap-2 sm:grid-cols-[5rem_1fr_5rem_5rem_2fr_auto]">
        <span class="self-center font-medium">
          {m.session_type === "THEORY" ? "Theory" : "Practice"}
        </span>
        <label>
          Day
          <select class={field} bind:value={m.day_of_week}>
            {#each Object.entries(DAY_NAMES) as [value, label]}<option value={Number(value)}>
                {label}
              </option>{/each}
          </select>
        </label>
        <label>
          First period
          <input
            class={field}
            required
            type="number"
            min="1"
            max="12"
            bind:value={m.start_period}
          />
        </label>
        <label>
          Last period
          <input class={field} required type="number" min="1" max="12" bind:value={m.end_period} />
        </label>
        <label class="min-w-0">
          Room and campus
          <select class={field} required bind:value={m.classroom_id}>
            <option disabled value="">Choose a room</option>
            {#each rooms as r}
              {#if m.session_type === "THEORY" || r.room_type === "COMPUTER_LAB" || m.classroom_id === r.id}
                <option value={r.id} disabled={r.room_capacity < draft.capacity}>
                  {r.room_code} · {r.building} · {CAMPUS_LABELS[r.campus]} · {r.room_capacity} seats{r.room_capacity <
                  draft.capacity
                    ? " (too small)"
                    : ""}
                </option>
              {/if}
            {/each}
          </select>
          {#if rooms.some((r) => r.id === m.classroom_id && r.room_capacity < draft.capacity)}
            <span class="text-xs text-red-700">Choose a larger room or reduce capacity.</span>
          {/if}
        </label>
        <button type="button" class={action + " h-10"} onclick={() => draft.schedules.splice(i, 1)}>
          Remove
        </button>
      </div>
    {/each}
  </section>
  <section class="space-y-2 border-t border-slate-200 pt-3">
    <div class="flex items-center justify-between">
      <h3 class="font-semibold">Teaching staff</h3>
      <button
        type="button"
        disabled={staff.length >= 20}
        class={secondary}
        onclick={() => staff.push({ lecturer_id: "", role: "TA", query: "" })}
      >
        Add lecturer
      </button>
    </div>
    <div class="flex flex-wrap items-center justify-between gap-2">
      <p class="text-xs text-[#526174]">
        Search by name or institutional ID. Choose exactly one primary lecturer.
      </p>
      <button type="button" class={action} disabled={loading} onclick={loadLecturers}>
        {loading ? "Loading lecturers…" : "Refresh lecturers"}
      </button>
    </div>
    {#if directoryError}
      <p role="alert" class="text-red-800">{directoryError} Refresh lecturers to try again.</p>
    {:else if !loading && !people.length}
      <p role="status">
        No active lecturers found. Newly created accounts may take a moment to appear.
      </p>
    {/if}
    <datalist id={listId}>
      {#each people as lecturer (lecturer.id)}
        <option value={lecturer.institutional_id}>{lecturer.full_name} · #{lecturer.id}</option>
      {/each}
    </datalist>
    {#each staff as person, i (person)}
      {@const lecturer = selected[i]}
      {@const previous = assignments.find((a) => a.id === person.lecturer_id)}
      <div class="grid grid-cols-2 items-end gap-2 sm:grid-cols-[1fr_1fr_1fr_auto]">
        <label>
          Lecturer
          <input
            class={field}
            required
            list={listId}
            placeholder={previous && !lecturer
              ? previous.full_name + " · #" + previous.id
              : "Name or institutional ID"}
            autocomplete="off"
            disabled={loading || !!directoryError}
            value={person.query ?? lecturer?.institutional_id ?? ""}
            oninput={(e) => (person.query = e.currentTarget.value)}
          />
        </label>
        <span class="self-center text-xs wrap-anywhere">
          {#if lecturer}{lecturer.full_name} · {lecturer.institutional_id} · #{lecturer.id}
          {:else if !loading && !directoryError && previous && !people.some((p) => p.id === previous.id)}
            <span class="text-red-800">
              {previous.full_name} · #{previous.id} is unavailable. Select an active replacement.
            </span>
          {:else if !loading && !directoryError && (person.query || person.lecturer_id)}
            <span class="text-red-800">Select a matching active lecturer.</span>
          {/if}
        </span>
        <label>
          Role
          <select class={field} bind:value={person.role}>
            <option value="PRIMARY">Primary lecturer</option>
            <option value="CO_LECTURER">Co-lecturer</option>
            <option value="TA">Teaching assistant</option>
          </select>
        </label>
        <button type="button" class={action + " h-10"} onclick={() => staff.splice(i, 1)}>
          Remove
        </button>
      </div>
    {/each}
  </section>
  {#if creatingCourse}
    <CourseEditor
      onclose={() => (creatingCourse = false)}
      onsaved={(created) => {
        oncourse(created);
        chooseCourse(created.id, created.has_lab);
        problem = "";
        creatingCourse = false;
      }}
    />
  {/if}
</Editor>
