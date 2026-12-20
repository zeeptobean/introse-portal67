<script lang="ts">
  import BellIcon from "phosphor-svelte/lib/BellIcon";
  import CalendarBlankIcon from "phosphor-svelte/lib/CalendarBlankIcon";
  import CaretDownIcon from "phosphor-svelte/lib/CaretDownIcon";
  import ClockIcon from "phosphor-svelte/lib/ClockIcon";
  import ClipboardTextIcon from "phosphor-svelte/lib/ClipboardTextIcon";
  import CreditCardIcon from "phosphor-svelte/lib/CreditCardIcon";
  import GraduationCapIcon from "phosphor-svelte/lib/GraduationCapIcon";
  import ListBulletsIcon from "phosphor-svelte/lib/ListBulletsIcon";
  import NotebookIcon from "phosphor-svelte/lib/NotebookIcon";
  import UserCircleIcon from "phosphor-svelte/lib/UserCircleIcon";
  import type { LayoutProps } from './$types';
  import { goto } from "$app/navigation";
  import { api } from "#lib/api/client";
  import { page } from '$app/state';

  let { children, data }: LayoutProps = $props();
  let user = $derived(data.user);
  let signingOut = $state(false);

  const roleMap = {
    "STUDENT": "Student",
    "LECTURER": "Lecturer",
    "ACADEMIC_STAFF": "Academic Staff",
    "AFFAIRS_STAFF": "Affairs Staff",
    "SYSTEM_ADMIN": "System Administrator",
    undefined: "Unknown role"
  };
  let role = $derived(user?.role ?? "UNKNOWN");

  const studentNavItems = $derived([
    { label: "Registration", icon: ListBulletsIcon, href: "/reg-catalog" },
    { label: "Schedule", icon: CalendarBlankIcon, href: "/schedule" },
    { label: "Exams", icon: NotebookIcon, href: "/exams-final" },
    { label: "Grades", icon: GraduationCapIcon, href: "/grades-summary" },
    { label: "Requests", icon: ClipboardTextIcon, href: "/requests" },
    { label: "Tuition", icon: CreditCardIcon, href: "/tuition" },
  ]);

  const affairsNavItems = $derived([
    { label: "Manage Tuition", icon: CreditCardIcon, href: "/tuition/manage" },
  ]);

  const navItems = $derived.by(() => {
    let tempNavItems = [
      { label: "Today", icon: ClockIcon, href: "/dashboard" },
      { label: "My profile", icon: UserCircleIcon, href: "/profile" },
    ];
    if (role === "STUDENT") {
      tempNavItems = [...tempNavItems, ...studentNavItems];
    }
    else if (role === "AFFAIRS_STAFF") {
      tempNavItems = [...tempNavItems, ...affairsNavItems];
    }
    return tempNavItems;
  });

  // Prefer route.id (pattern) so /schedule/123 still matches "Schedule";
  // fall back to pathname for catch-all/unmatched routes.
  let activeHref = $derived.by(() => {
    const id = page.route.id?.replace(/\/\d+$/, ''); // strip trailing param, if any
    const path = page.url.pathname;
    const item = navItems.find((i) => id === i.href || path === i.href || path.startsWith(`${i.href}/`));
    return item?.href ?? null;
  });

  async function logout(e: SubmitEvent) {
    e.preventDefault();
    const { response, data, error } = await api.POST("/api/auth/logout", {
      headers: { Authorization: `Bearer ${localStorage.getItem("access_token")}` },
      body: {refresh_token: localStorage.getItem("refresh_token") ?? ""},
    });
    if (response.ok) {
      localStorage.removeItem("access_token");
      localStorage.removeItem("access_token_expiry");
      localStorage.removeItem("refresh_token");
      localStorage.removeItem("refresh_token_expiry");
      signingOut = true;
      await goto("/login", { refreshAll: true });
    } else {
      console.error("Logout failed:", error);
    }
  }
</script>

<svelte:head>
  <title>Portal67 - Student portal</title>
</svelte:head>

