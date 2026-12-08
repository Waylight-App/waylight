import {
  type ClientSetup,
  type ConnectionDraft,
  type DownloadClient,
  type DownloadQueue,
  connectionDraft,
  validateSetup,
} from '../domain/downloads';

/** Output port: the downloads backend and the connections it reads. */
export interface DownloadsGateway {
  queue(connections?: string[]): Promise<DownloadQueue>;
  connectionNames(client: DownloadClient): Promise<string[]>;
  /** Saves a connection and returns its ID. */
  addConnection(draft: ConnectionDraft): Promise<string>;
  /** Fails with the reason when the client does not accept the connection. */
  checkConnection(id: string): Promise<void>;
  removeConnection(id: string): Promise<void>;
}

/** Application logic of the download queue (#964). */
export class DownloadsUseCases {
  constructor(private readonly gateway: DownloadsGateway) {}

  /** The queue of the named connections; without any, of every download client. */
  queue(connections?: string[]): Promise<DownloadQueue> {
    return this.gateway.queue(connections);
  }

  /** Saves a connection, keeps it only when it works and returns what it shows. */
  async connect(setup: ClientSetup): Promise<DownloadQueue> {
    const problem = validateSetup(setup);
    if (problem) throw new Error(problem);
    const names = await this.gateway.connectionNames(setup.client);
    const id = await this.gateway.addConnection(connectionDraft(setup, names));
    try {
      await this.gateway.checkConnection(id);
    } catch (err) {
      // The reason of the check matters more than a failed clean-up.
      await this.gateway.removeConnection(id).catch(() => undefined);
      throw err;
    }
    return this.gateway.queue([id]);
  }
}
