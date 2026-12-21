<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import type { PageProps } from "./$types";
  import { getQueue, type Queue, type Item } from "./queue";
  import { action, secondary, field, displayTime, message, result } from "../staff";
  import Records from "../Records.svelte";
  import Editor from "../Editor.svelte";
  let { data }: PageProps = $props();
  let queue = $state<Queue>(),
    loading = $state(true),
    error = $state(""),
    success = $state("");
  let selected = $state<Item>(),
    decision = $state<"" | "APPROVED" | "REJECTED">(""),
    busy = $state(false),
    problem = $state("");
  async function refresh() {
    loading = true;
    error = "";
    queue = undefined;
    try {
      queue = await getQueue(data.academic);
    } catch {
      error = "Could not load the work queue. Refresh to try again.";
    } finally {
      loading = false;
    }
  }
  onMount(() => {
    void refresh();
  });
  async function review() {
    const p = selected?.petition;
    if (!p || !decision || busy) return;
    busy = true;
    problem = "";
    try {
      const response = await api.PATCH("/api/registration/sections/{id}/petitions/{student_id}", {
        params: { path: { id: p.section_id, student_id: p.student_id } },
        body: { status: decision },
      });
      if (response.response.status === 409) {
        selected = undefined;
        await refresh();
        error = "This petition was already reviewed. The queue has been refreshed.";
        return;
      }
      const saved = result(response, "Could not save this decision.");
      success =
        saved.status === "APPROVED"
          ? "Petition approved. The student must register separately."
          : "Petition rejected.";
      selected = undefined;
      await refresh();
    } catch (e) {
      problem = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head><title>Work queue | Portal67</title></svelte:head>
<div class="text-sm text-[#172c42]">
  <header class="mb-5 flex items-start justify-between gap-3">
    <div>
      <h1 class="text-[26px] leading-8 font-semibold">Work queue</h1>
      <p class="mt-1.5 text-[#526174]">Items that need a decision from your office.</p>
    </div>
    <button class={secondary} onclick={refresh} disabled={loading}>Refresh</button>
  </header>
  {#if success}<p role="status" class="mb-4 rounded-lg bg-[#e7f2ee] p-4 text-[#175c59]">
      {success}
    </p>{/if}
  {#if error}<p role="alert" class="mb-4 rounded-lg bg-red-50 p-4 text-red-900">{error}</p>{/if}
  {#if loading}<p role="status">Loading your queue…</p>
  {:else if queue}
    {#each queue.warnings as warning}<p
        role="alert"
        class="mb-3 rounded-md bg-amber-50 p-3 text-amber-900"
      >
        {warning}
      </p>{/each}
    {#if queue.cards.length}
      <div
        class="mb-5 grid divide-y divide-[#cbd3dd] rounded-lg border border-[#cbd3dd] bg-white sm:grid-cols-3 sm:divide-x sm:divide-y-0"
      >
        {#each queue.cards as card}
          <a class="flex flex-col gap-1 p-5 hover:bg-slate-50" href={card.href}>
            <span class="text-xs text-[#526174]">{card.label}</span>
            <strong
              class="flex min-h-9 items-center font-semibold {card.value.length > 4
                ? 'text-xl'
                : 'text-[28px]'}"
            >
              {card.value}
            </strong>
            <span class="text-xs text-[#526174]">{card.hint}</span>
          </a>
        {/each}
      </div>
    {/if}
    <h2 id="next" class="mb-3 text-[17px] font-semibold">Next up</h2>
    {@const emptyMessage = queue.warnings.length
      ? "No items in the queues that loaded."
      : "No items waiting for review."}
    <Records
      headings={["Item", "Type", "Waiting since", "Action"]}
      empty={queue.items.length ? "" : emptyMessage}
    >
      {#each queue.items as item}
        <tr>
          <td class="font-medium">{item.title}</td>
          <td>{item.type}</td>
          <td>{displayTime(item.since)}</td>
          <td>
            {#if item.href}<a href={item.href} class="font-semibold text-[#245aa5] hover:underline">
                Review
              </a>
            {:else}<button
                class={action}
                onclick={() => {
                  decision = "";
                  problem = "";
                  success = "";
                  selected = item;
                }}
              >
                Review
              </button>{/if}
          </td>
        </tr>
      {/each}
    </Records>
  {/if}
</div>
{#if selected?.petition}
  <Editor
    title="Review cross-registration petition"
    description={selected.title}
    submit="Save decision"
    onclose={() => (selected = undefined)}
    onsave={review}
    {busy}
    error={problem}
  >
    <h3 class="font-semibold">Reason</h3>
    <p class="whitespace-pre-wrap break-words">{selected.petition.purpose}</p>
    <label>
      Decision
      <select required class={field} bind:value={decision}>
        <option value="" disabled>Choose a decision</option>
        <option value="APPROVED">Approve</option>
        <option value="REJECTED">Reject</option>
      </select>
    </label>
    <p class="text-slate-600">Approval permits registration. It does not reserve a seat.</p>
  </Editor>
{/if}