<div class="min-h-screen bg-slate-100 text-slate-900 lg:flex">
  <aside class="border-b border-slate-300 bg-white lg:fixed lg:inset-y-0 lg:left-0 lg:z-20 lg:flex lg:w-[195px] lg:flex-col lg:border-r lg:border-b-0">
    <a href="/" class="block border-b border-slate-200 px-4 py-3 lg:py-4">
      <span class="block text-xl font-bold tracking-tight text-brand-950">Portal67</span>
      <span class="mt-0.5 block text-xs text-slate-500">Student portal</span>
    </a>
    <nav aria-label="Main navigation" class="flex gap-1 overflow-x-auto p-2 lg:block lg:space-y-0.5 lg:overflow-visible lg:px-2 lg:py-4">
      {#each navItems as item}
        {@const Icon = item.icon}
        <a
          href={item.href}
          aria-current={page.url.pathname === item.href ? "page" : undefined}
          class="flex shrink-0 items-center gap-2.5 rounded px-2.5 py-2 text-sm font-medium text-slate-600 transition hover:bg-slate-100 hover:text-brand-950 aria-[current=page]:bg-emerald-50 aria-[current=page]:text-emerald-900 lg:w-full"
        >
          <Icon size={18} weight="regular" />
          <span>{item.label}</span>
        </a>
      {/each}
    </nav>
  </aside>

  <div class="min-w-0 flex-1 lg:ml-[195px]">
    <header class="flex h-[54px] items-center justify-between border-b border-slate-200 bg-white px-5 lg:px-7">
      <p class="truncate text-xs text-slate-600 sm:text-sm">HCMUS, Faculty of Information Technology</p>
      <div class="ml-4 flex shrink-0 items-center gap-3 sm:gap-5">
        <details class="relative">
          <summary class="relative flex h-9 w-9 cursor-pointer list-none items-center justify-center rounded text-slate-600 hover:bg-slate-100" aria-label="Notifications">
            <BellIcon size={20} weight="regular" />
            <span class="absolute right-0.5 top-0.5 flex h-4 min-w-4 items-center justify-center rounded-full bg-red-700 px-1 text-[10px] font-bold text-white">3</span>
          </summary>
          <div class="absolute right-0 z-30 mt-2 w-72 rounded border border-slate-200 bg-white p-4 shadow-lg">
            <h2 class="text-sm font-semibold">Notifications</h2>
            <ul class="mt-3 space-y-3 text-xs text-slate-600">
              <li class="border-t border-slate-100 pt-3">Registration for the next term opens soon.</li>
              <li class="border-t border-slate-100 pt-3">Your latest grade report is available.</li>
              <li class="border-t border-slate-100 pt-3">One document request needs your review.</li>
            </ul>
          </div>
        </details>
        <details class="relative">
          <summary class="flex cursor-pointer list-none items-center gap-2 rounded py-1 text-left hover:bg-slate-50">
            <span class="flex h-8 w-8 items-center justify-center rounded-full bg-brand-950 text-[11px] font-semibold text-white">{user?.full_name.split(" ").map((part: string) => part[0]).slice(-2).join("").toUpperCase() ?? "?"}</span>
            <span class="hidden min-w-0 sm:block">
              <span class="block max-w-36 truncate text-xs font-semibold">{user?.full_name ?? "Portal user"}</span>
              <span class="block text-[11px] text-slate-500">{user?.institutional_id ?? user?.email ?? "No ID or email"}</span>
            </span>
            <CaretDownIcon size={14} class="text-slate-500" />
          </summary>
          <div class="absolute right-0 z-30 mt-2 w-52 rounded border border-slate-200 bg-white p-1 shadow-lg">
            <a href="/" class="block rounded px-3 py-2 text-sm text-slate-700 hover:bg-slate-100">My profile</a>
            <form
              onsubmit={logout}
            >
              <button
                type="submit"
                disabled={signingOut}
                class="w-full rounded px-3 py-2 text-left text-sm text-red-700 hover:bg-red-50 disabled:opacity-60"
              >
                {signingOut ? "Signing out…" : "Sign out"}
              </button>
            </form>
          </div>
        </details>
      </div>
    </header>

    <main class="mx-auto w-full max-w-[1440px] px-4 py-5 sm:px-6 lg:px-7 lg:py-6">
      {@render children()}
    </main>
  </div>
</div>