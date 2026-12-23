<script lang="ts">
  import { goto } from "$app/navigation";
  import { api, saveSession } from "#lib/api/client";

  import { page } from "$app/state";
  import { onMount, tick } from "svelte";
  import EyeIcon from "phosphor-svelte/lib/EyeIcon";
  import EyeSlashIcon from "phosphor-svelte/lib/EyeSlashIcon";
  import Panel from "#lib/Panel.svelte";

  // These identifiers match db/seeds/00001_demo_users.sql. Authentication still uses the login form.
  const accounts = [
    ["24120001", "Nguyen Van An", "Student, Standard"],
    ["24120002", "Tran Thi Binh", "Student, Standard"],
    ["GV0001", "Le Hoang Cuong", "Lecturer"],
    ["GV0002", "Pham Minh Dung", "Lecturer"],
    ["NV0002", "Hoang Van Giang", "Academic Affairs"],
    ["NV0001", "Vo Thi Em", "Student Affairs"],
    ["QT0001", "Do Thi Hoa", "System administrator"],
  ] as const;
  let demo = $state(false);
  let passwordInput: HTMLInputElement;
  onMount(() => {
    demo = page.url.searchParams.get("demo") === "1";
  });
  async function selectAccount(id: string) {
    identifier = id;
    password = "";
    visible = false;
    errorString = null;
    demo = false;
    await tick();
    passwordInput.focus();
  }

  let identifier = $state("");
  let password = $state("");
  let visible = $state(false);
  let signingIn = $state(false);
  let errorString: string | null = $state(null);

  async function login(e: SubmitEvent) {
    e.preventDefault();
    if (signingIn) return;
    signingIn = true;
    visible = false;
    errorString = null;
    const unavailable = "Could not sign in right now. Please try again later.";
    try {
      const { response, data } = await api.POST("/api/auth/login", {
        body: { identifier, password },
      });
      if (!response.ok || !data) {
        if ([400, 401, 403].includes(response.status))
          errorString = "Check your ID or email and password, then try again.";
        else if (response.status === 429)
          errorString = "Too many sign-in attempts. Please try again later.";
        else errorString = unavailable;
        return;
      }
      saveSession(data);
      let destination = "/profile";
      if (data.user.role === "SYSTEM_ADMIN") destination = "/admin/accounts";
      if (data.user.role === "LECTURER") destination = "/lecturer";
      if (data.user.role === "STUDENT") destination = "/dashboard";
      if (data.user.role === "ACADEMIC_STAFF" || data.user.role === "AFFAIRS_STAFF")
        destination = "/work";
      await goto(destination, { refreshAll: true });
    } catch {
      errorString = unavailable;
    } finally {
      signingIn = false;
    }
  }
</script>

<svelte:head>
  <title>Sign in - Portal67</title>
</svelte:head>

