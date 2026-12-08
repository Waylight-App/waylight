<script lang="ts" generics="T">
  import type { Snippet } from 'svelte';
  import { t } from '../shared/i18n';

  /** Props: shows its content once something loaded on first use is there. */
  interface Props {
    load: () => Promise<T>;
    children: Snippet<[T]>;
  }
  let { load, children }: Props = $props();

  let attempt = $state(0);
  const loading = $derived.by(() => {
    void attempt; // dependency: a retry loads again
    return load();
  });
</script>

{#await loading then value}
  {@render children(value)}
{:catch}
  <p class="error" role="alert">
    {t('app.section_failed_to_load')}
    <button class="btn" type="button" onclick={() => attempt++}>{t('app.retry')}</button>
  </p>
{/await}
