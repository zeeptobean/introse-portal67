<script lang="ts">
  import { page } from "$app/state";
  import { api } from "#lib/api/client";
  import StatusBadge from "../StatusBadge.svelte";
  import { formatDateTime, apiErrorMessage } from "#lib/util";
  import {
    REQUEST_TYPE_LABELS,
    STATUS_LABELS,
    type RequestAttachment,
    type StudentRequest,
  } from "#lib/requests.js";
  import { attachmentsFromFiles } from "#lib/attachments.js";

  const id = $derived(page.params.id);

  let request = $state<StudentRequest | null>(null);
  let loading = $state(true);
  let notFound = $state(false);
  let loadError = $state("");

  async function loadRequest() {
    if (!id) {
      notFound = true;
      loading = false;
      return;
    }
    loading = true;
    notFound = false;
    loadError = "";
    const { data, error, response } = await api.GET("/api/affairs/requests/{id}", {
      params: { path: { id } },
    });
    if (response.status === 404) {
      notFound = true;
    } else if (error || !data) {
      loadError = apiErrorMessage(error, "Could not load this request.");
    } else {
      request = data;
    }
    loading = false;
  }

  $effect(() => {
    loadRequest();
  });

  const needsInfo = $derived(request?.status === "REQUIRES_INFORMATION");

  let reply = $state("");
  let revFiles = $state<File[]>([]);
  let reviseError = $state("");
  let conflict = $state(false);
  let revised = $state(false);
  let savingRevise = $state(false);

  function onRevFiles(e: Event) {
    revFiles = Array.from((e.currentTarget as HTMLInputElement).files ?? []);
  }

  async function submitRevision(e: SubmitEvent) {
    e.preventDefault();
    if (!request) return;

    const trimmed = reply.trim();
    if (trimmed.length < 1 || trimmed.length > 1000) {
      reviseError = "Reply must be 1–1000 characters.";
      return;
    }

    savingRevise = true;
    reviseError = "";
    conflict = false;
    try {
      const attachments = await attachmentsFromFiles(revFiles);
      const { error, response } = await api.PUT("/api/affairs/requests/{id}", {
        params: { path: { id: request.id } },
        body: {
          purpose: trimmed,
          version: request.version,
          ...(attachments.length ? { attachments } : {}),
        },
      });

      if (!error && response.ok) {
        revised = true;
        reply = "";
        revFiles = [];
        await loadRequest();
        return;
      }
      if (response.status === 409) {
        // RequestConflict: the request changed since the student read it.
        conflict = true;
      } else {
        reviseError = apiErrorMessage(error);
      }
    } catch (err) {
      reviseError = err instanceof Error ? err.message : "Something went wrong. Try again.";
    } finally {
      savingRevise = false;
    }
  }

  // --- attachment downloads (need the Authorization header, so fetch a Blob) ---
  let downloadingId = $state<string | null>(null);
  let downloadError = $state("");

  async function download(attachment: RequestAttachment) {
    if (!request || downloadingId) return;
    downloadingId = attachment.public_id;
    downloadError = "";
    try {
      const { data, error } = await api.GET("/api/affairs/requests/{id}/attachments/{attachment}", {
        params: { path: { id: request.id, attachment: attachment.public_id } },
        parseAs: "blob",
      });
      if (error || !data) throw new Error();
      const url = URL.createObjectURL(data);
      const a = document.createElement("a");
      a.href = url;
      a.download = attachment.original_name;
      a.click();
      setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch {
      downloadError = "Could not download the attachment.";
    } finally {
      downloadingId = null;
    }
  }
</script>

<svelte:head>
  <title>{request?.tracking_code ?? request?.id ?? "Request"} | Portal67</title>
</svelte:head>

<p class="mb-4 text-sm">
  <a href="/requests" class="text-sky-700 hover:underline">&larr; All requests</a>
</p>

{#if loading}
  <p class="py-10 text-center text-sm text-slate-500">Loading…</p>
{:else if notFound}
  <div class="rounded-md border border-slate-200 bg-white p-10 text-center shadow-sm">
    <p class="text-sm text-slate-600">Request not found.</p>
    <a href="/requests" class="mt-2 inline-block text-sm font-medium text-sky-700 hover:underline">
      Back to requests
    </a>
  </div>
{:else if loadError}
  <div class="rounded-md border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-700">
    {loadError}
    <button onclick={loadRequest} class="ml-2 font-medium underline">Retry</button>
  </div>
{:else if request}
  <div class="mb-6 rounded-md border border-slate-200 bg-white p-6 shadow-sm">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-xl font-bold text-brand-950">
          {request.tracking_code ?? `Request #${request.id}`}
        </h1>
        <p class="mt-0.5 text-sm text-slate-500">
          {REQUEST_TYPE_LABELS[request.request_type_code]} &middot; submitted
          {formatDateTime(request.submitted_at)} &middot; updated {formatDateTime(
            request.updated_at,
          )}
        </p>
      </div>
      <StatusBadge status={request.status} />
    </div>

    {#if needsInfo && request.staff_reason}
      <div
        class="mt-4 rounded-md border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800"
      >
        <p class="font-semibold">Student Affairs needs more information</p>
        <p class="mt-1">{request.staff_reason}</p>
      </div>
    {/if}

    {#if revised}
      <p
        class="mt-4 rounded-md border border-emerald-200 bg-emerald-50 px-4 py-2 text-sm text-emerald-700"
      >
        Your revision was submitted; the request is back with staff.
      </p>
    {/if}

    <section class="mt-5">
      <h2 class="text-sm font-semibold text-slate-700">Purpose (latest)</h2>
      <p class="mt-1 whitespace-pre-line text-sm text-slate-600">{request.purpose}</p>
    </section>

    {#if needsInfo && !revised}
      <form onsubmit={submitRevision} class="mt-6 space-y-4 border-t border-slate-200 pt-5 text-sm">
        {#if conflict}
          <div class="rounded-md border border-amber-200 bg-amber-50 px-4 py-3 text-amber-800">
            This request changed since you read it.
            <button
              onclick={() => {
                conflict = false;
                loadRequest();
              }}
              class="font-medium underline"
            >
              Reload
            </button>
            and submit again.
          </div>
        {/if}
        {#if reviseError}
          <p class="rounded-md border border-rose-200 bg-rose-50 px-3 py-2 text-rose-700">
            {reviseError}
          </p>
        {/if}

        <label class="block">
          <span class="mb-1 block font-medium text-slate-700">
            Reply with the requested information
          </span>
          <textarea
            bind:value={reply}
            required
            maxlength="1000"
            rows="4"
            class="w-full rounded-md border border-slate-300 px-3 py-2"></textarea>
        </label>

        <div>
          <span class="mb-1 block font-medium text-slate-700">Additional evidence (optional)</span>
          <input
            type="file"
            onchange={onRevFiles}
            multiple
            accept="application/pdf,image/jpeg,image/png"
            class="block w-full text-xs text-slate-500 file:mr-3 file:rounded-md file:border-0 file:bg-slate-100 file:px-3 file:py-2 file:text-sm"
          />
          {#if revFiles.length}
            <ul class="mt-1 text-xs text-slate-500">
              {#each revFiles as file (file.name + file.size)}
                <li>{file.name} ({Math.ceil(file.size / 1024)} KB)</li>
              {/each}
            </ul>
          {/if}
        </div>

        <button
          type="submit"
          disabled={savingRevise}
          class="rounded-md bg-brand-950 px-4 py-2 font-semibold text-white hover:bg-brand-800 disabled:opacity-60"
        >
          {savingRevise ? "Sending…" : "Send revision"}
        </button>
      </form>
    {/if}
  </div>

  <div class="grid gap-6 lg:grid-cols-2">
    <section class="rounded-md border border-slate-200 bg-white p-6 shadow-sm">
      <h2 class="text-sm font-semibold text-slate-700">History</h2>
      <ol class="mt-4 space-y-4">
        {#each request.history ?? [] as event (event.id)}
          <li class="border-l-2 border-slate-200 pl-4 text-sm">
            <p class="font-medium text-slate-800">
              {event.from_status
                ? `${STATUS_LABELS[event.from_status]} → ${STATUS_LABELS[event.to_status]}`
                : "Submitted"}
            </p>
            <p class="text-xs text-slate-500">
              {event.actor.full_name} &middot; {formatDateTime(event.created_at)}
            </p>
            {#if event.reason}
              <p class="mt-1 text-slate-600">{event.reason}</p>
            {/if}
          </li>
        {:else}
          <li class="text-sm text-slate-400">No history yet.</li>
        {/each}
      </ol>
    </section>

    <section class="rounded-md border border-slate-200 bg-white p-6 shadow-sm">
      <h2 class="text-sm font-semibold text-slate-700">Revisions</h2>
      {#if downloadError}
        <p
          class="mt-3 rounded-md border border-rose-200 bg-rose-50 px-3 py-2 text-xs text-rose-700"
        >
          {downloadError}
        </p>
      {/if}
      <ol class="mt-4 space-y-4">
        {#each request.revisions ?? [] as revision (revision.revision_number)}
          <li class="rounded-md border border-slate-100 p-3 text-sm">
            <p class="text-xs font-semibold text-slate-500">
              Revision {revision.revision_number} &middot; {formatDateTime(revision.submitted_at)}
            </p>
            <p class="mt-1 whitespace-pre-line text-slate-700">{revision.purpose}</p>
            {#if revision.attachments?.length}
              <ul class="mt-2 space-y-1">
                {#each revision.attachments as attachment (attachment.public_id)}
                  <li>
                    <button
                      onclick={() => download(attachment)}
                      disabled={downloadingId !== null}
                      class="text-sky-700 hover:underline disabled:opacity-60"
                    >
                      {downloadingId === attachment.public_id
                        ? `Downloading ${attachment.original_name}…`
                        : `📎 ${attachment.original_name}`}
                    </button>
                  </li>
                {/each}
              </ul>
            {/if}
          </li>
        {:else}
          <li class="text-sm text-slate-400">No revisions.</li>
        {/each}
      </ol>
    </section>
  </div>
{/if}
