import type { ServerMessageKey } from '../../../api-client/generated/server-messages/reverseproxy';

/**
 * German translations of the backend error messages of `reverseproxy` (#102, #193). The keys come
 * from the generated catalogue of the same name; the type makes a missing translation a
 * compile error. The English original is shown as a comment above each entry.
 */
export const serverDe: Record<ServerMessageKey, string> = {
  // Certificates expired or expiring: {names}.
  srv_86ad13d720d96039: 'Zertifikate abgelaufen oder bald ablaufend: {names}.',
  // Choose Connect in the widget, pick the proxy and enter its address and sign-in.
  srv_d8adb337be10f407: 'Wähle Verbinden im Widget, dann den Proxy und gib Adresse und Anmeldedaten ein.',
  // Choose Traefik or Nginx Proxy Manager.
  srv_f12bd333cb2527de: 'Wähle Traefik oder Nginx Proxy Manager.',
  // Enter both the user name and the password, or neither.
  srv_16c81d792b05f178: 'Benutzername und Passwort beide eingeben oder beide leer lassen.',
  // Errors on: {names}.
  srv_99c7cd308da09139: 'Fehler bei: {names}.',
  // Nginx Proxy Manager does not accept the sign-in. Check the email, password and permissions.
  srv_a2ee2374fb127ef5:
    'Nginx Proxy Manager lehnt die Anmeldung ab. Prüfe E-Mail, Passwort und Berechtigungen.',
  // Nginx Proxy Manager has paused sign-ins after too many attempts. Try again later.
  srv_25daee6e13a34b84:
    'Nginx Proxy Manager pausiert Anmeldungen nach zu vielen Versuchen. Versuche es später erneut.',
  // Nginx Proxy Manager needs an email address and a password.
  srv_8d7286e1834a2857: 'Nginx Proxy Manager braucht eine E-Mail-Adresse und ein Passwort.',
  // No Traefik or Nginx Proxy Manager connection is set up yet.
  srv_5163cb74c46c05fd: 'Noch keine Verbindung zu Traefik oder Nginx Proxy Manager eingerichtet.',
  // The reverse proxy answers with a server error. Try again later.
  srv_52f7d6176d729234: 'Der Reverse-Proxy antwortet mit einem Serverfehler. Versuche es später erneut.',
  // The reverse proxy refuses further requests for now. Try again later.
  srv_bc17c1adbe7fb69b: 'Der Reverse-Proxy lehnt vorerst weitere Anfragen ab. Versuche es später erneut.',
  // The address must look like http://proxy.example.lan:8080.
  srv_b38f0b72c9bfeaa4: 'Die Adresse muss wie http://proxy.example.lan:8080 aussehen.',
  // The answer of the reverse proxy is too large to read.
  srv_d185704e1f77671a: 'Die Antwort des Reverse-Proxys ist zu groß zum Auslesen.',
  // The hosts and routers of Traefik and Nginx Proxy Manager, their errors and ending certificates.
  srv_2127c793be05bba4:
    'Die Hosts und Router von Traefik und Nginx Proxy Manager, ihre Fehler und ablaufende Zertifikate.',
  // This account uses two-factor sign-in, which is not supported. Use an account without it.
  srv_bfa710a89bd0aaad:
    'Dieses Konto nutzt Zwei-Faktor-Anmeldung, was nicht unterstützt wird. Verwende ein Konto ohne sie.',
  // Traefik does not accept the sign-in. Check the user name and password.
  srv_e2de972b1b13d46c: 'Traefik lehnt die Anmeldung ab. Prüfe Benutzername und Passwort.',
};
