<script lang="ts">
  import Toast from "#lib/Toast.svelte";
  let notice = $state("");
  import { api } from "#lib/api/client";
  import type { components } from "#lib/api";
  import { APPEAL_STATUS_LABELS, type GradeAppeal } from "./manage/grades-manager";
  import { action, field, result, message, displayTime } from "../(staff)/staff";
  import Editor from "../(staff)/Editor.svelte";
  import { weightText } from "./grades";
  let {
    section,
    course,
    items,
    appeals,
  }: {
    section: string;
    course: string;
    items: components["schemas"]["ComponentResult"][];
    appeals: GradeAppeal[];
  } = $props();
  let submitted = $state<GradeAppeal[]>([]);
  const closes = $derived(items[0]?.appeal_closes_at);
  const history = $derived([...submitted, ...appeals]);
  const available = $derived(items.filter((i) => !history.some((a) => a.component === i.name)));
  let open = $state(false),
    component = $state(""),
    reason = $state(""),
    busy = $state(false),
    error = $state("");
  const item = $derived(available.find((i) => i.name === component));
  async function send() {
    if (!item || busy) return;
    if (!reason.trim()) {
      error = "Enter a reason for this review.";
      return;
    }
    busy = true;
    error = "";
    try {
      const saved = result(
        await api.POST("/api/grades/me/sections/{id}/appeals", {
          params: { path: { id: section } },
          body: { component: item.name, reason: reason.trim() },
        }),
        "Could not submit the grade review. Check whether the appeal window is open.",
      );
      submitted = [saved, ...submitted];
      notice =
        "Grade review submitted for " + saved.component + ". Your official score is unchanged.";
      open = false;
    } catch (e) {
      error = message(e);
    } finally {
      busy = false;
    }
  }
</script>

{#each history as a (a.public_id)}<p role="status" class="my-2 text-sm font-medium text-[#175c59]">
    {a.component} review · {APPEAL_STATUS_LABELS[a.status]}
  </p>{/each}
{#if closes === null}<p class="mt-2 text-sm text-slate-600">The grade review window is closed.</p>
{:else if available.length}
  <button
    class={action + " mt-2"}
    onclick={() => {
      component = available[0].name;
      reason = "";
      error = "";
      open = true;
    }}
  >
    Request a grade review
  </button>
{/if}
{#if open}
  <Editor
    title="Request a grade review"
    description={course + " · A request does not change your grade by itself."}
    submit="Submit grade review"
    {busy}
    {error}
    onclose={() => (open = false)}
    onsave={send}
  >
    {#if closes}<p>Window closes {displayTime(closes)} (UTC+7)</p>{/if}
    <label>
      Component
      <select class={field} required bind:value={component}>
        {#each available as c}<option value={c.name}>
            {c.name} · {weightText(c.weight_basis_points)}
          </option>{/each}
      </select>
    </label>
    <p>
      Recorded score <strong>{item?.score.toFixed(1)} / 10</strong>
    </p>
    <label>
      Reason
      <textarea
        class={field + " min-h-24 py-2"}
        required
        maxlength="1000"
        bind:value={reason}></textarea>
    </label>
    <p class="text-sm text-slate-600">
      Academic Affairs accepts requests during the review window only.
    </p>
  </Editor>
{/if}

{#if notice}<Toast message={notice} onclose={() => (notice = "")} />{/if}