<div class="flex min-h-screen">
  <!-- Brand panel -->
  <aside
    class="hidden w-[45%] flex-col justify-between bg-brand-950 px-12 py-10 text-white lg:flex select-none"
  >
    <p class="text-2xl font-bold tracking-tight">Portal67</p>

    <div class="max-w-md">
      <h1 class="text-5xl leading-tight font-bold">
        Your classes, grades and paperwork in one place.
      </h1>
      <p class="mt-6 text-lg text-slate-300">
        For students, lecturers and academic staff of the Faculty of Information Technology, HCMUS.
      </p>
    </div>

    <p class="text-slate-400 text-xs">Course project prototype with fictional records.</p>
  </aside>

  <!-- Sign-in panel -->
  <main class="flex flex-1 items-center justify-center px-6 py-12">
    <div class="w-full max-w-md">
      <h2 class="text-3xl font-bold text-slate-900 select-none">Sign in</h2>

      {#if errorString}
        <div class="mt-6 flex gap-3 rounded-lg border border-red-200 bg-red-50 p-4" role="alert">
          <svg
            class="mt-0.5 h-5 w-5 shrink-0 text-red-600"
            viewBox="0 0 20 20"
            fill="currentColor"
            aria-hidden="true"
          >
            <path
              fill-rule="evenodd"
              d="M8.485 2.495c.673-1.167 2.357-1.167 3.03 0l6.28 10.875c.673 1.167-.17 2.625-1.516 2.625H3.72c-1.347 0-2.189-1.458-1.515-2.625L8.485 2.495ZM10 5a.75.75 0 0 1 .75.75v3.5a.75.75 0 0 1-1.5 0v-3.5A.75.75 0 0 1 10 5Zm0 9a1 1 0 1 0 0-2 1 1 0 0 0 0 2Z"
              clip-rule="evenodd"
            />
          </svg>
          <div>
            <p class="font-semibold text-red-800">Sign-in failed</p>
            <p class="mt-1 text-sm text-red-700">
              {errorString}
            </p>
          </div>
        </div>
      {/if}

      <form class="mt-6 space-y-5" onsubmit={login}>
        <!-- <input type="hidden" name="next" value={next} /> -->
        <div>
          <label
            for="identifier"
            class="mb-1.5 block text-sm font-semibold text-slate-700 select-none"
          >
            MSSV / MSCB or registered email
          </label>
          <input
            id="identifier"
            type="text"
            bind:value={identifier}
            autocomplete="username"
            required
            class="w-full rounded-lg border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm outline-none focus:border-brand-900 focus:ring-2 focus:ring-brand-900/20"
          />
        </div>

        <div>
          <label
            for="password"
            class="mb-1.5 block text-sm font-semibold text-slate-700 select-none"
          >
            Password
          </label>
          <div class="relative">
            <input
              id="password"
              bind:this={passwordInput}
              type={visible ? "text" : "password"}
              bind:value={password}
              autocomplete="current-password"
              required
              class="w-full rounded-lg border border-slate-300 bg-white pl-3.5 pr-12 py-2.5 text-slate-900 shadow-sm outline-none focus:border-brand-900 focus:ring-2 focus:ring-brand-900/20"
            />
            <button
              type="button"
              aria-controls="password"
              aria-label={visible ? "Hide password" : "Show password"}
              onclick={() => (visible = !visible)}
              class="absolute inset-y-0 right-0 grid w-12 place-items-center rounded-lg text-slate-600 hover:text-brand-950 focus-visible:ring-2 focus-visible:ring-brand-900"
            >
              {#if visible}
                <EyeSlashIcon size={21} aria-hidden="true" />
              {:else}
                <EyeIcon size={21} aria-hidden="true" />
              {/if}
            </button>
          </div>
        </div>

        <button
          type="submit"
          disabled={signingIn}
          class="w-full rounded-lg bg-brand-950 px-4 py-3 font-semibold text-white transition hover:bg-brand-800 focus:ring-2 focus:ring-brand-900/40 focus:outline-none"
        >
          {signingIn ? "Signing in…" : "Sign in"}
        </button>

        <button
          type="button"
          disabled={signingIn}
          onclick={() => (demo = true)}
          class="w-full rounded-lg border border-slate-300 bg-white px-4 py-3 font-semibold text-slate-800 shadow-sm transition hover:bg-slate-50 focus:ring-2 focus:ring-brand-900/20 focus:outline-none"
        >
          Choose a demo account
        </button>
      </form>
    </div>
  </main>
</div>

{#if demo}
  <Panel
    title="Choose a demo account"
    description="Pick a seeded account, then enter its password to sign in."
    onclose={() => (demo = false)}
  >
    <div class="divide-y divide-slate-200">
      {#each accounts as [id, name, role] (id)}
        <button
          class="flex w-full items-center justify-between gap-3 rounded-lg px-3 py-3 text-left hover:bg-slate-50 focus-visible:bg-blue-50"
          onclick={() => selectAccount(id)}
        >
          <span>
            <strong class="block">{role}</strong>
            <span class="text-slate-600">{name}</span>
          </span>
          <span class="font-mono text-xs">{id}</span>
        </button>
      {/each}
    </div>
  </Panel>
{/if}
