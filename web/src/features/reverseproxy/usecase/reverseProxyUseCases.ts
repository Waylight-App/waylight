import {
  type ConnectionDraft,
  type ProxyOverview,
  type ProxySetup,
  connectionDraft,
  validateSetup,
} from '../domain/reverseProxy';

/** Output port: the reverse proxy backend and the connections it reads. */
export interface ReverseProxyGateway {
  overview(connections?: string[]): Promise<ProxyOverview>;
  connectionNames(service: string): Promise<string[]>;
  /** Saves a connection and returns its ID. */
  addConnection(draft: ConnectionDraft): Promise<string>;
  /** Fails with the reason when the proxy does not accept the connection. */
  checkConnection(id: string): Promise<void>;
  removeConnection(id: string): Promise<void>;
}

/** Application logic of the reverse proxy widget (#966). */
export class ReverseProxyUseCases {
  constructor(private readonly gateway: ReverseProxyGateway) {}

  /** What the named connections report; without any, every proxy. */
  overview(connections?: string[]): Promise<ProxyOverview> {
    return this.gateway.overview(connections);
  }

  /** Saves a connection, keeps it only when it works and returns what it shows. */
  async connect(setup: ProxySetup): Promise<ProxyOverview> {
    const problem = validateSetup(setup);
    if (problem) throw new Error(problem);
    const names = await this.gateway.connectionNames(setup.proxy);
    const id = await this.gateway.addConnection(connectionDraft(setup, names));
    try {
      await this.gateway.checkConnection(id);
    } catch (err) {
      // The reason of the check matters more than a failed clean-up.
      await this.gateway.removeConnection(id).catch(() => undefined);
      throw err;
    }
    return this.gateway.overview([id]);
  }
}
