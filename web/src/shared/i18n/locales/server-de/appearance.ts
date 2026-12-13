import type { ServerMessageKey } from '../../../api-client/generated/server-messages/appearance';

/**
 * German translations of the backend error messages of `appearance` (#102, #193). The keys come
 * from the generated catalogue of the same name; the type makes a missing translation a
 * compile error. The English original is shown as a comment above each entry.
 */
export const serverDe: Record<ServerMessageKey, string> = {
  // The place has no valid coordinates.
  srv_b5fe3821019d8977: 'Der Ort hat keine gültigen Koordinaten.',
  // The start time must look like 22:00.
  srv_8a46c2edfe6d8750: 'Die Startzeit muss wie 22:00 aussehen.',
  // The end time must look like 07:00.
  srv_926f1fed5ef1b316: 'Die Endzeit muss wie 07:00 aussehen.',
  // The start and end time must differ.
  srv_383d5445224f2cd8: 'Start- und Endzeit müssen sich unterscheiden.',
  // The place is not valid.
  srv_f8bccd0b00bc392c: 'Der Ort ist ungültig.',
  // The launcher shows both, services or bookmarks.
  srv_64b6233c48b2792b: 'Der Launcher zeigt beides, nur Dienste oder nur Lesezeichen.',
  // The accent color must look like #3b6ef5.
  srv_1c9c8a99006c73fe: 'Die Akzentfarbe muss wie #3b6ef5 aussehen.',
  // The custom CSS must be at most 64 KiB.
  srv_b410fbcb84d6e168: 'Das eigene CSS darf höchstens 64 KiB groß sein.',
  // The language must be en, de or empty (browser).
  srv_d55a4312396d903f: 'Die Sprache muss en, de oder leer (Browser) sein.',
  // The theme must be system, light or dark.
  srv_d28e94f3f2756a0b: 'Das Design muss system, light oder dark sein.',
  // At most 50 imported themes are supported.
  srv_910076e320aa7e64: 'Es werden höchstens 50 importierte Designs unterstützt.',
  // Built-in themes cannot be deleted.
  srv_23a5dd47efa15b4e: 'Mitgelieferte Designs können nicht gelöscht werden.',
  // Invalid value for {token}.
  srv_fb18e524af59aa63: 'Ungültiger Wert für {token}.',
  // The author must be at most 60 characters long.
  srv_cd1893bbd9659e1f: 'Der Autor darf höchstens 60 Zeichen lang sein.',
  // The file is not a Waylight theme (JSON).
  srv_8527099a2a6e9931: 'Die Datei ist kein Waylight-Design (JSON).',
  // The scheme must be light or dark.
  srv_a285cd5903e89e3c: 'Das Farbschema muss light oder dark sein.',
  // A theme with variants has no scheme of its own.
  srv_3a610d18cd76b0ea: 'Ein Design mit Varianten hat kein eigenes Farbschema.',
  // A theme with variants needs exactly a light and a dark variant.
  srv_36fa577b5dc82cc6: 'Ein Design mit Varianten braucht genau eine helle und eine dunkle Variante.',
  // The theme does not exist.
  srv_911cd2bd497af69e: 'Das Design gibt es nicht.',
  // The theme id must be 2–40 lowercase letters, digits or '-'.
  srv_02919e323edadf49: "Die Design-ID muss aus 2–40 Kleinbuchstaben, Ziffern oder '-' bestehen.",
  // The theme must set {token}.
  srv_40b907ddd29a3043: 'Das Design muss {token} festlegen.',
  // The theme needs a name of at most 40 characters.
  srv_22e23d9a32c91ddb: 'Das Design braucht einen Namen mit höchstens 40 Zeichen.',
  // There is no custom CSS to restore.
  srv_a7d52a4191c5896d: 'Es gibt kein eigenes CSS zum Wiederherstellen.',
  // Unknown token {token}.
  srv_213674f4c3cbfcf5: 'Unbekanntes Token {token}.',
  // The start page shows everyday topics or also the home network.
  srv_0b5bd2bd6b39fd9a: 'Die Startseite zeigt Alltagsthemen oder zusätzlich das Heimnetz.',
  // The text size must be normal, large or larger.
  srv_f3897995feaf1292: 'Die Schriftgröße muss normal, groß oder größer sein.',
  // A background picture must be at most 25 MB.
  srv_5d3afd2bbd181bb2: 'Ein Hintergrundbild darf höchstens 25 MB groß sein.',
  // At most 30 background pictures can be stored. Delete one first.
  srv_1d1fc935d2c877da: 'Es können höchstens 30 Hintergrundbilder gespeichert werden. Lösche zuerst eines.',
  // The background picture does not exist (any more).
  srv_d972a27017a770c5: 'Das Hintergrundbild gibt es nicht (mehr).',
};
