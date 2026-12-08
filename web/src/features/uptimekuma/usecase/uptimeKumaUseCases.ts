import {
  type ConnectionDraft,
  type MonitorOverview,
  type MonitoringSetup,
  connectionDraft,
  validateSetup,
} from '../domain/uptimeKuma';

/** Output port: the Uptime Kuma backend and the connections it reads. */
export interface UptimeKumaGateway {
  monitors(connections?: string[]): Promise<MonitorOverview>;
  connectionNames(): Promise<string[]>;
  /** Saves a connection and returns its ID. */
  addConnection(draft: ConnectionDraft): Promise<string>;
  /** Fails with the reason when Uptime Kuma does not accept the connection. */
  checkConnection(id: string): Promise<void>;
  removeConnection(id: string): Promise<void>;
}

/** Application logic of the Uptime Kuma widget (#965). */
export class UptimeKumaUseCases {
  constructor(private readonly gateway: UptimeKumaGateway) {}

  /** The monitors of the named connections; without any, of every instance. */
  monitors(connections?: string[]): Promise<MonitorOverview> {
    return this.gateway.monitors(connections);
  }

  /** Saves a connection, keeps it only when it works and returns what it shows. */
  async connect(setup: MonitoringSetup): Promise<MonitorOverview> {
    const problem = validateSetup(setup);
    if (problem) throw new Error(problem);
    const names = await this.gateway.connectionNames();
    const id = await this.gateway.addConnection(connectionDraft(setup, names));
    try {
      await this.gateway.checkConnection(id);
    } catch (err) {
      // The reason of the check matters more than a failed clean-up.
      await this.gateway.removeConnection(id).catch(() => undefined);
      throw err;
    }
    return this.gateway.monitors([id]);
  }
}
