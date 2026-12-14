<script lang="ts">
  import { backgroundCss, backgroundTile, specialScene } from '../../../shared/theme/background';
  import SceneThumb from '../../../shared/theme/SceneThumb.svelte';
  import { t } from '../../../shared/i18n';
  import { errorMessage } from '../../../shared/api-client/http';
  import { type Appearance, parseTextSize, TEXT_SIZES } from '../domain/appearance';
  import type { AppearanceUseCases } from '../usecase/appearanceUseCases';
  import type { SavedPlace, SavedPlaces } from '../../../shared/places/places';
  import { defaultQuietHours, type QuietHours } from '../../../shared/theme/quiet';
  import ThemeGallery from './ThemeGallery.svelte';

  /** Props of the appearance settings section. */
  interface Props {
    appearance: AppearanceUseCases;
    current: Appearance;
    /** Called with the saved preferences so the app can apply them. */
    onchange: (a: Appearance) => void;
    /** Shows the advanced fields (#602); custom CSS that is set stays visible anyway. */
    advanced?: boolean;
    /** Saved places for the sun schedule (#863); left out while the places module is off. */
    places?: SavedPlaces;
  }
  let { appearance, current, onchange, advanced = true, places }: Props = $props();

  // The form always has a quiet window to bind the fields to.
  type Form = Appearance & { quietHours: QuietHours };
  const toForm = (a: Appearance): Form => ({
    ...a,
    textSize: parseTextSize(a.textSize),
    quietHours: { ...(a.quietHours ?? defaultQuietHours) },
  });

  // svelte-ignore state_referenced_locally
  let form = $state<Form>(toForm(current));
  let error = $state('');
  let saved = $state(false);
  let picking = $state(false);
  const scene = $derived(specialScene(form.backgroundImage));
  let savedPlaces = $state<SavedPlace[]>([]);
  $effect(() => {
    places
      ?.list()
      .then((l) => (savedPlaces = l))
      .catch(() => (savedPlaces = []));
  });

  // The schedule keeps the coordinates of the place, so it goes on working
  // when the place is deleted; the place stays chosen until another is picked.
  const sunPlaceId = $derived(form.sunPlace?.id ?? '');
  function pickSunPlace(id: string) {
    const place = savedPlaces.find((p) => p.id === id);
    form.sunPlace = place ? { id: place.id, lat: place.lat, lon: place.lon } : { id: '', lat: 0, lon: 0 };
  }
  const loadPicker = () => import('./BackgroundPicker.svelte');

  // The picker saves right away, like on the dashboard; the rest of the
  // form keeps waiting for its own Save button.
  async function saveBackground(value: string) {
    const result = await appearance.setBackground(value);
    form.backgroundImage = result.backgroundImage;
    onchange({ ...current, backgroundImage: result.backgroundImage });
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    saved = false;
    try {
      const result = await appearance.save(form);
      onchange(result);
      saved = true;
    } catch (err) {
      error = errorMessage(err);
    }
  }
</script>

