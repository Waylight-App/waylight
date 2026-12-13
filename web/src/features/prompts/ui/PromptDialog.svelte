<script lang="ts">
  import { errorMessage } from '../../../shared/api-client/http';
  import { t } from '../../../shared/i18n';
  import type { Prompt, PromptValue } from '../../../shared/prompts/prompt';
  import Modal from '../../../shared/ui/Modal.svelte';
  import { initialAnswers } from '../domain/prompts';

  /** Props of the first-use prompt (#1107). */
  interface Props {
    prompt: Prompt;
    /** Applies the answers; rejects with the reason the dialog shows. */
    onanswer: (answers: Record<string, PromptValue>) => Promise<void>;
    /** The user skipped the prompt, by button, Escape or the close button. */
    onskip: () => void;
  }
  let { prompt, onanswer, onskip }: Props = $props();

  // The options are read once, when the prompt opens, so the fields start
  // at what is set now.
  // svelte-ignore state_referenced_locally
  const options = prompt.options();
  let answers = $state<Record<string, PromptValue>>(initialAnswers(options));
  let busy = $state(false);
  let error = $state('');

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      await onanswer(answers);
    } catch (err) {
      error = errorMessage(err);
      busy = false;
    }
  }
</script>

<Modal title={t(prompt.title)} onclose={onskip}>
  <form onsubmit={submit}>
    <p class="body">{t(prompt.body)}</p>
    {#each options as option (option.id)}
      {#if option.kind === 'toggle'}
        <label class="check">
          <input type="checkbox" bind:checked={answers[option.id] as boolean} />
          <span>{t(option.label)}</span>
        </label>
      {:else}
        <label class="field">
          <span>{t(option.label)}</span>
          <select class="input" bind:value={answers[option.id] as string}>
            {#each option.choices as choice (choice.value)}
              <option value={choice.value}>{t(choice.label)}</option>
            {/each}
          </select>
        </label>
      {/if}
    {/each}
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="actions">
      <button class="btn" type="button" onclick={onskip} disabled={busy}>{t('prompts.skip')}</button>
      <button class="btn btn-primary" type="submit" disabled={busy}>{t('prompts.apply')}</button>
    </div>
  </form>
</Modal>

<style>
  .body {
    margin: 0 0 var(--space-3);
  }
  .check {
    display: flex;
    gap: var(--space-2);
    align-items: center;
    margin-bottom: var(--space-3);
  }
  .actions {
    display: flex;
    gap: var(--space-2);
    justify-content: flex-end;
    margin-top: var(--space-4);
  }
</style>
