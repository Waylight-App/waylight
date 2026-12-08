import {
  type ConnectionDraft,
  type PortainerOverview,
  type PortainerSetup,
  connectionDraft,
  readProblem,
  validateSetup,
} from '../domain/portainer';

/** Output port: the Portainer backend and the connections it reads. */
export interface PortainerGateway {
  overview(connections?: string[]): Promise<PortainerOverview>;
  connectionNames(): Promise<string[]>;
  /** Saves a connection and returns its ID. */
  addConnection(draft: ConnectionDraft): Promise<string>;
  /** Fails with the reason when Portainer does not accept the connection. */
  checkConnection(id: string): Promise<void>;
  removeConnection(id: string): Promise<void>;
}

/** Application logic of the Portainer widget (#968). */
export class PortainerUseCases {
  constructor(private readonly gateway: PortainerGateway) {}

  /** What the named connections report; without any, every Portainer. */
  overview(connections?: string[]): Promise<PortainerOverview> {
    return this.gateway.overview(connections);
  }

  /** Saves a connection, keeps it only when it works and returns what it shows. */
  async connect(setup: PortainerSetup): Promise<PortainerOverview> {
    const problem = validateSetup(setup);
    if (problem) throw new Error(problem);
    const names = await this.gateway.connectionNames();
    const id = await this.gateway.addConnection(connectionDraft(setup, names));
    try {
      await this.gateway.checkConnection(id);
      const overview = await this.gateway.overview([id]);
      const problem = readProblem(overview);
      if (problem) throw new Error(problem);
      return overview;
    } catch (err) {
      // The reason of the check matters more than a failed clean-up.
      await this.gateway.removeConnection(id).catch(() => undefined);
      throw err;
    }
  }
}
