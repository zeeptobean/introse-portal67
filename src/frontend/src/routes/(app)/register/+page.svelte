<script lang="ts">
  import { api, withAuth } from "#lib/api/client";
  import SectionPickerModal from "./SectionPickerModal.svelte";
  import PlannerPanel from "./PlannerPanel.svelte";
  import type {
    CourseGroup,
    Enrollment,
    PlannerDraft,
    Section,
    Term,
    TimetableEntry,
  } from "./registration";
  import { CAMPUS_LABELS, courseDot, groupByCourse, sleep, scheduleSummary } from "./registration";

  let { data } = $props();
  const user = $derived(data.user);

  let tab = $state<"catalog" | "mine" | "planner">("catalog");
  let term = $state<Term | undefined>();
  let sections = $state<Section[]>([]);
  let enrollments = $state<Enrollment[]>([]);
  let timetable = $state<TimetableEntry[]>([]);
  let drafts = $state<PlannerDraft[]>([]);

  let loading = $state(true);
  let catalogError = $state<string | null>(null);
  let busy = $state(false);
  let notice = $state<{ kind: "ok" | "err"; text: string } | null>(null);

  let q = $state("");
  let kindFilter = $state<"all" | "course" | "specialized_topic">("all");
  let campusFilter = $state("all");
  let pickerGroup = $state<CourseGroup | null>(null);

  const authHeaders = () => ({
    Authorization: `Bearer ${localStorage.getItem("access_token") ?? ""}`,
  });

  const windowState = $derived.by<"open" | "closed" | "unknown">(() => {
    if (!term) return "unknown";
    const now = Date.now();
    return now >= Date.parse(term.registration_opens_at) &&
      now < Date.parse(term.registration_closes_at)
      ? "open"
      : "closed";
  });

  const subtitle = $derived.by(() => {
    if (!term) return "Loading term…";
    const track = user?.program_track ? user.program_track.toLowerCase() : "standard";
    const cohort = user?.cohort ? `, cohort ${user.cohort}` : "";
    const close = new Date(term.registration_closes_at).toLocaleString("en-GB", {
      day: "numeric",
      month: "short",
      hour: "2-digit",
      minute: "2-digit",
    });
    return `${term.code} ${term.name}, ${track} track${cohort}. ${windowState === "open" ? `Open until ${close}.` : "Closed."}`;
  });

  const filtered = $derived(
    sections.filter((s) => {
      const text = `${s.course.code} ${s.course.name}`.toLowerCase();
      return (
        (q.trim() === "" || text.includes(q.trim().toLowerCase())) &&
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

  async function loadMine() {
    if (!term) return;
    const query = { term_id: Number(term.id) };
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
    if (enRes.response.ok && enRes.data) enrollments = enRes.data;
    if (ttRes.response.ok && ttRes.data) timetable = ttRes.data;
    if (draftRes.response.ok && draftRes.data) drafts = draftRes.data;
  }

  async function loadAll() {
    loading = true;
    catalogError = null;
    const res = await api.GET("/api/academic/terms", {
      fetch: withAuth(fetch),
      headers: authHeaders(),
    });
    if (res.response.ok && res.data?.length) {
      const sorted = [...res.data].sort((a, b) => a.starts_on.localeCompare(b.starts_on));
      const now = Date.now();
      term =
        sorted.find(
          (t) =>
            now >= Date.parse(t.registration_opens_at) &&
            now < Date.parse(t.registration_closes_at),
        ) ?? sorted[sorted.length - 1];
      await Promise.all([loadSections(), loadMine()]);
    } else {
      catalogError = "Could not determine the current term.";
    }
    loading = false;
  }

  $effect(() => {
    void loadAll();
  });

  async function registerSections(picks: Section[]) {
    if (busy) return;
    busy = true;
    const problems: string[] = [];
    for (const s of picks) {
      try {
        const res = await api.POST("/api/registration/sections/register", {
          fetch: withAuth(fetch),
          headers: authHeaders(),
          body: { section_id: String(s.id), idempotency_key: crypto.randomUUID() },
        });
        if (!res.response.ok || !res.data) {
          problems.push(
            `${s.course.code} ${s.section_code}: ${res.error?.error ?? "request failed"}`,
          );
          continue;
        }
        let op = res.data;
        let tries = 0;
        while (op.status === "PENDING" && tries++ < 15) {
          await sleep(700);
          const poll = await api.GET("/api/registration/operations/{id}", {
            fetch: withAuth(fetch),
            headers: authHeaders(),
            params: { path: { id: op.operation_id } },
          });
          if (!poll.response.ok || !poll.data) break;
          op = poll.data;
        }
        if (op.status === "REJECTED")
          problems.push(`${s.course.code} ${s.section_code}: ${op.error_code ?? "refused"}`);
      } catch {
        problems.push(`${s.course.code}: network error, retry is safe (a new key is used).`);
      }
    }
    await Promise.all([loadSections(), loadMine()]);
    busy = false;
    pickerGroup = null;
    if (problems.length) flash("err", problems.join(" "));
    else flash("ok", "Enrollment confirmed.");
  }

  async function drop(enrollment: Enrollment) {
    if (!confirm(`Drop ${enrollment.course.code} ${enrollment.section_code}?`)) return;
    busy = true;
    const res = await api.DELETE("/api/registration/sections/{id}", {
      fetch: withAuth(fetch),
      headers: authHeaders(),
      params: {
        path: { id: String(enrollment.section_id) },
        header: { "Idempotency-Key": crypto.randomUUID() },
      },
    });
    busy = false;
    if (res.response.ok) {
      flash("ok", "Dropped. The seat was released.");
      await Promise.all([loadSections(), loadMine()]);
    } else {
      flash("err", res.error?.error ?? "Could not drop the enrollment.");
    }
  }

  const tabs = [
    ["catalog", "Available courses"],
    ["mine", "My registrations"],
    ["planner", "Trial planner"],
  ] as const;
</script>

<svelte:head><title>Registration | Portal67</title></svelte:head>

<div class="mb-4">
  <h1 class="text-2xl font-bold tracking-tight text-brand-950">Course registration</h1>
  <p class="mt-0.5 text-sm text-slate-600">{subtitle}</p>
</div>

{#if notice}
  <div
    class="mb-4 rounded border px-4 py-3 text-sm {notice.kind === 'ok'
      ? 'border-emerald-300 bg-emerald-50 text-emerald-900'
      : 'border-red-300 bg-red-50 text-red-900'}"
  >
    {notice.text}
    <button onclick={() => (notice = null)} class="ml-2 font-semibold underline">Dismiss</button>
  </div>
{/if}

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
  {#if tab === "catalog"}
    {#if catalogError && !loading}
      <div
        class="flex items-center justify-between rounded border border-red-300 bg-red-50 px-4 py-3"
      >
        <div class="text-sm text-red-900">
          <p class="font-bold">The course catalog could not load</p>
          <p>Your existing registrations are safe. Try again in a few minutes.</p>
        </div>
        <button
          onclick={loadAll}
          class="rounded border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:bg-slate-50"
        >
          Try again
        </button>
      </div>
    {:else if windowState === "closed"}
      <div
        class="flex items-center justify-between rounded border border-amber-300 bg-amber-50 px-4 py-3"
      >
        <div class="text-sm text-amber-900">
          <p class="font-bold">Registration is suspended</p>
          <p>You cannot add or drop courses right now. Existing registrations are unchanged.</p>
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
      <div class="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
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
                    <span class="rounded bg-red-50 px-3 py-1.5 text-xs font-semibold text-red-700">
                      Full
                    </span>
                  {:else}
                    <button
                      onclick={() => (pickerGroup = group)}
                      disabled={windowState !== "open" || busy}
                      class="font-medium text-blue-800 hover:underline disabled:opacity-50"
                    >
                      {group.practice.length ? "Choose sections" : "Choose section"}
                    </button>
                  {/if}
                </td>
              </tr>
            {:else}
              <tr><td colspan="5" class="px-4 py-6 text-center text-slate-500">No results</td></tr>
            {/each}
          </tbody>
        </table>
      </div>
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
            {@const en = group.items[0]}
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
                {#if en && !en.graded && windowState === "open"}
                  <button
                    onclick={() => drop(en)}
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
  {:else}
    <PlannerPanel
      {sections}
      {timetable}
      {drafts}
      termId={term?.id}
      locked={windowState !== "open"}
      {busy}
      onRegister={registerSections}
      onChanged={loadMine}
    />
  {/if}
</div>

{#if pickerGroup}
  <SectionPickerModal
    group={pickerGroup}
    {timetable}
    onCancel={() => (pickerGroup = null)}
    onConfirm={registerSections}
  />
{/if}
