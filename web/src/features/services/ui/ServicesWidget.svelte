<script lang="ts">
  import Icon from '../../../shared/ui/icons/Icon.svelte';
  import EmptyState from '../../../shared/ui/EmptyState.svelte';
  import { usePolling } from '../../../shared/refresh';
  import { intlLocale, t } from '../../../shared/i18n';
  import { errorMessage } from '../../../shared/api-client/http';
  import {
    canWake,
    certificateDaysLeft,
    lastReachable,
    type LatencyPoint,
    type Service,
    stateWord,
    statusText,
  } from '../domain/service';
  import type { ServicesUseCases } from '../usecase/servicesUseCases';
  import { MAP_MIN_WIDTH_PX, parseServicesConfig } from '../domain/networkMap';
  import { serviceDots } from '../domain/serviceDots';
  import ServiceIcon from './ServiceIcon.svelte';
  import ServiceDots from './ServiceDots.svelte';
  import ServicesMap from './ServicesMap.svelte';
  import LatencyChart from './LatencyChart.svelte';

  /** Props of the service tiles widget. */
  interface Props {
    services: ServicesUseCases;
    config: Record<string, unknown>;
  }
  let { services, config }: Props = $props();
  const poll = usePolling();

  const POLL_MS = 30_000;
  let list = $state<Service[]>([]);
  let history = $state<Record<string, LatencyPoint[]>>({});
  let notice = $state('');

  async function wake(s: Service) {
    if (!confirm(t('services.confirm_wake', { name: s.name }))) return;
    try {
      await services.wake(s.id);
      notice = t('services.wake_sent', { name: s.name });
      error = '';
    } catch (err) {
      error = errorMessage(err);
    }
  }
  let error = $state('');
  const compact = $derived(config['compact'] === true);
  // The map needs room for its labels; a narrow widget keeps the list.
  let width = $state(0);
  const asMap = $derived(parseServicesConfig(config).view === 'map' && width >= MAP_MIN_WIDTH_PX);

  $effect(() => {
    const load = () => {
      services
        .history()
        .then((h) => (history = h))
        .catch(() => {});
      return services
        .list()
        .then((l) => ((list = l), (error = '')))
        .catch((err) => {
          error = errorMessage(err);
          throw err;
        });
    };
    return poll(load, POLL_MS);
  });
</script>

{#if error}<p class="error">{error}</p>{/if}
{#if notice}<p class="muted small" role="status">{notice}</p>{/if}
{#if list.length === 0 && !error}
  <EmptyState text={t('services.no_services_yet_add_them_under')} section="services" />
{/if}
<div class="view" bind:clientWidth={width}>
  {#if asMap}
    <ServicesMap services={list} {width} />
  {:else}
    <ul class="tiles" class:compact>
      {#each list as s (s.id)}
        {@const seen = lastReachable(s, new Date())}
        <li>
          <a href={s.url} target="_blank" rel="noopener noreferrer" title={statusText(s)}>
            <ServiceIcon icon={s.icon} name={s.name} />
            <span class="text">
              <span class="name">{s.name}</span>
              {#if seen}<span class="muted desc" data-testid="last-reachable">{seen}</span>{/if}
              {#if s.description && !compact}<span class="muted desc">{s.description}</span>{/if}
              {#if history[s.id]?.length}
                <LatencyChart name={s.name} points={history[s.id] ?? []} />
              {/if}
            </span>
            {#if s.certExpiresSoon}
              {@const days = certificateDaysLeft(s, new Date())}
              <span
                class="cert"
                title={t('services.tls_certificate_expires', {
                  value: s.certExpiresAt?.toLocaleDateString(intlLocale()) ?? '',
                })}
              >
                <Icon name="lock" size={12} />
                {days}d
              </span>
            {/if}
            <ServiceDots dots={serviceDots(s, new Date())} />
            {#if s.state !== 'online' && !compact}<span class="state">{stateWord(s)}</span>{/if}
          </a>
          {#if canWake(s)}
            <button
              data-action
              class="btn btn-icon wake"
              type="button"
              title={t('services.wake_up_wake_on_lan')}
              aria-label={t('services.wake_up', { name: s.name })}
              onclick={() => wake(s)}
            >
              ⏻
            </button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  li {
    position: relative;
  }
  .state {
    font-size: var(--fs-xs);
    color: var(--color-text-subtle);
  }
  .wake {
    position: absolute;
    right: 4px;
    bottom: 2px;
    padding: 0 var(--space-1);
    font-size: var(--fs-xs);
    line-height: 1.2;
  }
  .small {
    font-size: var(--fs-xs);
  }
  .tiles {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
    gap: var(--space-2);
  }
  .tiles.compact {
    grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
  }
  a {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2);
    border-radius: var(--radius-sm);
    background: var(--color-surface-2);
    color: inherit;
    text-decoration: none;
  }
  a:hover {
    outline: 1px solid var(--color-accent-text);
  }
  .text {
    display: flex;
    flex-direction: column;
    min-width: 0;
    flex: 1;
  }
  .name,
  .desc {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .desc {
    font-size: var(--fs-xs);
  }
  .cert {
    font-size: var(--fs-xs);
    color: var(--color-warning);
    white-space: nowrap;
  }
</style>
