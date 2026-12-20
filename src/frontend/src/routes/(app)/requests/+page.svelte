<script lang="ts">
  import { api } from "#lib/api/client";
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

  $effect(() => {
    loadRequests();
  });

  const filtered = $derived(
    requests.filter((r) => {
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
    files = [];
    submitError = "";
    idempotencyKey = crypto.randomUUID();
    showNew = true;
  }

  function onFilesChange(e: Event) {
    files = Array.from((e.currentTarget as HTMLInputElement).files ?? []);
  }

  async function submitNew(e: SubmitEvent) {
    e.preventDefault();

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

    for (let attempt = 0; ; attempt++) {
      try {
        const attachments = await attachmentsFromFiles(files);
        const { error, response } = await api.POST("/api/affairs/requests", {
          body: {
            request_type_code: requestType,
            purpose: trimmed,
            idempotency_key: idempotencyKey,
            ...(attachments.length ? { attachments } : {}),
          },
        });

        if (!error && response.ok) {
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
      } catch (err) {
        submitError = err instanceof Error ? err.message : "Something went wrong. Try again.";
        return;
      } finally {
        saving = false;
      }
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
    bind:value={statusFilter}
    class="rounded-md border border-slate-300 bg-white px-3 py-2 text-sm"
  >
    <option value="all">All statuses</option>
    {#each REQUEST_STATUSES as status (status)}
      <option value={status}>{STATUS_LABELS[status]}</option>
    {/each}
  </select>
  <input
    type="search"
    bind:value={query}
    placeholder="Search reference or purpose…"
    class="w-64 rounded-md border border-slate-300 px-3 py-2 text-sm"
  />
</div>

<div class="overflow-hidden rounded-md border border-slate-200 bg-white shadow-sm">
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
          <td colspan="5" class="px-4 py-10;text-center text-slate-50 00">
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
            <td class="px-4 py-3"><StatusBadge status={r.status} /></td>
            <td class="px-4 py-3 text-right">
              <a href="/requests/{r.id}" class="font-medium text-sky-700 hover:underline">Open</a>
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
  <div
    class="fixed inset-0 z-50 flex items-start justify-center overflow-y-auto bg-slate-900/40 p-4 pt-20"
    role="dialog"
    aria-modal="true"
    aria-label="New request"
    onclick={(e) => {
      if (e.target === e.currentTarget && !saving) showNew = false;
    }}
    onkeydown={(e) => e.key === "Escape" && !saving && (showNew = false)}
  >
    <div class="w-full max-w-lg rounded-lg bg-white shadow-xl">
      <div class="flex items-center justify-between border-b border-slate-200 px-5 py-3">
        <h2 class="text-base font-semibold text-brand-950">New request</h2>
        <button
          onclick={() => (showNew = false)}
          disabled={saving}
          aria-label="Close"
          class="text-xl text-slate-400 hover:text-slate-600"
        >
          &times;
        </button>
      </div>

      <form onsubmit={submitNew} class="space-y-4 p-5 text-sm">
        <label class="block">
          <span class="mb-1 block font-medium text-slate-700">Request type</span>
          <select
            bind:value={requestType}
            required
            class="w-full rounded-md border border-slate-300 px-3 py-2"
          >
            <option value="" disabled>Choose a type…</option>
            {#each REQUEST_TYPES as code (code)}
              <option value={code}>{REQUEST_TYPE_LABELS[code]}</option>
            {/each}
          </select>
        </label>

        <label class="block">
          <span class="mb-1 block font-medium text-slate-700">Purpose</span>
          <textarea
            bind:value={purpose}
            required
            maxlength="1000"
            rows="4"
            placeholder="Describe what you need this document for…"
            class="w-full rounded-md border border-slate-300 px-3 py-2"></textarea>
        </label>

        <div>
          <span class="mb-1 block font-medium text-slate-700">Evidence (optional)</span>
          <input
            type="file"
            onchange={onFilesChange}
            multiple
            accept="application/pdf,image/jpeg,image/png"
            class="block w-full text-xs text-slate-500 file:mr-3 file:rounded-md file:border-0 file:bg-slate-100 file:px-3 file:py-2 file:text-sm"
          />
          {#if files.length}
            <ul class="mt-1 text-xs text-slate-500">
              {#each files as file (file.name + file.size)}
                <li>{file.name} ({Math.ceil(file.size / 1024)} KB)</li>
              {/each}
            </ul>
          {/if}
          <span class="mt-1 block text-xs text-slate-400">
            PDF, JPEG or PNG, max ~900 KB in total.
          </span>
        </div>

        {#if submitError}
          <p class="rounded-md border border-rose-200 bg-rose-50 px-3 py-2 text-rose-700">
            {submitError}
          </p>
        {/if}

        <div class="flex justify-end gap-2 pt-2">
          <button
            type="button"
            onclick={() => (showNew = false)}
            disabled={saving}
            class="rounded-md px-4 py-2 text-slate-600 hover:bg-slate-100"
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={saving}
            class="rounded-md bg-brand-950 px-4 py-2 font-semibold text-white hover:bg-brand-800 disabled:opacity-60"
          >
            {saving ? "Submitting…" : "Submit request"}
          </button>
        </div>
      </form>
    </div>
  </div>
{/if}
