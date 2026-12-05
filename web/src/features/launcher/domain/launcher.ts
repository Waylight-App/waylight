/**
 * Launcher (#189): one overview of services and bookmarks with a filter,
 * segments and short sections. Pure rules; the data comes through ports.
 */

export type LauncherContent = 'both' | 'services' | 'bookmarks';
export type Segment = 'all' | 'services' | 'bookmarks';
export type ServiceState = 'online' | 'offline' | 'unknown';

export interface LauncherService {
  id: string;
  name: string;
  url: string;
  state: ServiceState;
  latencyMs: number;
  /** Example tile of the sample data (#854). */
  example?: boolean;
}

export interface LauncherBookmark {
  id: string;
  title: string;
  url: string;
  folder: string;
  /** Favicon URL, null when there is none; initials are the fallback. */
  icon: string | null;
}

/** Rows shown per section before "Show all". */
export const SERVICE_PREVIEW = 6;
export const BOOKMARK_PREVIEW = 6;

/** Lower-cased text without diacritics. */
const fold = (s: string) =>
  s
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase();

/** Whether every word of the filter occurs in one of the texts. */
export function matches(filter: string, ...texts: string[]): boolean {
  const words = fold(filter).split(/\s+/).filter(Boolean);
  const hay = fold(texts.join(' '));
  return words.every((w) => hay.includes(w));
}

/** Only http(s) links are opened from the launcher. */
export function safeUrl(url: string): string | null {
  try {
    const u = new URL(url);
    return u.protocol === 'http:' || u.protocol === 'https:' ? u.href : null;
  } catch {
    return null;
  }
}

export interface Section<T> {
  /** Items to show (all, or the first rows). */
  items: T[];
  /** Number of matching items. */
  total: number;
  /** Whether "Show all" is offered (items are hidden). */
  more: boolean;
}

function section<T>(list: T[], limit: number, expanded: boolean): Section<T> {
  return {
    items: expanded ? list : list.slice(0, limit),
    total: list.length,
    more: !expanded && list.length > limit,
  };
}

export interface LauncherView {
  services: Section<LauncherService> | null;
  bookmarks: Section<LauncherBookmark> | null;
  /** Counts for the segment buttons. */
  counts: Record<Segment, number>;
}

/**
 * Builds the launcher for a filter and segment. The content setting hides
 * a kind completely; "Show all" expands one section.
 */
export function buildView(
  services: readonly LauncherService[],
  bookmarks: readonly LauncherBookmark[],
  opts: {
    filter: string;
    segment: Segment;
    content: LauncherContent;
    expanded: Set<'services' | 'bookmarks'>;
  },
): LauncherView {
  const withServices = opts.content !== 'bookmarks';
  const withBookmarks = opts.content !== 'services';
  const s = withServices ? services.filter((x) => matches(opts.filter, x.name, x.url)) : [];
  const b = withBookmarks ? bookmarks.filter((x) => matches(opts.filter, x.title, x.url, x.folder)) : [];
  const counts = { all: s.length + b.length, services: s.length, bookmarks: b.length };
  // A segment alone shows its full list.
  const only = (kind: 'services' | 'bookmarks') => opts.segment === kind || opts.expanded.has(kind);
  return {
    services:
      withServices && opts.segment !== 'bookmarks' ? section(s, SERVICE_PREVIEW, only('services')) : null,
    bookmarks:
      withBookmarks && opts.segment !== 'services' ? section(b, BOOKMARK_PREVIEW, only('bookmarks')) : null,
    counts,
  };
}

/**
 * Summary of the status pill: all online, how many are offline, "examples"
 * while only example tiles of the sample data exist (they do not count,
 * #854), or "empty" without any service; "none" is the state before the
 * first load.
 */
export function statusSummary(services: readonly Pick<LauncherService, 'state' | 'example'>[]): {
  kind: 'none' | 'empty' | 'examples' | 'ok' | 'offline';
  offline: number;
} {
  const own = services.filter((s) => !s.example);
  if (own.length === 0) return { kind: services.length > 0 ? 'examples' : 'empty', offline: 0 };
  const offline = own.filter((s) => s.state === 'offline').length;
  return { kind: offline > 0 ? 'offline' : 'ok', offline };
}

export interface StatusGroups {
  /** Services that are down. */
  offline: LauncherService[];
  /** Services not checked yet. */
  unknown: LauncherService[];
  /** Services that answer. */
  online: LauncherService[];
}

/**
 * Services of the status popover (#858): what is down first, then what was
 * not checked yet, then what is fine, each by name.
 */
export function statusGroups(services: readonly LauncherService[]): StatusGroups {
  const byName = (a: LauncherService, b: LauncherService) => a.name.localeCompare(b.name);
  const of = (state: ServiceState) => services.filter((s) => s.state === state).sort(byName);
  return { offline: of('offline'), unknown: of('unknown'), online: of('online') };
}

/** The first letter (or digit) of a name for the avatar of a bookmark. */
export function initial(name: string): string {
  const m = name.trim().match(/[\p{L}\p{N}]/u);
  return (m?.[0] ?? '?').toUpperCase();
}

/**
 * Message of an empty list: "none yet" when there is nothing at all, "no
 * match" only when a filter hides everything (#315).
 */
export function emptyKey(
  kind: 'services' | 'bookmarks',
  total: number,
  filter: string,
): 'launcher.no_services' | 'launcher.no_bookmarks' | 'launcher.none_services' | 'launcher.none_bookmarks' {
  if (total > 0 && filter.trim() !== '')
    return kind === 'services' ? 'launcher.no_services' : 'launcher.no_bookmarks';
  return kind === 'services' ? 'launcher.none_services' : 'launcher.none_bookmarks';
}
