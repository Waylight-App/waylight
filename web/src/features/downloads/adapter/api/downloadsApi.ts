import { withConnections } from '../../../../shared/connection/connection';
import type { HttpClient } from '../../../../shared/api-client/http';
import type { QueueDTO } from '../../../../shared/api-client/generated/downloads';
import type { ChoiceDTO, ConnectionDTO } from '../../../../shared/api-client/generated/integrations';
import type { ConnectionInputDTO } from '../../../../shared/api-client/generated/integrations-requests';
import type { ConnectionDraft, DownloadClient, DownloadQueue } from '../../domain/downloads';
import type { DownloadsGateway } from '../../usecase/downloadsUseCases';

const connectionPath = (id: string) => `/api/integrations/connections/${encodeURIComponent(id)}`;

/** DownloadsGateway backed by the REST API. */
export class DownloadsApi implements DownloadsGateway {
  constructor(private readonly http: HttpClient) {}

  async queue(connections?: string[]): Promise<DownloadQueue> {
    const d = await this.http.get<QueueDTO>(withConnections('/api/downloads/queue', connections));
    return { sources: d.sources, downloads: d.downloads, total: d.total };
  }
  async connectionNames(client: DownloadClient): Promise<string[]> {
    const q = new URLSearchParams({ service: client });
    return (await this.http.get<ChoiceDTO[]>(`/api/integrations/choices?${q}`)).map((c) => c.name);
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
