<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import Toast from "#lib/Toast.svelte";
  import Editor from "../../(staff)/Editor.svelte";
  import { action, secondary, message, result } from "../../(staff)/staff";
  import {
    heading,
    panel,
    caption,
    roles,
    services,
    warning,
    checkWrite,
    type Rule,
  } from "../admin";
  const groups: Rule["role"][] = ["STUDENT", "LECTURER", "ACADEMIC_STAFF", "AFFAIRS_STAFF"];
  const targets = Object.keys(services) as Rule["service"][];
  const operations: Rule["operation"][] = ["read", "write"];
  let role = $state<Rule["role"]>("STUDENT");
  let rules = $state<Rule[]>([]),
    loading = $state(true),
    problem = $state(""),
    notice = $state("");
  let pending = $state<Rule & { restricted: boolean }>(),
    busy = $state(false),
    error = $state("");
  async function load() {
    loading = true;
    problem = "";
    try {
      rules = result(await api.GET("/api/admin/policies"), "Could not load access policies.");
    } catch (e) {
      problem = message(e);
    } finally {
      loading = false;
    }
  }
  onMount(() => {
    void load();
  });
  async function apply() {
    if (!pending || busy) return;
    busy = true;
    error = "";
    try {
      checkWrite(await api.PUT("/api/admin/policies", { body: pending }));
      notice =
        roles[pending.role] +
        " · " +
        services[pending.service] +
        " · " +
        pending.operation +
        (pending.restricted ? " restricted." : " restored to role defaults.");
      pending = undefined;
      await load();
    } catch (e) {
      error = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head><title>Access policies | Portal67</title></svelte:head>
<header>
  <h1 class={heading}>Access policies</h1>
  <p class={caption}>
    Choose a role to manage its access. The number beside each role counts active restrictions.
  </p>
</header>
{#if problem}<p class="rounded bg-red-50 p-4 text-red-900" role="alert">
    {problem}
    <button class="underline" onclick={load}>Retry</button>
  </p>
{:else if loading}<p role="status">Loading policies…</p>
{:else}
  <nav aria-label="Roles" class="flex flex-wrap gap-2">
    {#each groups as group}
      {@const count = rules.filter((r) => r.role === group).length}
      <button
        aria-pressed={role === group}
        class={secondary +
          " bg-white aria-pressed:border-brand-950 aria-pressed:bg-brand-950 aria-pressed:text-white"}
        onclick={() => (role = group)}
      >
        {roles[group]}
        <span class="ml-1 text-xs">({count})</span>
      </button>
    {/each}
  </nav>
  <section class={panel + " overflow-hidden"}>
    <header class="border-b border-slate-200 px-5 py-4">
      <h2 class="font-semibold">{roles[role]} restrictions</h2>
      <dl class="mt-3 grid gap-3 text-sm text-slate-700 sm:grid-cols-2">
        <div>
          <dt class="font-semibold text-brand-950">Default</dt>
          <dd>
            Normal role permissions apply. For example, students can view only their own grades.
          </dd>
        </div>
        <div>
          <dt class="font-semibold text-amber-900">Restricted</dt>
          <dd>
            Restrict blocks this action for everyone in the role. Restore removes the block and
            returns to normal permissions.
          </dd>
        </div>
      </dl>
    </header>
    <div
      class="grid grid-cols-[1.3fr_1fr_1fr] gap-2 bg-slate-50 px-4 py-3 text-xs font-semibold text-slate-600"
    >
      <span>Service</span>
      <span>Read (view)</span>
      <span>Write (submit or change)</span>
    </div>
    {#each targets as service}
      <div
        class="grid grid-cols-[1.3fr_1fr_1fr] items-center gap-2 border-t border-slate-200 px-4 py-3 [overflow-wrap:anywhere]"
      >
        <span class="font-medium">{services[service]}</span>
        {#each operations as operation}
          {@const restricted = rules.some(
            (r) => r.role === role && r.operation === operation && r.service === service,
          )}
          {#if service === "identity" && operation === "write"}<span class="text-xs text-slate-500">
              Unavailable
            </span>
          {:else}
            <div class="flex flex-wrap items-center gap-x-4 gap-y-1">
              <span
                class={restricted
                  ? "rounded bg-amber-50 px-2 py-1 text-xs font-medium text-amber-900"
                  : "text-slate-600"}
              >
                {restricted ? "Restricted" : "Default"}
              </span>
              <button
                class={action}
                aria-label={(restricted ? "Restore " : "Restrict ") +
                  services[service] +
                  " " +
                  operation}
                onclick={() => {
                  pending = { role, service, operation, restricted: !restricted };
                  error = "";
                }}
              >
                {restricted ? "Restore" : "Restrict"}
              </button>
            </div>
          {/if}
        {/each}
      </div>
    {/each}
  </section>
  <p class={caption}>
    Staff directory restrictions apply to directory lookups only. Sign-in, session controls and
    administration stay available.
  </p>
{/if}
{#if pending}
  <Editor
    title={pending.restricted ? "Restrict access?" : "Restore role defaults?"}
    description={[roles[pending.role], services[pending.service], pending.operation].join(" · ")}
    submit={pending.restricted ? "Restrict access" : "Restore defaults"}
    danger={pending.restricted}
    {busy}
    {error}
    onclose={() => (pending = undefined)}
    onsave={apply}
  >
    {#if pending.restricted}<p class={warning}>
        This immediately blocks {pending.operation} requests to {services[pending.service]} for everyone
        with the {roles[pending.role]} role, including requests from the dashboard.
      </p>
    {:else}<p>
        This removes the restriction. The service still checks each user's role and permissions.
      </p>{/if}
  </Editor>
{/if}
{#if notice}<Toast message={notice} onclose={() => (notice = "")} />{/if}
