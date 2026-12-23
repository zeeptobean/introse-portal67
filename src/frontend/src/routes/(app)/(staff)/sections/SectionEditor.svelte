<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { api } from "#lib/api/client";
  import CourseEditor from "./CourseEditor.svelte";
  import Editor from "../Editor.svelte";
  import { field, action, secondary, message, tracks, result, type Schemas } from "../staff";
  import { findLecturer, meeting, meetingsForCourse, validate, type Setup } from "./setup";
  import { roomOptions } from "./rooms";
  import { ROOM_TYPES } from "./classrooms/classrooms";
  import { DAY_NAMES, CAMPUS_LABELS } from "../../register/registration";
  let {
    sections,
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
    sections: Schemas["Section"][];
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
    draft.schedules = meetingsForCourse(draft.schedules, !!hasLab);
  }
  const choices = $derived(draft.schedules.map((m) => roomOptions(rooms, sections, draft, m, id)));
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
    if (
      sections.some(
        (s) =>
          s.id !== id &&
          s.term.id === draft.term_id &&
          s.course.id === draft.course_id &&
          s.section_code === draft.section_code.trim(),
      )
    ) {
      problem =
        "This course already has a section with that code this semester. Choose a different section code.";
      return;
    }
    const invalid = choices.find((c) => c.selected?.reason)?.selected;
    if (invalid) {
      problem = invalid.room.room_code + " · " + invalid.reason + ". Choose another room or time.";
      return;
    }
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
      if (response.response.status === 409) {
        problem =
          "Check the section code, room and lecturer bookings. Another section may have been saved since you opened this form.";
        return;
      }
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
      Cohort (entry year)
      <input
        aria-describedby={listId + "-cohort"}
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
  <p class="text-xs text-slate-600" id={listId + "-cohort"}>
    Enter the year students started university, such as 2024. Leave this blank to allow all entry
    years.
  </p>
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
    <p class="text-xs text-slate-600">
      Choose a day and periods to see rooms that fit the section. Availability is checked again when
      you save.
    </p>
    {#each draft.schedules as m, i (m)}
      {@const choice = choices[i]}
      {@const suggestion = choice.available[0]?.room}
      <div class="rounded-lg border border-slate-200 bg-slate-50 p-3">
        <div
          class="grid grid-cols-2 items-end gap-2 md:grid-cols-[4rem_6rem_5rem_5rem_minmax(0,1fr)_auto]"
        >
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
            <input
              class={field}
              required
              type="number"
              min="1"
              max="12"
              bind:value={m.end_period}
            />
          </label>
          <label class="min-w-0">
            Room and campus
            <select class={field} required disabled={!!choice.conflict} bind:value={m.classroom_id}>
              <option disabled value="">Choose a room</option>
              {#each choice.options as option (option.room.id)}
                {@const r = option.room}
                <option value={r.id} disabled={!!option.reason}>
                  {r.room_code} · {CAMPUS_LABELS[r.campus]} · {ROOM_TYPES[r.room_type] ??
                    r.room_type} · {r.room_capacity} seats{option.reason
                    ? " · " + option.reason
                    : ""}
                </option>
              {/each}
            </select>
          </label>
          <button
            type="button"
            class={action + " h-10"}
            onclick={() => draft.schedules.splice(i, 1)}
          >
            Remove
          </button>
        </div>
        <div
          class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-slate-600"
          role="status"
        >
          {#if !choice.conflict && choice.selected?.reason}
            <span class="font-medium text-red-800">
              {choice.selected.room.room_code} · {choice.selected.reason}
            </span>
          {/if}
          {#if choice.conflict}
            <span class="font-medium text-red-800">
              Overlaps another meeting in this section ({DAY_NAMES[choice.conflict.day_of_week]}
              P{choice.conflict.start_period}–{choice.conflict.end_period}). Change the day or
              periods to choose a room.
            </span>
          {:else if !suggestion}
            <span>No suitable room. Try a different time or capacity.</span>
          {:else}
            <span>
              {choice.available.length}
              {choice.available.length === 1 ? "room fits" : "rooms fit"}
            </span>
            {#if !choice.selected || choice.selected.reason}
              <button type="button" class={action} onclick={() => (m.classroom_id = suggestion.id)}>
                Use {suggestion.room_code} · {CAMPUS_LABELS[suggestion.campus]} · {suggestion.room_capacity}
                seats
              </button>
            {:else}
              <span class="font-medium text-emerald-800">
                {choice.selected.room.room_code} · {CAMPUS_LABELS[choice.selected.room.campus]} · {choice
                  .selected.room.room_capacity} seats
              </span>
            {/if}
          {/if}
        </div>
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
