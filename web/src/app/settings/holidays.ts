import { defineSettingsSection } from '../settingsKit';

export const section = defineSettingsSection({
  id: 'holidays',
  label: 'settings.section.holidays',
  module: 'holidays',
  area: 'dashboard',
  load: () => import('../../features/holidays').then((m) => m.HolidaysSettings),
  needs: ['holidays'],
  props: (c) => ({ holidays: c.holidays }),
});
