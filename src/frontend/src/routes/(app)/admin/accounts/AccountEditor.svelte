<script lang="ts">
  import { onMount, untrack } from "svelte";
  import { apiErrorMessage } from "#lib/util";
  import { goto } from "$app/navigation";
  import { api, clearSession } from "#lib/api/client";
  import { dateKey } from "#lib/academics/calendar";
  import Editor from "../../(staff)/Editor.svelte";
  import { field, message, result } from "../../(staff)/staff";
  import {
    roles,
    warning,
    checkWrite,
    checkPassword,
    accountProfile,
    numericId,
    type Profile,
    type Account,
    type Settings,
  } from "../admin";

  const titles = {
    create: "Create account",
    edit: "Edit account",
    password: "Reset password",
    sessions: "Sign out everywhere",
  };
  let {
    kind,
    account,
    self,
    onclose,
    onfinish,
  }: {
    kind: keyof typeof titles;
    account?: Account;
    self: boolean;
    onclose: () => void;
    onfinish: (message: string, failed?: boolean) => void;
  } = $props();
  const initial = untrack(() => account);
  let name = $state(initial?.full_name ?? ""),
    email = $state(initial?.email ?? ""),
    role = $state<Profile["role"]>(initial?.role ?? "STUDENT");
  let active = $state(initial?.is_active ?? true),
    track = $state<Profile["program_track"]>(
      initial?.program_track === "PROJECT_BASED" ? "PROJECT_BASED" : "STANDARD",
    ),
    cohort = $state(initial?.cohort ?? new Date().getFullYear());
  let identifier = $state(""),
    birth = $state(""),
    password = $state(""),
    confirmation = $state("");
  let settings = $state<Settings>(),
    error = $state(""),
    busy = $state(false);
  const needsPassword = $derived(kind === "password" || kind === "create");

  async function getSettings() {
    error = "";
    try {
      settings = result(
        await api.GET("/api/admin/security"),
        "Could not read the password requirements.",
      );
    } catch (e) {
      error = message(e);
    }
  }
  onMount(() => {
    if (needsPassword) void getSettings();
  });

  async function save() {
    if (busy) return;
    error = "";
    busy = true;
    try {
      if (needsPassword) {
        if (!settings) throw new Error("Load the password requirements before saving.");
        checkPassword(password, confirmation, settings);
      }
      if (kind === "create") {
        const id = identifier.trim();
        if (!id || /[\s@]/.test(id) || new TextEncoder().encode(id).length > 30)
          throw new Error("Use an institutional ID of up to 30 bytes without spaces or @.");
        checkWrite(
          await api.POST("/api/admin/accounts", {
            body: {
              ...accountProfile(name, email, role, track, cohort),
              institutional_id: id,
              date_of_birth: birth,
              password,
            },
          }),
        );
        onfinish("Created account " + id + ". Directory updates may take a moment.");
        return;
      }
      if (!account) return;
      const params = { path: { id: numericId(account.id) } };
      const version = account.version;
      let response;
      if (kind === "edit") {
        if (self && (!active || role !== "SYSTEM_ADMIN"))
          throw new Error("You cannot deactivate or demote yourself.");
        response = await api.PUT("/api/admin/accounts/{id}", {
          params,
          body: { ...accountProfile(name, email, role, track, cohort), version, is_active: active },
        });
      } else if (kind === "password") {
        response = await api.PUT("/api/admin/accounts/{id}/password", {
          params,
          body: { version, password },
        });
      } else {
        response = await api.DELETE("/api/admin/accounts/{id}/sessions", { params });
      }
      if (
        response.response.status === 409 &&
        apiErrorMessage(response.error) === "account has changed"
      ) {
        onfinish("Account changed. Review the refreshed account before retrying.", true);
        return;
      }
      checkWrite(response);
      if (self) {
        clearSession();
        await goto("/login", { replace: true, refreshAll: true });
        return;
      }
      const saved = {
        edit: "Account updated.",
        password: "Password reset.",
        sessions: "Sign-out complete.",
      };
      onfinish(saved[kind] + " All sessions ended for " + account.institutional_id + ".");
    } catch (e) {
      error = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<Editor
  title={titles[kind]}
  description={account
    ? account.full_name + " · " + account.institutional_id
    : "The new account will be active immediately."}
  submit={kind === "edit" ? "Save changes" : titles[kind]}
  danger={kind === "sessions" || (!active && kind === "edit")}
  {busy}
  {error}
  {onclose}
  onsave={save}
>
  {#if kind === "create"}
    <div class="grid gap-4 sm:grid-cols-2">
      <label>
        Institutional ID
        <input class={field} required maxlength="30" bind:value={identifier} />
      </label>
      <label>
        Date of birth
        <input class={field} required type="date" max={dateKey(new Date())} bind:value={birth} />
      </label>
    </div>
  {/if}
  {#if kind === "create" || kind === "edit"}
    <div class="grid gap-4 sm:grid-cols-2">
      <label>
        Full name
        <input class={field} required maxlength="200" bind:value={name} />
      </label>
      <label>
        Email
        <input class={field} type="email" required maxlength="254" bind:value={email} />
      </label>
      <label>
        Role
        <select class={field} bind:value={role} disabled={self}>
          {#each Object.entries(roles) as [value, label]}<option {value}>{label}</option>{/each}
        </select>
      </label>
      {#if kind === "edit"}
        <label>
          Account status
          <select class={field} bind:value={active} disabled={self}>
            <option value={true}>Active</option>
            <option value={false}>Inactive</option>
          </select>
        </label>
      {/if}
      {#if role === "STUDENT"}
        <label>
          Study track
          <select class={field} required bind:value={track}>
            <option value="STANDARD">Standard</option>
            <option value="PROJECT_BASED">Project-based</option>
          </select>
        </label>
        <label>
          Cohort year
          <input class={field} type="number" min="2000" max="2100" required bind:value={cohort} />
        </label>
      {/if}
    </div>
  {/if}
  {#if needsPassword}
    {#if settings}
      <div class="grid gap-4 sm:grid-cols-2">
        <label>
          New password
          <input
            class={field}
            required
            autocomplete="new-password"
            type="password"
            bind:value={password}
          />
        </label>
        <label>
          Confirm password
          <input
            class={field}
            required
            autocomplete="new-password"
            type="password"
            bind:value={confirmation}
          />
        </label>
      </div>
      <p class="text-slate-600">
        Use at least {settings.min_password_length} characters{settings.require_digit
          ? ", including a digit"
          : ""}.
      </p>
    {:else if error}<button type="button" class="underline" onclick={getSettings}>
        Retry loading password requirements
      </button>
    {:else}<p role="status">Loading password requirements…</p>{/if}
  {/if}
  {#if account}
    <div class={warning}>
      {#if kind === "edit" && !active}This account will lose access. Existing records are retained.{/if}
      {#if self}This ends your current session and all other sessions. Sign in again to continue.
      {:else}This ends all active sessions for {account.institutional_id}.{/if}
    </div>
  {/if}
</Editor>
