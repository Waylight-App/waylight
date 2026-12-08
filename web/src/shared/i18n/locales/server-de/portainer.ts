import type { ServerMessageKey } from '../../../api-client/generated/server-messages/portainer';

/**
 * German translations of the backend error messages of `portainer` (#102, #193). The keys come
 * from the generated catalogue of the same name; the type makes a missing translation a
 * compile error. The English original is shown as a comment above each entry.
 */
export const serverDe: Record<ServerMessageKey, string> = {
  // Access was denied before Portainer saw the token. Check what protects this address, such as a proxy in front of Portainer.
  srv_b38dd1985d163688:
    'Der Zugriff wurde abgelehnt, bevor Portainer das Token gesehen hat. Prüfe, was diese Adresse schützt, etwa ein Proxy vor Portainer.',
  // Choose Connect in the widget and enter the address of Portainer and an access token.
  srv_d42e27b7060ad7a8:
    'Wähle Verbinden im Widget und gib die Adresse von Portainer und ein Zugriffstoken ein.',
  // Containers with problems: {names}.
  srv_83bdec4dd0fe1a3b: 'Container mit Problemen: {names}.',
  // Environments not reachable: {names}.
  srv_c5b1f8b7b5291deb: 'Umgebungen nicht erreichbar: {names}.',
  // Environments that could not be read: {names}.
  srv_60f1b2e9db1c7205: 'Umgebungen, die nicht gelesen werden konnten: {names}.',
  // No Portainer connection is set up yet.
  srv_e1fc9313012eb653: 'Noch keine Verbindung zu Portainer eingerichtet.',
  // Portainer answers with a server error. Try again later.
  srv_688533a4ce981d9f: 'Portainer antwortet mit einem Serverfehler. Versuche es später erneut.',
  // Portainer could not be read.
  srv_b6d5b8bf8a64bb90: 'Portainer konnte nicht gelesen werden.',
  // Portainer did not accept the request over http. Try the https:// address.
  srv_268e8b8a4b93e062:
    'Portainer hat die Anfrage über http nicht angenommen. Versuche die https://-Adresse.',
  // Portainer does not accept the access token. Check that it was copied completely and still exists.
  srv_972cb94fd860b567:
    'Portainer lehnt das Zugriffstoken ab. Prüfe, ob es vollständig kopiert wurde und noch existiert.',
  // Portainer needs an access token.
  srv_2ebeac904a9137dc: 'Portainer braucht ein Zugriffstoken.',
  // Portainer refuses further requests for now. Try again later.
  srv_3ee791206fd121ca: 'Portainer lehnt vorerst weitere Anfragen ab. Versuche es später erneut.',
  // The address must look like https://portainer.example.lan:9443.
  srv_ef46da40d5613731: 'Die Adresse muss wie https://portainer.example.lan:9443 aussehen.',
  // The answer of Portainer is too large to read.
  srv_5922790c77eacef5: 'Die Antwort von Portainer ist zu groß zum Auslesen.',
  // The certificate of Portainer is not trusted. Check the SHA-256 fingerprint, or give Portainer a certificate this server trusts.
  srv_40f4cc023f21d52d:
    'Dem Zertifikat von Portainer wird nicht vertraut. Prüfe den SHA-256-Fingerabdruck oder gib Portainer ein Zertifikat, dem dieser Server vertraut.',
  // The environments of Portainer and the state of their containers.
  srv_6d22a4d24848acc9: 'Die Umgebungen von Portainer und der Zustand ihrer Container.',
  // The user of the access token may not read the environments in Portainer.
  srv_c0ed5115e57303fc: 'Der Benutzer des Zugriffstokens darf die Umgebungen in Portainer nicht lesen.',
  // This address redirects elsewhere. Enter the address Portainer is reached at, usually with https://.
  srv_94623494e2a23c6a:
    'Diese Adresse leitet woanders hin weiter. Gib die Adresse ein, unter der Portainer erreichbar ist, meist mit https://.',
  // Unhealthy containers in: {names}.
  srv_25e82ec89f27fc3a: 'Fehlerhafte Container in: {names}.',
  // This address does not speak https. Try the http:// address, by default on port 9000, or the https port, by default 9443.
  srv_c00585855f2c3d0b:
    'Diese Adresse spricht kein https. Versuche die http://-Adresse, standardmäßig auf Port 9000, oder den https-Port, standardmäßig 9443.',
};
