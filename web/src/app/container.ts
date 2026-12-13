/**
 * Composition root of the frontend: creates the HTTP client, the API adapters
 * and the use cases, and hands them to the UI. Nothing else instantiates
 * adapters, so features stay independent of each other.
 */
import { createRefreshScheduler, type RefreshScheduler } from '../shared/refresh';
import { ShortcutRegistry } from '../shared/shortcuts/registry';
import { QuickLinkTargets } from '../features/bookmarks/usecase/quickLinkTargets';
import { QuickActionsUseCases } from '../features/quickactions/usecase/quickActionsUseCases';
import { quickTargets } from './quickTargets';
import { AttentionApi } from '../features/attention/adapter/api/attentionApi';
import { SnoozeApi } from '../features/attention/adapter/api/snoozeApi';
import { AttentionUseCases } from '../features/attention/usecase/attentionUseCases';
import { SnoozeUseCases } from '../features/attention/usecase/snoozeUseCases';
import { AppearanceApi } from '../features/appearance/adapter/api/appearanceApi';
import { AppearanceUseCases } from '../features/appearance/usecase/appearanceUseCases';
import { AuthApi } from '../features/auth/adapter/api/authApi';
import { AuthUseCases } from '../features/auth/usecase/authUseCases';
import { BrowserPasskeys } from '../features/auth/adapter/browser/webauthn';
import { BookmarksApi } from '../features/bookmarks/adapter/api/bookmarksApi';
import { BookmarksUseCases } from '../features/bookmarks/usecase/bookmarksUseCases';
import { DashboardApi } from '../features/dashboard/adapter/api/dashboardApi';
import { DashboardUseCases } from '../features/dashboard/usecase/dashboardUseCases';
import { NotesApi } from '../features/notes/adapter/api/notesApi';
import { NotesUseCases } from '../features/notes/usecase/notesUseCases';
import { OnboardingApi } from '../features/onboarding/adapter/api/onboardingApi';
import { OnboardingUseCases } from '../features/onboarding/usecase/onboardingUseCases';
import { SearchApi } from '../features/search/adapter/api/searchApi';
import { SearchUseCases } from '../features/search/usecase/searchUseCases';
import { ServicesApi } from '../features/services/adapter/api/servicesApi';
import { ServicesUseCases } from '../features/services/usecase/servicesUseCases';
import { OfflineNotesGateway } from './offline/offlineNotes';
import { OfflineTodosGateway } from './offline/offlineTodos';
import { OfflineSync } from './offline/sync.svelte';
import { IndexedDbOutboxStore } from '../shared/offline/adapter/outboxStore';
import { TodosApi } from '../features/todos/adapter/api/todosApi';
import { TodosUseCases } from '../features/todos/usecase/todosUseCases';
import { WeatherApi } from '../features/weather/adapter/api/weatherApi';
import { WeatherUseCases } from '../features/weather/usecase/weatherUseCases';
import type { InfoResponse } from '../shared/api-client/generated/modules';
import { FetchHttpClient } from '../shared/api-client/http';
import type { ServiceFactory, Services } from './serviceKit';
import { CompactApi } from '../features/compact/adapter/api/compactApi';
import { CompactUseCases } from '../features/compact/usecase/compactUseCases';
import { PasteApi, type PasteGateway } from '../shared/setup/paste';
import { SignInApi, type SignInGateway } from '../shared/setup/signin';

/**
 * Everything the UI talks to from the start. Features that register
 * themselves from src/app/services/<name>.ts (#193) are loaded on first use
 * (`use`), so their code stays out of the first chunk (ADR 0011).
 */
export interface Container {
  compact: CompactUseCases;
  setupSignin: SignInGateway;
  setupPaste: PasteGateway;
  /** Loads a registered service once; the same instance on every call. */
  use<K extends keyof Services>(key: K): Promise<Services[K]>;
  http: FetchHttpClient;
  /**
   * True in the browser extension's local mode (ADR 0019): no server, only
   * the modules of app/local/modules.ts. The UI then says what a server adds.
   */
  localMode: boolean;
  /** Outbox of to-do and note changes made offline (#80). */
  offline: OfflineSync;
  auth: AuthUseCases;
  dashboard: DashboardUseCases;
  appearance: AppearanceUseCases;
  search: SearchUseCases;
  weather: WeatherUseCases;
  services: ServicesUseCases;
  bookmarks: BookmarksUseCases;
  notes: NotesUseCases;
  todos: TodosUseCases;
  /** The to-dos of a list: '' = built-in, else a connected list (#169). */
  todosFor: (source: string) => TodosUseCases;
  /** What needs the account's attention (#592). */
  attention: AttentionUseCases;
  /** Snoozed entries of the attention line (#1104). */
  snoozes: SnoozeUseCases;
  /** Shared refresh scheduler of all widgets (#117). */
  refresh: RefreshScheduler;
  /** Global keyboard shortcuts (#95). */
  shortcuts: ShortcutRegistry;
  /** Links the digits 1 to 9 open, published by quick links widgets (#859). */
  quickLinks: QuickLinkTargets;
  /** Quick capture and palette commands (#105, #67). */
  quickActions: QuickActionsUseCases;
  onboarding: OnboardingUseCases;
  /** Loads which backend modules and widget kinds are enabled. */
  enabledModules(): Promise<{
    modules: Set<string>;
    widgetKinds: Set<string>;
    dataKinds: Record<string, string>;
  }>;
}

