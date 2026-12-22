<script lang="ts">
  import { page } from "$app/state";
  let { children } = $props();
  const tabs = [
    ["/sections", "Sections"],
    ["/sections/courses", "Courses"],
    ["/sections/classrooms", "Classrooms"],
  ] as const;
</script>

<nav class="mb-5 flex gap-6 border-b border-slate-300" aria-label="Academic setup">
  {#each tabs as [href, label] (href)}
    <a
      {href}
      aria-current={page.url.pathname === href ? "page" : undefined}
      class="border-b-2 border-transparent pb-2 text-sm font-semibold text-slate-600 hover:text-slate-900 aria-[current=page]:border-emerald-700 aria-[current=page]:text-emerald-900"
    >
      {label}
    </a>
  {/each}
</nav>
{@render children()}
