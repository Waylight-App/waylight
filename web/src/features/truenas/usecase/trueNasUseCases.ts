import {
  type ConnectionDraft,
  type TrueNasOverview,
  type TrueNasSetup,
  connectionDraft,
  readProblem,
  validateSetup,
} from '../domain/trueNas';

/** Output port: the TrueNAS backend and the connections it reads. */
export interface TrueNasGateway {
  overview(connections?: string[]): Promise<TrueNasOverview>;
  connectionNames(): Promise<string[]>;
  /** Saves a connection and returns its ID. */
  addConnection(draft: ConnectionDraft): Promise<string>;
  /** Fails with the reason when TrueNAS does not accept the connection. */
  checkConnection(id: string): Promise<void>;
  removeConnection(id: string): Promise<void>;
}

/** Application logic of the TrueNAS widget (#967). */
export class TrueNasUseCases {
  constructor(private readonly gateway: TrueNasGateway) {}

  /** What the named connections report; without any, every system. */
  overview(connections?: string[]): Promise<TrueNasOverview> {
    return this.gateway.overview(connections);
  }

  /** Saves a connection, keeps it only when it works and returns what it shows. */
  async connect(setup: TrueNasSetup): Promise<TrueNasOverview> {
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
