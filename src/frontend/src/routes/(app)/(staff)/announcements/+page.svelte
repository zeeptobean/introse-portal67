<script lang="ts">
  import { onMount } from "svelte";
  import { api } from "#lib/api/client";
  import Markdown from "#lib/Markdown.svelte";
  import StaffPage from "../StaffPage.svelte";
  import Editor from "../Editor.svelte";
  import Records from "../Records.svelte";
  import { result, displayTime, badge, field, message, type Schemas } from "../staff";
  import { targetKey, audienceLabel, content, recipient, type Audience } from "./audience";
  let items = $state<Schemas["Announcement"][]>([]),
    targets = $state<Audience[]>([]);
  let loading = $state(true),
    error = $state(""),
    success = $state(""),
    problem = $state(""),
    busy = $state(false);
  let composing = $state(false),
    preview = $state<Schemas["AnnouncementContent"]>();
  let title = $state(""),
    body = $state(""),
    audience = $state(""),
    highlight = $state("");
  async function load() {
    loading = true;
    error = "";
    try {
      const [feed, choices] = await Promise.all([
        api.GET("/api/affairs/announcements"),
        api.GET("/api/affairs/announcements/audiences"),
      ]);
      items = result(feed, "Could not load announcements.");
      targets = result(choices, "Could not load audiences.");
    } catch (e) {
      error = message(e);
    } finally {
      loading = false;
    }
  }
  onMount(() => {
    void load();
  });
  function start() {
    preview = undefined;
    problem = "";
    success = "";
    title = "";
    body = "";
    audience = "";
    composing = true;
  }
  function back() {
    problem = "";
    if (preview) preview = undefined;
    else composing = false;
  }
  async function submit() {
    if (busy) return;
    problem = "";
    try {
      if (!preview) {
        preview = content(title, body, audience, targets);
        return;
      }
      busy = true;
      const saved = result(
        await api.POST("/api/affairs/announcements", { body: preview }),
        "Could not publish the announcement.",
      );
      items = [saved, ...items.filter((item) => item.id !== saved.id)];
      highlight = saved.id;
      success = "Announcement published Â· " + recipient(saved, targets);
      composing = false;
    } catch (e) {
      problem = message(e);
    } finally {
      busy = false;
    }
  }
</script>

<StaffPage
  title="Announcements"
  description="Messages scoped to the students who need them."
  create="New announcement"
  {loading}
  {error}
  {success}
  retry={load}
  onclick={start}
>
  <Records
    headings={["Title", "Audience", "Published", "Status"]}
    empty={items.length ? "" : "No announcements yet."}
  >
    {#each items as item (item.id)}
      <tr class:bg-emerald-50={highlight === item.id}>
        <td class="max-w-md">
          <details>
            <summary class="cursor-pointer font-medium break-words">{item.title}</summary>
            <div class="mt-2 text-[#526174]"><Markdown source={item.body_markdown} /></div>
          </details>
        </td>
        <td>{recipient(item, targets)}</td>
        <td>{displayTime(item.published_at)}</td>
        <td><span class={badge}>Published</span></td>
      </tr>
    {/each}
  </Records>
</StaffPage>
{#if composing}
  <Editor
    title={preview ? "Preview before publishing" : "New announcement"}
    description={preview
      ? "Audience Â· " + recipient(preview, targets)
      : "You can review it before publishing."}
    submit={preview ? "Publish" : "Preview"}
    cancel={preview ? "Back to editing" : "Cancel"}
    onclose={back}
    onsave={submit}
    {busy}
    error={problem}
  >
    {#if preview}
      <h2 class="text-lg font-semibold break-words">{preview.title}</h2>
      <Markdown source={preview.body_markdown} />
      <p class="text-[#526174]">Office of Academic Affairs Â· Publishes immediately</p>
    {:else}
      <label>
        Title
        <input class={field} bind:value={title} required maxlength="200" />
      </label>
      <label>
        Message
        <textarea class={field + " min-h-28 py-2"} required bind:value={body}></textarea>
        <span class="mt-1 block text-xs font-normal text-[#526174]">
          Supports Markdown, such as **bold**, lists and links.
        </span>
      </label>
      <div class="grid gap-4 sm:grid-cols-2">
        <label>
          Audience
          <select class={field} required bind:value={audience}>
            <option value="" disabled>Choose an audience</option>
            <option value="GLOBAL">Everyone</option>
            {#each targets as target (targetKey(target))}<option value={targetKey(target)}>
                {audienceLabel(target)}
              </option>{/each}
          </select>
        </label>
        <label>
          Publish on
          <input readonly class={field + " bg-slate-50"} value="Immediately after confirmation" />
        </label>
      </div>
    {/if}
  </Editor>
{/if}
