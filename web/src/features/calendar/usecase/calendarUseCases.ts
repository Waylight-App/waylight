import type { ShareGroup } from '../../../shared/sharing/sharing';
import {
  type CalendarEvent,
  type CalendarSettings,
  type SharedCalendar,
  type CalendarSubscription,
  monthGrid,
  type NewEventInput,
  type SubscriptionInput,
  validateNewEvent,
  type WeekStart,
  validateSubscription,
} from '../domain/calendar';
import type {
  CalendarAccount,
  CalendarAccounts,
  CalendarChoice,
  CalendarProvider,
  SignInStatus,
} from '../domain/accounts';

/** Upcoming events with status information. */
export interface Agenda {
  events: CalendarEvent[];
  error: string;
  shared: SharedCalendar[];
}

/** The outcome of connecting by server address (#588). */
export interface CalendarConnection {
  calendars: { url: string; name: string }[];
  /** The next few events, for the setup preview. */
  next: CalendarEvent[];
}

/** Output port: calendar backend. */
export interface CalendarGateway {
  settings(): Promise<CalendarSettings>;
  saveSettings(urls: string[], username: string, password: string): Promise<CalendarSettings>;
  /** signIn is a finished Nextcloud sign-in of the setup assistant (#654) that replaces all three. */
  connect(server: string, username: string, password: string, signIn?: string): Promise<CalendarConnection>;
  events(days: number): Promise<Agenda>;
  range(from: Date, to: Date): Promise<Agenda>;
  create(input: {
    calendarUrl: string;
    summary: string;
    location: string;
    allDay: boolean;
    start: string;
    end: string;
  }): Promise<CalendarEvent>;
  subscriptions(): Promise<CalendarSubscription[]>;
  addSubscription(input: SubscriptionInput): Promise<CalendarSubscription>;
  updateSubscription(id: string, input: SubscriptionInput): Promise<CalendarSubscription>;
  deleteSubscription(id: string): Promise<void>;
  /** Groups the account may share a subscription with. */
  shareGroups(): Promise<ShareGroup[]>;
  accounts(): Promise<CalendarAccounts>;
  startSignIn(
    provider: CalendarProvider,
    clientId: string,
    clientSecret: string,
  ): Promise<{ url: string; state: string }>;
  signInStatus(state: string): Promise<SignInStatus>;
  setCalendars(id: string, enabled: string[]): Promise<CalendarAccount>;
  disconnect(id: string): Promise<void>;
  writable(): Promise<CalendarChoice[]>;
}

/** Application logic of the calendar feature. */
export class CalendarUseCases {
  /** Month grids already loaded, by year-month-weekStart (#163). */
  private readonly months = new Map<string, Promise<Agenda>>();

  constructor(private readonly gateway: CalendarGateway) {}

  settings(): Promise<CalendarSettings> {
    return this.gateway.settings();
  }

  /** Saves the connection; URLs are given one per line. */
  saveSettings(urls: string, username: string, password: string): Promise<CalendarSettings> {
    const list = urls
      .split(/\s+/)
      .map((u) => u.trim())
      .filter(Boolean);
    return this.gateway.saveSettings(list, username.trim(), password);
  }

  /** Finds, checks and saves the calendars of an account from its server address (#588). */
  connect(server: string, username: string, password: string): Promise<CalendarConnection> {
    return this.gateway.connect(server.trim(), username.trim(), password);
  }

  /** Connects with a finished Nextcloud sign-in of the setup assistant (#654). */
  connectSignIn(signIn: string): Promise<CalendarConnection> {
    return this.gateway.connect('', '', '', signIn);
  }

  events(days: number): Promise<Agenda> {
    return this.gateway.events(days);
  }

  /** Events of a period, e.g. a month grid (at most 42 days). */
  range(from: Date, to: Date): Promise<Agenda> {
    return this.gateway.range(from, to);
  }

