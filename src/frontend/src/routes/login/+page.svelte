<script lang="ts">
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
  import { api, apiErrorMessage } from "#lib/api";
  import { setStoredUser } from "#lib/auth";

  let email = $state("");
  let password = $state("");
  let failed = $state(false);
  let errorMessage = $state("");
  let submitting = $state(false);

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault();
    if (submitting) return;

    failed = false;
    errorMessage = "";

    if (!email || !password) {
      failed = true;
      errorMessage = "Enter your email and password.";
      return;
    }

    submitting = true;
    try {
      const { data, error, response } = await api.POST("/api/auth/login", {
        body: { email, password },
      });
      if (error || !data) {
        failed = true;
        errorMessage = await apiErrorMessage(response);
        return;
      }
      setStoredUser(data);
      const next = page.url.searchParams.get("next");
      await goto(next && next.startsWith("/") ? next : "/");
    } finally {
      submitting = false;
    }
  }
</script>

<svelte:head>
  <title>Sign in · Portal67</title>
</svelte:head>

<div class="flex min-h-screen">
  <!-- Brand panel -->
  <aside
    class="hidden w-[45%] flex-col justify-between bg-brand-950 px-12 py-10 text-white lg:flex"
  >
    <p class="text-2xl font-bold tracking-tight">Portal67</p>

    <div class="max-w-md">
      <h1 class="text-5xl leading-tight font-bold">
        Your classes, grades and paperwork in one place.
      </h1>
      <p class="mt-6 text-lg text-slate-300">
        For students, lecturers and academic staff of the Faculty of Information
        Technology, HCMUS.
      </p>
    </div>

    <p class="text-sm text-slate-400">
      Course project prototype with fictional records.
    </p>
  </aside>

  <!-- Sign-in panel -->
  <main class="flex flex-1 items-center justify-center px-6 py-12">
    <div class="w-full max-w-md">
      <h2 class="text-3xl font-bold text-slate-900">Sign in</h2>
      <p class="mt-2 text-slate-500">
        Use your pre-provisioned institutional account.
      </p>

      {#if failed}
        <div
          class="mt-6 flex gap-3 rounded-lg border border-red-200 bg-red-50 p-4"
          role="alert"
        >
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
              {errorMessage ||
                "Check your email and password, or contact staff if your account is inactive."}
            </p>
          </div>
        </div>
      {/if}

      <form class="mt-6 space-y-5" onsubmit={handleSubmit} novalidate>
        <div>
          <label
            for="email"
            class="mb-1.5 block text-sm font-semibold text-slate-700"
          >
            Email
          </label>
          <input
            id="email"
            name="email"
            type="email"
            autocomplete="username"
            bind:value={email}
            class="w-full rounded-lg border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm outline-none focus:border-brand-900 focus:ring-2 focus:ring-brand-900/20"
          />
        </div>

        <div>
          <label
            for="password"
            class="mb-1.5 block text-sm font-semibold text-slate-700"
          >
            Password
          </label>
          <input
            id="password"
            name="password"
            type="password"
            autocomplete="current-password"
            bind:value={password}
            class="w-full rounded-lg border border-slate-300 bg-white px-3.5 py-2.5 text-slate-900 shadow-sm outline-none focus:border-brand-900 focus:ring-2 focus:ring-brand-900/20"
          />
        </div>

        <button
          type="submit"
          disabled={submitting}
          class="w-full rounded-lg bg-brand-950 px-4 py-3 font-semibold text-white transition hover:bg-brand-800 focus:ring-2 focus:ring-brand-900/40 focus:outline-none disabled:cursor-not-allowed disabled:opacity-60"
        >
          {submitting ? "Signing in…" : "Sign in"}
        </button>

        <button
          type="button"
          class="w-full rounded-lg border border-slate-300 bg-white px-4 py-3 font-semibold text-slate-800 shadow-sm transition hover:bg-slate-50 focus:ring-2 focus:ring-brand-900/20 focus:outline-none"
        >
          Continue with university SSO
        </button>
      </form>
    </div>
  </main>
</div>