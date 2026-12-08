import { defineSettingsSection } from '../settingsKit';

export const section = defineSettingsSection({
  id: 'summary',
  label: 'settings.section.summary',
  module: 'summary',
  homelab: true,
  load: () => import('../../features/summary/ui/SummarySettings.svelte').then((m) => m.default),
  needs: ['summary'],
  props: (c) => ({ summary: c.summary }),
});
