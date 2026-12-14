<script lang="ts">
  import { t } from '../../../shared/i18n';
  import type { Service } from '../domain/service';
  import { MAP_HEIGHT, MAP_WIDTH, mapLabel, mapNodes, nodePositions } from '../domain/networkMap';
  import { serviceDots } from '../domain/serviceDots';

  /**
   * The services as nodes around a central host. A node is a link to the
   * service; its colour follows the worst of the four dots, and the state is
   * also in the link text, so it never rests on colour alone.
   */
  interface Props {
    services: Service[];
  }
  let { services }: Props = $props();

  const nodes = $derived(mapNodes(services));
  const points = $derived(nodePositions(nodes.shown.length));

  function level(s: Service): 'ok' | 'warning' | 'failed' | 'stopped' {
    const levels = serviceDots(s, new Date()).map((d) => d.level);
    if (levels.includes('failed')) return 'failed';
    if (levels.includes('warning')) return 'warning';
    return s.state === 'unknown' ? 'stopped' : 'ok';
  }
  const levelText = {
    ok: 'services.dot_ok',
    warning: 'services.dot_warning',
    failed: 'services.dot_failed',
    stopped: 'services.dot_unknown',
  } as const;
</script>

<svg viewBox="0 0 {MAP_WIDTH} {MAP_HEIGHT}" role="group" aria-label={t('services.map_label')}>
  {#each points as p, i (nodes.shown[i]?.id)}
    <line class="edge" x1={MAP_WIDTH / 2} y1={MAP_HEIGHT / 2} x2={p.x} y2={p.y} />
  {/each}
  <circle class="host" cx={MAP_WIDTH / 2} cy={MAP_HEIGHT / 2} r="14" />
  {#each nodes.shown as s, i (s.id)}
    {@const p = points[i]}
    {@const l = level(s)}
    {#if p}
      <a href={s.url} target="_blank" rel="noopener noreferrer" aria-label={`${s.name}: ${t(levelText[l])}`}>
        <circle class="node" data-level={l} cx={p.x} cy={p.y} r="10" />
        <text x={p.x} y={p.y + 24} text-anchor="middle">{mapLabel(s.name)}</text>
      </a>
    {/if}
  {/each}
</svg>
{#if nodes.hidden > 0}<p class="muted small">{t('services.map_more', { n: nodes.hidden })}</p>{/if}

<style>
  svg {
    display: block;
    width: 100%;
    height: auto;
    max-height: 100%;
  }
  .edge {
    stroke: var(--color-border);
    stroke-width: 1.5;
  }
  .host {
    fill: var(--color-accent);
  }
  .node {
    fill: var(--color-ok);
  }
  .node[data-level='warning'] {
    fill: var(--color-warning);
  }
  .node[data-level='failed'] {
    fill: var(--color-danger);
  }
  .node[data-level='stopped'] {
    fill: var(--color-surface);
    stroke: var(--color-text-subtle);
    stroke-width: 1.5;
  }
  text {
    fill: var(--color-text);
    font-size: var(--fs-xs);
  }
  a:hover .node,
  a:focus-visible .node {
    stroke: var(--color-accent-text);
    stroke-width: 2;
  }
  a:focus-visible {
    outline: none;
  }
</style>
