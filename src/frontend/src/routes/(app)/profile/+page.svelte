<script lang="ts">
  import LockKeyIcon from "phosphor-svelte/lib/LockKeyIcon";
  import EyeIcon from "phosphor-svelte/lib/EyeIcon";
  import type { PageProps } from "./$types";
  import type { User } from "#lib/auth";

  let { data }: PageProps = $props();
  const user: User = $derived(data.user);
  const personalFields = [
    ["Last name and middle name", "Nguyễn Minh"],
    ["First name", "An"],
    ["Date of birth", "14 Mar 2006"],
    ["Gender", "Female"],
    ["Place of birth", "Ho Chi Minh City"],
    ["Nationality", "Vietnam"],
    ["Ethnicity", "Kinh"],
    ["Religion", "Prefer not to say"],
    ["Citizen ID", "079 ***** 001", "visible"],
    ["Citizen ID issued", "20 Mar 2024, Ho Chi Minh City"],
  ];
  const academicFields = $derived([
    ["Student ID", user.institutional_id ?? "24990001"],
    ["Enrollment date", "5 Sep 2024"],
    ["Level", "Undergraduate (Đại học)"],
    ["Program type", "Chuẩn (Standard)"],
    ["Major", "Information Technology"],
    ["Faculty", "Information Technology"],
    ["Status", "Studying"],
    ["Class and cohort", "24CTT1, cohort 2024"],
    ["Academic advisor", "Dr. Linh Nguyen"],
    ["Training mode", "Full-time"],
    ["Expected graduation", "Sep 2028"],
    ["English certificate", "IELTS 6.5, verified"],
  ]);
</script>

<svelte:head>
  <title>My profile | Portal67</title>
</svelte:head>

<div class="mb-4 flex flex-wrap items-start justify-between gap-3">
  <div>
    <h1 class="text-2xl font-bold tracking-tight text-brand-950">My profile</h1>
    <p class="mt-0.5 text-sm text-slate-600">Fields with a lock are managed by the university. Everything else is yours to edit.</p>
  </div>
  <button type="button" class="rounded border border-slate-400 bg-white px-4 py-2 text-sm font-semibold text-slate-800 shadow-sm hover:bg-slate-50">Customize fields</button>
</div>

<section class="mb-3 flex flex-wrap items-center gap-4 rounded-md border border-slate-300 bg-white p-4 shadow-sm">
  <div class="flex h-16 w-16 shrink-0 items-center justify-center rounded-full bg-brand-950 text-base font-semibold text-white">{user.full_name.split(" ").map((part: string) => part[0]).slice(-2).join("").toUpperCase()}</div>
  <div class="min-w-0 flex-1">
    <h2 class="truncate text-xl font-bold text-brand-950">{user.full_name}</h2>
    <p class="mt-0.5 text-sm text-slate-600">Student ID {user.institutional_id ?? "24990001"}, class 24CTT1, cohort 2024</p>
    <div class="mt-1.5 flex flex-wrap gap-1.5 text-[11px] font-medium">
      <span class="rounded bg-emerald-50 px-2 py-0.5 text-emerald-800">Studying</span>
      <span class="rounded bg-slate-100 px-2 py-0.5 text-slate-700">Undergraduate</span>
      <span class="rounded bg-slate-100 px-2 py-0.5 text-slate-700">Chuẩn</span>
    </div>
  </div>
  <button type="button" class="rounded border border-slate-400 bg-white px-4 py-2 text-sm font-semibold text-slate-800 shadow-sm hover:bg-slate-50">Change photo</button>
</section>

<section class="mb-3 rounded-md border border-slate-300 bg-white px-4 py-3 shadow-sm sm:px-5">
  <div class="flex flex-wrap items-start justify-between gap-2">
    <div>
      <h2 class="font-semibold text-brand-950">Personal information</h2>
      <p class="text-xs text-slate-600">Name and identity changes need a correction request with evidence.</p>
    </div>
    <button type="button" class="rounded border border-slate-400 bg-white px-4 py-1.5 text-sm font-semibold text-slate-800 shadow-sm hover:bg-slate-50">Edit details</button>
  </div>
  <dl class="mt-3 grid grid-cols-1 gap-x-5 gap-y-3 sm:grid-cols-2 xl:grid-cols-4">
    {#each personalFields as [label, value, visibility]}
      <div class="min-w-0">
        <dt class="text-xs text-slate-500">{label}</dt>
        <dd class="mt-0.5 flex items-center justify-between gap-2 text-sm font-medium text-slate-900">
          <span class="truncate">{value}</span>
          {#if visibility === "visible"}<EyeIcon size={15} class="shrink-0 text-slate-500" />{:else}<LockKeyIcon size={14} class="shrink-0 text-slate-500" />{/if}
        </dd>
      </div>
    {/each}
  </dl>
  <a href="/?request=personal-correction" class="mt-5 inline-block text-xs font-medium text-blue-800 hover:underline">Request a correction to locked fields</a>
</section>

<section class="rounded-md border border-slate-300 bg-white px-4 py-3 shadow-sm sm:px-5">
  <div class="flex flex-wrap items-start justify-between gap-2">
    <div>
      <h2 class="font-semibold text-brand-950">Academic information</h2>
      <p class="text-xs text-slate-600">Managed by Academic Affairs and read-only here.</p>
    </div>
    <button type="button" class="rounded border border-slate-400 bg-white px-4 py-1.5 text-sm font-semibold text-slate-800 shadow-sm hover:bg-slate-50">Request a correction</button>
  </div>
  <dl class="mt-3 grid grid-cols-1 gap-x-5 gap-y-3 sm:grid-cols-2 xl:grid-cols-4">
    {#each academicFields as [label, value]}
      <div class="min-w-0">
        <dt class="text-xs text-slate-500">{label}</dt>
        <dd class="mt-0.5 flex items-center justify-between gap-2 text-sm font-medium text-slate-900">
          <span class="truncate">{value}</span>
          <LockKeyIcon size={14} class="shrink-0 text-slate-500" />
        </dd>
      </div>
    {/each}
  </dl>
</section>