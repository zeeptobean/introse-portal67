<script lang="ts">
  import Personal from "./Personal.svelte";
  let photo = $state("");
  import LockKeyIcon from "phosphor-svelte/lib/LockKeyIcon";
  import CorrectionModal from "./CorrectionModal.svelte";
  import type { PageProps } from "./$types";

  let { data }: PageProps = $props();

  const user = $derived(data.user);
  const sections = $derived(data.sections ?? []);

  const canRequestCorrection = $derived(user?.role === "STUDENT");
  let correctionOpen = $state(false);
  const correctableFields = $derived.by(() => {
    if (!user) return [];
    return [
      { key: "full_name", label: "Full name", current: user.full_name },
      { key: "date_of_birth", label: "Date of birth", current: formatDate(user.date_of_birth) },
    ];
  });

  const roleLabels: Record<string, string> = {
    STUDENT: "Student",
    LECTURER: "Lecturer",
    ACADEMIC_STAFF: "Academic Affairs",
    AFFAIRS_STAFF: "Student Affairs",
    SYSTEM_ADMIN: "System Administrator",
  };

  const trackLabels: Record<string, string> = {
    STANDARD: "Chuẩn (Standard)",
    PROJECT_BASED: "Project-Based",
  };

  const teachingRoleLabels: Record<string, string> = {
    PRIMARY: "Primary lecturer",
    CO_LECTURER: "Co-lecturer",
    TA: "Teaching assistant",
  };

  const initials = $derived.by(() => {
    if (!user) return "?";
    return user.full_name
      .split(" ")
      .map((part: string) => part[0])
      .slice(-2)
      .join("")
      .toUpperCase();
  });

  const roleLabel = $derived(user ? (roleLabels[user.role] ?? user.role) : "");

  const trackLabel = $derived(
    user?.program_track ? (trackLabels[user.program_track] ?? user.program_track) : "",
  );

  function formatDate(value: string): string {
    return new Date(value).toLocaleDateString("en-GB", {
      day: "numeric",
      month: "short",
      year: "numeric",
    });
  }
</script>