const registered = import.meta.glob<{ service: ServiceFactory }>('./services/*.ts');

/** Replaces how single services are created (the extension's local mode). */
export type ServiceOverrides = { [K in keyof Services]?: () => Services[K] };

/** The loader of Container.use; a loaded service is also set on the target. */
function serviceLoader(target: object, http: FetchHttpClient, overrides: ServiceOverrides): Container['use'] {
  const cache = new Map<keyof Services, Promise<unknown>>();
  return <K extends keyof Services>(key: K) => {
    let service = cache.get(key);
    if (!service) {
      const override = overrides[key];
      const load = override
        ? Promise.resolve(override())
        : (
            registered[`./services/${key}.ts`]?.() ?? Promise.reject(new Error(`unknown service ${key}`))
          ).then((m) => m.service.create(http));
      service = load.then((created) => {
        // Renderers read their services from the container once they are loaded.
        Object.assign(target, { [key]: created });
        return created;
      });
      // A failed chunk (e.g. offline after an update) can be retried.
      service.catch(() => cache.delete(key));
      cache.set(key, service);
    }
    return service as Promise<Services[K]>;
  };
}

/** Builds the container. `onUnauthorized` fires when the session expired. */
export function createContainer(onUnauthorized: () => void, overrides: ServiceOverrides = {}): Container {
  const http = new FetchHttpClient(onUnauthorized);
  // Offline editing of to-dos and notes (#80): their gateways record changes
  // made without a connection; the sync replays them when it is back.
  const offline = new OfflineSync(new IndexedDbOutboxStore());
  const localTodos = new TodosUseCases(new OfflineTodosGateway(new TodosApi(http), offline));
  const todoLists = new Map<string, TodosUseCases>();
  const c: Omit<Container, 'quickActions' | 'use'> = {
    compact: new CompactUseCases(new CompactApi(http)),
    setupSignin: new SignInApi(http),
    setupPaste: new PasteApi(http),
    localMode: false,
    http,
    auth: new AuthUseCases(new AuthApi(http), http, new BrowserPasskeys()),
    dashboard: new DashboardUseCases(new DashboardApi(http)),
    appearance: new AppearanceUseCases(new AppearanceApi(http)),
    search: new SearchUseCases(new SearchApi(http)),
    weather: new WeatherUseCases(new WeatherApi(http)),
    services: new ServicesUseCases(new ServicesApi(http)),
    bookmarks: new BookmarksUseCases(new BookmarksApi(http)),
    notes: new NotesUseCases(new OfflineNotesGateway(new NotesApi(http), offline)),
    todos: localTodos,
    todosFor: (source) => {
      if (!source || source === 'local') return localTodos;
      let uc = todoLists.get(source);
      if (!uc) {
        uc = new TodosUseCases(
          new OfflineTodosGateway(new TodosApi(http, source), offline, `todo@${source}`),
        );
        todoLists.set(source, uc);
      }
      return uc;
    },
    offline,
    attention: new AttentionUseCases(new AttentionApi(http)),
    snoozes: new SnoozeUseCases(new SnoozeApi(http)),
    refresh: createRefreshScheduler(),
    shortcuts: new ShortcutRegistry(),
    quickLinks: new QuickLinkTargets((url) => window.open(url, '_blank', 'noopener,noreferrer')),
    onboarding: new OnboardingUseCases(new OnboardingApi(http)),
    async enabledModules() {
      const info = await http.get<InfoResponse>('/api/modules');
      return {
        modules: new Set(info.modules),
        widgetKinds: new Set(info.widgetKinds),
        dataKinds: info.dataKinds ?? {},
      };
    },
  };
  const container = { ...c } as Container;
  container.use = serviceLoader(container, http, overrides);
  container.quickActions = new QuickActionsUseCases(quickTargets(container));
  return container;
}