  /**
   * Events of the 6×7 grid of a month (one range request of at most 42 days),
   * cached per month so navigating back and forth loads nothing twice (#163).
   * fresh bypasses and renews the cache (the periodic refresh, a new event);
   * a failed request is not cached.
   */
  month(year: number, month: number, weekStart: WeekStart, fresh = false): Promise<Agenda> {
    const key = `${year}-${month}-${weekStart}`;
    const cached = this.months.get(key);
    if (cached && !fresh) return cached;
    const cells = monthGrid(year, month, new Date(), weekStart);
    const first = cells[0]?.date ?? new Date(year, month, 1);
    const last = cells[cells.length - 1]?.date ?? new Date(year, month + 1, 0);
    const to = new Date(last.getFullYear(), last.getMonth(), last.getDate() + 1);
    const load = this.gateway.range(first, to);
    this.months.set(key, load);
    load.catch(() => {
      if (this.months.get(key) === load) this.months.delete(key);
    });
    return load;
  }

  /** Validates and creates an event from the quick-add form. */
  async createEvent(input: NewEventInput): Promise<CalendarEvent> {
    const problem = validateNewEvent(input);
    if (problem) throw new Error(problem);
    const base = {
      calendarUrl: input.calendarUrl,
      summary: input.summary.trim(),
      location: input.location.trim(),
      allDay: input.allDay,
    };
    if (input.allDay)
      return this.gateway.create({ ...base, start: input.date, end: input.endDate || input.date });
    const at = (time: string) => new Date(`${input.date}T${time}`).toISOString();
    return this.gateway.create({ ...base, start: at(input.startTime), end: at(input.endTime) });
  }

  /** ICS subscriptions (#98). */
  subscriptions(): Promise<CalendarSubscription[]> {
    return this.gateway.subscriptions();
  }

  /** Adds or updates a subscription after validation; an empty URL keeps the stored one. */
  saveSubscription(input: SubscriptionInput, id?: string): Promise<CalendarSubscription> {
    const problem = validateSubscription(input, !id);
    if (problem) return Promise.reject(new Error(problem));
    const clean = { ...input, name: input.name.trim(), url: input.url.trim() };
    return id ? this.gateway.updateSubscription(id, clean) : this.gateway.addSubscription(clean);
  }

  deleteSubscription(id: string): Promise<void> {
    return this.gateway.deleteSubscription(id);
  }

  shareGroups(): Promise<ShareGroup[]> {
    return this.gateway.shareGroups();
  }

  /** The shared calendars of the agenda; a calendar widget marks them. */
  async sharedCalendars(): Promise<SharedCalendar[]> {
    return (await this.gateway.events(1)).shared;
  }

  /** Connected Google and Microsoft accounts (#282). */
  accounts(): Promise<CalendarAccounts> {
    return this.gateway.accounts();
  }

  /** Starts signing in with the user's own app registration. */
  startSignIn(
    provider: CalendarProvider,
    clientId: string,
    clientSecret: string,
  ): Promise<{ url: string; state: string }> {
    return this.gateway.startSignIn(provider, clientId.trim(), clientSecret.trim());
  }

  /** Polls until the sign-in window finished, failed or stop() says so. */
  async waitForSignIn(
    state: string,
    stopped: () => boolean,
    sleep: (ms: number) => Promise<void> = (ms) => new Promise((r) => setTimeout(r, ms)),
  ): Promise<SignInStatus> {
    // About ten minutes, then the sign-in on the server expires anyway.
    for (let i = 0; i < 300 && !stopped(); i++) {
      const s = await this.gateway.signInStatus(state);
      if (s !== 'pending') return s;
      await sleep(2000);
    }
    return 'pending';
  }

  setCalendars(id: string, enabled: string[]): Promise<CalendarAccount> {
    return this.gateway.setCalendars(id, enabled);
  }

  disconnect(id: string): Promise<void> {
    return this.gateway.disconnect(id);
  }

  /** Calendars that accept new events: CalDAV and account calendars. */
  writable(): Promise<CalendarChoice[]> {
    return this.gateway.writable();
  }
}
