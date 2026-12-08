import type { Container } from '../container';

/** A container for tests whose `use` hands out the given fakes. */
export const withServices = <T extends object>(fakes: T): Container =>
  ({
    ...fakes,
    use: (key: string) => Promise.resolve((fakes as Record<string, unknown>)[key]),
  }) as unknown as Container;
