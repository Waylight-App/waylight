import { withConnections } from '../../../../shared/connection/connection';
import type { HttpClient } from '../../../../shared/api-client/http';
import type { OverviewDTO } from '../../../../shared/api-client/generated/reverseproxy';
import type { ChoiceDTO, ConnectionDTO } from '../../../../shared/api-client/generated/integrations';
import type { ConnectionInputDTO } from '../../../../shared/api-client/generated/integrations-requests';
import type { ConnectionDraft, ProxyOverview } from '../../domain/reverseProxy';
import type { ReverseProxyGateway } from '../../usecase/reverseProxyUseCases';

const connectionPath = (id: string) => `/api/integrations/connections/${encodeURIComponent(id)}`;

/** ReverseProxyGateway backed by the REST API. */
export class ReverseProxyApi implements ReverseProxyGateway {
  constructor(private readonly http: HttpClient) {}

  overview(connections?: string[]): Promise<ProxyOverview> {
    return this.http.get<OverviewDTO>(withConnections('/api/reverseproxy/overview', connections));
  }
  async connectionNames(service: string): Promise<string[]> {
    const choices = await this.http.get<ChoiceDTO[]>(
      `/api/integrations/choices?service=${encodeURIComponent(service)}`,
    );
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
