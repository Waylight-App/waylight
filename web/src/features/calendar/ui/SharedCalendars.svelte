<script lang="ts">
  import type { ShareGroup } from '../../../shared/sharing/sharing';
  import SharedMark from '../../../shared/ui/SharedMark.svelte';
  import type { SharedCalendar } from '../domain/calendar';
  import type { CalendarUseCases } from '../usecase/calendarUseCases';

  /** Props of the marks that name the shared calendars of the widget and with whom. */
  interface Props {
    calendar: CalendarUseCases;
    /** Changes after the widget was set up or an event added. */
    reload: number;
  }
  let { calendar, reload }: Props = $props();
  let shared = $state<SharedCalendar[]>([]);
  let groups = $state<ShareGroup[]>([]);

  $effect(() => {
    void reload;
    // Without the marks the widget still shows its events.
    calendar
      .sharedCalendars()
      .then(async (list) => {
        if (list.length) groups = await calendar.shareGroups();
        shared = list;
      })
      .catch(() => {});
  });
</script>

{#each shared as c, i (i)}
  <p class="muted small">
    <span class="name">{c.name}</span><SharedMark visibility={c.visibility} {groups} />
  </p>
{/each}

<style>
  p {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-1) var(--space-2);
    margin: var(--space-2) 0 0;
  }
  .small {
    font-size: var(--fs-xs);
  }
</style>
