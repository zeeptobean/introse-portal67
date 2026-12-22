<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import Toast from "#lib/Toast.svelte";
  import Editor from "../../(staff)/Editor.svelte";
  import { field, primary, secondary, message, result } from "../../(staff)/staff";
  import { caption, heading, panel, checkWrite, type Settings } from "../admin";
  let current = $state<Settings>(),
    draft = $state<Settings>(),
    problem = $state(""),
    notice = $state("");
  let confirming = $state(false),
    busy = $state(false),
    error = $state("");
  const fields = {
    min_password_length: "Minimum password length",
    require_digit: "Require a digit",
    identifier_limit: "Failures per account",
    ip_limit: "Attempts per IP address",
  };
  const keys = Object.keys(fields) as (keyof Settings)[];
  const changes = $derived(keys.filter((key) => draft?.[key] !== current?.[key]));
  function format(value: number | boolean) {
    if (typeof value === "number") return String(value);
    return value ? "Yes" : "No";
  }
  async function read() {
    return result(await api.GET("/api/admin/security"), "Could not load security settings.");
  }
  async function load() {
    problem = "";
    try {
      current = await read();
      draft = { ...current };
    } catch (e) {
      problem = message(e);
    }
  }
  onMount(() => {
    void load();
  });
  async function save() {
    if (!draft || busy) return;
    busy = true;
    error = "";
    try {
      const latest = await read();
      if (keys.some((key) => latest[key] !== current?.[key])) {
        current = latest;
        draft = { ...latest };
        confirming = false;
        problem =
          "Another administrator changed these settings. Review the latest values before editing again.";
        return;
      }
      checkWrite(await api.PUT("/api/admin/security", { body: draft }));
      current = { ...draft };
      confirming = false;
      notice = "Security settings saved.";
    } catch (e) {
      error = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head><title>Security settings | Portal67</title></svelte:head>
<header>
  <h1 class={heading}>Security settings</h1>
  <p class={caption}>Set password requirements and sign-in limits for every account.</p>
</header>
{#if problem}<p role="alert" class="rounded bg-amber-50 p-4 text-amber-950">
    {problem}
    {#if !draft}<button class="underline" onclick={load}>Retry</button>{/if}
  </p>{/if}
{#if current && draft}
  <form
    class="max-w-4xl space-y-4"
    onsubmit={(e) => {
      e.preventDefault();
      problem = "";
      error = "";
      confirming = true;
    }}
  >
    <fieldset class={panel + " p-5"}>
      <h2 class="text-base font-semibold">Passwords</h2>
      <p class={caption}>
        New accounts and password resets use these rules. Existing passwords stay valid.
      </p>
      <div class="mt-4 grid items-end gap-5 sm:grid-cols-2">
        <label class="font-medium">
          Minimum length (12–128 characters)
          <input
            class={field}
            type="number"
            required
            min="12"
            max="128"
            bind:value={draft.min_password_length}
          />
        </label>
        <label class="flex min-h-10 items-center gap-2">
          <input
            type="checkbox"
            class="size-4 accent-brand-950"
            bind:checked={draft.require_digit}
          />
          <span>Require at least one digit</span>
        </label>
      </div>
    </fieldset>
    <fieldset class={panel + " p-5"}>
      <h2 class="text-base font-semibold">Sign-in limits</h2>
      <p class={caption}>
        Limits apply over 15 minutes. Email and institutional ID share the same account counter.
      </p>
      <div class="mt-4 grid gap-5 sm:grid-cols-2">
        <label class="font-medium">
          Failures per account (1–5)
          <input
            class={field}
            type="number"
            required
            min="1"
            max="5"
            bind:value={draft.identifier_limit}
          />
        </label>
        <label class="font-medium">
          Attempts per IP address (1–30)
          <input
            class={field}
            type="number"
            required
            min="1"
            max="30"
            bind:value={draft.ip_limit}
          />
        </label>
      </div>
    </fieldset>
    <div class="flex flex-wrap gap-3">
      <button class={primary} disabled={!changes.length || busy}>Review changes</button>
      <button
        type="button"
        class={secondary}
        disabled={!changes.length || busy}
        onclick={() => {
          if (current) draft = { ...current };
        }}
      >
        Discard changes
      </button>
    </div>
  </form>
  {#if confirming}
    <Editor
      title="Apply security settings?"
      description="These changes take effect immediately for all roles."
      submit="Save settings"
      {busy}
      {error}
      onclose={() => (confirming = false)}
      onsave={save}
    >
      {#each changes as key}<p class="flex justify-between gap-3">
          <span>{fields[key]}</span>
          <strong>{format(current[key])} → {format(draft[key])}</strong>
        </p>{/each}
    </Editor>
  {/if}
{:else if !problem}<p role="status">Loading settings…</p>{/if}
{#if notice}<Toast message={notice} onclose={() => (notice = "")} />{/if}
