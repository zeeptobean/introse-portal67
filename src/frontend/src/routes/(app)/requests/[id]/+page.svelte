<script lang="ts">
  import { page } from "$app/state";
  import RequestDetail from "../RequestDetail.svelte";
</script>

{#key page.params.id}
  <RequestDetail id={page.params.id} />
{/key}
