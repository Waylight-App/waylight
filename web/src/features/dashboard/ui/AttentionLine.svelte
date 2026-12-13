<script lang="ts">
  import { lastReachableText } from '../../../shared/date/ago';
  import { t } from '../../../shared/i18n';
  import StatusDot from '../../../shared/ui/StatusDot.svelte';
  import type { AttentionEntry } from '../domain/attentionLine';

  /**
   * Props of the alert bar (#593, #770): the most urgent entry of the tab at
   * the top with a link to its widget, and a count of the others. Nothing is rendered
   * when all is well.
   */
  interface Props {
    /** Entries ordered by urgency (see byUrgency). */
    entries: AttentionEntry[];
    /** Shows the widget an entry belongs to. */
    onview: (widgetId: string) => void;
    /** Hides an entry until the next morning (#1104); without it the line offers no snooze. */
    onsnooze?: (entry: AttentionEntry) => void;
  }
  let { entries, onview, onsnooze }: Props = $props();

  const first = $derived(entries[0]);
</script>

{#if first}
  <div class="alert" data-level={first.level} role="status" data-testid="attention-line">
    <StatusDot
      level={first.level === 'problem' ? 'failed' : 'warning'}
      label={t(first.level === 'problem' ? 'compact.level_problem' : 'compact.level_attention')}
      word
    />
    <span class="text">
      <strong>{first.title}:</strong>
      {first.text}{#if first.lastOkAt}<span class="seen" data-testid="attention-last-seen">
          · {lastReachableText(first.lastOkAt, new Date())}
        </span>{/if}
      {#if entries.length > 1}<span class="more">
          {t('dashboard.attention_more', { count: entries.length - 1 })}
        </span>{/if}
    </span>
    <span class="actions">
      {#if onsnooze}
        <button
          class="btn btn-sm"
          type="button"
          title={t('dashboard.attention_snooze_hint')}
          onclick={() => onsnooze(first)}
          data-testid="attention-snooze"
        >
          {t('dashboard.attention_snooze')}<span class="sr-only">: {first.title}</span>
        </button>
      {/if}
      {#if first.widgetId}
        {@const id = first.widgetId}
        <button class="btn btn-sm" type="button" onclick={() => onview(id)}>
          {t('dashboard.attention_view')}<span class="sr-only">: {first.title}</span>
        </button>
      {/if}
    </span>
  </div>
{/if}

<style>
  /* One bar for the most important failure: surface, a stronger hairline and a status dot; no tint, no glow. */
  .alert {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    border: 1px solid var(--color-border-strong);
    background: var(--color-surface);
  }
  .alert :global(.word) {
    color: var(--color-text);
    font-weight: 600;
  }
  .text {
    flex: 1;
    min-width: 0;
  }
  .seen,
  .more {
    margin-left: var(--space-1);
    color: var(--color-text-subtle);
  }
  .actions {
    display: flex;
    flex: none;
    gap: var(--space-2);
  }
  @media (max-width: 640px) {
    .alert {
      font-size: var(--fs-xs);
      line-height: var(--lh-xs);
      flex-wrap: wrap;
      gap: var(--space-1) var(--space-3);
    }
    .text {
      flex-basis: 100%;
      order: 2;
    }
    .actions {
      order: 1;
      margin-left: auto;
    }
  }
</style>
