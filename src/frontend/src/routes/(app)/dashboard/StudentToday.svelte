<script lang="ts">
  import { onMount } from "svelte";
  import ArrowClockwiseIcon from "phosphor-svelte/lib/ArrowClockwiseIcon";
  import CalendarBlankIcon from "phosphor-svelte/lib/CalendarBlankIcon";
  import MegaphoneIcon from "phosphor-svelte/lib/MegaphoneIcon";
  import { api } from "#lib/api/client";
  import { results, unwrap } from "#lib/academics/data";
  import { REQUEST_TYPE_LABELS } from "#lib/requests";
  import { gpaText } from "../grades/grades";
  import { campusShort, courseColor } from "../register/registration";
  import StatusBadge from "../requests/StatusBadge.svelte";
  import { dailyClasses, longDate, pendingRequests } from "./today";
  import Panel from "./Panel.svelte";
  let now = $state(new Date());
  let revision = $state(0);
  function refresh() {
    now = new Date();
    revision++;
  }
  onMount(() => {
    const timer = setInterval(() => {
      if (!document.hidden) refresh();
    }, 60000);
    const visible = () => {
      if (!document.hidden) refresh();
    };
    document.addEventListener("visibilitychange", visible);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", visible);
    };
  });
  async function classes() {
    return unwrap(await api.GET("/api/registration/me/timetable"));
  }
  async function requests() {
    return pendingRequests(unwrap(await api.GET("/api/affairs/requests/mine")));
  }
  async function announcements() {
    return unwrap(await api.GET("/api/affairs/announcements"));
  }
  const panel = "min-w-0 overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm";
  const heading = "flex items-center justify-between gap-2 border-b border-slate-100 px-5 py-4";
  const link = "text-sm font-semibold text-blue-800 hover:underline";
</script>

<header class="mb-5 flex flex-wrap items-center justify-between gap-3">
  <div>
    <h1 class="text-2xl font-bold tracking-tight text-brand-950">Today</h1>
    <p class="mt-1 text-sm text-slate-600">{longDate.format(now)} · Vietnam time</p>
  </div>
  <button
    class="flex items-center gap-2 rounded-md border border-slate-300 bg-white px-3 py-2 text-sm font-medium hover:bg-slate-50"
    onclick={refresh}
  >
    <ArrowClockwiseIcon size={16} />Refresh
  </button>
</header>
<div class="grid items-start gap-5 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
  <div class="grid min-w-0 gap-5">
    <section class={panel}>
      <div class={heading}>
        <h2 class="flex items-center gap-2 font-bold">
          <CalendarBlankIcon size={20} />Today's classes
        </h2>
        <a class={link} href="/schedule">Full schedule</a>
      </div>
      <Panel load={classes} {revision} label="classes">
        {#snippet children(entries)}
          <ul class="divide-y divide-slate-100">
            {#each dailyClasses(entries, now) as { entry, start, end, status } (entry.id)}
              <li class="flex flex-wrap gap-3 p-4">
                <div class="w-28 text-sm tabular-nums">
                  <p class="font-semibold">{start} – {end}</p>
                  {#if status}<span
                      class="mt-1 inline-block rounded-full bg-slate-100 px-2 py-1 text-xs font-medium"
                    >
                      {status}
                    </span>{/if}
                </div>
                <div
                  class={"min-w-0 grow basis-48 rounded-md border-l-4 p-3 text-sm " +
                    courseColor(entry.course_code)}
                >
                  <p class="font-bold">{entry.course_name}</p>
                  <p>
                    {entry.course_code} · {entry.section_code} · {entry.session_type === "PRACTICE"
                      ? "Practice"
                      : "Theory"}
                  </p>
                  <p class="mt-1">
                    {entry.classroom.room_code} · {campusShort(entry.classroom.campus)} · {entry.lecturer_name}
                  </p>
                  {#if entry.conflicts_with?.length}<p class="mt-1 font-semibold text-red-800">
                      Overlapping class
                    </p>{/if}
                </div>
              </li>
            {:else}<li class="p-6 text-sm text-slate-600">No classes scheduled today.</li>
            {/each}
          </ul>
        {/snippet}
      </Panel>
    </section>
    <section class={panel}>
      <div class={heading}>
        <h2 class="flex items-center gap-2 font-bold"><MegaphoneIcon size={20} />Announcements</h2>
      </div>
      <Panel {revision} load={announcements} label="announcements">
        {#snippet children(posts)}
          <ul class="divide-y divide-slate-100">
            {#each posts.slice(0, 5) as post (post.id)}
              <li class="p-5 [overflow-wrap:anywhere]">
                <p class="text-xs text-slate-500">{longDate.format(new Date(post.published_at))}</p>
                <h3 class="my-1 font-semibold">{post.title}</h3>
                <p class="whitespace-pre-wrap text-sm leading-6 text-slate-700">
                  {post.body_markdown}
                </p>
              </li>
            {:else}<li class="p-5 text-sm text-slate-600">No recent announcements.</li>{/each}
          </ul>
        {/snippet}
      </Panel>
    </section>
  </div>
  <div class="grid min-w-0 gap-5">
    <section class={panel}>
      <div class={heading}>
        <h2 class="font-bold">Academic progress</h2>
        <a class={link} href="/grades">Grades</a>
      </div>
      <Panel load={results} {revision} label="academic progress">
        {#snippet children(report)}
          <dl class="flex flex-wrap gap-6 bg-brand-900 p-5 text-white">
            <div class="grow">
              <dt class="text-sm text-slate-200">Cumulative GPA</dt>
              <dd class="mt-1 text-2xl font-semibold">
                {gpaText(
                  report.cumulative_gpa,
                  report.conversion_missing,
                )}{#if report.cumulative_gpa != null && !report.conversion_missing}<span
                    class="text-sm text-slate-300"
                  >
                    / 4.00
                  </span>{/if}
              </dd>
            </div>
            <div>
              <dt class="text-sm text-slate-200">Earned credits</dt>
              <dd class="mt-1 text-2xl font-semibold">{report.earned_credits}</dd>
            </div>
          </dl>
          {#if report.conversion_missing}<p class="p-4 text-sm text-amber-800">
              A grade conversion is missing. GPA is unavailable.
            </p>{/if}
        {/snippet}
      </Panel>
    </section>
    <section class={panel}>
      <div class={heading}>
        <h2 class="font-bold">Pending requests</h2>
        <a class={link} href="/requests">View all</a>
      </div>
      <Panel {revision} load={requests} label="requests">
        {#snippet children(rows)}
          <ul class="divide-y divide-slate-100">
            {#each rows as row (row.id)}
              <li>
                <a class="block p-5 hover:bg-slate-50" href={"/requests/" + row.id}>
                  <div
                    class="mb-2 flex flex-wrap items-center justify-between gap-2 text-xs text-slate-500"
                  >
                    {row.tracking_code ?? "#" + row.id}<StatusBadge status={row.status} />
                  </div>
                  <p class="text-sm font-semibold text-brand-950">
                    {REQUEST_TYPE_LABELS[row.request_type_code]}
                  </p>
                </a>
              </li>
            {:else}<li class="p-5 text-sm text-slate-600">No requests awaiting action.</li>{/each}
          </ul>
        {/snippet}
      </Panel>
    </section>
  </div>
</div>
