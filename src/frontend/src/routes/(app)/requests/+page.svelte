<script lang="ts">
  import { terms } from "#lib/academics/data";
  import { dateKey, type Term } from "#lib/academics/calendar";
  import Toast from "#lib/Toast.svelte";
  let semesters = $state<Term[]>([]);
  let semesterId = $state("");
  let confirmation = $state("");
  const semester = $derived(semesters.find((t) => t.id === semesterId));
  import Panel from "#lib/Panel.svelte";
  import RequestDetail from "./RequestDetail.svelte";
  let openId = $state<string>();
  let revising = $state(false);
  import { onMount } from "svelte";
  import EvidenceFields from "./EvidenceFields.svelte";
  import { cleanFields, formFor, type Templates } from "./forms";
  let templates = $state<Templates>([]);
  let values = $state<Record<string, string | number | undefined>>({});
  onMount(() => {
    void api
      .GET("/api/affairs/request-types")
      .then((r) => {
        if (r.data) templates = r.data;
      })
      .catch(() => {
        /* The bundled forms remain usable offline. */
      });
  });

  import { api } from "#lib/api/client";
  import { page } from "$app/state";
  import Editor from "../(staff)/Editor.svelte";
  import { field } from "../(staff)/staff";
  import { pickupStatus } from "./forms";
  import StatusBadge from "./StatusBadge.svelte";
  import { formatDateTime, apiErrorMessage } from "#lib/util";
  import {
    REQUEST_TYPES,
    REQUEST_TYPE_LABELS,
    REQUEST_STATUSES,
    STATUS_LABELS,
    type RequestStatus,
    type RequestTypeCode,
    type StudentRequest,
  } from "#lib/requests.js";
  import { attachmentsFromFiles } from "#lib/attachments.js";

  let requests = $state<StudentRequest[]>([]);
  let loading = $state(true);
  let loadError = $state("");

  let statusFilter = $state<RequestStatus | "all">("all");
  let query = $state("");

  // --- new request modal ---
  let showNew = $state(false);
  let requestType = $state<RequestTypeCode | "">("");
  let purpose = $state("");
  let files = $state<File[]>([]);
  let idempotencyKey = $state(crypto.randomUUID());
  let submitError = $state("");
  let saving = $state(false);

  async function loadRequests() {
    loading = true;
    loadError = "";
    // 401 (expired/revoked session) is handled by withAuth: refresh or redirect to /login.
    const { data, error } = await api.GET("/api/affairs/requests/mine");
    if (error || !data) {
      loadError = apiErrorMessage(error, "Could not load requests.");
    } else {
      requests = data;
    }
    loading = false;
  }

  onMount(() => {
    void terms()
      .then((data) => (semesters = data))
      .catch(() => {
        semesters = [];
      });
  });

  $effect(() => {
    loadRequests();
  });

  const filtered = $derived(
    requests.filter((r) => {
      if (semester) {
        const day = dateKey(new Date(r.submitted_at));
        if (day < semester.starts_on || day > semester.ends_on) return false;
      }
      if (statusFilter !== "all" && r.status !== statusFilter) return false;
      const q = query.trim().toLowerCase();
      if (!q) return true;
      return (
        r.purpose.toLowerCase().includes(q) || (r.tracking_code ?? "").toLowerCase().includes(q)
      );
    }),
  );

  function openNew() {
    requestType = "";
    purpose = "";
    values = {};
    files = [];
    submitError = "";
    idempotencyKey = crypto.randomUUID();
    showNew = true;
  }

  function onFilesChange(e: Event) {
    files = Array.from((e.currentTarget as HTMLInputElement).files ?? []);
  }

  onMount(() => {
    const q = page.url.searchParams;
    if (q.get("type") === "TUITION_EXTENSION") {
      openNew();
      requestType = "TUITION_EXTENSION";
      values = { semester: q.get("semester") ?? "" };
    } else if (q.get("type") === "EXAM_POSTPONEMENT") {
      openNew();
      requestType = "EXAM_POSTPONEMENT";
      values = { exam: q.get("exam") ?? "", exam_date: q.get("exam_date") ?? "" };
    }
  });
  async function submitNew() {
    if (saving) return;

    const trimmed = purpose.trim();
    if (!requestType) {
      submitError = "Choose a request type.";
      return;
    }
    if (trimmed.length < 1 || trimmed.length > 1000) {
      submitError = "Purpose must be 1–1000 characters.";
      return;
    }

    saving = true;
    submitError = "";

    try {
      const attachments = await attachmentsFromFiles(files);
      for (let attempt = 0; ; attempt++) {
        const { data, error, response } = await api.POST("/api/affairs/requests", {
          body: {
            request_type_code: requestType,
            purpose: trimmed,
            fields: cleanFields(values),
            idempotency_key: idempotencyKey,
            ...(attachments.length ? { attachments } : {}),
          },
        });

        if (!error && response.ok) {
          confirmation =
            "Request submitted" +
            (data?.tracking_code ? " · " + data.tracking_code : "") +
            ". Follow it in your request history.";
          showNew = false;
          void loadRequests();
          return;
        }

        // The key was already used for different content (user edited and retried):
        // start a fresh operation once, then surface any remaining error.
        const code = (error as { code?: string } | undefined)?.code;
        if (response.status === 409 && code === "IDEMPOTENCY_KEY_REUSED" && attempt === 0) {
          idempotencyKey = crypto.randomUUID();
          continue;
        }

        submitError = apiErrorMessage(error);
        return;
      }
    } catch (err) {
      submitError = err instanceof Error ? err.message : "Something went wrong. Try again.";
      return;
    } finally {
      saving = false;
    }
  }
