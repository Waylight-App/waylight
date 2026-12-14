<script lang="ts">
  import type { Snippet } from 'svelte';
  import { intlLocale, t } from '../../../shared/i18n';
  import {
    degrees,
    formatDate,
    formatTime,
    parseTonightConfig,
    warningLevel,
    worstWarning,
  } from '../domain/tonight';
  import { type OutlookLine, outlook } from '../domain/outlook';
  import type { TonightUseCases } from '../usecase/tonightUseCases';
  import { useTonight } from './useTonight.svelte';
  import { appointmentText } from './appointmentText';
  import { useOpenSettings } from '../../../shared/ui/settingsLink';
  import WidgetHeader from '../../../shared/ui/WidgetHeader.svelte';
  import Icon from '../../../shared/ui/icons/Icon.svelte';
  import { warningLabel } from '../../../shared/weather/warningLabel';
  import type { IconName } from '../../../shared/ui/icons/paths';

  /** Props of the Tonight card: the clock and the current weather in one lit card. */
  interface Props {
    tonight: TonightUseCases;
    config: Record<string, unknown>;
    /** Draws the icon of a weather kind; the weather feature owns the icons. */
    icon: Snippet<[string]>;
  }
  let { tonight, config, icon }: Props = $props();

  const openSettings = useOpenSettings();
  const cfg = $derived(parseTonightConfig(config));
  const data = useTonight(() => ({ tonight, config }), true);
  const warning = $derived(worstWarning(data.warnings));
  const lines = $derived(outlook(data.weather, data.agenda, data.now, cfg));
  const weekday = (d: Date) =>
    d.toLocaleDateString(intlLocale(), { weekday: 'short', timeZone: cfg.timeZone || undefined });
  const time = (d: Date) => formatTime(d, cfg, intlLocale());
  const list = (items: readonly string[]) =>
    new Intl.ListFormat(intlLocale(), { style: 'long', type: 'conjunction' }).format(items);

  /** The icon and the words of one outlook line. */
  function describeLine(l: OutlookLine): { icon: IconName; text: string } {
    switch (l.kind) {
      case 'services':
        return {
          icon: 'server',
          text:
            l.names.length === 1
              ? t('tonight.services_down_one', { name: l.names[0] ?? '' })
              : t('tonight.services_down', { n: l.names.length, names: list(l.names) }),
        };
      case 'evening': {
        const range = { from: degrees(l.from), to: degrees(l.to) };
        if (!l.rainFrom) return { icon: 'cloud', text: t('tonight.evening_dry', range) };
        const wet = { ...range, time: time(l.rainFrom) };
        return l.snow
          ? { icon: 'snowflake', text: t('tonight.evening_snow', wet) }
          : { icon: 'rain', text: t('tonight.evening_rain', wet) };
      }
      case 'event': {
        const text = appointmentText(l.event, l.tomorrow, time);
        const parts = [text];
        if (l.wakeAt) parts.push(t('tonight.wake_up', { time: time(l.wakeAt) }));
        if (l.more > 0) parts.push(t('tonight.more_warnings', { n: l.more }));
        return { icon: l.wakeAt ? 'bell' : 'calendar', text: parts.join(' · ') };
      }
      case 'connect_calendar':
        return { icon: 'calendar', text: t('tonight.connect_calendar') };
      case 'morning': {
        const key = l.ice ? 'tonight.morning_ice' : l.frost ? 'tonight.morning_frost' : 'tonight.morning';
        return { icon: l.ice || l.frost ? 'snowflake' : 'sun', text: t(key, { t: degrees(l.min) }) };
      }
      case 'waste':
        return { icon: 'trash', text: t('tonight.waste', { labels: list(l.labels) }) };
      case 'todos':
        return {
          icon: 'check',
          text:
            l.titles.length === 1
              ? t('tonight.todo_one', { title: l.titles[0] ?? '' })
              : t('tonight.todos', { n: l.titles.length }),
        };
      case 'pollen':
        return {
          icon: 'leaf',
          text: t('tonight.pollen', {
            items: list(l.items.map((p) => t(`tonight.pollen_${p.level}`, { label: p.label }))),
          }),
        };
      case 'uv':
        return { icon: 'sun', text: t('tonight.uv', { index: l.index, level: t(`tonight.uv_${l.level}`) }) };
      case 'sunset':
        return { icon: 'sun', text: t('tonight.sunset', { time: time(l.at) }) };
      case 'moon': {
        const phase = t(`tonight.moon_${l.phase}`);
        return { icon: 'moon', text: l.clear ? `${phase} · ${t('tonight.clear_sky')}` : phase };
      }
    }
  }
