<script lang="ts">
  import type { Tone } from "./grades-manager.ts";

  let { label, tone = "neutral" }: { label: string; tone?: Tone } = $props();

  const TONES: Record<Tone, string> = {
    neutral: "bg-slate-100 text-slate-700",
    info: "bg-sky-100 text-sky-800",
    warn: "bg-amber-100 text-amber-800",
    good: "bg-emerald-100 text-emerald-800",
    bad: "bg-rose-100 text-rose-800",
  };
</script>

<span class="inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium {TONES[tone]}">
  {label}
</span>