<form onsubmit={submit}>
  <label class="field">
    <span>{t('appearance.greeting_name')}</span>
    <input class="input" bind:value={form.greetingName} maxlength="40" autocomplete="given-name" />
  </label>
  <label class="check">
    <input type="checkbox" bind:checked={form.greetingMoment} />
    <span>{t('appearance.greeting_moment')}</span>
  </label>
  <label class="field">
    <span>{t('appearance.profile')}</span>
    <select class="input" bind:value={form.profile}>
      <option value="everyday">{t('auth.profile_everyday')} – {t('auth.profile_everyday_hint')}</option>
      <option value="homelab">{t('auth.profile_homelab')}</option>
    </select>
    <span class="muted small">{t('appearance.profile_hint')}</span>
  </label>
  <label class="field" id="settings-launcher">
    <span>{t('appearance.launcher')}</span>
    <select class="input" bind:value={form.launcher}>
      <option value="both">{t('appearance.launcher_both')}</option>
      <option value="services">{t('appearance.launcher_services')}</option>
      <option value="bookmarks">{t('appearance.launcher_bookmarks')}</option>
    </select>
  </label>
  <label class="field">
    <span>{t('appearance.language')}</span>
    <select class="input" bind:value={form.language}>
      <option value="">{t('appearance.language_browser')}</option>
      <option value="en">English</option>
      <option value="de">Deutsch</option>
    </select>
  </label>
  <label class="field">
    <span>{t('appearance.theme')}</span>
    <select class="input" bind:value={form.theme} disabled={form.themeLocked}>
      <option value="system">{t('appearance.system')}</option>
      <option value="light">{t('appearance.light')}</option>
      <option value="dark">{t('appearance.dark')}</option>
    </select>
  </label>
  {#if form.theme === 'system' && (savedPlaces.length || sunPlaceId)}
    <label class="field">
      <span>{t('appearance.sun_place')}</span>
      <select
        class="input"
        value={sunPlaceId}
        aria-describedby="sun-place-hint"
        disabled={form.themeLocked}
        onchange={(e) => pickSunPlace(e.currentTarget.value)}
      >
        <option value="">{t('appearance.sun_place_system')}</option>
        {#each savedPlaces as p (p.id)}
          <option value={p.id}>{p.label ? `${p.name} – ${p.label}` : p.name}</option>
        {/each}
        {#if sunPlaceId && !savedPlaces.some((p) => p.id === sunPlaceId)}
          <option value={sunPlaceId}>{t('appearance.sun_place_deleted')}</option>
        {/if}
      </select>
    </label>
    <p class="muted small" id="sun-place-hint">{t('appearance.sun_place_hint')}</p>
  {/if}
  <label class="field">
    <span>{t('appearance.accent_color')}</span>
    <span class="color">
      <input
        type="color"
        value={form.accentColor || '#f2b441'}
        disabled={form.themeLocked}
        oninput={(e) => (form.accentColor = e.currentTarget.value)}
      />
      <input
        class="input"
        bind:value={form.accentColor}
        placeholder={t('appearance.default')}
        disabled={form.themeLocked}
      />
    </span>
  </label>
  <p class="muted small">{t('appearance.accent_hint')}</p>
  {#if form.themeLocked}<p class="muted small">{t('appearance.theme_locked')}</p>{/if}
  <div class="field">
    <span>{t('appearance.background_image')}</span>
    <span class="bg-row">
      <span
        class="bg-preview"
        style:background-image={scene ? 'none' : (backgroundCss(form.backgroundImage) ?? 'none')}
        style:background-size={backgroundTile(form.backgroundImage) ?? 'cover'}
      >
        {#if scene}<SceneThumb name={scene} />{/if}
      </span>
      <button class="btn" type="button" onclick={() => (picking = true)}>
        {t('appearance.background_choose')}
      </button>
    </span>
  </div>
  <fieldset class="access" id="settings-accessibility">
    <legend>{t('appearance.accessibility')}</legend>
    <label class="field">
      <span>{t('appearance.text_size')}</span>
      <select class="input" bind:value={form.textSize}>
        {#each TEXT_SIZES as size (size)}
          <option value={size}>{t(`appearance.text_size_${size}`)}</option>
        {/each}
      </select>
    </label>
    <label class="check">
      <input type="checkbox" bind:checked={form.highContrast} aria-describedby="high-contrast-hint" />
      <span>{t('appearance.high_contrast')}</span>
    </label>
    <p class="muted small hint" id="high-contrast-hint">{t('appearance.high_contrast_hint')}</p>
    <label class="check">
      <input type="checkbox" bind:checked={form.simpleView} aria-describedby="simple-view-hint" />
      <span>{t('appearance.simple_view')}</span>
    </label>
    <p class="muted small hint" id="simple-view-hint">{t('appearance.simple_view_hint')}</p>
  </fieldset>
  <fieldset class="access" id="settings-quiet-mode">
    <legend>{t('appearance.quiet_mode')}</legend>
    <label class="check">
      <input type="checkbox" bind:checked={form.quietHours.enabled} aria-describedby="quiet-mode-hint" />
      <span>{t('appearance.quiet_mode_on')}</span>
    </label>
    <p class="muted small hint" id="quiet-mode-hint">{t('appearance.quiet_mode_hint')}</p>
    <div class="times">
      <label class="field">
        <span>{t('appearance.quiet_start')}</span>
        <input class="input" type="time" bind:value={form.quietHours.start} required />
      </label>
      <label class="field">
        <span>{t('appearance.quiet_end')}</span>
        <input class="input" type="time" bind:value={form.quietHours.end} required />
      </label>
    </div>
  </fieldset>
  {#if advanced || current.customCss.trim() !== ''}
    <label class="field">
      <span>{t('appearance.custom_css_override_variables_such_as')}</span>
      <textarea class="input css" bind:value={form.customCss} rows="6" spellcheck="false"></textarea>
    </label>
  {/if}
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if saved}<p class="muted">Saved.</p>{/if}
  <button class="btn btn-primary" type="submit">{t('appearance.save_appearance')}</button>
</form>

<ThemeGallery
  {appearance}
  onapply={(a) => {
    form = toForm(a);
    saved = false;
    onchange(a);
  }}
/>

{#if picking}
  {#await loadPicker() then { default: BackgroundPicker }}
    <BackgroundPicker
      {appearance}
      globalValue={form.backgroundImage}
      onsave={(value) => saveBackground(value)}
      onclose={() => (picking = false)}
    />
  {/await}
{/if}

<style>
  .check {
    display: flex;
    gap: var(--space-1);
    align-items: center;
    margin-bottom: var(--space-2);
  }
  .bg-row {
    display: flex;
    gap: var(--space-2);
    align-items: center;
  }
  .bg-preview {
    display: block;
    overflow: hidden;
    width: 5rem;
    aspect-ratio: 16 / 10;
    border-radius: var(--radius-sm);
    border: 1px solid var(--color-border);
    background-color: var(--color-bg);
    background-size: cover;
    background-position: center;
  }
  .color {
    display: flex;
    gap: var(--space-2);
    align-items: center;
  }
  .css {
    font-family: var(--font-mono);
    font-size: var(--fs-xs);
  }
  .small {
    font-size: var(--fs-xs);
    margin: 0;
  }
  .access {
    margin: 0 0 var(--space-3);
    padding: var(--space-3);
    border: 1px solid var(--color-border);
    border-radius: var(--radius-sm);
  }
  .access legend {
    padding: 0 var(--space-1);
    font-weight: 600;
  }
  .times {
    display: flex;
    gap: var(--space-3);
  }
  .hint {
    margin: 0 0 var(--space-2);
  }
</style>
