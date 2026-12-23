<script lang="ts">
  import { api } from "#lib/api/client";
  import { unwrap, results } from "#lib/academics/data";
  import { dateKey } from "#lib/academics/calendar";
  import { displayTime } from "../(staff)/staff";
  import { summarize, isPublished, classification } from "../grades/summary";
  import { tuitionBalance } from "../tuition/balance";
  import Panel from "./Panel.svelte";
  import { openWindows, upcoming } from "./today";
  let { now, revision }: { now: Date; revision: number } = $props();
  async function dates() {
    const [windows, exams, terms] = await Promise.allSettled([
      api.GET("/api/registration/windows").then(unwrap),
      api.GET("/api/registration/me/exams").then(unwrap),
      api.GET("/api/academic/terms").then(unwrap),
    ]);
    if (windows.status === "rejected" && exams.status === "rejected") throw new Error();
    return {
      windows: windows.status === "fulfilled" ? windows.value : [],
      exams: exams.status === "fulfilled" ? exams.value : [],
      terms: terms.status === "fulfilled" ? terms.value : [],
      partial: windows.status === "rejected" || exams.status === "rejected",
    };
  }
  async function tuition() {
    return unwrap(await api.GET("/api/affairs/me/tuition"));
  }
</script>

<div class="mb-5 grid gap-4 text-sm text-[#172c42]">
  <Panel {revision} load={dates} label="upcoming events">
    {#snippet children(data)}
      {#each openWindows(data.windows, now) as w}
        {@const adding = Date.parse(w.closes_at) > now.getTime()}
        <div
          class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-emerald-200 bg-[#e7f2ee] p-4 text-[#175c59]"
        >
          <div>
            <h2 class="font-semibold">
              {adding ? "Registration is open" : "Course drops are open"} until {displayTime(
                adding ? w.closes_at : w.drop_deadline,
              )}
            </h2>
            <p>
              {data.terms.find((t) => t.id === w.term_id)?.name ?? "Current registration period"} · {adding
                ? "Browse available sections and register."
                : "Only existing registrations can be changed."}
            </p>
          </div>
          <a href="/register" class="rounded-md bg-[#175c59] px-4 py-2 font-semibold text-white">
            {adding ? "Browse courses" : "View registrations"}
          </a>
        </div>
      {/each}
      <section
        class="order-last flex flex-wrap items-center gap-x-6 gap-y-2 rounded-lg border border-[#cbd3dd] bg-white p-4"
      >
        <h2 class="font-semibold">Coming up</h2>
        {#each upcoming(data.windows, data.exams, now) as event}
          <a class="border-l border-slate-200 pl-4 hover:underline" href={event.href}>
            <span class="block text-xs text-slate-600">{displayTime(event.at)}</span>
            {event.name}
          </a>
        {:else}<span class="text-slate-600">No upcoming events in the available data.</span>{/each}
        {#if data.partial}<span class="text-amber-800">Some events could not be loaded.</span>{/if}
      </section>
    {/snippet}
  </Panel>
  <div
    class="grid overflow-hidden rounded-lg border border-[#cbd3dd] bg-white sm:grid-cols-2 lg:grid-cols-4"
  >
    <div class="grid sm:col-span-2 sm:grid-cols-3 lg:col-span-3">
      <Panel {revision} load={results} label="academic progress">
        {#snippet children(report)}
          {@const average = summarize(report.terms).filter(isPublished).at(-1)?.cumulative ?? null}
          {@const band = classification(average)}
          {@const current = report.terms.find(
            (t) => t.term.starts_on <= dateKey(now) && dateKey(now) <= t.term.ends_on,
          )}
          {@render metric(
            "Cumulative GPA",
            average === null ? "—" : average.toFixed(2) + " / 10",
            report.cumulative_gpa == null
              ? "4-point GPA unavailable"
              : report.cumulative_gpa.toFixed(2) + " on the 4-point scale",
            "/grades",
          )}
          {@render metric(
            "Classification",
            band?.label ?? "—",
            band?.description ?? "No classification available",
            "/grades",
          )}
          {@render metric(
            "Credits earned",
            String(report.earned_credits),
            current
              ? current.courses.reduce((n, c) => n + c.course.credits, 0) +
                  " registered this semester"
              : "Across all semesters",
            "/register",
          )}
        {/snippet}
      </Panel>
    </div>
    <Panel {revision} load={tuition} label="tuition">
      {#snippet children(t)}
        {@const balance = tuitionBalance(t.balance_vnd)}
        {@render metric(
          "Tuition · " + balance.label,
          balance.amount,
          "All semesters",
          "/tuition",
          balance.color,
        )}
      {/snippet}
    </Panel>
  </div>
</div>
{#snippet metric(label: string, value: string, hint: string, href: string, color = "")}
  <a {href} class="flex min-w-0 flex-col gap-1 border-slate-200 p-4 hover:bg-slate-50 sm:border-r">
    <span class="text-xs text-[#526174]">{label}</span>
    <strong class={"text-xl font-semibold tabular-nums " + color}>{value}</strong>
    <span class="text-xs text-[#526174]">{hint}</span>
  </a>
{/snippet}
