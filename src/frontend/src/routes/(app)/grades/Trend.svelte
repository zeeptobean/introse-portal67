<script lang="ts">
  import type { PublishedSummary } from "./summary";
  let { rows }: { rows: PublishedSummary[] } = $props();
  const series = [
    { key: "average", name: "Semester GPA", color: "#245aa5" },
    { key: "cumulative", name: "Cumulative GPA", color: "#175c59" },
  ] as const;
  const values = $derived(rows.flatMap((r) => [r.average, r.cumulative]));
  const low = $derived(Math.max(0, Math.min(8, Math.floor(Math.min(...values)))));
  const high = $derived(Math.min(10, Math.max(low + 2, Math.ceil(Math.max(...values)))));
  const width = $derived(Math.max(720, rows.length * 140));
  const x = (i: number) =>
    rows.length === 1 ? width / 2 : 80 + (i * (width - 160)) / (rows.length - 1);
  const y = (value: number) => 20 + (144 * (high - value)) / (high - low);
</script>

<section class="mt-5 rounded-lg border border-[#cbd3dd] bg-white p-5">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <h2 class="text-[17px] font-semibold">GPA trend, 10-point scale</h2>
    <div class="flex gap-4 text-xs">
      {#each series as line}
        <span class="flex items-center gap-2">
          <span class="h-0.5 w-5" style:background={line.color}></span>
          {line.name}
        </span>
      {/each}
    </div>
  </div>
  <div class="mt-3 overflow-x-auto">
    <svg
      role="img"
      aria-label="Semester and cumulative GPA from oldest to newest. Exact values are in the summary table."
      viewBox={"0 0 " + width + " 206"}
      class="w-full fill-[#526174] text-xs"
      style:min-width={width + "px"}
    >
      {#each [high, (high + low) / 2, low] as tick}
        <text x="32" y={y(tick) + 4} text-anchor="end">{Number(tick.toFixed(2))}</text>
        <line x1="42" x2={width - 25} y1={y(tick)} y2={y(tick)} stroke="#dbe1e7" />
      {/each}
      {#each series as line}
        <polyline
          points={rows.map((r, i) => x(i) + "," + y(r[line.key])).join(" ")}
          stroke={line.color}
          stroke-width="2.5"
          fill="none"
          stroke-linejoin="round"
        />
        {#each rows as row, i}
          <circle
            cx={x(i)}
            cy={y(row[line.key])}
            r={line.key === "average" ? 6 : 4}
            fill={line.color}
            stroke="white"
            stroke-width="1.5"
          >
            <title>{row.semester.term.code} · {line.name} {row[line.key].toFixed(2)}</title>
          </circle>
        {/each}
      {/each}
      {#each rows as row, i}<text x={x(i)} y="192" text-anchor="middle">
          {row.semester.term.code}
        </text>{/each}
    </svg>
  </div>
</section>
