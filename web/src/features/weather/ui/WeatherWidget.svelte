<script lang="ts">
  import Icon from '../../../shared/ui/icons/Icon.svelte';
  import { usePolling } from '../../../shared/refresh';
  import { intlLocale, t } from '../../../shared/i18n';
  import { warningLabel } from '../../../shared/weather/warningLabel';
  import { scrollFocusable } from '../../../shared/a11y/scrollFocusable';
  import { errorMessage } from '../../../shared/api-client/http';
  import {
    compass,
    describe,
    type Forecast,
    forecastHint,
    type HintKind,
    type HealthReport,
    isDayAt,
    parseWeatherConfig,
    severityColors,
    validity,
    type WeatherWarning,
  } from '../domain/weather';
  import { pollenColors, uvColors } from '../domain/healthColors';
  import HintChip from '../../../shared/ui/HintChip.svelte';
  import type { WeatherUseCases } from '../usecase/weatherUseCases';
  import WeatherIcon from './WeatherIcon.svelte';

  /** Props of the weather widget. */
  interface Props {
    weather: WeatherUseCases;
    config: Record<string, unknown>;
  }
  let { weather, config }: Props = $props();
  const poll = usePolling();

  /** The backend refreshes every 15 minutes; polling more often is pointless. */
  const POLL_MS = 10 * 60 * 1000;
  const cfg = $derived(parseWeatherConfig(config));
  let forecast = $state<Forecast | null>(null);
  let error = $state('');
  let warnings = $state<WeatherWarning[]>([]);
  let health = $state<HealthReport | null>(null);
  let open = $state('');

  $effect(() => {
    const c = cfg;
    if (!c) return;
    const load = () => {
      weather
        .warnings(c)
        .then((w) => (warnings = w))
        .catch(() => {}); // warnings are optional; the forecast stays usable
      weather
        .health(c)
        .then((h) => (health = h))
        .catch(() => (health = null)); // pollen and UV are optional as well
      return weather
        .forecast(c)
        .then((f) => ((forecast = f), (error = '')))
        .catch((err) => {
          error = errorMessage(err);
          throw err;
        });
    };
    return poll(load, POLL_MS);
  });

  // Every display shows the newest observation, whoever loaded it (#853).
  $effect(() => {
    const c = cfg;
    if (!c) return;
    return weather.watch(c, (f) => ((forecast = f), (error = '')));
  });

  // Day and night follow sunrise and sunset, so the icon changes without a new forecast.
  let clock = $state(new Date());
  $effect(() => {
    const id = setInterval(() => (clock = new Date()), 60_000);
    return () => clearInterval(id);
  });

  const hourLabel = (d: Date) => d.toLocaleTimeString(intlLocale(), { hour: '2-digit', minute: '2-digit' });
  // The hours of the next half day, enough to see the rain coming without a list of 24 columns.
  const HOURS_SHOWN = 12;
  function rainText(n: Forecast['rainNotice']): string {
    if (!n) return '';
    if (n.ongoing) return t(n.kind === 'snow' ? 'weather.snow_now' : 'weather.rain_now');
    return t(n.kind === 'snow' ? 'weather.snow_from' : 'weather.rain_from', { time: hourLabel(n.from) });
  }

  const weekday = (d: Date) => d.toLocaleDateString(intlLocale(), { weekday: 'short' });
  const deg = (v: number) => `${Math.round(v)}°`;

  // One hint for the next days (#509): thunderstorm, frost, heat or rain.
  // The rain notice is more precise than the daily "rain likely" hint, so it replaces it.
  const hint = $derived.by(() => {
    const h = forecast ? forecastHint(forecast.days) : null;
    return h?.kind === 'rain' && forecast?.rainNotice ? null : h;
  });
  const hintTone: Record<HintKind, 'accent' | 'warning'> = {
    storm: 'warning',
    frost: 'warning',
    heat: 'warning',
    rain: 'accent',
  };
  function hintWhen(day: number, date: Date): string {
    if (day === 0) return t('weather.hint_today');
    if (day === 1) return t('weather.hint_tomorrow');
    return t('weather.hint_on', { day: date.toLocaleDateString(intlLocale(), { weekday: 'long' }) });
  }
