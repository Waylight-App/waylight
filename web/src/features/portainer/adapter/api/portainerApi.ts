import { withConnections } from '../../../../shared/connection/connection';
import type { HttpClient } from '../../../../shared/api-client/http';
import type { OverviewDTO } from '../../../../shared/api-client/generated/portainer';
import type { ChoiceDTO, ConnectionDTO } from '../../../../shared/api-client/generated/integrations';
import type { ConnectionInputDTO } from '../../../../shared/api-client/generated/integrations-requests';
import type { ConnectionDraft, PortainerOverview } from '../../domain/portainer';
import type { PortainerGateway } from '../../usecase/portainerUseCases';

const connectionPath = (id: string) => `/api/integrations/connections/${encodeURIComponent(id)}`;

/** PortainerGateway backed by the REST API. */
export class PortainerApi implements PortainerGateway {
  constructor(private readonly http: HttpClient) {}

  overview(connections?: string[]): Promise<PortainerOverview> {
    return this.http.get<OverviewDTO>(withConnections('/api/portainer/overview', connections));
  }
  async connectionNames(): Promise<string[]> {
    const choices = await this.http.get<ChoiceDTO[]>('/api/integrations/choices?service=portainer');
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
