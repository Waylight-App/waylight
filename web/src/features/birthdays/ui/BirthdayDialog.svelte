<script lang="ts">
  import { errorMessage } from '../../../shared/api-client/http';
  import { t } from '../../../shared/i18n';
  import Modal from '../../../shared/ui/Modal.svelte';
  import { type BirthdayInput, MAX_NAME_LENGTH } from '../domain/birthdays';
  import { type BirthdaysUseCases, InvalidBirthday } from '../usecase/birthdaysUseCases';

  /** Props of the dialog that adds a birthday by hand (#287). */
  interface Props {
    birthdays: BirthdaysUseCases;
    onsaved: () => void;
    onclose: () => void;
  }
  let { birthdays, onsaved, onclose }: Props = $props();

  let form = $state<BirthdayInput>({ name: '', date: '', yearKnown: true });
  let error = $state('');
  let busy = $state(false);
  let icsUrl = $state('');
  let calendarError = $state('');
  let calendarMessage = $state('');

  $effect(() => {
    birthdays
      .settings()
      .then((s) => (icsUrl = s.icsUrl))
      .catch(() => {});
  });

  async function saveCalendar(e: SubmitEvent) {
    e.preventDefault();
    calendarError = calendarMessage = '';
    busy = true;
    try {
      icsUrl = (await birthdays.connectCalendar(icsUrl)).icsUrl;
      calendarMessage = t('birthdays.saved');
      onsaved();
    } catch (err) {
      calendarError = errorMessage(err);
    } finally {
      busy = false;
    }
  }

  async function importFile(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    calendarError = calendarMessage = '';
    try {
      const r = await birthdays.importFile(file);
      calendarMessage = t('birthdays.imported', { added: r.added, duplicates: r.duplicates });
      onsaved();
    } catch (err) {
      calendarError = errorMessage(err);
    } finally {
      input.value = '';
    }
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    try {
      await birthdays.add(form);
      onsaved();
      onclose();
    } catch (err) {
      error = err instanceof InvalidBirthday ? t(err.key) : errorMessage(err);
    } finally {
      busy = false;
    }
  }
</script>

<Modal title={t('birthdays.new')} {onclose}>
  <form onsubmit={submit}>
    <label class="field">
      <span>{t('birthdays.name')}</span>
      <!-- svelte-ignore a11y_autofocus -->
      <input class="input" bind:value={form.name} maxlength={MAX_NAME_LENGTH} required autofocus />
    </label>
    <label class="field">
      <span>{t('birthdays.date')}</span>
      <input class="input" type="date" bind:value={form.date} required />
    </label>
    <label class="check">
      <input type="checkbox" bind:checked={form.yearKnown} />
      {t('birthdays.year_known')}
    </label>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <button class="btn btn-primary" type="submit" disabled={busy}>{t('common.save')}</button>
  </form>

  <form class="calendar" onsubmit={saveCalendar}>
    <h3>{t('birthdays.ics_title')}</h3>
    <p class="muted small">{t('birthdays.ics_hint')}</p>
    <label class="field">
      <span>{t('birthdays.ics_url')}</span>
      <input
        class="input"
        type="text"
        inputmode="url"
        autocomplete="off"
        bind:value={icsUrl}
        placeholder="https://calendar.example.org/birthdays.ics"
      />
    </label>
    <button class="btn" type="submit" disabled={busy}>{t('common.save')}</button>
    <label class="btn file">
      {t('birthdays.import_button')}<input
        type="file"
        accept=".vcf,.ics,.cal,text/vcard,text/x-vcard,text/calendar"
        onchange={importFile}
      />
    </label>
    {#if calendarError}<p class="error" role="alert">{calendarError}</p>{/if}
    {#if calendarMessage}<p class="muted" role="status">{calendarMessage}</p>{/if}
  </form>
</Modal>

<style>
  form {
    display: grid;
    gap: var(--space-2);
    justify-items: start;
  }
  form .field {
    justify-self: stretch;
  }
  .calendar {
    margin-top: var(--space-3);
    padding-top: var(--space-3);
    border-top: 1px solid var(--color-border);
  }
  h3 {
    margin: 0;
    font-size: inherit;
  }
  .small {
    margin: 0;
    font-size: var(--fs-xs);
  }
  .file {
    position: relative;
    overflow: hidden;
  }
  .file input {
    position: absolute;
    inset: 0;
    opacity: 0;
    cursor: pointer;
  }
  .check {
    display: flex;
    gap: var(--space-1);
    align-items: center;
  }
</style>
