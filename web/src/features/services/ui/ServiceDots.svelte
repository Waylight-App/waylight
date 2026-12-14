<script lang="ts">
  import { t, type MessageKey } from '../../../shared/i18n';
  import type { StatusLevel } from '../../../shared/ui/StatusDot.svelte';
  import type { ServiceDot, ServiceDotKey } from '../domain/serviceDots';

  /**
   * Four small dots in a square, one per check of a service. The dots carry a
   * text for assistive tech and as a tooltip, so a state never rests on
   * colour alone; an unjudged check is a hollow ring like a stopped status dot.
   */
  interface Props {
    dots: ServiceDot[];
  }
  let { dots }: Props = $props();

  const names: Record<ServiceDotKey, MessageKey> = {
    reachable: 'services.dot_reachable',
    response: 'services.dot_response',
    certificate: 'services.dot_certificate',
    http: 'services.dot_http',
  };
  const states: Record<StatusLevel, MessageKey> = {
    ok: 'services.dot_ok',
    warning: 'services.dot_warning',
    failed: 'services.dot_failed',
    stopped: 'services.dot_unknown',
  };
  const text = (d: ServiceDot) => `${t(names[d.key])}: ${t(states[d.level])}`;
  const summary = $derived(dots.map(text).join(', '));
</script>

<span class="dots" role="img" aria-label={summary} title={summary}>
  {#each dots as d (d.key)}
    <span class="dot" data-level={d.level}></span>
  {/each}
</span>

<style>
  .dots {
    display: inline-grid;
    grid-template-columns: repeat(2, 0.375rem);
    gap: var(--space-1);
    flex: none;
  }
  .dot {
    width: 0.375rem;
    height: 0.375rem;
    border-radius: 50%;
    background: var(--color-ok);
  }
  [data-level='warning'] {
    background: var(--color-warning);
  }
  [data-level='failed'] {
    background: var(--color-danger);
  }
  [data-level='stopped'] {
    background: transparent;
    box-shadow: inset 0 0 0 1.5px var(--color-text-subtle);
  }
</style>
