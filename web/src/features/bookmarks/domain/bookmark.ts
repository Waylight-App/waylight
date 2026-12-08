import { t } from '../../../shared/i18n';
/** A saved link. */
export interface Bookmark {
  id: string;
  folderId: string;
  title: string;
  url: string;
  description: string;
  tags: string[];
  /** Result of the last link check (#72). */
  link: LinkStatus;
  /** A favicon is stored on the server. */
  hasIcon: boolean;
  /** Equal for own bookmarks of the same address, '' without a duplicate (#991). */
  duplicateGroup: string;
  /** ISO time the bookmark was added. */
  createdAt: string;
  /** "private", "everyone" or "group:<id>"; follows its folder (#298). */
  visibility: string;
  /** False for a bookmark someone shared with the viewer; it is read-only. */
  mine: boolean;
}

/** Result of a link check; state '' = not checked yet. */
export interface LinkStatus {
  state: '' | 'ok' | 'redirect' | 'broken';
  code: number;
  /** Final URL of a redirect. */
  target: string;
  /** ISO time of the check ('' = never). */
  checkedAt: string;
}

/** Outbound features of the bookmarks module; both off by default (#72). */
export interface BookmarkSettings {
  enrich: boolean;
  checkLinks: boolean;
}

/**
 * Icon source of a bookmark: the copy stored on the server, otherwise the
 * site's own /favicon.ico (loaded by the browser).
 */
export function iconSrc(b: Pick<Bookmark, 'id' | 'url' | 'hasIcon'>): string | null {
  if (b.hasIcon) return `/api/bookmarks/${encodeURIComponent(b.id)}/icon`;
  return faviconUrl(b.url);
}

/**
 * Two letters for a bookmark's tile when it has no icon: the first letters
 * of the first two words ("AdGuard Home" → "AH"), or the first two letters
 * of a single word ("Nextcloud" → "NE").
 */
export function initials(title: string): string {
  const words = title
    .trim()
    .split(/[\s\-_.]+/u)
    .filter(Boolean);
  const [first = '', second = ''] = words;
  if (!first) return '?';
  const letters = second
    ? [...first].slice(0, 1).join('') + [...second].slice(0, 1).join('')
    : [...first].slice(0, 2).join('');
  return letters.toLocaleUpperCase();
}

/** Describes a link problem for a tooltip, or '' when the link is fine. */
export function linkProblem(link: LinkStatus, locale?: string): string {
  const when = link.checkedAt ? new Date(link.checkedAt).toLocaleDateString(locale) : '';
  if (link.state === 'broken')
    return link.code
      ? t('bookmarks.link_broken_code', { code: link.code, when })
      : t('bookmarks.link_unreachable', { when });
  if (link.state === 'redirect') return t('bookmarks.link_redirects', { target: link.target, when });
  return '';
}

/** A folder with its bookmark count. */
export interface Folder {
  id: string;
  name: string;
  count: number;
  /** "private", "everyone" or "group:<id>": a folder shared with a group is its link directory (#298). */
  visibility: string;
  /** False for a folder someone shared with the viewer. */
  mine: boolean;
}

/** A tag with its usage count. */
export interface Tag {
  name: string;
  count: number;
}

/** Editable fields of a bookmark. */
export type BookmarkInput = Pick<Bookmark, 'folderId' | 'title' | 'url' | 'description' | 'tags'>;

/** Folder filter value that selects bookmarks without folder. */
export const UNFILED = 'none';

/** Configuration of the bookmarks widget. */
export interface BookmarksConfig {
  folderId: string;
  tag: string;
  sort: BookmarkSort;
}

/** Sort order of the widget: as delivered by the server, A-Z, or newest first (#120). */
export type BookmarkSort = 'manual' | 'az' | 'newest';

const SORTS: readonly BookmarkSort[] = ['manual', 'az', 'newest'];

/** Reads a stored widget configuration. */
export function parseBookmarksConfig(raw: Record<string, unknown>): BookmarksConfig {
  return {
    folderId: typeof raw['folderId'] === 'string' ? raw['folderId'] : '',
    tag: typeof raw['tag'] === 'string' ? raw['tag'] : '',
    sort: SORTS.find((s) => s === raw['sort']) ?? 'manual',
  };
}

/**
 * Orders bookmarks for display without changing the input. A-Z compares
 * titles with the locale's rules (case-insensitive, numbers by value, so
 * "Server 2" comes before "Server 10"); newest first uses the date added and
 * falls back to A-Z for equal dates.
 */
export function sortBookmarks<T extends Pick<Bookmark, 'title' | 'createdAt'>>(
  list: readonly T[],
  sort: BookmarkSort,
  locale?: string,
): T[] {
  if (sort === 'manual') return [...list];
  const collator = new Intl.Collator(locale, { sensitivity: 'base', numeric: true });
  const byTitle = (a: T, b: T) => collator.compare(a.title, b.title);
  if (sort === 'az') return [...list].sort(byTitle);
  const time = (b: T) => Date.parse(b.createdAt) || 0;
  return [...list].sort((a, b) => time(b) - time(a) || byTitle(a, b));
}

/**
 * The form under which two bookmarks count as the same address, like the
 * server's AddressKey: scheme and host without case, default port and
 * trailing slashes ignored, query and fragment significant.
 */
export function addressKey(url: string): string {
  try {
    const u = new URL(url);
    const user = u.username ? `${u.username}${u.password ? `:${u.password}` : ''}@` : '';
    return `${u.protocol}//${user}${u.host}${u.pathname.replace(/\/+$/, '')}${u.search}${u.hash}`;
  } catch {
    return url;
  }
}

/** Gives every bookmark that shares its address with another one the common group. */
export function markDuplicates(list: readonly Bookmark[]): Bookmark[] {
  const count = new Map<string, number>();
  for (const b of list) count.set(addressKey(b.url), (count.get(addressKey(b.url)) ?? 0) + 1);
  return list.map((b) => {
    const key = addressKey(b.url);
    return { ...b, duplicateGroup: (count.get(key) ?? 0) > 1 ? key : '' };
  });
}

/** Orders bookmarks so that equal addresses are adjacent, keeping the order within a group. */
export function groupDuplicates<T extends Pick<Bookmark, 'duplicateGroup'>>(list: readonly T[]): T[] {
  return [...list].sort((a, b) => a.duplicateGroup.localeCompare(b.duplicateGroup));
}

/** Splits user input like "go, web #server" into tags. */
export function parseTags(input: string): string[] {
  const tags = input
    .split(/[\s,]+/)
    .map((t) => t.replace(/^#/, '').trim().toLowerCase())
    .filter((t) => t !== '');
  return [...new Set(tags)];
}

/** Returns the favicon URL of a bookmark's host via the site itself. */
export function faviconUrl(url: string): string | null {
  try {
    const u = new URL(url);
    return `${u.protocol}//${u.host}/favicon.ico`;
  } catch {
    return null;
  }
}
