<script lang="ts">
  import { page } from "$app/state";
  import LockKeyIcon from "phosphor-svelte/lib/LockKeyIcon";
  import QuestionIcon from "phosphor-svelte/lib/QuestionIcon";
  import WarningCircleIcon from "phosphor-svelte/lib/WarningCircleIcon";

  let { error } = $props();
</script>

<svelte:head>
  <title>{page.status} | Portal67</title>
</svelte:head>

<section class="mx-auto flex min-h-[55vh] max-w-xl items-center justify-center">
  <div class="w-full rounded-lg border border-slate-200 bg-white p-8 text-center shadow-sm sm:p-10">
    <div
      class="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-amber-50 text-amber-700"
      aria-hidden="true"
    >
      {#if page.status === 403}
        <LockKeyIcon size={28} weight="regular" />
      {:else if page.status === 404}
        <QuestionIcon size={28} weight="regular" />
      {:else}
        <WarningCircleIcon size={28} weight="regular" />
      {/if}
    </div>
    <p class="mt-5 text-xs font-semibold uppercase tracking-[0.18em] text-slate-500">
      Error {error.status}
    </p>
    <h3 class="mx-auto mt-3 max-w-md text-lg font-semibold leading-6 text-brand-950">
      {error.message}
    </h3>
    <a
      href="/dashboard"
      class="mt-6 inline-flex rounded-md bg-brand-950 px-4 py-2.5 text-sm font-semibold text-white shadow-sm transition hover:bg-brand-900"
    >
      Return to dashboard
    </a>
  </div>
</section>
