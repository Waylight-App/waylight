<script lang="ts">
  import { t } from '../../../shared/i18n';
  import type { Service } from '../domain/service';
  import { MAP_HOST_RADIUS, MAP_NODE_RADIUS, mapLabel, mapSize, nodePositions } from '../domain/networkMap';
  import { serviceDots } from '../domain/serviceDots';

  /**
   * The services as nodes around a central host. A node is a link to the
   * service; its colour follows the worst of the four dots, and the state is
   * also in the link text, so it never rests on colour alone.
   */
  interface Props {
    services: Service[];
    /** Width of the widget in px; the map is drawn at this size, not scaled. */
    width: number;
  }
  let { services, width }: Props = $props();

  const size = $derived(mapSize(services.length, width));
  const points = $derived(nodePositions(services.length, width));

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

<svg {width} height={size.height} role="group" aria-label={t('services.map_label')}>
  {#each points as p, i (services[i]?.id)}
    <line class="edge" x1={width / 2} y1={size.height / 2} x2={p.x} y2={p.y} />
  {/each}
  <circle class="host" cx={width / 2} cy={size.height / 2} r={MAP_HOST_RADIUS} />
  {#each services as s, i (s.id)}
    {@const p = points[i]}
    {@const l = level(s)}
    {#if p}
      <a href={s.url} target="_blank" rel="noopener noreferrer" aria-label={`${s.name}: ${t(levelText[l])}`}>
        <circle class="node" data-level={l} cx={p.x} cy={p.y} r={MAP_NODE_RADIUS} />
        <text x={p.labelX} y={p.labelY} text-anchor={p.anchor} dominant-baseline="central">
          {mapLabel(s.name)}
        </text>
      </a>
    {/if}
  {/each}
</svg>

<style>
  svg {
    display: block;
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
