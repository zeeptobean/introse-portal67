<script lang="ts">
  import { api } from "#lib/api/client";
  import Toast from "#lib/Toast.svelte";
  import { action, primary, field, secondary, badge, result } from "../../(staff)/staff";
  import { roles, heading, caption, type Account } from "../admin";
  import type { PageProps } from "./$types";
  import Records from "../Records.svelte";
  import AccountEditor from "./AccountEditor.svelte";
  import PlusIcon from "phosphor-svelte/lib/PlusIcon";
  let { data }: PageProps = $props();
  let search = $state(""),
    query = $state(""),
    revision = $state(0),
    notice = $state(""),
    conflict = $state(false);
  let editor = $state<{ kind: "create" | "edit" | "password" | "sessions"; account?: Account }>();
  function filter(value: string) {
    search = value.trim();
    query = search;
    revision++;
  }
  async function load(before?: number) {
    return result(
      await api.GET("/api/admin/accounts", {
        params: { query: { q: query || undefined, before } },
      }),
      "Could not load accounts.",
    );
  }
  function finish(message: string, failed = false) {
    conflict = failed;
    editor = undefined;
    notice = message;
    revision++;
  }
</script>

<svelte:head><title>Accounts | Portal67</title></svelte:head>
<header class="flex flex-wrap items-center justify-between gap-3">
  <div>
    <h1 class={heading}>Accounts</h1>
    <p class={caption}>Manage sign-in access, roles and student profiles.</p>
  </div>
  <button
    class={primary + " inline-flex items-center gap-2"}
    onclick={() => (editor = { kind: "create" })}
  >
    <span class="inline-flex shrink-0" aria-hidden="true">
      <PlusIcon size={17} />
    </span>
    Create account
  </button>
</header>
<form
  class="flex flex-wrap items-end gap-2"
  onsubmit={(e) => {
    e.preventDefault();
    filter(search);
  }}
>
  <label class="min-w-44 max-w-lg grow font-medium">
    Find an account
    <input
      type="search"
      class={field}
      placeholder="Institutional ID, email or full name"
      bind:value={search}
    />
  </label>
  <button class={secondary}>Search</button>
  {#if query}<button type="button" class={action + " min-h-10 px-2"} onclick={() => filter("")}>
      Clear search
    </button>{/if}
</form>
{#key revision}
  <Records {load} empty="No accounts found. Try a different ID, email or name.">
    {#snippet children(rows)}
      <ul class="divide-y divide-slate-200">
        {#each rows as account (account.id)}
          <li
            class="grid gap-3 px-5 py-4 sm:grid-cols-[minmax(0,1fr)_minmax(9rem,0.6fr)_auto] sm:items-center"
          >
            <div class="min-w-0 wrap-anywhere">
              <h2 class="font-semibold">
                {account.full_name}
                <span class="text-xs font-normal text-slate-500">#{account.id}</span>
                {#if account.id === data.user?.id}<span
                    class="ml-1 text-xs font-normal text-slate-600"
                  >
                    (you)
                  </span>{/if}
              </h2>
              <p class="mt-1 text-slate-600">{account.institutional_id} · {account.email}</p>
            </div>
            <div>
              <p class="font-medium">{roles[account.role]}</p>
              {#if account.role === "STUDENT"}<p class={caption}>
                  {account.program_track === "PROJECT_BASED" ? "Project-based" : "Standard"} · {account.cohort}
                </p>{/if}
            </div>
            <div class="sm:text-right">
              <span
                class={account.is_active
                  ? badge
                  : "rounded-full bg-slate-100 px-2.5 py-1 text-xs font-medium text-slate-600"}
              >
                {account.is_active ? "Active" : "Inactive"}
              </span>
              <div
                class="mt-2 flex flex-wrap gap-x-4 gap-y-2"
                role="group"
                aria-label={"Actions for " + account.institutional_id}
              >
                <button class={action} onclick={() => (editor = { kind: "edit", account })}>
                  Edit
                </button>
                <button class={action} onclick={() => (editor = { kind: "password", account })}>
                  Reset password
                </button>
                <button
                  class="font-semibold text-red-800 hover:underline"
                  onclick={() => (editor = { kind: "sessions", account })}
                >
                  Sign out everywhere
                </button>
              </div>
            </div>
          </li>
        {/each}
      </ul>
    {/snippet}
  </Records>
{/key}
{#if editor}
  <AccountEditor
    {...editor}
    self={editor.account?.id === data.user?.id}
    onclose={() => (editor = undefined)}
    onfinish={finish}
  />
{/if}
{#if notice}<Toast error={conflict} message={notice} onclose={() => (notice = "")} />{/if}
