/**
 * Building blocks of the widget registry: the definition type and lazy().
 * Every widget is defined in its own src/app/widgets/<kind>.ts (#193).
 */
import type { Component } from 'svelte';
import type { WidgetType } from '../features/dashboard';
import type { IconName } from '../shared/ui/icons/paths';
import type { ChoiceLoader } from '../shared/connection/connection';
import type { Container } from './container';
import type { Services } from './serviceKit';

/** Configuration object stored per widget. */
export type Config = Record<string, unknown>;

/** A lazily loaded component together with a function that builds its props (#116). */
export interface Renderer {
  /** Loads the component's chunk; the promise is cached per kind. */
  load: (c: Container) => Promise<Component<Record<string, unknown>>>;
  props: (config: Config, c: Container) => Record<string, unknown>;
}

/** Everything the dashboard needs to know about one widget kind. */
export interface WidgetDefinition {
  type: WidgetType;
  /** Tile icon of the widget picker (#104); required for every kind. */
  icon: IconName;
  /** Rendered without card chrome outside edit mode. */
  chromeless?: boolean;
  view: Renderer;
  /** Settings form; it additionally receives an `onsave(config)` prop, as does the view. */
  settings?: Renderer;
  /** The settings are only options: adding the widget does not open them. */
  settingsOptional?: boolean;
  /**
   * The source of the compact state (GET /api/<module>/compact, #597) the
   * widget's compact view shows in small and strip tiles (#595): the module,
   * with a query when the state depends on the configuration (compactSource,
   * #614), or undefined when this configuration has none. Widgets without
   * it keep their full view at every size.
   */
  compact?: (config: Config) => string | undefined;
  /**
   * A compact view of the widget's own, drawn instead of the generic one
   * (title and detail of the compact state) in small and strip tiles. It
   * receives the widget's configuration and `strip`; `compact` still
   * decides whether the widget has a compact view at all.
   */
  compactView?: Renderer;
  /** Example of the compact view for the size previews of the picker (#596). */
  compactExample?: () => string;
  /**
   * The widget watches something that can fail (a service, a backup, a
   * drive), so its detail panel offers to set up notifications (#594).
   */
  alerts?: boolean;
}

/** The saved connections of a service, for the pickers and setups of widgets (#709). */
export const choicesOf =
  (c: Container): ChoiceLoader =>
  async (service) =>
    (await c.use('integrations')).choices(service);

/** Finds a service in the home network, for the setup of a widget (#590). */
export const discoverOf = (c: Container) => async (service: string) =>
  (await c.use('discovery')).find(service);

/**
 * Type-checks props against the lazily imported component and erases the
 * type for the registry. `needs` names the services the props read; they are
 * loaded together with the component. Only this file knows how widget code
 * is loaded.
 */
export function lazy<P extends object, K extends keyof Services = never>(
  load: () => Promise<{ default: Component<P> }>,
  props: (config: Config, c: Container & Pick<Services, K>) => Omit<P, 'onsave'>,
  ...needs: K[]
): Renderer {
  let loaded: Promise<Component<Record<string, unknown>>> | undefined;
  return {
    load: async (c) => {
      loaded ??= load().then((m) => m.default as unknown as Component<Record<string, unknown>>);
      // A failed chunk (e.g. offline after an update) can be retried.
      loaded.catch(() => (loaded = undefined));
      const [component] = await Promise.all([loaded, ...needs.map((k) => c.use(k))]);
      return component;
    },
    props: props as Renderer['props'],
  };
}
