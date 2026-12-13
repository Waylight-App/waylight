import type { Snooze } from '../domain/snooze';

/** Output port: the snoozes of the attention line on the server. */
export interface SnoozeGateway {
  /** The snoozes that have not ended. */
  list(): Promise<Snooze[]>;
  /** Snoozes an entry, replacing an earlier snooze of it. */
  set(snooze: Snooze): Promise<void>;
}

/** Application logic of snoozing entries of the attention line (#1104). */
export class SnoozeUseCases {
  constructor(private readonly gateway: SnoozeGateway) {}

  list(): Promise<Snooze[]> {
    return this.gateway.list();
  }

  set(snooze: Snooze): Promise<void> {
    return this.gateway.set(snooze);
  }
}
