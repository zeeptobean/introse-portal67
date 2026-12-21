<script lang="ts">
  import { api } from "#lib/api/client";
  import type { RequestAttachment, RequestRevision } from "#lib/requests";
  let { requestId, revision }: { requestId: string; revision: RequestRevision } = $props();
  // --- attachment downloads (need the Authorization header, so fetch a Blob) ---
  let downloadingId = $state<string | null>(null);
  let downloadError = $state("");

  async function download(attachment: RequestAttachment) {
    if (downloadingId) return;
    downloadingId = attachment.public_id;
    downloadError = "";
    try {
      const { data, error } = await api.GET("/api/affairs/requests/{id}/attachments/{attachment}", {
        params: { path: { id: requestId, attachment: attachment.public_id } },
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

{#if revision.fields && Object.keys(revision.fields).length}
  <dl class="mt-2 space-y-1 rounded bg-slate-50 p-3">
    {#each Object.entries(revision.fields) as [name, value] (name)}
      <div class="grid grid-cols-3 gap-2 break-words">
        <dt class="font-medium capitalize">{name.replaceAll("_", " ")}</dt>
        <dd class="col-span-2 whitespace-pre-wrap">{value}</dd>
      </div>
    {/each}
  </dl>
{/if}
{#if downloadError}<p role="alert" class="text-sm text-rose-700">{downloadError}</p>{/if}
{#if revision.attachments?.length}
  <ul class="mt-2 space-y-1">
    {#each revision.attachments as attachment (attachment.public_id)}
      <li>
        <button
          type="button"
          onclick={() => download(attachment)}
          disabled={downloadingId !== null}
          class="text-sky-700 hover:underline disabled:opacity-60"
        >
          {downloadingId === attachment.public_id
            ? `Downloading ${attachment.original_name}…`
            : `Download ${attachment.original_name}`}
        </button>
      </li>
    {/each}
  </ul>
{/if}
