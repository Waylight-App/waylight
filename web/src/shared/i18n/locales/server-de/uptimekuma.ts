import type { ServerMessageKey } from '../../../api-client/generated/server-messages/uptimekuma';

/**
 * German translations of the backend error messages of `uptimekuma` (#102, #193). The keys come
 * from the generated catalogue of the same name; the type makes a missing translation a
 * compile error. The English original is shown as a comment above each entry.
 */
export const serverDe: Record<ServerMessageKey, string> = {
  // Choose Connect in the widget and enter the address of Uptime Kuma and an API key.
  srv_20f1425b80ec838a:
    'Wähle Verbinden im Widget und gib die Adresse von Uptime Kuma und einen API-Schlüssel ein.',
  // Down: {names} and {count} more.
  srv_c0b75756007f28e8: 'Ausgefallen: {names} und {count} weitere.',
  // Down: {names}.
  srv_0353c98a4936e4bf: 'Ausgefallen: {names}.',
  // No Uptime Kuma connection is set up yet.
  srv_3da194145016b357: 'Noch keine Verbindung zu Uptime Kuma eingerichtet.',
  // The API key is required.
  srv_80ac49019fb5bed8: 'Der API-Schlüssel ist erforderlich.',
  // The address must look like http://status.example.lan:3001.
  srv_9da657594bb180d8: 'Die Adresse muss wie http://status.example.lan:3001 aussehen.',
  // The metrics of Uptime Kuma are too large to read.
  srv_691aaa91b28656fa: 'Die Metriken von Uptime Kuma sind zu groß zum Auslesen.',
  // The monitors of Uptime Kuma and whether they are up or down.
  srv_4afc2fcb06ab2056: 'Die Monitore von Uptime Kuma und ob sie erreichbar sind.',
  // Uptime Kuma does not accept the API key.
  srv_e9d1e80c29865b11: 'Uptime Kuma akzeptiert den API-Schlüssel nicht.',
};
