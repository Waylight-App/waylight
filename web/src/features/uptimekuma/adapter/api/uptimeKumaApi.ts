import { withConnections } from '../../../../shared/connection/connection';
import type { HttpClient } from '../../../../shared/api-client/http';
import type { MonitorsDTO } from '../../../../shared/api-client/generated/uptimekuma';
import type { ChoiceDTO, ConnectionDTO } from '../../../../shared/api-client/generated/integrations';
import type { ConnectionInputDTO } from '../../../../shared/api-client/generated/integrations-requests';
import type { ConnectionDraft, MonitorOverview } from '../../domain/uptimeKuma';
import type { UptimeKumaGateway } from '../../usecase/uptimeKumaUseCases';

const connectionPath = (id: string) => `/api/integrations/connections/${encodeURIComponent(id)}`;

/** UptimeKumaGateway backed by the REST API. */
export class UptimeKumaApi implements UptimeKumaGateway {
  constructor(private readonly http: HttpClient) {}

  async monitors(connections?: string[]): Promise<MonitorOverview> {
    const d = await this.http.get<MonitorsDTO>(withConnections('/api/uptimekuma/monitors', connections));
    return { sources: d.sources, monitors: d.monitors, total: d.total, down: d.down };
  }
  async connectionNames(): Promise<string[]> {
    const choices = await this.http.get<ChoiceDTO[]>('/api/integrations/choices?service=uptimekuma');
    return choices.map((c) => c.name);
  }
  async addConnection(draft: ConnectionDraft): Promise<string> {
    const body: ConnectionInputDTO = draft;
    return (await this.http.post<ConnectionDTO>('/api/integrations/connections', body)).id;
  }
  checkConnection(id: string): Promise<void> {
    return this.http.post(`${connectionPath(id)}/check`);
  }
  removeConnection(id: string): Promise<void> {
    // No widget names a connection that was just added, so nothing to confirm.
    return this.http.delete(connectionPath(id));
  }
}
