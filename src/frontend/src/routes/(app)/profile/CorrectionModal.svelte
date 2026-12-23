<script lang="ts">
  import { uuid } from "#lib/uuid";
  import { dateKey } from "#lib/academics/calendar";
  import { apiErrorMessage } from "#lib/util";
  import { api } from "#lib/api/client";
  import type { paths } from "#lib/api";
  import XIcon from "phosphor-svelte/lib/XIcon";
  import PaperclipIcon from "phosphor-svelte/lib/PaperclipIcon";
  import TrashIcon from "phosphor-svelte/lib/TrashIcon";
  import CheckCircleIcon from "phosphor-svelte/lib/CheckCircleIcon";

  type StudentRequest =
    paths["/api/affairs/requests"]["post"]["responses"][201]["content"]["application/json"];

  interface CorrectableField {
    key: string;
    label: string;
    current: string;
  }
  interface Props {
    fields: CorrectableField[];
    onclose: () => void;
  }

  let { fields, onclose }: Props = $props();

  type AllowedMime = "application/pdf" | "image/jpeg" | "image/png";

  const ALLOWED_MIME: AllowedMime[] = ["application/pdf", "image/jpeg", "image/png"];
  const MAX_FILE = 5 * 1024 * 1024;
  const MAX_TOTAL = 15 * 1024 * 1024;

  function isAllowedMime(mime: string): mime is AllowedMime {
    return (ALLOWED_MIME as string[]).includes(mime);
  }

  let selectedKey = $derived(fields[0]?.key ?? "");
  let correctValue = $state("");
  let reason = $state("");
  let attachments = $state<{ name: string; mime: AllowedMime; size: number; base64: string }[]>([]);
  let fileError = $state<string | null>(null);
  let submitting = $state(false);
  let error = $state<string | null>(null);
  let done = $state<StudentRequest | null>(null);
  let idempotencyKey = $state(uuid());

  const selected = $derived(fields.find((f) => f.key === selectedKey));

  const canSubmit = $derived(
    Boolean(selected) &&
      correctValue.trim().length >= 1 &&
      correctValue.trim().length <= 1000 &&
      reason.trim().length >= 1 &&
      reason.trim().length <= 1000,
  );

  function readAsBase64(file: File): Promise<string> {
    return new Promise((resolve, reject) => {
      const reader = new FileReader();
      reader.onload = () => resolve(String(reader.result).split(",")[1] ?? "");
      reader.onerror = () => reject(reader.error);
      reader.readAsDataURL(file);
    });
  }

  async function onFilesPicked(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const picked = Array.from(input.files ?? []);
    input.value = ""; // allow re-picking the same file later
    fileError = null;

    let total = attachments.reduce((sum, a) => sum + a.size, 0);
    for (const file of picked) {
      if (!isAllowedMime(file.type)) {
        fileError = `${file.name}: only PDF, JPEG or PNG files are accepted.`;
        continue;
      }
      if (file.size < 1 || file.size > MAX_FILE) {
        fileError = `${file.name}: must be at most 5 MiB.`;
        continue;
      }
      if (total + file.size > MAX_TOTAL) {
        fileError = "Attachments exceed the 15 MiB total limit.";
        continue;
      }
      try {
        const base64 = await readAsBase64(file);
        attachments = [
          ...attachments,
          { name: file.name, mime: file.type, size: file.size, base64 },
        ];
        total += file.size;
      } catch {
        fileError = `${file.name}: could not be read.`;
      }
    }
  }

  function removeAttachment(index: number) {
    attachments = attachments.filter((_, i) => i !== index);
  }

  async function submit() {
    if (submitting || !selected || !canSubmit) return;
    submitting = true;
    error = null;
    try {
      const {
        response,
        data,
        error: failure,
      } = await api.POST("/api/affairs/requests", {
        headers: { Authorization: `Bearer ${localStorage.getItem("access_token")}` },
        body: {
          request_type_code: "OTHER",
          purpose: reason.trim(),
          fields: {
            field: selected.key,
            current_value: selected.current,
            correct_value: correctValue.trim(),
          },
          attachments: attachments.map((a) => ({
            original_name: a.name,
            mime_type: a.mime,
            content_base64: a.base64,
          })),
          idempotency_key: idempotencyKey,
        },
      });

      if (response.ok && data) {
        done = data;
        return;
      }
      if (response.status === 409) {
        // Key already used with different content: rotate so the user can edit and retry.
        idempotencyKey = uuid();
        error =
          "This request was already submitted with different content. Check your requests, or edit and submit again.";
        return;
      }
      error = apiErrorMessage(failure, `Request failed (${response.status}).`);
    } catch {
      error = "Network error — check your connection and try again.";
    } finally {
      submitting = false;
    }
  }

  // Close on Escape while not submitting.
  $effect(() => {
    function onKey(event: KeyboardEvent) {
      if (event.key === "Escape" && !submitting) onclose();
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });
</script>

<div
  class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/40 p-4"
  role="dialog"
  tabindex="-1"
  aria-modal="true"
  aria-labelledby="correction-title"
  onpointerdown={(e) => {
    if (e.target === e.currentTarget && !submitting) onclose();
  }}
>
  <div class="flex max-h-[90vh] w-full max-w-2xl flex-col rounded-lg bg-white shadow-xl">
    <!-- Header -->
    <div class="flex items-start justify-between gap-3 border-b border-slate-200 px-5 py-4">
      <div>
        <h2 id="correction-title" class="text-xl font-bold text-brand-950">Request a correction</h2>
        <p class="mt-0.5 text-sm text-slate-600">
          Staff review it, and the field stays unchanged until they approve.
        </p>
      </div>
      <button
        type="button"
        class="rounded p-1 text-slate-500 hover:bg-slate-100"
        onclick={onclose}
        aria-label="Close"
      >
        <XIcon size={18} aria-hidden="true" />
      </button>
    </div>

    {#if done}
      <!-- Success -->
      <div class="px-5 py-8 text-center">
        <CheckCircleIcon size={40} class="mx-auto text-emerald-600" aria-hidden="true" />
        <h3 class="mt-2 text-lg font-semibold text-brand-950">Correction request submitted</h3>
        <p class="mt-1 text-sm text-slate-600">
          Tracking code <span class="font-mono font-semibold text-slate-900">
            {done.tracking_code}
          </span>
          · status
          {done.status}. Staff will review it; nothing changes until they approve.
        </p>
        <button
          type="button"
          class="mt-5 rounded border border-slate-400 bg-white px-4 py-2 text-sm font-semibold text-slate-800 shadow-sm hover:bg-slate-50"
          onclick={onclose}
        >
          Done
        </button>
      </div>
    {:else}
      <form
        onsubmit={(e) => {
          e.preventDefault();
          submit();
        }}
        class="flex min-h-0 flex-1 flex-col"
      >
        <div class="min-h-0 flex-1 space-y-4 overflow-y-auto px-5 py-4">
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <label class="block">
              <span class="text-sm font-medium text-slate-800">Field to correct</span>
              <select
                bind:value={selectedKey}
                onchange={() => {
                  correctValue = "";
                  error = null;
                }}
                class="mt-1 w-full rounded border border-slate-400 bg-white px-3 py-2 text-sm text-slate-900"
              >
                {#each fields as f (f.key)}
                  <option value={f.key}>{f.label}</option>
                {/each}
              </select>
            </label>
            <label class="block">
              <span class="text-sm font-medium text-slate-800">Current value</span>
              <input
                value={selected?.current ?? ""}
                readonly
                class="mt-1 w-full rounded border border-slate-300 bg-slate-50 px-3 py-2 text-sm text-slate-600"
              />
            </label>
          </div>

          <label class="block">
            <span class="text-sm font-medium text-slate-800">Correct value</span>
            <input
              type={selectedKey === "date_of_birth" ? "date" : "text"}
              max={selectedKey === "date_of_birth" ? dateKey(new Date()) : undefined}
              bind:value={correctValue}
              maxlength={1000}
              required
              class="mt-1 w-full rounded border border-slate-400 px-3 py-2 text-sm text-slate-900"
            />
          </label>

          <label class="block">
            <span class="text-sm font-medium text-slate-800">Reason and evidence</span>
            <textarea
              bind:value={reason}
              maxlength={1000}
              required
              rows={5}
              class="mt-1 w-full resize-y rounded border border-slate-400 px-3 py-2 text-sm text-slate-900"></textarea>
            <span class="mt-0.5 block text-right text-[11px] text-slate-400">
              {reason.trim().length}/1000
            </span>
          </label>

          <!-- Optional attachments -->
          <div>
            <span class="text-sm font-medium text-slate-800">Evidence files (optional)</span>
            <div class="mt-1 flex flex-wrap items-center gap-2">
              <label
                class="inline-flex cursor-pointer items-center gap-1.5 rounded border border-slate-400 bg-white px-3 py-1.5 text-sm font-medium text-slate-700 hover:bg-slate-50"
              >
                <PaperclipIcon size={15} aria-hidden="true" />
                Attach files
                <input
                  type="file"
                  accept=".pdf,.jpg,.jpeg,.png"
                  multiple
                  class="sr-only"
                  onchange={onFilesPicked}
                />
              </label>
              <span class="text-[11px] text-slate-500">
                PDF, JPEG or PNG · up to 5 MiB each, 15 MiB total
              </span>
            </div>
            {#if attachments.length > 0}
              <ul class="mt-2 space-y-1">
                {#each attachments as a, i (a.name + i)}
                  <li
                    class="flex items-center justify-between gap-2 rounded border border-slate-200 bg-slate-50 px-2 py-1 text-xs"
                  >
                    <span class="truncate text-slate-700">
                      {a.name} · {(a.size / 1024).toFixed(0)} KiB
                    </span>
                    <button
                      type="button"
                      class="text-slate-500 hover:text-red-600"
                      onclick={() => removeAttachment(i)}
                      aria-label="Remove {a.name}"
                    >
                      <TrashIcon size={14} aria-hidden="true" />
                    </button>
                  </li>
                {/each}
              </ul>
            {/if}
            {#if fileError}
              <p class="mt-1 text-xs text-red-600">{fileError}</p>
            {/if}
          </div>

          {#if error}
            <p class="rounded border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-700">
              {error}
            </p>
          {/if}
        </div>

        <!-- Footer -->
        <div class="flex justify-end gap-2 border-t border-slate-200 px-5 py-3">
          <button
            type="button"
            class="rounded border border-slate-400 bg-white px-4 py-2 text-sm font-semibold text-slate-800 shadow-sm hover:bg-slate-50"
            onclick={onclose}
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={!canSubmit || submitting}
            class="rounded bg-brand-950 px-4 py-2 text-sm font-semibold text-white shadow-sm hover:bg-brand-900 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {submitting ? "Submitting…" : "Submit correction"}
          </button>
        </div>
      </form>
    {/if}
  </div>
</div>
