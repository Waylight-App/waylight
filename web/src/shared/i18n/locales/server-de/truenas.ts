import type { ServerMessageKey } from '../../../api-client/generated/server-messages/truenas';

/**
 * German translations of the backend error messages of `truenas` (#102, #193). The keys come
 * from the generated catalogue of the same name; the type makes a missing translation a
 * compile error. The English original is shown as a comment above each entry.
 */
export const serverDe: Record<ServerMessageKey, string> = {
  // Choose Connect in the widget and enter the https address of TrueNAS, a user name and its API key.
  srv_27a202f80b9a1387:
    'Wähle Verbinden im Widget und gib die https-Adresse von TrueNAS, einen Benutzernamen und dessen API-Schlüssel ein.',
  // No TrueNAS API was found at this address. TrueNAS 25.04 or newer is needed.
  srv_60705307fba2480e: 'Unter dieser Adresse gibt es keine TrueNAS-API. Nötig ist TrueNAS 25.04 oder neuer.',
  // No TrueNAS connection is set up yet.
  srv_5c70e9d2381b61bb: 'Noch keine Verbindung zu TrueNAS eingerichtet.',
  // Pools with problems: {names}.
  srv_fbe8ffc16e0f7faa: 'Pools mit Problemen: {names}.',
  // The TrueNAS account may not read pools and alerts. Give it the read-only administrator role.
  srv_620a0d3f922ada89:
    'Das TrueNAS-Konto darf Pools und Warnmeldungen nicht lesen. Gib ihm die Rolle „Read-Only Administrator“.',
  // The address must look like https://nas.example.lan.
  srv_6f24210ab6583f55: 'Die Adresse muss wie https://nas.example.lan aussehen.',
  // The address must start with https://. TrueNAS revokes API keys that are sent without encryption.
  srv_6d4852c71936c87d:
    'Die Adresse muss mit https:// beginnen. TrueNAS widerruft API-Schlüssel, die unverschlüsselt gesendet werden.',
  // The answer of TrueNAS is too large to read.
  srv_b1fad549559fd735: 'Die Antwort von TrueNAS ist zu groß zum Auslesen.',
  // The certificate fingerprint has to be a SHA-256 value of 64 hexadecimal characters.
  srv_8e9acd088a8a4a71: 'Der Zertifikat-Fingerabdruck muss ein SHA-256-Wert aus 64 Hexadezimalzeichen sein.',
  // The certificate of TrueNAS is not trusted. Check the SHA-256 fingerprint, or give TrueNAS a certificate this server trusts.
  srv_7469838173c69161:
    'Dem Zertifikat von TrueNAS wird nicht vertraut. Prüfe den SHA-256-Fingerabdruck oder gib TrueNAS ein Zertifikat, dem dieser Server vertraut.',
  // The storage pools of TrueNAS with their usage and state, and the active alerts.
  srv_7d4deab78f323093:
    'Die Speicherpools von TrueNAS mit Belegung und Zustand sowie die aktiven Warnmeldungen.',
  // This address does not speak https, which TrueNAS needs. Check the port.
  srv_803cae84869da4a4: 'Diese Adresse spricht kein https, das TrueNAS braucht. Prüfe den Port.',
  // This is the standby node of a high-availability system. Use the shared address.
  srv_fa6a665c53b5153f:
    'Das ist der Standby-Knoten eines Hochverfügbarkeitssystems. Verwende die gemeinsame Adresse.',
  // TrueNAS alert: {text}
  srv_903f2bfefb4d8dbc: 'TrueNAS-Warnmeldung: {text}',
  // TrueNAS answers with a server error. Try again later.
  srv_7cc1728fef13a18f: 'TrueNAS antwortet mit einem Serverfehler. Versuche es später erneut.',
  // TrueNAS closed the connection. Check that it allows the address of this server.
  srv_5d7c004a1b9bc3cd:
    'TrueNAS hat die Verbindung geschlossen. Prüfe, ob es die Adresse dieses Servers zulässt.',
  // TrueNAS could not be read.
  srv_531ed506eb3febc0: 'TrueNAS konnte nicht gelesen werden.',
  // TrueNAS does not accept the API key. Check the user name and the key; a revoked or expired key has to be renewed in TrueNAS.
  srv_800d64237ea67fd1:
    'TrueNAS lehnt den API-Schlüssel ab. Prüfe Benutzername und Schlüssel; ein widerrufener oder abgelaufener Schlüssel muss in TrueNAS erneuert werden.',
  // TrueNAS needs the user name of the API key and the key.
  srv_c15cb1daef1137fb: 'TrueNAS braucht den Benutzernamen des API-Schlüssels und den Schlüssel.',
  // TrueNAS refuses further requests for now. Try again later.
  srv_0fc5b4779c1e3c7a: 'TrueNAS lehnt vorerst weitere Anfragen ab. Versuche es später erneut.',
  // Access was denied before the sign-in. Check what protects this address, such as a proxy in front of TrueNAS.
  srv_7b8c46dc6199fc19:
    'Der Zugriff wurde schon vor der Anmeldung abgelehnt. Prüfe, was diese Adresse schützt, etwa ein Proxy vor TrueNAS.',
  // {name} could not be read. Test its connection to see why.
  srv_0ea1d54b19feca03: '{name} konnte nicht gelesen werden. Teste die Verbindung, um den Grund zu sehen.',
};
