<script lang="ts">
  import UsersIcon from "phosphor-svelte/lib/UsersIcon";
  import ShieldCheckIcon from "phosphor-svelte/lib/ShieldCheckIcon";
  import LockKeyIcon from "phosphor-svelte/lib/LockKeyIcon";
  import BooksIcon from "phosphor-svelte/lib/BooksIcon";
  import MegaphoneIcon from "phosphor-svelte/lib/MegaphoneIcon";
  import BellIcon from "phosphor-svelte/lib/BellIcon";
  import CalendarBlankIcon from "phosphor-svelte/lib/CalendarBlankIcon";
  import ClockIcon from "phosphor-svelte/lib/ClockIcon";
  import CaretDownIcon from "phosphor-svelte/lib/CaretDownIcon";
  import ClipboardTextIcon from "phosphor-svelte/lib/ClipboardTextIcon";
  import CreditCardIcon from "phosphor-svelte/lib/CreditCardIcon";
  import GraduationCapIcon from "phosphor-svelte/lib/GraduationCapIcon";
  import ListBulletsIcon from "phosphor-svelte/lib/ListBulletsIcon";
  import NotebookIcon from "phosphor-svelte/lib/NotebookIcon";
  import UserCircleIcon from "phosphor-svelte/lib/UserCircleIcon";
  import type { LayoutProps } from "./$types";
  import { goto } from "$app/navigation";
  import { api, withAuth, clearSession } from "#lib/api/client";
  import { page } from "$app/state";
  import { notificationHref } from "#lib/notifications";
  import type { paths } from "#lib/api";

  type Notification =
    paths["/api/notifications/mine"]["get"]["responses"][200]["content"]["application/json"][number];

  let notifications = $state<Notification[]>([]);
  let notifLoading = $state(false);
  let notifOpen = $state(false);
  let profileOpen = $state(false);

  const unreadCount = $derived(notifications.filter((n) => !n.read_at).length);
  const unreadLabel = $derived(unreadCount > 99 ? "99+" : String(unreadCount));
  async function loadNotifications() {
    if (!localStorage.getItem("access_token")) return;
    notifLoading = true;
    try {
      const { response, data } = await api.GET("/api/notifications/mine", {
        fetch: withAuth(fetch),
      });
      if (response.ok && data) notifications = data;
    } catch {
      // Keep the current list. The next refresh tries again.
    } finally {
      notifLoading = false;
    }
  }

  $effect(() => {
    if (data.user?.role !== "SYSTEM_ADMIN") void loadNotifications();
  });

  async function markRead(n: Notification) {
    if (n.read_at) return;
    const previous = n.read_at;
    n.read_at = new Date().toISOString(); // optimistic
    const { response } = await api.PATCH("/api/affairs/notifications/{id}/read", {
      fetch: withAuth(fetch),
      params: { path: { id: n.event_id } },
    });
    if (!response.ok) n.read_at = previous; // revert on failure
  }

  async function openNotification(n: Notification) {
    void markRead(n);
    const href = notificationHref(n.kind, n.subject_id);
    if (!href) return;
    notifOpen = false;
    await goto(href);
  }

  // Pick up new notifications without a page reload.
  $effect(() => {
    if (!data.user || data.user.role === "SYSTEM_ADMIN") return;
    const timer = setInterval(() => {
      if (!document.hidden) void loadNotifications();
    }, 60_000);
    return () => clearInterval(timer);
  });

  function markAllRead() {
    for (const n of notifications) void markRead(n);
  }

  function relativeTime(iso: string): string {
    const diff = Date.now() - new Date(iso).getTime();
    const mins = Math.round(diff / 60_000);
    if (mins < 1) return "just now";
    if (mins < 60) return `${mins} min ago`;
    const hours = Math.round(mins / 60);
    if (hours < 24) return `${hours} h ago`;
    const days = Math.round(hours / 24);
    if (days < 7) return `${days} d ago`;
    return new Date(iso).toLocaleDateString("en-GB", { day: "numeric", month: "short" });
  }

  export function isRouteActive(
    pathname: string,
    href: string,
    options: { exact?: boolean; includeRoot?: boolean } = {},
  ): boolean {
    const normalize = (path: string) => {
      const clean = path.split(/[?#]/)[0] || "/";
      return clean.length > 1 && clean.endsWith("/") ? clean.slice(0, -1) : clean;
    };

    const current = normalize(pathname);
    const target = normalize(href);

    if (options.exact) {
      return current === target;
    }

    // Avoid matching every route when href is "/" unless explicitly desired
    if (target === "/") {
      return options.includeRoot ? current === "/" : false;
    }

    return current === target || current.startsWith(`${target}/`);
  }

  let { children, data }: LayoutProps = $props();
  let user = $derived(data.user);
  let signingOut = $state(false);
  let logoutFailed = $state(false);

  const roleMap = {
    STUDENT: "Student",
    LECTURER: "Lecturer",
    ACADEMIC_STAFF: "Academic Staff",
    AFFAIRS_STAFF: "Affairs Staff",
    SYSTEM_ADMIN: "System Administrator",
    undefined: "Unknown role",
  };
  let role = $derived(user?.role ?? "UNKNOWN");

  const staff = $derived(role === "ACADEMIC_STAFF" || role === "AFFAIRS_STAFF");
  const admin = $derived(role === "SYSTEM_ADMIN");
  const home = $derived.by(() => {
    if (admin) return "/admin/accounts";
    return staff ? "/work" : "/";
  });
  const studentNavItems = $derived([
    { label: "Today", icon: ClockIcon, href: "/dashboard" },
    { label: "Registration", icon: ListBulletsIcon, href: "/register" },
    { label: "Schedule", icon: CalendarBlankIcon, href: "/schedule" },
    { label: "Exams", icon: NotebookIcon, href: "/exams" },
    { label: "Grades", icon: GraduationCapIcon, href: "/grades" },
    { label: "Requests", icon: ClipboardTextIcon, href: "/requests" },
    { label: "Tuition", icon: CreditCardIcon, href: "/tuition" },
  ]);

  const workQueue = { label: "Work queue", icon: ListBulletsIcon, href: "/work" };
  const affairsNavItems = $derived([
    { label: "Student requests", icon: ClipboardTextIcon, href: "/requests/manage" },
    { label: "Announcements", icon: MegaphoneIcon, href: "/announcements" },
    { label: "Tuition records", icon: CreditCardIcon, href: "/tuition/manage" },
  ]);

  const academicNavItems = $derived([
    { label: "Section timetable", icon: CalendarBlankIcon, href: "/schedule" },
    { label: "Grade approvals", icon: GraduationCapIcon, href: "/grades/manage" },
    { label: "Courses and sections", icon: BooksIcon, href: "/sections" },
    { label: "Registration periods", icon: CalendarBlankIcon, href: "/windows" },
    { label: "Grade appeal", icon: GraduationCapIcon, href: "/grades/appeals" },
  ]);

  const lecturerNavItems = $derived([
    { label: "Teaching schedule", icon: CalendarBlankIcon, href: "/schedule" },
    { label: "Teaching sections", icon: GraduationCapIcon, href: "/lecturer" },
  ]);

  const navItems = $derived.by(() => {
    let tempNavItems = [{ label: "My profile", icon: UserCircleIcon, href: "/profile" }];
    if (admin) {
      return [
        { label: "Accounts", icon: UsersIcon, href: "/admin/accounts" },
        { label: "Access policies", icon: ShieldCheckIcon, href: "/admin/policies" },
        { label: "Security settings", icon: LockKeyIcon, href: "/admin/security" },
        { label: "Audit log", icon: ClipboardTextIcon, href: "/admin/audit" },
      ];
    }
    if (role === "STUDENT") {
      tempNavItems = [...tempNavItems, ...studentNavItems];
    } else if (role === "AFFAIRS_STAFF") {
      tempNavItems = [workQueue, ...affairsNavItems, ...tempNavItems];
    } else if (role === "ACADEMIC_STAFF") {
      tempNavItems = [workQueue, ...academicNavItems, ...tempNavItems];
    } else if (role === "LECTURER") {
      tempNavItems = [...tempNavItems, ...lecturerNavItems];
    }
    return tempNavItems;
  });

  async function logout(e: SubmitEvent) {
    e.preventDefault();
    if (signingOut) return;
    const switchAccount = e.submitter?.getAttribute("value") === "switch";
    signingOut = true;
    logoutFailed = false;
    try {
      const { response } = await api.POST("/api/auth/logout", {
        headers: { Authorization: `Bearer ${localStorage.getItem("access_token")}` },
        body: { refresh_token: localStorage.getItem("refresh_token") ?? "" },
      });
      if (response.ok) {
        notifications = [];
        clearSession();
        await goto(switchAccount ? "/login?demo=1" : "/login", {
          refreshAll: true,
        });
      } else {
        logoutFailed = true;
      }
    } catch {
      logoutFailed = true;
    } finally {
      signingOut = false;
    }
  }
</script>

<svelte:head>
  <title>Portal67 - {roleMap[user?.role ?? "undefined"]}</title>
</svelte:head>

<svelte:window
  onclick={(e) => {
    const target = e.target as Element;
    if (notifOpen && !target.closest?.("[data-notifications]")) notifOpen = false;
    if (profileOpen && !target.closest?.("[data-profile-menu]")) profileOpen = false;
  }}
  onkeydown={(e) => {
    if (e.key === "Escape") {
      notifOpen = false;
      profileOpen = false;
    }
  }}
/>

<div class="min-h-screen bg-slate-100 text-slate-900 lg:flex">
  <aside
    class="border-b border-slate-300 bg-white lg:fixed lg:inset-y-0 lg:left-0 lg:z-20 lg:flex {staff ||
    admin
      ? 'lg:w-[232px]'
      : 'lg:w-[195px]'} lg:flex-col lg:border-r lg:border-b-0"
  >
    <a href={home} class="block border-b border-slate-200 px-4 py-3 lg:py-4">
      <span class="block text-xl font-bold tracking-tight text-brand-950">Portal67</span>
      <span class="mt-0.5 block text-xs text-slate-500">
        {roleMap[user?.role ?? "undefined"]} portal
      </span>
    </a>
    <nav
      aria-label="Main navigation"
      class="{admin
        ? 'grid grid-cols-2 sm:grid-cols-4'
        : 'flex overflow-x-auto'} gap-1 p-2 lg:block lg:space-y-0.5 lg:overflow-visible lg:px-2 lg:py-4"
    >
      {#each navItems as item}
        {@const Icon = item.icon}
        <a
          href={item.href}
          aria-current={isRouteActive(page.url.pathname, item.href) ? "page" : undefined}
          class="flex shrink-0 items-center gap-2.5 rounded px-2.5 py-2 text-sm font-medium text-slate-600 transition hover:bg-slate-100 hover:text-brand-950 aria-[current=page]:bg-[#e7f2ee] aria-[current=page]:text-emerald-900 lg:w-full"
        >
          <span class="inline-flex shrink-0" aria-hidden="true">
            <Icon size={18} weight="regular" />
          </span>
          <span>{item.label}</span>
        </a>
      {/each}
    </nav>
  </aside>

  <div class="min-w-0 flex-1 {staff || admin ? 'lg:ml-[232px]' : 'lg:ml-[195px]'}">
    <header
      class="sticky top-0 z-30 flex {staff || admin
        ? 'h-16'
        : 'h-[54px]'} items-center justify-between border-b border-slate-200 bg-white px-5 lg:px-7"
    >
      <p class="truncate text-xs text-slate-600 sm:text-sm">
        {#if admin}
          HCMUS, System administration
        {:else if role === "AFFAIRS_STAFF"}
          HCMUS, Office of Student Affairs
        {:else if role === "ACADEMIC_STAFF"}
          HCMUS, Office of Academic Affairs
        {:else}
          HCMUS, Faculty of Information Technology
        {/if}
      </p>
      <div class="ml-4 flex shrink-0 items-center gap-3 sm:gap-5">
        {#if !admin}<div class="relative select-none" data-notifications>
            <details bind:open={notifOpen}>
              <summary
                class="relative flex h-9 w-9 cursor-pointer list-none items-center justify-center rounded text-slate-600 hover:bg-slate-100"
                aria-label={unreadCount > 0
                  ? `Notifications, ${unreadLabel} unread`
                  : "Notifications"}
              >
                <span class="inline-flex shrink-0" aria-hidden="true">
                  <BellIcon size={20} weight="regular" />
                </span>
                {#if unreadCount > 0}
                  <span
                    class="absolute right-0.5 top-0.5 flex h-4 min-w-4 items-center justify-center rounded-full bg-red-700 px-1 text-[10px] font-bold text-white"
                  >
                    {unreadLabel}
                  </span>
                {/if}
              </summary>

              <div
                class="absolute right-0 z-30 mt-2 w-80 rounded border border-slate-200 bg-white shadow-lg"
              >
                <div class="flex items-center justify-between border-b border-slate-100 px-4 py-3">
                  <h2 class="text-sm font-semibold text-brand-950">Notifications</h2>
                  {#if unreadCount > 0}
                    <button
                      onclick={markAllRead}
                      class="text-xs font-medium text-emerald-800 hover:underline"
                    >
                      Mark all as read
                    </button>
                  {/if}
                </div>

                {#if notifLoading && notifications.length === 0}
                  <p class="px-4 py-6 text-center text-xs text-slate-500">Loading…</p>
                {:else if notifications.length === 0}
                  <p class="px-4 py-6 text-center text-xs text-slate-600">
                    You have no notifications.
                  </p>
                {:else}
                  <ul class="max-h-80 divide-y divide-slate-100 overflow-y-auto">
                    {#each notifications as n (n.event_id)}
                      <li>
                        <button
                          onclick={() => openNotification(n)}
                          class="flex w-full items-start gap-2 px-4 py-3 text-left text-xs hover:bg-slate-50"
                        >
                          <span
                            class="mt-1 h-1.5 w-1.5 shrink-0 rounded-full {n.read_at
                              ? 'bg-transparent'
                              : 'bg-red-700'}"
                            aria-hidden="true"
                          ></span>
                          <span class="min-w-0 flex-1">
                            <span
                              class={n.read_at
                                ? "block text-slate-500"
                                : "block font-medium text-slate-800"}
                            >
                              {n.message}
                            </span>
                            <span class="mt-0.5 block text-[11px] text-slate-400">
                              {relativeTime(n.occurred_at)}
                            </span>
                          </span>
                        </button>
                      </li>
                    {/each}
                  </ul>
                {/if}
              </div>
            </details>
          </div>
        {/if}
        <details class="relative select-none" data-profile-menu bind:open={profileOpen}>
          <summary
            class="flex cursor-pointer list-none items-center gap-2 rounded py-1 text-left hover:bg-slate-50"
          >
            <span
              class="flex h-8 w-8 items-center justify-center rounded-full bg-brand-950 text-[11px] font-semibold text-white"
            >
              {user?.full_name
                .split(" ")
                .map((part: string) => part[0])
                .slice(-2)
                .join("")
                .toUpperCase() ?? "?"}
            </span>
            <span class="hidden min-w-0 sm:block">
              <span class="block max-w-36 truncate text-xs font-semibold">
                {user?.full_name ?? "Portal user"}
              </span>
              <span class="block text-[11px] text-slate-500">
                {user?.institutional_id ?? user?.email ?? "No ID or email"}
              </span>
            </span>
            <span class="inline-flex shrink-0" aria-hidden="true">
              <CaretDownIcon size={14} class="text-slate-500" />
            </span>
          </summary>
          <div
            class="absolute right-0 z-30 mt-2 w-52 rounded border border-slate-200 bg-white p-1 shadow-lg"
          >
            <a
              href="/profile"
              onclick={() => (profileOpen = false)}
              class="block rounded px-3 py-2 text-sm text-slate-700 hover:bg-slate-100"
            >
              My profile
            </a>
            <form onsubmit={logout}>
              {#if logoutFailed}<p class="px-3 py-2 text-xs text-red-800" role="alert">
                  Could not sign out. Please try again.
                </p>{/if}
              <button
                type="submit"
                value="switch"
                disabled={signingOut}
                class="w-full rounded px-3 py-2 text-left text-sm text-slate-700 hover:bg-slate-100"
              >
                Switch demo account
              </button>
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

    <main
      class="mx-auto w-full max-w-[1440px] px-4 py-5 sm:px-6 {staff || admin
        ? 'lg:px-8 lg:py-5'
        : 'lg:px-7 lg:py-6'}"
    >
      {@render children()}
    </main>
  </div>
</div>
