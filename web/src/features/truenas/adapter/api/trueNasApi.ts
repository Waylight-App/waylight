import { withConnections } from '../../../../shared/connection/connection';
import type { HttpClient } from '../../../../shared/api-client/http';
import type { OverviewDTO } from '../../../../shared/api-client/generated/truenas';
import type { ChoiceDTO, ConnectionDTO } from '../../../../shared/api-client/generated/integrations';
import type { ConnectionInputDTO } from '../../../../shared/api-client/generated/integrations-requests';
import type { ConnectionDraft, TrueNasOverview } from '../../domain/trueNas';
import type { TrueNasGateway } from '../../usecase/trueNasUseCases';

const connectionPath = (id: string) => `/api/integrations/connections/${encodeURIComponent(id)}`;

/** TrueNasGateway backed by the REST API. */
export class TrueNasApi implements TrueNasGateway {
  constructor(private readonly http: HttpClient) {}

  overview(connections?: string[]): Promise<TrueNasOverview> {
    return this.http.get<OverviewDTO>(withConnections('/api/truenas/overview', connections));
  }
  async connectionNames(): Promise<string[]> {
    const choices = await this.http.get<ChoiceDTO[]>('/api/integrations/choices?service=truenas');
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
