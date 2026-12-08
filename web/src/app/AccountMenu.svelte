<script lang="ts">
  import { t } from '../shared/i18n';
  import Icon from '../shared/ui/icons/Icon.svelte';

  /** Props of the account menu of the top bar (#189): edit, settings, log out. */
  interface Props {
    /** Initial shown in the avatar. */
    initial: string;
    editing: boolean;
    /** Guests cannot edit the layout. */
    canEdit: boolean;
    /** Why editing is locked although the user may edit, e.g. CONFIG_FILE (#88). */
    editLocked?: string;
    onedit: () => void;
    onsettings: () => void;
    onlogout: () => void;
  }
  let { initial, editing, canEdit, editLocked = '', onedit, onsettings, onlogout }: Props = $props();

  let open = $state(false);
  let trigger: HTMLButtonElement;
  let menu = $state<HTMLDivElement>();

  const items = () => [...(menu?.querySelectorAll<HTMLButtonElement>('[role="menuitem"]') ?? [])];

  function close(focusTrigger = true) {
    open = false;
    if (focusTrigger) trigger.focus();
  }

  function choose(action: () => void) {
    close(false);
    action();
  }

  // Focus the first item when the menu opens.
  $effect(() => {
    if (open) items()[0]?.focus();
  });

  function onkeydown(e: KeyboardEvent) {
    const list = items();
    const i = list.indexOf(document.activeElement as HTMLButtonElement);
    if (e.key === 'Escape') {
      e.preventDefault();
      e.stopPropagation();
      close();
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      const next = (i + (e.key === 'ArrowDown' ? 1 : list.length - 1)) % list.length;
      list[next]?.focus();
    } else if (e.key === 'Home' || e.key === 'End') {
      e.preventDefault();
      list[e.key === 'Home' ? 0 : list.length - 1]?.focus();
    } else if (e.key === 'Tab') {
      close(false);
    }
  }

  // Clicks outside close the menu.
  $effect(() => {
    if (!open) return;
    const away = (e: PointerEvent) => {
      const target = e.target as Node;
      if (!menu?.contains(target) && !trigger.contains(target)) close(false);
    };
    document.addEventListener('pointerdown', away);
    return () => document.removeEventListener('pointerdown', away);
  });
</script>

<div class="account">
  <!-- The tour points at this button for "Settings", and for "Edit mode" where the edit button of the top bar is hidden. -->
  <span data-tour="settings">
    <button
      bind:this={trigger}
      class="trigger"
      type="button"
      data-tour="edit"
      aria-haspopup="menu"
      aria-expanded={open}
      aria-controls="account-menu"
      aria-label={t('app.account')}
      title={t('app.account')}
      onclick={() => (open = !open)}
    >
      <!-- Without a greeting name there is no initial; the person icon keeps the circle from looking empty. -->
      <span class="avatar" aria-hidden="true">
        {#if initial}{initial}{:else}<Icon name="user" size={16} />{/if}
      </span>
    </button>
  </span>
  {#if open}
    <div
      id="account-menu"
      class="menu card"
      role="menu"
      aria-label={t('app.account')}
      bind:this={menu}
      tabindex="-1"
      {onkeydown}
    >
      {#if canEdit && editLocked}
        <button type="button" role="menuitem" aria-disabled="true" class="locked">
          <Icon name="pencil" size={18} />
          <span class="label">{t('app.edit')}<span class="hint">{editLocked}</span></span>
        </button>
      {:else if canEdit}
        <button type="button" role="menuitem" onclick={() => choose(onedit)}>
          <Icon name={editing ? 'done' : 'pencil'} size={18} />
          {editing ? t('app.done') : t('app.edit')}
        </button>
      {/if}
      <button type="button" role="menuitem" onclick={() => choose(onsettings)}>
        <Icon name="gear" size={18} />
        {t('app.settings')}
      </button>
      <button type="button" role="menuitem" onclick={() => choose(onlogout)}>
        <Icon name="power" size={18} />
        {t('app.log_out')}
      </button>
    </div>
  {/if}
</div>

<style>
  .account {
    position: relative;
  }
  .trigger {
    display: inline-flex;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: none;
    cursor: pointer;
  }
  .trigger:hover .avatar,
  .trigger[aria-expanded='true'] .avatar {
    background: var(--color-accent-hover);
  }
  .avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    display: grid;
    place-items: center;
    background: var(--color-accent);
    color: var(--color-accent-contrast);
    font-size: var(--fs-xs);
    font-weight: 600;
    transition: background-color 0.15s;
  }
  .menu {
    position: absolute;
    right: 0;
    top: calc(100% + var(--space-1));
    z-index: 40;
    min-width: 12rem;
    padding: var(--space-1);
    display: grid;
    box-shadow: var(--shadow-pop);
  }
  [role='menuitem'] {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    padding: var(--space-2) var(--space-3);
    border: none;
    border-radius: var(--radius-sm);
    background: none;
    color: var(--color-text);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  [role='menuitem']:hover,
  [role='menuitem']:focus-visible {
    background: color-mix(in srgb, var(--color-accent) 10%, transparent);
    outline: none;
  }
  .locked {
    cursor: default;
    color: var(--color-text-subtle, var(--color-text));
  }
  .label {
    display: grid;
  }
  .hint {
    font-size: var(--fs-xs);
    max-width: 16rem;
    white-space: normal;
  }
</style>
