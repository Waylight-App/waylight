import {
  type ConnectionDraft,
  type PaperlessFound,
  type PaperlessInbox,
  type PaperlessSetup,
  connectionDraft,
  readProblem,
  validateSetup,
} from '../domain/paperless';

/** Output port: the Paperless-ngx backend and the connections it reads. */
export interface PaperlessGateway {
  inbox(connections?: string[]): Promise<PaperlessInbox>;
  search(query: string): Promise<PaperlessFound>;
  connectionNames(): Promise<string[]>;
  /** Saves a connection and returns its ID. */
  addConnection(draft: ConnectionDraft): Promise<string>;
  /** Fails with the reason when Paperless-ngx does not accept the connection. */
  checkConnection(id: string): Promise<void>;
  removeConnection(id: string): Promise<void>;
}

/** Application logic of the Paperless-ngx widget and search (#969). */
export class PaperlessUseCases {
  constructor(private readonly gateway: PaperlessGateway) {}

  /** The inbox of the named connections; without any, of every Paperless-ngx. */
  inbox(connections?: string[]): Promise<PaperlessInbox> {
    return this.gateway.inbox(connections);
  }

  /** Documents matching the query in every connection. */
  search(query: string): Promise<PaperlessFound> {
    return this.gateway.search(query);
  }

  /** Saves a connection, keeps it only when it works and returns its inbox. */
  async connect(setup: PaperlessSetup): Promise<PaperlessInbox> {
    const problem = validateSetup(setup);
    if (problem) throw new Error(problem);
    const names = await this.gateway.connectionNames();
    const id = await this.gateway.addConnection(connectionDraft(setup, names));
    try {
      await this.gateway.checkConnection(id);
      const inbox = await this.gateway.inbox([id]);
      const problem = readProblem(inbox);
      if (problem) throw new Error(problem);
      return inbox;
    } catch (err) {
      // The reason of the check matters more than a failed clean-up.
      await this.gateway.removeConnection(id).catch(() => undefined);
      throw err;
    }
  }
}