</script>

<section class="lit" aria-label={t('tonight.label')}>
  <WidgetHeader title={t('tonight.title')} icon="sun" />
  <div class="head">
    <div class="clock">
      <time class="time" datetime={data.now.toISOString()}>{formatTime(data.now, cfg, intlLocale())}</time>
      <div class="muted line">{formatDate(data.now, cfg, intlLocale())}</div>
    </div>
    {#if data.weather}
      {@const w = data.weather}
      <div class="now">
        <div class="temp">{degrees(w.temperature)}</div>
        <div class="muted line">
          {w.condition}{w.feelsLike !== undefined
            ? ` · ${t('tonight.feels', { t: degrees(w.feelsLike) })}`
            : ''}
        </div>
      </div>
    {:else if data.loaded}
      <p class="muted note">{t('tonight.choose_a_location')}</p>
    {:else if data.error}
      <p class="muted note">{t('tonight.weather_unavailable')}</p>
    {/if}
  </div>
  {#if warning}
    <p class="warning" data-level={warningLevel(warning)}>
      <span class="dot" aria-hidden="true"></span>
      <span class="sr-only">{t('tonight.warning')}:</span>
      <span>{warningLabel(warning.title)}{warning.validity ? ` ${warning.validity}` : ''}</span>
      {#if data.warnings.length > 1}
        <span class="muted">{t('tonight.more_warnings', { n: data.warnings.length - 1 })}</span>
      {/if}
    </p>
  {/if}
  {#if lines.length}
    <div class="outlook-box">
      <!-- Lines come by priority; those that do not fit wrap into a hidden column. -->
      <ul class="outlook" aria-label={t('tonight.outlook')}>
        {#each lines as l, i (l.kind === 'event' ? `event-${i}` : l.kind)}
          {@const d = describeLine(l)}
          <li data-kind={l.kind}>
            <span class="muted line-icon"><Icon name={d.icon} size={16} /></span>
            {#if l.kind === 'connect_calendar' && openSettings}
              <button type="button" class="text connect" onclick={() => openSettings('calendar')}>
                {d.text}
              </button>
            {:else}
              <span class="text">{d.text}</span>
            {/if}
          </li>
        {/each}
      </ul>
    </div>
  {/if}
  {#if data.weather?.days.length}
    <ul class="days" aria-label={t('tonight.forecast')}>
      {#each data.weather.days as d (d.date.getTime())}
        <li title={d.label}>
          <span class="muted day">{weekday(d.date)}<span class="day-icon">{@render icon(d.icon)}</span></span>
          <span class="range">{degrees(d.max)} / {degrees(d.min)}</span>
          <span class="muted rain">{Math.round(d.rain)} %</span>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  /* The one lit card of the screen: its colours follow the theme (design guide, Surfaces). */
  .lit {
    box-sizing: border-box;
    min-height: 100%;
    display: flex;
    flex-direction: column;
    gap: var(--space-6);
    padding: var(--space-6);
    border-radius: var(--radius-md);
    /* The header and the text inside read the lit colours. */
    --color-text: var(--color-lit-text);
    --color-text-muted: var(--color-lit-muted);
    --color-text-subtle: var(--color-lit-muted);
    background: var(--color-lit);
    color: var(--color-lit-text);
    box-shadow: var(--shadow);
    overflow: hidden;
  }
  .muted {
    color: var(--color-lit-muted);
  }
  /* The frame's help button floats over the card's top right corner: the header's end stays clear of it. */
  .lit > :global(.widget-header) {
    padding-inline-end: var(--space-6);
  }
  .head {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    justify-content: space-between;
    gap: var(--space-3) var(--space-4);
  }
  /* 32/40 at medium; a larger box may grow the two figures with it. */
  .time,
  .temp {
    display: block;
    font-family: var(--font-display);
    font-size: clamp(var(--fs-lg), min(5cqi, 10cqh), 5rem);
    font-weight: 500;
    font-variant-numeric: tabular-nums;
    line-height: 1.25;
  }
  .now {
    text-align: right;
  }
  .line,
  .note {
    margin: 0;
    font-size: var(--fs-xs);
    line-height: var(--lh-xs);
  }
  /* A chip in the lit chip colour: the lit text at a low share of the card. */
  .warning {
    margin: 0;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    align-self: flex-start;
    gap: var(--space-1) var(--space-2);
    min-height: 32px;
    padding: var(--space-1) var(--space-3);
    border-radius: 999px;
    background: color-mix(in srgb, var(--color-lit-accent) 14%, var(--color-lit));
    font-size: var(--fs-xs);
    line-height: var(--lh-xs);
    font-weight: 500;
  }
  .dot {
    flex: none;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--color-lit-warning);
  }
  [data-level='problem'] .dot {
    background: var(--color-lit-danger);
  }
  /*
   * The box takes the room between the head and the forecast. Its negative
   * margin swallows the card's gap in front of it, so a box without room
   * costs nothing and the forecast keeps its place; the list brings the gap
   * back inside.
   */
  .outlook-box {
    flex: 1 1 0;
    min-height: 0;
    margin-top: calc(-1 * var(--space-6));
    position: relative;
    container: outlook / size;
  }
  /*
   * The list wraps into columns as wide as the card, so a line that does not
   * fit moves into the clipped second column whole instead of being cut in
   * half.
   */
  .outlook {
    list-style: none;
    position: absolute;
    inset: var(--space-6) 0 0;
    margin: 0;
    padding: 0;
    display: flex;
    flex-flow: column wrap;
    align-content: flex-start;
    column-gap: var(--space-6);
    row-gap: var(--space-1);
    overflow: hidden;
    font-size: var(--fs-xs);
    line-height: var(--lh-xs);
  }
  .outlook li {
    width: 100%;
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }
  .line-icon {
    flex: none;
    display: inline-flex;
  }
  .text {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .connect {
    padding: 0;
    border: 0;
    background: none;
    color: var(--color-lit-accent);
    font: inherit;
    font-weight: 500;
    text-decoration: underline;
    cursor: pointer;
  }
  .days {
    list-style: none;
    margin: 0;
    padding: var(--space-4) 0 0;
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: var(--space-2);
    border-top: 1px solid color-mix(in srgb, var(--color-lit-text) 14%, transparent);
    font-size: var(--fs-xs);
    line-height: var(--lh-xs);
  }
  .days li {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-1);
    min-width: 0;
  }
  .day {
    display: inline-flex;
    align-items: center;
    gap: var(--space-1);
  }
  .day-icon {
    display: inline-flex;
  }
  /* Line icons are 16 px everywhere. */
  .day-icon :global(svg) {
    width: 16px;
    height: 16px;
  }
  .range {
    font-size: var(--fs-sm);
    line-height: var(--lh-sm);
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  /* Narrow boxes keep the forecast to the days that fit. */
  @container widget (max-width: 259px) {
    .days {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
    .days li:nth-child(n + 3) {
      display: none;
    }
  }
  /* Medium tiles are short: the rain chance goes before anything else. */
  @container widget (max-height: 300px) {
    .rain {
      display: none;
    }
  }
  /*
   * A flex line always keeps its first item, so the list hides itself while
   * the gap and one line (1.5rem + 1rem) do not fit; queries cannot read
   * custom properties.
   */
  @container outlook (height < 2.5rem) {
    .outlook {
      display: none;
    }
  }
  /* Short boxes drop the forecast first. */
  @container widget (max-height: 190px) and (min-width: 260px) {
    .days {
      display: none;
    }
  }
</style>
