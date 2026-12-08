import { withConnections } from '../../../../shared/connection/connection';
import type { HttpClient } from '../../../../shared/api-client/http';
import type { FoundDTO, InboxDTO } from '../../../../shared/api-client/generated/paperless';
import type { ChoiceDTO, ConnectionDTO } from '../../../../shared/api-client/generated/integrations';
import type { ConnectionInputDTO } from '../../../../shared/api-client/generated/integrations-requests';
import type { ConnectionDraft, PaperlessFound, PaperlessInbox } from '../../domain/paperless';
import type { PaperlessGateway } from '../../usecase/paperlessUseCases';

const connectionPath = (id: string) => `/api/integrations/connections/${encodeURIComponent(id)}`;

/** PaperlessGateway backed by the REST API. */
export class PaperlessApi implements PaperlessGateway {
  constructor(private readonly http: HttpClient) {}

  inbox(connections?: string[]): Promise<PaperlessInbox> {
    return this.http.get<InboxDTO>(withConnections('/api/paperless/inbox', connections));
  }
  search(query: string): Promise<PaperlessFound> {
    return this.http.get<FoundDTO>(`/api/paperless/search?q=${encodeURIComponent(query)}`);
  }
  async connectionNames(): Promise<string[]> {
    const choices = await this.http.get<ChoiceDTO[]>('/api/integrations/choices?service=paperless');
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
