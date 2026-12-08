import { connectionIdsOf } from '../../../shared/connection/connection';
import { t } from '../../../shared/i18n';

/** One asked Paperless-ngx. */
export interface PaperlessSource {
  name: string;
  failed: boolean;
}

/** A document; url opens it in Paperless-ngx. */
export interface PaperlessDocument {
  source: string;
  title: string;
  /** RFC 3339, or empty when unknown. */
  added: string;
  url: string;
}

/** The inbox the widget shows. */
export interface PaperlessInbox {
  sources: PaperlessSource[];
  /** The newest ones; not all of the inbox when there are many. */
  documents: PaperlessDocument[];
  count: number;
}

/** What a search found; failed names the instances that did not answer. */
export interface PaperlessFound {
  documents: PaperlessDocument[];
  failed: string[];
}

/** Shortest query sent to Paperless-ngx; the server enforces the same. */
export const MIN_QUERY_LENGTH = 3;

/** What the setup asks for. */
export interface PaperlessSetup {
  url: string;
  token: string;
}

/** A new named Paperless-ngx connection. */
export interface ConnectionDraft {
  service: 'paperless';
  name: string;
  url: string;
  credential: Record<string, string>;
}

/** Validates the setup form and returns the problem, or null. */
export function validateSetup(s: PaperlessSetup): string | null {
  if (!/^https?:\/\/\S+$/i.test(s.url.trim())) return t('paperless.invalid_url');
  return s.token.trim() ? null : t('paperless.token_required');
}

/**
 * Drops the query and fragment of a pasted address, which a connection cannot
 * hold; the server drops the page. Only a query tells the document list apart
 * from a Paperless-ngx served under /documents.
 */
function paperlessAddress(url: string): string {
  try {
    const u = new URL(url);
    if (u.search) u.pathname = u.pathname.replace(/\/documents\/?$/, '');
    u.hash = '';
    u.search = '';
    return u.href.replace(/\/+$/, '');
  } catch {
    // The server names what is wrong with it.
    return url;
  }
}

/** The connection for a setup, named after the product or numbered when that name is taken. */
export function connectionDraft(s: PaperlessSetup, taken: readonly string[]): ConnectionDraft {
  const used = new Set(taken.map((n) => n.toLowerCase()));
  let name = 'Paperless-ngx';
  for (let n = 2; used.has(name.toLowerCase()); n++) name = `Paperless-ngx ${n}`;
  return {
    service: 'paperless',
    name,
    url: paperlessAddress(s.url.trim()),
    credential: { token: s.token.trim() },
  };
}

/** Why the first read of a new connection shows nothing, or null. */
export function readProblem(inbox: PaperlessInbox): string | null {
  return inbox.sources.some((s) => s.failed) ? t('paperless.setup_unread') : null;
}

/**
 * ID of a search result in the search field. Two connections may reach the
 * same document, so the address alone is not unique.
 */
export function resultId(d: PaperlessDocument, position: number): string {
  return `${position}:${d.url}`;
}

/** The day a document was added, or empty when unknown. */
export function addedDay(d: PaperlessDocument, locale: string): string {
  return d.added ? new Date(d.added).toLocaleDateString(locale, { day: 'numeric', month: 'short' }) : '';
}

/** Reads the widget configuration: the connections to show, none for all. */
export function parseWidgetConfig(raw: Record<string, unknown>): { connectionIds: string[] } {
  return { connectionIds: connectionIdsOf(raw) };
}