{#snippet field(label: String, value: String, locked = true)}
  <div class="min-w-0">
    <dt class="text-xs text-slate-500">{label}</dt>
    <dd class="mt-0.5 flex items-center justify-between gap-2 text-sm font-medium text-slate-900">
      <span class="truncate">{value}</span>
      {#if locked}
        <span class="inline-flex shrink-0" aria-hidden="true">
          <LockKeyIcon size={14} class="text-slate-500" />
        </span>
        <span class="sr-only">(locked)</span>
      {/if}
    </dd>
  </div>
{/snippet}

{#snippet cardHeader(title: String, subtitle: String)}
  <div>
    <h2 class="font-semibold text-brand-950">{title}</h2>
    <p class="text-xs text-slate-600">{subtitle}</p>
  </div>
{/snippet}

<svelte:head>
  <title>My profile | Portal67</title>
</svelte:head>

<div class="mb-4 flex flex-wrap items-start justify-between gap-3">
  <div>
    <h1 class="text-2xl font-bold tracking-tight text-brand-950">My profile</h1>
    <p class="mt-0.5 text-sm text-slate-600">
      {canRequestCorrection
        ? "Fields with a lock are managed by the university. To change one, submit a correction request."
        : "Fields with a lock are managed by the university. Contact Academic Affairs to change one."}
    </p>
  </div>
</div>

{#if !user}
  <section class="rounded-md border border-slate-300 bg-white px-4 py-10 text-center shadow-sm">
    <h2 class="text-lg font-semibold text-brand-950">You are not signed in</h2>
    <p class="mt-1 text-sm text-slate-600">
      Sign in with your institutional ID (MSSV or MSCB) to see your profile.
    </p>
    <a
      href="/login"
      class="mt-4 inline-block rounded border border-slate-400 bg-white px-4 py-2 text-sm font-semibold text-slate-800 shadow-sm hover:bg-slate-50"
    >
      Go to sign in
    </a>
  </section>
{:else}
  <!-- Summary -->
  <section
    class="mb-3 flex flex-wrap items-center gap-4 rounded-md border border-slate-300 bg-white p-4 shadow-sm"
  >
    <div
      class="flex h-16 w-16 shrink-0 items-center justify-center rounded-full bg-brand-950 text-base font-semibold text-white"
    >
      {#if photo}<img
          src={photo}
          alt="Profile"
          class="h-16 w-16 rounded-full object-cover"
        />{:else}{initials}{/if}
    </div>
    <div class="min-w-0 flex-1">
      <h2 class="truncate text-xl font-bold text-brand-950">{user.full_name}</h2>
      <p class="mt-0.5 text-sm text-slate-600">
        {roleLabel} · ID {user.institutional_id}{#if user.cohort}, cohort {user.cohort}{/if}
      </p>
      <div class="mt-1.5 flex flex-wrap gap-1.5 text-[11px] font-medium">
        <span class="rounded bg-slate-100 px-2 py-0.5 text-slate-700">{roleLabel}</span>
        {#if user.program_track}
          <span class="rounded bg-slate-100 px-2 py-0.5 text-slate-700">
            {trackLabel}
          </span>
        {/if}
        {#if user.is_active}
          <span class="rounded bg-emerald-50 px-2 py-0.5 text-emerald-800">Active</span>
        {:else}
          <span class="rounded bg-red-50 px-2 py-0.5 text-red-700">Inactive</span>
        {/if}
      </div>
    </div>
  </section>

  <!-- Personal information (locked for every role) -->
  <section class="mb-3 rounded-md border border-slate-300 bg-white px-4 py-3 shadow-sm sm:px-5">
    {@render cardHeader(
      "Personal information",
      canRequestCorrection
        ? "Managed by the university. Changes need a correction request with evidence."
        : "Managed by the university. Contact Academic Affairs to request a change.",
    )}
    <dl class="mt-3 grid grid-cols-1 gap-x-5 gap-y-3 sm:grid-cols-2 xl:grid-cols-4">
      {@render field("Full name", user.full_name)}
      {@render field("Date of birth", formatDate(user.date_of_birth))}
    </dl>
    {#if canRequestCorrection}
      <button
        type="button"
        class="mt-5 inline-block text-xs font-medium text-blue-800 hover:underline"
        onclick={() => (correctionOpen = true)}
      >
        Request correction
      </button>
    {/if}
  </section>

  <!-- Role-specific section -->
  {#if user.role === "STUDENT"}
    <section class="mb-3 rounded-md border border-slate-300 bg-white px-4 py-3 shadow-sm sm:px-5">
      {@render cardHeader("Academic program", "Managed by Academic Affairs and read-only here.")}
      <dl class="mt-3 grid grid-cols-1 gap-x-5 gap-y-3 sm:grid-cols-2 xl:grid-cols-4">
        {#if user.program_track}
          {@render field("Program type", trackLabel)}
        {/if}
        {#if user.cohort}
          {@render field("Cohort", String(user.cohort))}
        {/if}
      </dl>
    </section>
  {:else if user.role === "LECTURER"}
    <section class="mb-3 rounded-md border border-slate-300 bg-white px-4 py-3 shadow-sm sm:px-5">
      {@render cardHeader("Teaching load", "Sections you are assigned to.")}
      {#if sections.length === 0}
        <p class="mt-3 text-sm text-slate-600">No teaching assignments yet.</p>
      {:else}
        <ul class="mt-3 divide-y divide-slate-200">
          {#each sections as section (section.id)}
            <li class="flex flex-wrap items-center justify-between gap-2 py-2">
              <div class="min-w-0">
                <p class="truncate text-sm font-medium text-slate-900">
                  {section.course.name} · {section.course.code} — {section.section_code}
                </p>
                <p class="text-xs text-slate-500">{section.term.code} · {section.term.name}</p>
              </div>
              {#if section.teaching_role}
                <span
                  class="rounded bg-slate-100 px-2 py-0.5 text-[11px] font-medium text-slate-700"
                >
                  {teachingRoleLabels[section.teaching_role] ?? section.teaching_role}
                </span>
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
    </section>
  {/if}

  {#key user.id}<Personal onphoto={(value) => (photo = value)} />{/key}
  <!-- Account information -->
  <section class="rounded-md border border-slate-300 bg-white px-4 py-3 shadow-sm sm:px-5">
    {@render cardHeader("Account", "Sign-in and account details.")}
    <dl class="mt-3 grid grid-cols-1 gap-x-5 gap-y-3 sm:grid-cols-2 xl:grid-cols-4">
      {@render field("Institutional ID", user.institutional_id)}
      {@render field("Institutional email", user.email)}
      {@render field("Role", roleLabel)}
      {@render field("Account status", user.is_active ? "Active" : "Inactive")}
      {@render field("Member since", formatDate(user.created_at))}
      {#if user.public_id}
        {@render field("Public ID", user.public_id)}
      {/if}
    </dl>
  </section>
{/if}

{#if correctionOpen && user}
  <CorrectionModal fields={correctableFields} onclose={() => (correctionOpen = false)} />
{/if}
