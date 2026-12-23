<script lang="ts">
  import { uuid } from "#lib/uuid";
  import Panel from "#lib/Panel.svelte";
  import Editor from "../(staff)/Editor.svelte";
  import { primary, secondary } from "../(staff)/staff";
  import { onMount } from "svelte";
  import { api, withAuth } from "#lib/api/client";
  import ProjectCatalog from "./ProjectCatalog.svelte";
  import { canRegister, type Petition } from "./petitions";
  import SectionPickerModal from "./SectionPickerModal.svelte";
  import PlannerPanel from "./PlannerPanel.svelte";
  import AutoSchedulePanel from "./AutoSchedulePanel.svelte";
  import type {
    CourseGroup,
    Enrollment,
    PlannerDraft,
    Section,
    Term,
    TimetableEntry,
  } from "./registration";
  import { CAMPUS_LABELS, courseDot, groupByCourse } from "./registration";

  import { settleEnrollment, type EnrollmentAttempt } from "./enrollment";
  import type { components } from "#lib/api";

  let { data } = $props();
  const user = $derived(data.user);

  const project = $derived(user?.program_track === "PROJECT_BASED");
  let petitions = $state<Petition[]>();
  let checking = $state(false),
    petitionError = $state("");
  let availableTerms = $state<Term[]>([]);
  async function loadPetitions() {
    if (!project || checking) return;
    checking = true;
    petitionError = "";
    petitions = undefined;
    try {
      const res = await api.GET("/api/registration/petitions/mine");
      if (!res.data) throw new Error();
      petitions = res.data;
    } catch {
      petitionError =
        "Could not check your petitions. Refresh petitions before choosing a standard section.";
    } finally {
      checking = false;
    }
  }
  function choose(group: CourseGroup) {
    if (!project) {
      pickerGroup = group;
      return;
    }
    const allowed = group.sections.filter((section) => canRegister(section, petitions));
    if (allowed.length) {
      pickerGroup = groupByCourse(allowed)[0];
      return;
    }
    tab = "catalog";
    flash("err", "Check the section’s petition status before registering.");
  }

  let tab = $state<"catalog" | "mine" | "planner" | "auto">("catalog");
  let term = $state<Term | undefined>();
  let sections = $state<Section[]>([]);
  let enrollments = $state<Enrollment[]>([]);
  let timetable = $state<TimetableEntry[]>([]);
  let timetableError = $state("");
  let plannerError = $state("");
  let drafts = $state<PlannerDraft[]>([]);

  let loading = $state(true);
  let catalogError = $state<string | null>(null);
  let busy = $state(false);
  let notice = $state<{ kind: "ok" | "err"; text: string } | null>(null);

  let q = $state("");
  let kindFilter = $state<"all" | "course" | "specialized_topic">("all");
  let departments = $state<{ id: string; department_name: string }[]>([]);
  let departmentFilter = $state("all");
  let campusFilter = $state("all");
  let pickerGroup = $state<CourseGroup | null>(null);

  const authHeaders = () => ({
    Authorization: `Bearer ${localStorage.getItem("access_token") ?? ""}`,
  });

  let activeWindow = $state<components["schemas"]["RegistrationWindow"]>();
  let now = $state(Date.now());
  $effect(() => {
    const timer = setInterval(() => (now = Date.now()), 1000);
    return () => clearInterval(timer);
  });
  const started = $derived(
    activeWindow?.status === "OPEN" && now >= Date.parse(activeWindow.opens_at),
  );
  const canAdd = $derived(started && activeWindow && now < Date.parse(activeWindow.closes_at));
  const canDrop = $derived(started && activeWindow && now < Date.parse(activeWindow.drop_deadline));

  const subtitle = $derived.by(() => {
    if (!term) return "Loading term…";
    const track = project ? "Đề án" : "standard";
    const cohort = user?.cohort ? `, cohort ${user.cohort}` : "";
    if (!activeWindow)
      return term.code + " · " + track + " track · No registration window for this cohort.";
    const close = new Date(activeWindow.closes_at).toLocaleString("en-GB", {
      timeZone: "Asia/Ho_Chi_Minh",
      day: "numeric",
      month: "short",
      hour: "2-digit",
      minute: "2-digit",
    });
    return `${term.code} ${term.name}, ${track} track${cohort}. ${canAdd ? `Open until ${close}.` : "Closed."}`;
  });

  const filtered = $derived(
    sections.filter((s) => {
      const text = `${s.course.code} ${s.course.name}`.toLowerCase();
      return (
        (q.trim() === "" || text.includes(q.trim().toLowerCase())) &&
        (departmentFilter === "all" || s.department_id === departmentFilter) &&
        (kindFilter === "all" || s.course.kind === kindFilter) &&
        (campusFilter === "all" || s.schedules.some((sc) => sc.classroom.campus === campusFilter))
      );
    }),
  );
  const groups = $derived(groupByCourse(filtered));

  const myGroups = $derived.by(() => {
    const map = new Map<
      string,
      { code: string; name: string; credits: number; items: Enrollment[] }
    >();
    for (const en of enrollments) {
      const key = String(en.course.id);
      map.set(key, {
        code: en.course.code,
        name: en.course.name,
        credits: en.course.credits,
        items: [...(map.get(key)?.items ?? []), en],
      });
    }
    return [...map.values()];
  });
  const enrolledCredits = $derived(
    enrollments
      .filter((e) => e.status === "enrolled")
      .reduce((sum, e) => sum + e.course.credits, 0),
  );

  function flash(kind: "ok" | "err", text: string) {
    notice = { kind, text };
    setTimeout(() => {
      if (notice?.text === text) notice = null;
    }, 7000);
  }

  async function loadSections() {
    if (!term) return;
    const res = await api.GET("/api/registration/sections", {
      fetch: withAuth(fetch),
      headers: authHeaders(),
      params: { query: { term_id: Number(term.id) } },
    });
    if (res.response.ok && res.data) {
      sections = res.data;
      catalogError = null;
    } else catalogError = res.error?.error ?? "The catalog request failed.";
  }

  let mineRequestId = 0;

  async function loadMine() {
    if (!term) return;
    const requestId = ++mineRequestId;
    const requestTermId = term.id;
    const query = { term_id: Number(requestTermId) };
    const [enRes, ttRes, draftRes] = await Promise.all([
      api.GET("/api/registration/me/enrollments", {
        fetch: withAuth(fetch),
        headers: authHeaders(),
        params: { query },
      }),
      api.GET("/api/registration/me/timetable", {
        fetch: withAuth(fetch),
        headers: authHeaders(),
        params: { query },
      }),
      api.GET("/api/registration/planner/mine", {
        fetch: withAuth(fetch),
        headers: authHeaders(),
        params: { query },
      }),
    ]);
    if (requestId !== mineRequestId || term?.id !== requestTermId) return;
    if (enRes.response.ok && enRes.data) enrollments = enRes.data;
    timetableError = "";
    if (ttRes.response.ok && ttRes.data) timetable = ttRes.data;
    else timetableError = "Could not load your current timetable.";
    plannerError = "";
    if (draftRes.response.ok && draftRes.data) drafts = draftRes.data;
    else plannerError = "Could not load saved plans.";
  }

  async function loadAll(preferred?: string) {
    mineRequestId++;
    loading = true;
    catalogError = null;
    if (preferred) tab = "catalog";
    activeWindow = undefined;
    sections = [];
    enrollments = [];
    drafts = [];
    plannerError = "";
    timetableError = "";
    timetable = [];
    try {
      const [terms, windows] = await Promise.all([
        api.GET("/api/academic/terms"),
        api.GET("/api/registration/windows"),
      ]);
      if (!terms.data?.length || !windows.data) {
        catalogError = "Could not load the registration period.";
        return;
      }
      const time = Date.now();
      const current = windows.data.find(
        (w) =>
          w.status === "OPEN" &&
          Date.parse(w.opens_at) <= time &&
          time < Math.max(Date.parse(w.closes_at), Date.parse(w.drop_deadline)),
      );
      const sorted = [...terms.data].sort((a, b) => b.starts_on.localeCompare(a.starts_on));
      availableTerms = sorted;
      term =
        sorted.find((t) => t.id === preferred) ??
        sorted.find((t) => t.id === current?.term_id) ??
        sorted.find(
          (t) =>
            time >= Date.parse(t.registration_opens_at) &&
            time < Date.parse(t.registration_closes_at),
        ) ??
        sorted[0];
      activeWindow = windows.data.find((w) => w.term_id === term?.id);
      await Promise.all([loadSections(), loadMine()]);
    } catch {
      catalogError = "Could not load registration data.";
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    void api
      .GET("/api/academic/departments")
      .then((r) => (departments = r.data ?? []))
      .catch(() => {
        departments = [];
      });
    void loadAll();
    void loadPetitions();
  });

  type Pending = EnrollmentAttempt & { label: string; courseId: string };
  let checkingSeat = $state<Pending>();
  let full = $state<Pending>();
  let pending = $state<Pending[]>([]);

  async function register(section: Section) {
    if (busy || !canAdd || (project && !canRegister(section, petitions))) return;
    pickerGroup = null;
    const existing = pending.find((item) => item.sectionId === section.id);
    await checkEnrollment(
      existing ?? {
        sectionId: section.id,
        courseId: section.course.id,
        key: uuid(),
        label: section.course.code + " " + section.section_code,
      },
    );
  }

  async function checkEnrollment(attempt: Pending) {
    if (busy) return;
    busy = true;
    notice = null;
    checkingSeat = attempt;
    try {
      const result = await settleEnrollment(attempt);
      pending = pending.filter((item) => item.key !== attempt.key);
      if (result.status === "unknown") {
        pending.push(attempt);
        return;
      }
      checkingSeat = undefined;
      if (result.status === "full") full = attempt;
      else if (result.status === "confirmed")
        flash("ok", attempt.label + " · Enrollment confirmed.");
      else flash("err", attempt.label + " · " + result.message);
      await Promise.all([loadSections(), loadMine()]);
    } catch {
      catalogError = "Could not reload registration data. Refresh to check your enrollments.";
    } finally {
      busy = false;
    }
  }

  let dropping = $state<Enrollment>();
  let dropKey = "";
  let dropError = $state("");
  async function drop() {
    if (!dropping || busy) return;
    if (!canDrop) {
      dropError = "The drop deadline has passed.";
      return;
    }
    busy = true;
    dropError = "";
    try {
      const res = await api.DELETE("/api/registration/sections/{id}", {
        params: {
          path: { id: String(dropping.section_id) },
          header: { "Idempotency-Key": dropKey },
        },
      });
      if (!res.response.ok || res.data?.status !== "cancelled") {
        dropError = res.error?.error ?? "Could not confirm the drop. Refresh your registrations.";
        return;
      }
      dropping = undefined;
      flash("ok", "Dropped. The seat was released.");
      await Promise.all([loadSections(), loadMine()]);
    } catch {
      if (dropping) dropError = "Could not confirm the drop. Refresh your registrations.";
      else catalogError = "Refresh to see the latest registrations.";
    } finally {
      busy = false;
    }
  }

  function chooseAnother(attempt: Pending) {
    full = undefined;
    tab = "catalog";
    const alternatives = sections.filter(
      (s) =>
        s.course.id === attempt.courseId && s.id !== attempt.sectionId && s.seats_available > 0,
    );
    if (alternatives.length && canAdd) choose(groupByCourse(alternatives)[0]);
    else flash("err", "No other class is currently available for this course.");
  }

  const tabs = [
    ["catalog", "Available courses"],
    ["mine", "My registrations"],
    ["planner", "Trial planner"],
    ["auto", "Auto-schedule"],
  ] as const;
