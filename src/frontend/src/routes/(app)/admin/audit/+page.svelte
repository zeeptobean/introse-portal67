<script lang="ts">
  import { api } from "#lib/api/client";
  import Panel from "#lib/Panel.svelte";
  import { displayTime, action, field, secondary, result } from "../../(staff)/staff";
  import { heading, caption, numericId, type AuditEvent } from "../admin";
  import Records from "../Records.svelte";
  const actions = [
    "login",
    "access.denied",
    "account.created",
    "account.updated",
    "credentials.reset",
    "sessions.revoked",
    "policy.updated",
    "security.updated",
  ];
  let actor = $state(""),
    eventName = $state(""),
    error = $state("");
  let filters = $state<{ actor_id?: number; action?: string }>({});
  let selected = $state<AuditEvent>();
  function search() {
    error = "";
    try {
      filters = {
        actor_id: actor.trim() ? numericId(actor.trim()) : undefined,
        action: eventName.trim() || undefined,
      };
    } catch {
      error = "Enter a positive numeric actor ID.";
    }
  }
  async function load(before?: number) {
    return result(
      await api.GET("/api/admin/audit", { params: { query: { ...filters, before } } }),
      "Could not load the audit log.",
    );
  }
</script>

<svelte:head><title>Audit log | Portal67</title></svelte:head>
<header>
  <h1 class={heading}>Audit log</h1>
  <p class={caption}>
    Review sign-in attempts, denied access and administrator changes. Times use campus time (UTC+7).
  </p>
</header>
<form
  class="flex flex-wrap items-end gap-3"
  onsubmit={(e) => {
    e.preventDefault();
    search();
  }}
>
  <label class="font-medium">
    Actor ID
    <input class={field} placeholder="Numeric user ID" inputmode="numeric" bind:value={actor} />
  </label>
  <label class="font-medium">
    Action
    <input class={field} placeholder="All actions" list="actions" bind:value={eventName} />
  </label>
  <datalist id="actions">
    {#each actions as value}<option {value}></option>{/each}
  </datalist>
  <button class={secondary}>Filter events</button>
  <button
    type="button"
    class={action + " min-h-10 px-2"}
    onclick={() => {
      actor = "";
      eventName = "";
      search();
    }}
  >
    Clear filters
  </button>
</form>
{#if error}<p role="alert" class="text-red-800">{error}</p>{/if}
{#key filters}
  <Records {load} empty="No events match these filters.">
    {#snippet children(rows)}
      <div class="overflow-x-auto">
        <table class="w-full text-left sm:whitespace-nowrap">
          <thead class="max-sm:sr-only bg-slate-50 text-xs text-slate-600 [&_th]:px-4 [&_th]:py-3">
            <tr>
              <th>Time</th>
              <th>Action</th>
              <th>Actor ID</th>
              <th>Target</th>
              <th>Client IP</th>
              <th>HTTP status</th>
            </tr>
          </thead>
          <tbody>
            {#each rows as row (row.id)}
              <tr
                class="border-t border-slate-200 hover:bg-slate-50 max-sm:grid max-sm:grid-cols-[1fr_auto] max-sm:gap-1 max-sm:p-4 sm:[&_td]:px-4 sm:[&_td]:py-3"
              >
                <td
                  class="max-sm:row-start-2 max-sm:col-span-2 max-sm:text-xs max-sm:text-slate-600"
                >
                  {displayTime(row.occurred_at)}
                </td>
                <td>
                  <button class={action} onclick={() => (selected = row)}>{row.action}</button>
                </td>
                <td class="max-sm:row-start-3 max-sm:text-xs">
                  <span class="sm:hidden">Actor</span>
                  {row.actor_id ?? "Unknown"}
                </td>
                <td class="max-w-64 truncate max-sm:hidden">{row.target || "—"}</td>
                <td class="max-sm:hidden">{row.client_ip || "—"}</td>
                <td class="max-sm:col-start-2 max-sm:row-start-1">
                  <span
                    class={"rounded px-2 py-1 text-xs font-semibold " +
                      (row.status >= 400
                        ? "bg-red-50 text-red-800"
                        : "bg-emerald-50 text-emerald-800")}
                  >
                    {row.status}
                  </span>
                </td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/snippet}
  </Records>
{/key}
{#if selected}
  <Panel
    drawer
    title={selected.action}
    description={"Event #" + selected.id + " · " + displayTime(selected.occurred_at) + " (UTC+7)"}
    onclose={() => (selected = undefined)}
  >
    <dl
      class="grid grid-cols-[auto_1fr] gap-x-5 gap-y-4 wrap-anywhere [&_dt]:text-slate-600 [&_dd]:font-medium"
    >
      <dt>Actor ID</dt>
      <dd>{selected.actor_id ?? "Unknown"}</dd>
      <dt>Target</dt>
      <dd>{selected.target || "—"}</dd>
      <dt>Client IP</dt>
      <dd>{selected.client_ip || "—"}</dd>
      <dt>HTTP status</dt>
      <dd>{selected.status}</dd>
    </dl>
    <h3 class="mt-6 mb-2 font-semibold">Event details</h3>
    <pre class="rounded bg-slate-50 p-4 text-xs wrap-anywhere whitespace-pre-wrap">{JSON.stringify(
        selected.details ?? {},
        null,
        2,
      )}</pre>
  </Panel>
{/if}
