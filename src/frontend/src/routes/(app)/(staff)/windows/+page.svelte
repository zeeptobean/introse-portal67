<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import { terms } from "#lib/academics/data";
  import { action, field, tracks, message, result, displayTime, type Schemas } from "../staff";
  import StaffPage from "../StaffPage.svelte";
  import Records from "../Records.svelte";
  import Editor from "../Editor.svelte";
  import { dates, campusTime, keyOf, labels, type Period } from "./windows";
  let list = $state<Period[]>([]);
  let semesters = $state<Schemas["Term"][]>([]);
  let loading = $state(true),
    error = $state(""),
    success = $state(""),
    busy = $state(false),
    problem = $state("");
  let mode = $state<"new" | "edit" | "suspend" | "open" | "close" | null>(null);
  let selected = $state<Period>();
  let term = $state(""),
    track = $state<Period["program_track"]>("STANDARD"),
    cohort = $state<number>();
  let opens = $state(""),
    closes = $state(""),
    deadline = $state(""),
    status = $state<Period["status"]>("SCHEDULED");
  let highlight = $state("");
  const names = $derived(new Map(semesters.map((t) => [t.id, t.name || t.code])));
  const editing = $derived(mode === "new" || mode === "edit");
  const titles = {
    new: "New registration window",
    edit: "Edit registration window",
    suspend: "Suspend this window?",
    open: "Open this window?",
    close: "Close this window?",
  };
  const buttons = {
    new: "Save window",
    edit: "Save window",
    suspend: "Suspend window",
    open: "Open window",
    close: "Close window",
  };
  async function load() {
    loading = true;
    error = "";
    try {
      const [t, w] = await Promise.all([terms(), api.GET("/api/registration/windows")]);
      semesters = t;
      list = result(w, "Could not load registration periods.");
    } catch {
      error = "Could not load registration periods and semesters.";
    } finally {
      loading = false;
    }
  }
  onMount(() => {
    void load();
  });
  function show(next: NonNullable<typeof mode>, row?: Period) {
    problem = "";
    success = "";
    selected = row;
    term = row?.term_id ?? semesters[0]?.id ?? "";
    track = row?.program_track ?? "STANDARD";
    cohort = row?.cohort_year;
    opens = row ? campusTime(row.opens_at) : "";
    closes = row ? campusTime(row.closes_at) : "";
    deadline = row ? campusTime(row.drop_deadline) : "";
    status = row?.status ?? "SCHEDULED";
    mode = next;
  }
  async function save() {
    if (!mode || busy || !cohort) return;
    busy = true;
    problem = "";
    try {
      let body: Period;
      if (mode === "new" || mode === "edit") {
        body = {
          term_id: term,
          program_track: track,
          cohort_year: cohort,
          status,
          version: selected?.version ?? 0,
          ...dates(opens, closes, deadline),
        };
        if (!selected && list.some((row) => keyOf(row) === keyOf(body)))
          throw new Error(
            "This audience already has a window for the semester. Edit that window instead.",
          );
      } else {
        if (!selected) return;
        const transitions = { open: "OPEN", suspend: "SUSPENDED", close: "CLOSED" } as const;
        body = { ...selected, status: transitions[mode] };
      }
      const response = await api.PUT("/api/registration/windows", { body });
      if (response.response.status === 409) {
        mode = null;
        error = "This window changed. Reload the latest version before trying again.";
        return;
      }
      const saved = result(response, "Could not save the registration period.");
      highlight = keyOf(saved);
      list = [saved, ...list.filter((row) => keyOf(row) !== highlight)];
      success =
        (names.get(saved.term_id) ?? saved.term_id) +
        " · " +
        tracks[saved.program_track] +
        ", " +
        saved.cohort_year +
        " · " +
        labels[saved.status] +
        ".";
      mode = null;
    } catch (e) {
      problem = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<StaffPage
  title="Registration periods"
  description="Each window targets a track, cohort and date range."
  create="New window"
  {loading}
  {error}
  {success}
  retry={load}
  onclick={() => show("new")}
  disabled={!semesters.length}
>
  {#if !semesters.length}<p class="mb-4">A semester is required before creating a window.</p>{/if}
  <Records
    headings={["Window", "Audience", "Opens", "Closes", "Status", "Actions"]}
    empty={list.length ? "" : "No registration windows yet."}
  >
    {#each list as row (keyOf(row))}
      <tr class:bg-emerald-50={highlight === keyOf(row)}>
        <td class="font-medium">{names.get(row.term_id) ?? row.term_id}</td>
        <td>{tracks[row.program_track]}, cohort {row.cohort_year}</td>
        <td>{displayTime(row.opens_at)}</td>
        <td>
          {displayTime(row.closes_at)}
          <span class="block text-xs text-slate-600">Drop by {displayTime(row.drop_deadline)}</span>
        </td>
        <td>
          <span
            class="rounded-full px-2.5 py-1 text-xs font-medium"
            class:bg-blue-50={row.status === "SCHEDULED"}
            class:bg-emerald-100={row.status === "OPEN"}
            class:bg-amber-100={row.status === "SUSPENDED"}
            class:bg-slate-100={row.status === "CLOSED"}
          >
            {labels[row.status]}
          </span>
        </td>
        <td>
          <div class="flex flex-wrap gap-3">
            {#if row.status === "OPEN"}<button class={action} onclick={() => show("suspend", row)}>
                Suspend
              </button>
            {:else}<button class={action} onclick={() => show("open", row)}>
                {row.status === "SUSPENDED" ? "Resume" : "Open"}
              </button>{/if}
            <button class={action} onclick={() => show("edit", row)}>Edit</button>
            {#if row.status !== "CLOSED"}<button class={action} onclick={() => show("close", row)}>
                Close
              </button>{/if}
          </div>
        </td>
      </tr>
    {/each}
  </Records>
  <p class="mt-3 text-xs text-slate-600">
    All times are in Vietnam (UTC+7). Scheduled windows need to be opened by staff. Access also
    requires the current time to be inside the window.
  </p>
</StaffPage>
{#if mode}
  <Editor
    title={titles[mode]}
    description={editing
      ? "Check the audience and dates before saving. Times are in Vietnam (UTC+7)."
      : (names.get(term) ?? term) + " · " + tracks[track] + ", cohort " + cohort}
    submit={buttons[mode]}
    danger={mode === "suspend" || mode === "close"}
    {busy}
    error={problem}
    onclose={() => (mode = null)}
    onsave={save}
  >
    {#if editing}
      <div class="grid gap-4 sm:grid-cols-2">
        <label>
          Semester
          <select class={field} required disabled={!!selected} bind:value={term}>
            {#each semesters as t}<option value={t.id}>{t.name || t.code}</option>{/each}
          </select>
        </label>
        <label>
          Track
          <select class={field} disabled={!!selected} bind:value={track}>
            {#each Object.entries(tracks) as [id, label]}<option value={id}>{label}</option>{/each}
          </select>
        </label>
        <label>
          Cohort
          <input
            class={field}
            type="number"
            min="2000"
            max="2100"
            required
            disabled={!!selected}
            bind:value={cohort}
          />
        </label>
        <label>
          Status
          <select
            class={field}
            bind:value={status}
            disabled={!!selected && (selected.status === "OPEN" || selected.status === "SUSPENDED")}
          >
            {#each Object.entries(labels) as [id, label]}{#if id === "SCHEDULED" || id === "OPEN" || id === selected?.status}<option
                  value={id}
                >
                  {label}
                </option>{/if}{/each}
          </select>
        </label>
        <label>
          Opens
          <input class={field} type="datetime-local" required bind:value={opens} />
        </label>
        <label>
          Closes
          <input class={field} type="datetime-local" required bind:value={closes} />
        </label>
        <label>
          Drop deadline
          <input class={field} type="datetime-local" bind:value={deadline} />
          <span class="mt-1 block text-xs text-slate-600">
            Leave blank to use the closing time.
          </span>
        </label>
      </div>
    {:else if mode === "open" && selected}
      <p>
        Students in this audience can register between {displayTime(selected.opens_at)} and {displayTime(
          selected.closes_at,
        )}.
      </p>
    {:else}
      <p class="font-semibold">Students lose add and drop access immediately.</p>
      <p>Existing registrations stay. You can open the window again later.</p>
    {/if}
  </Editor>
{/if}
