<script lang="ts">
  import { formFor, type Templates } from "./forms";
  import type { RequestTypeCode } from "#lib/requests";
  import { field } from "../(staff)/staff";
  let {
    code,
    templates,
    values = $bindable(),
  }: {
    code: RequestTypeCode;
    templates: Templates;
    values: Record<string, string | number | undefined>;
  } = $props();
  const form = $derived(formFor(code, templates));
</script>

<div class="grid gap-3 sm:grid-cols-2">
  {#each form.fields as item (item.name)}
    <label class="text-sm font-medium">
      {item.label}{item.required ? "" : " (optional)"}
      {#if item.name === "language"}
        <select class={field} required bind:value={values[item.name]}>
          <option value="">Select language</option>
          <option>Vietnamese</option>
          <option>English</option>
        </select>
      {:else}
        <input
          class={field}
          type={item.type}
          required={item.required}
          min={item.type === "number" ? 1 : undefined}
          step={item.type === "number" ? 1 : undefined}
          maxlength="1000"
          bind:value={values[item.name]}
        />
      {/if}
    </label>
  {/each}
</div>
