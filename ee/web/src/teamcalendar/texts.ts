import type { Catalogue } from '../lib/texts';

/** Texts of the team calendar section (#299). */
export const texts: Catalogue = {
  label: { en: 'Team calendar', de: 'Teamkalender' },
  description: {
    en: 'Share a connected Google or Microsoft account with a group: its members see the events of the calendars you enabled, read-only.',
    de: 'Teile ein verbundenes Google- oder Microsoft-Konto mit einer Gruppe: Ihre Mitglieder sehen die Termine der eingeschalteten Kalender, nur lesend.',
  },
  hint: {
    en: 'Calendar subscriptions (ICS) are shared under Settings → Calendar.',
    de: 'Kalender-Abos (ICS) teilst du unter Einstellungen → Kalender.',
  },
  only_me: { en: 'Only me', de: 'Nur ich' },
  everyone: { en: 'Everyone', de: 'Alle' },
  group: { en: 'Group: {name}', de: 'Gruppe: {name}' },
  saved: { en: 'Saved.', de: 'Gespeichert.' },
  none: {
    en: 'You have no connected calendar accounts yet.',
    de: 'Du hast noch keine verbundenen Kalenderkonten.',
  },
  read_only: {
    en: 'The licence has expired: shared accounts stay visible, but sharing cannot be changed.',
    de: 'Die Lizenz ist abgelaufen: Geteilte Konten bleiben sichtbar, die Freigabe lässt sich aber nicht ändern.',
  },
};