</script>

<svelte:head><title>Registration | Portal67</title></svelte:head>

<div class="mb-4">
  <h1 class="text-[26px] font-semibold tracking-tight text-[#172c42]">Course registration</h1>
  <p class="mt-0.5 text-sm text-slate-600">{subtitle}</p>
  {#if project && availableTerms.length > 1}
    <label class="mt-3 flex items-center gap-3 text-sm font-medium">
      Semester
      <select
        class="min-w-0 rounded-md border border-slate-300 bg-white px-3 py-2"
        disabled={loading || busy}
        value={term?.id}
        onchange={(e) => loadAll(e.currentTarget.value)}
      >
        {#each availableTerms as t (t.id)}<option value={t.id}>{t.code} · {t.name}</option>{/each}
      </select>
    </label>
  {/if}
</div>

{#if notice}
  <div
    role="status"
    class="mb-4 rounded border px-4 py-3 text-sm {notice.kind === 'ok'
      ? 'border-emerald-300 bg-emerald-50 text-emerald-900'
      : 'border-red-300 bg-red-50 text-red-900'}"
  >
    {notice.text}
    <button onclick={() => (notice = null)} class="ml-2 font-semibold underline">Dismiss</button>
  </div>
{/if}

{#each pending as attempt (attempt.key)}
  <div
    role="status"
    class="mb-4 rounded border border-amber-300 bg-amber-50 p-4 text-sm text-amber-900"
  >
    {attempt.label} · Enrollment has not been confirmed.
    <button
      class="ml-2 font-semibold underline"
      disabled={busy || loading}
      onclick={() => checkEnrollment(attempt)}
    >
      {attempt.operationId ? "Check status" : "Retry same request"}
    </button>
  </div>
{/each}

<nav class="flex gap-6 border-b border-slate-300" aria-label="Registration sections">
  {#each tabs as [id, label] (id)}
    <button
      onclick={() => (tab = id)}
      class="border-b-2 pb-2 text-sm font-semibold {tab === id
        ? 'border-emerald-700 text-emerald-900'
        : 'border-transparent text-slate-500 hover:text-slate-800'}"
    >
      {label}
    </button>
  {/each}
</nav>

<div class="mt-5">
  {#if loading}
    <p role="status" class="text-sm text-slate-600">Loading registration data…</p>
  {:else if tab === "catalog"}
    {#if catalogError && !loading}
      <div
        class="flex items-center justify-between rounded border border-red-300 bg-red-50 px-4 py-3"
      >
        <div class="text-sm text-red-900">
          <p class="font-bold">The course catalog could not load</p>
          <p>Your existing registrations are safe. Try again in a few minutes.</p>
        </div>
        <button
          onclick={() => loadAll(term?.id)}
          class="rounded border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:bg-slate-50"
        >
          Try again
        </button>
      </div>
    {:else if !canAdd && !loading}
      <div
        class="flex items-center justify-between rounded border border-amber-300 bg-amber-50 px-4 py-3"
      >
        <div class="text-sm text-amber-900">
          <p class="font-bold">Registration is closed</p>
          <p>{canDrop ? "You can still drop courses." : "Existing registrations are unchanged."}</p>
        </div>
        <button
          onclick={() => (tab = "mine")}
          class="rounded border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:bg-slate-50"
        >
          View my registrations
        </button>
      </div>
    {/if}

    {#if !catalogError}
      <div class="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
        <label class="lg:col-span-2 text-sm">
          <span class="mb-1 block font-medium text-slate-700">Search</span>
          <input
            type="search"
            bind:value={q}
            placeholder="Machine, political, or a course code"
            class="w-full rounded border border-slate-300 px-3 py-2 text-sm"
          />
        </label>
        <label class="text-sm">
          <span class="mb-1 block font-medium text-slate-700">Campus</span>
          <select
            bind:value={campusFilter}
            class="w-full rounded border border-slate-300 px-3 py-2 text-sm"
          >
            <option value="all">All campuses</option>
            {#each Object.entries(CAMPUS_LABELS) as [value, label] (value)}<option {value}>
                {label}
              </option>{/each}
          </select>
        </label>
        <label class="text-sm">
          <span class="mb-1 block font-medium text-slate-700">Department</span>
          <select
            bind:value={departmentFilter}
            disabled={!departments.length}
            class="w-full rounded border border-slate-300 px-3 py-2 text-sm"
          >
            <option value="all">All departments</option>
            {#each departments as dep (dep.id)}<option value={dep.id}>
                {dep.department_name}
              </option>{/each}
          </select>
        </label>
        <label class="text-sm">
          <span class="mb-1 block font-medium text-slate-700">Kind</span>
          <select
            bind:value={kindFilter}
            class="w-full rounded border border-slate-300 px-3 py-2 text-sm"
          >
            <option value="all">All kinds</option>
            <option value="course">Course</option>
            <option value="specialized_topic">Specialized topic</option>
          </select>
        </label>
      </div>

      {#if project}
        <ProjectCatalog
          sections={filtered}
          {petitions}
          locked={loading || busy || !canAdd}
          onchoose={(section) => (pickerGroup = groupByCourse([section])[0])}
          onsent={(saved) =>
            (petitions = [
              saved,
              ...(petitions ?? []).filter((p) => p.section_id !== saved.section_id),
            ])}
          refresh={loadPetitions}
          loading={checking}
          error={petitionError}
        />
      {:else}
        <div class="mt-4 overflow-x-auto rounded-md border border-slate-300 bg-white">
          <table class="w-full text-left text-sm">
            <thead class="border-b border-slate-200 text-xs uppercase tracking-wide text-slate-500">
              <tr>
                <th class="px-4 py-2.5">Course</th>
                <th>Credits</th>
                <th>Meetings</th>
                <th>Seats</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {#each groups as group (group.key)}
                <tr class="border-b border-slate-100 last:border-0">
                  <td class="px-4 py-3">
                    <span
                      class="mr-2 inline-block h-2.5 w-2.5 rounded-sm {courseDot(group.code)}"
                    ></span>
                    <span class="font-semibold text-brand-950">{group.code}</span>
                    {group.name}
                  </td>
                  <td class="px-2 py-3">{group.credits}</td>
                  <td class="px-2 py-">
                    {group.practice.length ? "Theory and practice" : "Theory only"}
                  </td>
                  <td class="px-2 py-">{group.seatsAvailable} of {group.capacity}</td>
                  <td class="px-4 py-3 text-right">
                    {#if group.registered}
                      <span
                        class="rounded bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-800"
                      >
                        Registered
                      </span>
                    {:else if group.seatsAvailable <= 0}
                      <span
                        class="rounded bg-red-50 px-3 py-1.5 text-xs font-semibold text-red-700"
                      >
                        Full
                      </span>
                    {:else}
                      <button
                        onclick={() => (pickerGroup = group)}
                        disabled={!canAdd || busy}
                        class="font-medium text-blue-800 hover:underline disabled:opacity-50"
                      >
                        Choose section
                      </button>
                    {/if}
                  </td>
                </tr>
              {:else}
                <tr>
                  <td colspan="5" class="px-4 py-6 text-center text-slate-500">No results</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      {/if}
    {/if}
  {:else if tab === "mine"}
    <div class="rounded-md border border-slate-300 bg-white">
      <div class="flex items-center justify-between border-b border-slate-200 px-4 py-3">
        <h2 class="font-semibold text-brand-950">Registered this semester</h2>
        <span class="text-sm text-slate-600">{enrolledCredits} credits</span>
      </div>
      <table class="w-full text-left text-sm">
        <thead class="border-b border-slate-100 text-xs uppercase tracking-wide text-slate-500">
          <tr>
            <th class="px-4 py-2">Course</th>
            <th>Credits</th>
            <th>Classes</th>
            <th>Status</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          {#each myGroups as group (group.code)}
            {@const en = group.items.find((item) => item.status === "enrolled")}
            <tr class="border-b border-slate-100 last:border-0">
              <td class="px-4 py-3">
                <span
                  class="mr-2 inline-block h-2.5 w-2.5 rounded-sm {courseDot(group.code)}"
                ></span>
                <span class="font-semibold text-brand-950">{group.code}</span>
                {group.name}
              </td>
              <td class="px-2 py-3">{group.credits}</td>
              <td class="px-2 py-">
                {group.items.map((item) => item.section_code).join(", ")}
              </td>
              <td class="px-2 py-">
                {#each group.items as item (item.id)}
                  <span
                    class="rounded px-2 py-0.5 text-xs font-semibold {item.status === 'enrolled'
                      ? 'bg-emerald-50 text-emerald-800'
                      : 'bg-slate-100 text-slate-600'}"
                  >
                    {item.status === "enrolled" ? "Confirmed" : "Cancelled"}
                  </span>
                {/each}
              </td>
              <td class="px-4 py-3 text-right">
                {#if en && en.status === "enrolled" && !en.graded && canDrop}
                  <button
                    onclick={() => {
                      dropError = "";
                      dropKey = uuid();
                      dropping = en;
                    }}
                    disabled={busy}
                    class="font-medium text-red-700 hover:underline disabled:opacity-50"
                  >
                    Drop
                  </button>
                {/if}
              </td>
            </tr>
          {:else}
            <tr>
              <td colspan="5" class="px-4 py-6 text-center text-slate-500">
                You have no registrations for this term.
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {:else if tab === "auto"}
    {#if catalogError}
      <p role="alert" class="text-sm text-red-700">
        {catalogError}
        <button class="underline" onclick={() => loadAll()}>Retry</button>
      </p>
    {:else}
      <AutoSchedulePanel
        {sections}
        {timetable}
        {timetableError}
        onRetryTimetable={loadMine}
        canRegisterSection={(section) => !project || canRegister(section, petitions)}
        locked={!canAdd || loading}
        {busy}
        onRegister={choose}
      />
    {/if}
  {:else}
    {#if catalogError || plannerError}
      <p role="alert" class="text-sm text-red-700">
        {catalogError || plannerError}
        <button class="underline" onclick={() => loadAll()}>Retry</button>
      </p>
    {:else}
      <PlannerPanel
        {sections}
        {timetable}
        {drafts}
        termId={term?.id}
        locked={!canAdd || loading}
        {busy}
        onRegister={choose}
        onChanged={loadMine}
      />
    {/if}
  {/if}
</div>

{#if pickerGroup}
  <SectionPickerModal
    group={pickerGroup}
    {timetable}
    onCancel={() => (pickerGroup = null)}
    onConfirm={register}
  />
{/if}

{#if dropping}
  <Editor
    title={"Drop " + dropping.course.code + "?"}
    description={dropping.course.name + " · " + dropping.section_code}
    submit="Drop course"
    cancel="Keep course"
    danger
    {busy}
    error={dropError}
    onclose={() => (dropping = undefined)}
    onsave={drop}
  >
    <p>All meetings for this section will be released together.</p>
    <div class="rounded-lg border border-amber-200 bg-amber-50 p-4 text-amber-950">
      <strong>You may not get this seat back</strong>
      <p class="mt-1">
        Dropping does not create a tuition refund. Getting a seat again depends on availability.
      </p>
    </div>
  </Editor>
{/if}

{#if checkingSeat}
  {@const attempt = checkingSeat}
  <Panel
    title="Confirming your registration"
    description={attempt.label}
    onclose={() => (checkingSeat = undefined)}
  >
    <div role="status" class="rounded-lg bg-blue-50 p-4 text-blue-950">
      <strong>{busy ? "Please wait for the result" : "Registration is still unconfirmed"}</strong>
      <p class="mt-1">Do not submit again. A queued seat is not confirmed.</p>
    </div>
    <div class="mt-5 flex gap-3">
      <button class={primary} disabled={busy} onclick={() => checkEnrollment(attempt)}>
        {busy ? "Checking…" : "Check result"}
      </button>
      <button class={secondary} onclick={() => (checkingSeat = undefined)}>Close</button>
    </div>
  </Panel>
{:else if full}
  {@const attempt = full}
  <Panel
    title="This group is now full"
    description={attempt.label}
    onclose={() => (full = undefined)}
  >
    <p>No registration was created. Your other courses are unchanged.</p>
    <p class="mt-2 text-slate-600">Choose another class or check back later.</p>
    <button class={primary + " mt-5"} disabled={busy} onclick={() => chooseAnother(attempt)}>
      Choose another class
    </button>
  </Panel>
{/if}
