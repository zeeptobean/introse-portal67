<script lang="ts">
  import type { Token, Tokens } from "marked";
  import { parse, safeHref } from "./markdown";
  let { source }: { source: string } = $props();
  const blocks = $derived(parse(source));
</script>

<!-- Tokens become elements directly. Raw HTML stays text, so nothing needs sanitizing. -->
{#snippet inline(tokens: Token[])}
  {#each tokens as token}
    {#if token.type === "strong"}<strong>{@render inline(token.tokens ?? [])}</strong>
    {:else if token.type === "em"}<em>{@render inline(token.tokens ?? [])}</em>
    {:else if token.type === "del"}<del>{@render inline(token.tokens ?? [])}</del>
    {:else if token.type === "codespan"}<code class="rounded bg-slate-100 px-1">{token.text}</code>
    {:else if token.type === "br"}<br />
    {:else if token.type === "link"}
      {@const href = safeHref(token.href)}
      {#if href}<a {href} rel="noopener noreferrer" class="font-medium text-blue-800 underline">
          {@render inline(token.tokens ?? [])}
        </a>{:else}{@render inline(token.tokens ?? [])}{/if}
    {:else if "tokens" in token && token.tokens}{@render inline(token.tokens)}
    {:else if "text" in token}{token.text}{/if}
  {/each}
{/snippet}

{#snippet block(tokens: Token[])}
  {#each tokens as token}
    {#if token.type === "heading"}
      <svelte:element this={"h" + Math.min(token.depth + 3, 6)} class="font-semibold">
        {@render inline(token.tokens ?? [])}
      </svelte:element>
    {:else if token.type === "paragraph"}<p>{@render inline(token.tokens ?? [])}</p>
    {:else if token.type === "list"}
      {@const list = token as Tokens.List}
      <svelte:element
        this={list.ordered ? "ol" : "ul"}
        start={typeof list.start === "number" && list.start !== 1 ? list.start : undefined}
        class={"space-y-1 pl-5 " + (list.ordered ? "list-decimal" : "list-disc")}
      >
        {#each list.items as item}
          <li>
            {#if item.task}{item.checked ? "☑" : "☐"}{/if}
            {@render block(item.tokens.filter((t) => t.type !== "checkbox"))}
          </li>
        {/each}
      </svelte:element>
    {:else if token.type === "blockquote"}
      <blockquote class="space-y-2 border-l-4 border-slate-300 pl-3">
        {@render block(token.tokens ?? [])}
      </blockquote>
    {:else if token.type === "code"}
      <pre class="overflow-x-auto rounded bg-slate-100 p-3 text-xs">{token.text}</pre>
    {:else if token.type === "hr"}<hr class="border-slate-200" />
    {:else if token.type === "table"}
      {@const table = token as Tokens.Table}
      <div class="overflow-x-auto">
        <table
          class="text-left [&_td]:border [&_td]:px-2 [&_td]:py-1 [&_th]:border [&_th]:px-2 [&_th]:py-1"
        >
          <thead>
            <tr>
              {#each table.header as cell}<th>{@render inline(cell.tokens)}</th>{/each}
            </tr>
          </thead>
          <tbody>
            {#each table.rows as row}
              <tr>
                {#each row as cell}<td>{@render inline(cell.tokens)}</td>{/each}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {:else if token.type !== "space" && token.type !== "def"}{@render inline([token])}{/if}
  {/each}
{/snippet}

<div class="space-y-2 [overflow-wrap:anywhere]">{@render block(blocks)}</div>