</script>

<svelte:head>
  <title>Requests | Portal67</title>
</svelte:head>

<div class="mb-6 flex items-start justify-between gap-4">
  <div>
    <h1 class="text-2xl font-bold tracking-tight text-brand-950">Requests</h1>
    <p class="mt-0.5 text-sm text-slate-600">
      Ask for certificates, submit credentials and follow every request in one history.
    </p>
  </div>
  <button
    onclick={openNew}
    class="rounded-md bg-brand-950 px-4 py-2 text-sm font-semibold text-white hover:bg-brand-800"
  >
    New request
  </button>
</div>

<div class="mb-4 flex flex-wrap items-center gap-3">
  <select
    aria-label="Request status"
    bind:value={statusFilter}
    class="rounded-md border border-slate-300 bg-white px-3 py-2 text-sm"
  >
    <option value="all">All statuses</option>
    {#each REQUEST_STATUSES as status (status)}
      <option value={status}>{STATUS_LABELS[status]}</option>
    {/each}
  </select>
  <select
    aria-label="Semester submitted"
    bind:value={semesterId}
    disabled={!semesters.length}
    class="rounded-md border border-slate-300 bg-white px-3 py-2 text-sm"
  >
    <option value="">All semesters</option>
    {#each semesters as t (t.id)}<option value={t.id}>{t.name}</option>{/each}
  </select>
  <input
    type="search"
    bind:value={query}
    placeholder="Search reference or purpose…"
    class="w-64 rounded-md border border-slate-300 px-3 py-2 text-sm"
  />
</div>

<div class="overflow-x-auto rounded-md border border-slate-200 bg-white shadow-sm">
  <table class="w-full text-left text-sm">
    <thead class="border-b border-slate-200 text-xs uppercase tracking-wide text-slate-500">
      <tr>
        <th class="px-4 py-3 font-medium">Reference</th>
        <th class="px-4 py-3">Request type</th>
        <th class="px-4 py-3">Submitted</th>
        <th class="px-4 py-3">Status</th>
        <th class="px-4 py-3"></th>
      </tr>
    </thead>
    <tbody class="divide-y divide-slate-100">
      {#if loading}
        <tr><td colspan="5" class="px-4 py-10 text-center text-slate-500">Loading…</td></tr>
      {:else if loadError}
        <tr>
          <td colspan="5" class="px-4 py-10 text-center text-slate-600">
            {loadError}
            <button onclick={loadRequests} class="ml-2 font-medium text-sky-700 hover:underline">
              Retry
            </button>
          </td>
        </tr>
      {:else}
        {#each filtered as r (r.id)}
          <tr class="hover:bg-slate-50">
            <td class="px-4 py-3 font-medium text-brand-950">{r.tracking_code ?? `#${r.id}`}</td>
            <td class="px-4 py-3 text-slate-700">{REQUEST_TYPE_LABELS[r.request_type_code]}</td>
            <td class="px-4 py-3 whitespace-nowrap text-slate-500">
              {formatDateTime(r.submitted_at)}
            </td>
            <td class="px-4 py-3">
              <StatusBadge status={r.status} />
              <p class="text-xs text-emerald-800">{pickupStatus(r, dateKey(new Date()))}</p>
            </td>
            <td class="px-4 py-3 text-right">
              <a
                href="/requests/{r.id}"
                onclick={(event) => {
                  if (
                    event.ctrlKey ||
                    event.metaKey ||
                    event.shiftKey ||
                    event.altKey ||
                    event.button !== 0
                  )
                    return;
                  event.preventDefault();
                  openId = r.id;
                }}
                class="font-medium text-sky-700 hover:underline"
              >
                Open
              </a>
            </td>
          </tr>
        {:else}
          <tr>
            <td colspan="5" class="px-4 py-10 text-center text-slate-500">No requests match.</td>
          </tr>
        {/each}
      {/if}
    </tbody>
  </table>
</div>

{#if showNew}
  <Editor
    title="New request"
    description="Check your request history for duplicates before submitting."
    busy={saving}
    error={submitError}
    onclose={() => (showNew = false)}
    onsave={submitNew}
    submit="Submit request"
  >
    <label>
      Request type
      <select
        class={field}
        required
        value={requestType}
        onchange={(e) => {
          requestType = e.currentTarget.value as RequestTypeCode;
          values = {};
          files = [];
          submitError = "";
          idempotencyKey = crypto.randomUUID();
        }}
      >
        <option value="" disabled>Choose a type…</option>
        {#each REQUEST_TYPES.filter((code) => !templates.length || templates.some((t) => t.code === code)) as code}<option
            value={code}
          >
            {REQUEST_TYPE_LABELS[code]}
          </option>{/each}
      </select>
    </label>
    {#if requestType}
      {@const form = formFor(requestType, templates)}
      {#key requestType}
        <EvidenceFields {semesters} code={requestType} {templates} bind:values />
        <label>
          Purpose or reason
          <textarea
            class={field + " min-h-20 py-2"}
            required
            maxlength="1000"
            bind:value={purpose}></textarea>
        </label>
        <label>
          {form.attachment ? form.attachment + " (required)" : "Evidence (optional)"}
          <input
            class="mt-2 block w-full text-sm file:mr-3 file:rounded file:bg-slate-100 file:px-3 file:py-2"
            type="file"
            multiple
            required={!!form.attachment}
            accept="application/pdf,image/jpeg,image/png"
            onchange={onFilesChange}
          />
        </label>
        <p class="text-xs text-slate-600">PDF, JPEG or PNG. Up to 5 MiB per file, 15 MiB total.</p>
      {/key}
      {#each requests.filter((r) => r.request_type_code === requestType).slice(0, 3) as previous}
        <p class="text-xs text-slate-600">
          {previous.tracking_code ?? previous.id} · {STATUS_LABELS[previous.status]} · {formatDateTime(
            previous.submitted_at,
          )}
        </p>
      {/each}
    {/if}
  </Editor>
{/if}

{#if openId}
  <Panel drawer title="Request details" busy={revising} onclose={() => (openId = undefined)}>
    <RequestDetail {semesters} id={openId} onchanged={loadRequests} bind:savingRevise={revising} />
  </Panel>
{/if}

{#if confirmation}<Toast message={confirmation} onclose={() => (confirmation = "")} />{/if}
