<script lang="ts">
  import { Button } from "@kenn-io/kit-ui";

  interface Props {
    /** show how to log back in, on the login screen */
    login?: boolean;
  }
  let { login = false }: Props = $props();

  let height = $state(0);

  // The screens' sticky headers sit under the banner, not behind it.
  $effect(() => {
    document.documentElement.style.setProperty("--demo-banner", `${height}px`);
  });
</script>

<div class="demo-banner" bind:offsetHeight={height}>
  <div class="text">
    <strong>Demo: invented data. Nothing is saved, and reloading starts again.</strong>
    {#if login}
      <span>Log back in as Máire Manager: PIN 9999, password kitchen-demo.</span>
    {/if}
  </div>
  <a href="https://cathalbyrnegit.github.io/Kishtin/install/">Install Kishtin</a>
  <Button size="sm" label="Start again" onclick={() => window.location.reload()} />
</div>

<style>
  .demo-banner {
    position: sticky;
    top: 0;
    z-index: 11;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-3) var(--space-5);
    padding: var(--space-3) var(--space-5);
    background: var(--bg-inset);
    border-bottom: 2px solid var(--accent-blue);
    font-size: var(--font-size-sm);
  }

  .text {
    flex: 1 1 260px;
    display: flex;
    flex-direction: column;
  }
</style>
