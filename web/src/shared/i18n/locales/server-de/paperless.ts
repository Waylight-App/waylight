import type { ServerMessageKey } from '../../../api-client/generated/server-messages/paperless';

/**
 * German translations of the backend error messages of `paperless` (#102, #193). The keys come
 * from the generated catalogue of the same name; the type makes a missing translation a
 * compile error. The English original is shown as a comment above each entry.
 */
export const serverDe: Record<ServerMessageKey, string> = {
  // Access was denied before Paperless-ngx saw the token. Check what protects this address, such as a proxy in front of Paperless-ngx.
  srv_859a2d7778bee7f2:
    'Der Zugriff wurde abgelehnt, bevor Paperless-ngx das Token gesehen hat. Prüfe, was diese Adresse schützt, etwa ein Proxy vor Paperless-ngx.',
  // Choose Connect in the widget and enter the address of Paperless-ngx and an API token.
  srv_5c7b8306c0697add:
    'Wähle Verbinden im Widget und gib die Adresse von Paperless-ngx und ein API-Token ein.',
  // No Paperless-ngx connection is set up yet.
  srv_665d43d06073c71a: 'Es ist noch keine Verbindung zu Paperless-ngx eingerichtet.',
  // Paperless-ngx answers with a server error. Try again later.
  srv_a9fddfedfde4b662: 'Paperless-ngx antwortet mit einem Serverfehler. Versuche es später erneut.',
  // Paperless-ngx could not be read.
  srv_8901f01732a69553: 'Paperless-ngx konnte nicht gelesen werden.',
  // Paperless-ngx does not accept the API token. Check that it was copied completely and was not created again since.
  srv_b5e872c205b373f2:
    'Paperless-ngx akzeptiert das API-Token nicht. Prüfe, ob es vollständig kopiert und seitdem nicht neu erzeugt wurde.',
  // Paperless-ngx refuses further requests for now. Try again later.
  srv_0aaf33cd6c837915: 'Paperless-ngx lehnt vorerst weitere Anfragen ab. Versuche es später erneut.',
  // The API of Paperless-ngx is not at this address. Enter the address of its start page without anything after it.
  srv_134f237178af40ba:
    'Unter dieser Adresse liegt die API von Paperless-ngx nicht. Gib die Adresse der Startseite ohne Zusatz dahinter ein.',
  // The API token is required.
  srv_2709b7983b14a4ea: 'Das API-Token ist erforderlich.',
  // The address must look like http://paperless.example.lan:8000.
  srv_e6f5244bc39b82e3: 'Die Adresse muss wie http://paperless.example.lan:8000 aussehen.',
  // The answer of Paperless-ngx is too large to read.
  srv_25ac9b8e34cf06e8: 'Die Antwort von Paperless-ngx ist zu groß zum Lesen.',
  // The documents in the inbox of Paperless-ngx. The search field finds documents too. Guests and kiosk displays see none.
  srv_298c58c08997ae16:
    'Die Dokumente im Posteingang von Paperless-ngx. Das Suchfeld findet auch Dokumente. Gäste und Kiosk-Anzeigen sehen keine.',
  // The request was rejected. Check that Paperless-ngx allows this host name (PAPERLESS_URL), or try the https:// address.
  srv_e09bc7853365e50d:
    'Die Anfrage wurde abgelehnt. Prüfe, ob Paperless-ngx diesen Hostnamen erlaubt (PAPERLESS_URL), oder versuche die https://-Adresse.',
  // The user of the API token may not view documents in Paperless-ngx.
  srv_ecf4c64e7c1d67eb: 'Der Benutzer des API-Tokens darf in Paperless-ngx keine Dokumente ansehen.',
  // This Paperless-ngx does not offer API version 9. Update Paperless-ngx.
  srv_4f74fbe14d0d1067: 'Dieses Paperless-ngx bietet die API-Version 9 nicht an. Aktualisiere Paperless-ngx.',
  // This address redirects elsewhere. Enter the address Paperless-ngx is reached at.
  srv_25e105b989411ffb:
    'Diese Adresse leitet woandershin weiter. Gib die Adresse ein, unter der Paperless-ngx erreichbar ist.',
};