</script>

{#if !cfg}
  <p class="muted">{t('weather.choose_a_location_in_the_widget')}</p>
{:else if error && !forecast}
  <p class="error">{error}</p>
{:else if forecast}
  {@const now = describe(forecast.code, isDayAt(forecast, clock))}
  {#each warnings as w (w.id)}
    <button
      type="button"
      class="warning"
      style="--sev: {severityColors[w.severity]}"
      aria-expanded={open === w.id}
      onclick={() => (open = open === w.id ? '' : w.id)}
    >
      <strong><Icon name="warning" size={16} /> {warningLabel(w.event || w.headline)}</strong>
      <span class="small">{validity(w, new Date())}</span>
      {#if open === w.id}
        <span class="detail">
          {w.description}{w.instruction ? ` ${w.instruction}` : ''} <em>{t('weather.source_dwd')}</em>
        </span>
      {/if}
    </button>
  {/each}
  <div class="weather">
    {#if hint}
      <p class="hint">
        <HintChip
          lead={t(`weather.hint_${hint.kind}`)}
          text={hintWhen(hint.day, hint.date)}
          tone={hintTone[hint.kind]}
        />
      </p>
    {/if}
    <div class="now">
      <span class="icon"><WeatherIcon icon={now.icon} /></span>
      <div>
        <div class="temp">{deg(forecast.temperature)}</div>
        <div class="muted">{now.label}{cfg.label ? ` · ${cfg.label}` : ''}</div>
        <div class="muted small details">
          {t('weather.feels_km_h', {
            value: deg(forecast.apparentTemperature),
            value2: Math.round(forecast.humidity),
            value3: Math.round(forecast.windSpeed),
          })}
          {#if forecast.windDirection !== null}
            {@const wind = compass(forecast.windDirection)}
            {@const full = t('weather.wind_from', { direction: t(`weather.wind_name_${wind}`) })}
            <span class="wind" title={full}>
              <span aria-hidden="true">{t(`weather.wind_${wind}`)}</span><span class="sr-only">{full}</span>
            </span>
          {/if}
        </div>
      </div>
    </div>
    {#if forecast.rainNotice}
      <p class="hint"><HintChip lead={rainText(forecast.rainNotice)} tone="accent" /></p>
    {/if}
    {#if forecast.hours.length > 1}
      <ul class="hours" aria-label={t('weather.next_hours')} use:scrollFocusable={t('weather.next_hours')}>
        {#each forecast.hours.slice(0, HOURS_SHOWN) as h, i (h.time.getTime())}
          {@const c = describe(h.code, isDayAt(forecast, h.time))}
          <li title={c.label}>
            <span class="muted small">{i === 0 ? t('weather.now') : hourLabel(h.time)}</span>
            <span class="day-icon"><WeatherIcon icon={c.icon} /></span>
            <span>{deg(h.temperature)}</span>
            {#if h.precipitationProbability >= 10}<span class="rain small">
                {Math.round(h.precipitationProbability)}%
              </span>{/if}
          </li>
        {/each}
      </ul>
    {/if}
    {#if forecast.days.length}
      <ul class="days">
        {#each forecast.days as d (d.date.getTime())}
          {@const c = describe(d.code)}
          <li title={c.label}>
            <span class="muted">{weekday(d.date)}</span>
            <span class="day-icon"><WeatherIcon icon={c.icon} /></span>
            <span>{deg(d.max)} <span class="muted">{deg(d.min)}</span></span>
            {#if d.precipitationProbability > 0}<span class="rain small">
                {Math.round(d.precipitationProbability)}%
              </span>{/if}
          </li>
        {/each}
      </ul>
    {/if}
    {#if health && (health.pollen || health.uv)}
      <section class="health" aria-label={t('weather.pollen_uv_dwd')}>
        <div class="health-head muted small">
          <span></span><span>{t('weather.today')}</span><span>{t('weather.tomorrow')}</span>
        </div>
        {#if health.uv}
          <div class="health-row">
            <span>{t('weather.uv_index')}</span>
            {#each [[health.uv.today, health.uv.todayLevel], [health.uv.tomorrow, health.uv.tomorrowLevel]] as const as [v, level], i (i)}
              <span class="chip" style:--chip={uvColors[level]} title={t(`weather.uv_${level}`)}>
                {v < 0 ? '–' : v}<span class="sr-only"> ({t(`weather.uv_${level}`)})</span>
              </span>
            {/each}
          </div>
        {/if}
        {#each health.pollen?.days ?? [] as d (d.type)}
          <div class="health-row">
            <span>{t(`weather.pollen_${d.type}`)}</span>
            {#each [[d.today, d.todayBurden], [d.tomorrow, d.tomorrowBurden]] as const as [v, burden], i (i)}
              <span
                class="chip pollen"
                style:--chip={pollenColors[burden]}
                title={t(`weather.burden_${burden}`)}
              >
                {v || '–'}<span class="sr-only"> ({t(`weather.burden_${burden}`)})</span>
              </span>
            {/each}
          </div>
        {/each}
      </section>
    {/if}
  </div>
{:else}
  <p class="muted">{t('weather.loading')}</p>
{/if}

<style>
  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  .wind {
    white-space: nowrap;
  }
  .warning {
    display: block;
    width: 100%;
    text-align: left;
    margin: 0 0 var(--space-1);
    padding: var(--space-1) var(--space-2);
    border: 0;
    border-left: 5px solid var(--sev);
    border-radius: var(--radius-sm);
    background: color-mix(in srgb, var(--sev) 18%, transparent);
    color: inherit;
    font: inherit;
    font-size: var(--fs-xs);
    cursor: pointer;
  }
  .detail {
    display: block;
    margin-top: var(--space-1);
    font-size: var(--fs-sm);
  }
  .weather {
    height: 100%;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: var(--space-3);
    min-width: 0;
  }
  .now > div {
    min-width: 0;
  }
  .now {
    display: flex;
    gap: var(--space-2);
    align-items: center;
    justify-content: center;
  }
  .icon {
    display: flex;
    font-size: clamp(2rem, min(20cqmin, 18cqw), 8rem);
    line-height: 1;
    color: var(--color-accent-text);
  }
  .temp {
    font-family: var(--font-display);
    font-size: clamp(1.6rem, 15cqmin, 6rem);
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    line-height: 1;
  }
  .hint {
    margin: 0 0 var(--space-2);
    text-align: center;
  }
  .small {
    font-size: var(--fs-xs);
  }
  .days {
    list-style: none;
    margin: 0;
    padding: 0;
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(3.5em, 1fr));
    gap: var(--space-2);
    text-align: center;
  }
  /* Hours scroll sideways instead of squeezing, so the widget keeps its size. */
  .hours {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    gap: var(--space-3);
    overflow-x: auto;
    text-align: center;
  }
  .hours li {
    flex: none;
    min-width: 3em;
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }
  .days li {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
  }
  .day-icon {
    font-size: clamp(1.2rem, 8cqmin, 3rem);
  }
  .rain {
    color: var(--color-accent-text);
  }
  .health {
    display: grid;
    gap: var(--space-1);
    font-size: var(--fs-xs);
  }
  .health-head,
  .health-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 4.5em 4.5em;
    gap: var(--space-1);
    align-items: center;
  }
  .health-head span:not(:first-child) {
    text-align: center;
  }
  .chip {
    text-align: center;
    border-radius: var(--radius-sm);
    border-left: 4px solid var(--chip);
    background: color-mix(in srgb, var(--chip) 18%, transparent);
    font-variant-numeric: tabular-nums;
  }
  /* Wide widgets: forecast next to the current conditions. */
  @container widget (min-aspect-ratio: 2.2 / 1) and (min-width: 520px) {
    .weather {
      flex-direction: row;
      align-items: center;
    }
    .days {
      flex: 1;
    }
  }
  /* Low widgets drop the forecast, very low ones the details as well. */
  @container widget (max-height: 150px) and (max-width: 519px) {
    .days,
    .hours,
    .health {
      display: none;
    }
  }
  @container widget (max-height: 90px) {
    .details {
      display: none;
    }
  }
</style>
