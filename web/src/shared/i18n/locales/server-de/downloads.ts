import type { ServerMessageKey } from '../../../api-client/generated/server-messages/downloads';

/**
 * German translations of the backend error messages of `downloads` (#102, #193). The keys come
 * from the generated catalogue of the same name; the type makes a missing translation a
 * compile error. The English original is shown as a comment above each entry.
 */
export const serverDe: Record<ServerMessageKey, string> = {
  // A download client does not answer.
  srv_5c6ba26d939c7dd5: 'Ein Download-Programm antwortet nicht.',
  // Choose Connect in the widget, pick the client and enter its address and password or key.
  srv_e5a446c2637a27ac:
    'Wähle Verbinden im Widget, wähle das Programm und gib Adresse und Passwort oder Schlüssel ein.',
  // Choose qBittorrent or SABnzbd.
  srv_41adb4336e9e53a9: 'Wähle qBittorrent oder SABnzbd.',
  // No qBittorrent or SABnzbd connection is set up yet.
  srv_3b6e4aa369ddfacc: 'Noch keine Verbindung zu qBittorrent oder SABnzbd eingerichtet.',
  // SABnzbd refuses this host name. Add it to the host whitelist in SABnzbd or use the IP address.
  srv_028d63cd5bda5375:
    'SABnzbd lehnt diesen Hostnamen ab. Trage ihn in SABnzbd in die Host-Whitelist ein oder nutze die IP-Adresse.',
  // The address must look like http://downloads.example.lan:8080.
  srv_47896634632b8701: 'Die Adresse muss wie http://downloads.example.lan:8080 aussehen.',
  // The download queue of qBittorrent and SABnzbd, with progress and speed.
  srv_c9b89bc9c6ebdda0:
    'Die Download-Warteschlange von qBittorrent und SABnzbd, mit Fortschritt und Geschwindigkeit.',
  // The password or API key is required.
  srv_a7cb24debdb2ce22: 'Das Passwort oder der API-Schlüssel ist erforderlich.',
  // qBittorrent does not accept the user name and password.
  srv_bbab14a9b9366282: 'qBittorrent akzeptiert Benutzername und Passwort nicht.',
  // qBittorrent has blocked this server after too many failed sign-ins. Wait or restart qBittorrent.
  srv_ae7013b1a5b26607:
    'qBittorrent hat diesen Server nach zu vielen Fehlanmeldungen gesperrt. Warte oder starte qBittorrent neu.',
  // qBittorrent needs a user name.
  srv_1866b90eaf83096f: 'qBittorrent braucht einen Benutzernamen.',
  // The download queue is too large to read.
  srv_80694361c9eb99ab: 'Die Download-Warteschlange ist zu groß zum Auslesen.',
};
