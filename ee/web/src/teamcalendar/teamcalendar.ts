import type { PluginHttp } from '../../../../web/src/app/plugins/api';

/** An own connected calendar account and who else sees its events (ee/teamcalendar, #299). */
export interface Account {
  id: string;
  name: string;
  /** "private", "everyone" or "group:<id>". */
  visibility: string;
}

export interface Group {
  id: string;
  name: string;
}

export class TeamCalendarApi {
  constructor(private readonly http: PluginHttp) {}

  /** The groups the signed-in account may share with: its own, or all for admins. */
  async groups(): Promise<Group[]> {
    const list = await this.http.get<{ id: string; name: string }[]>('/api/auth/my-groups');
    return list.map((g) => ({ id: g.id, name: g.name }));
  }

  /** Own connected Google or Microsoft accounts (#463). */
  accounts(): Promise<Account[]> {
    return this.http.get<Account[]>('/api/teamcalendar/accounts');
  }

  /** Sharing an account shares its enabled calendars. */
  shareAccount(id: string, visibility: string): Promise<{ visibility: string }> {
    return this.http.put(`/api/teamcalendar/accounts/${encodeURIComponent(id)}`, { visibility });
  }
}
