import { describe, expect, it, vi } from 'vitest';
import type { Tab } from '../domain/dashboard';
import { DashboardUseCases, DashboardValidationError } from './dashboardUseCases';
import type { DashboardGateway } from './ports';

const tab = (id: string, position: number, widgets: Tab['widgets'] = []): Tab => ({
  id,
  name: id,
  position,
  background: '',
  rules: [],
  widgets,
  mobile: [],
  mobileCustom: false,
  mine: true,
  zoned: false,
});

function setup() {
  const gateway = {
    load: vi.fn().mockResolvedValue({ tabs: [tab('b', 1), tab('a', 0)], defaultTabId: 'b' }),
    createTab: vi.fn(),
    renameTab: vi.fn(),
    deleteTab: vi.fn(),
    reorderTabs: vi.fn().mockResolvedValue(undefined),
    addWidget: vi.fn(),
    configureWidget: vi.fn(),
    saveLayout: vi.fn().mockResolvedValue(undefined),
    deleteWidget: vi.fn(),
    setBackground: vi.fn(),
    setRules: vi.fn().mockResolvedValue(tab('a', 0)),
    setZones: vi.fn().mockResolvedValue({ ...tab('a', 0), zoned: true }),
    moveToZone: vi.fn().mockResolvedValue(undefined),
    saveMobileLayout: vi.fn().mockResolvedValue(tab('a', 0)),
    resetMobileLayout: vi.fn().mockResolvedValue(tab('a', 0)),
    listTemplates: vi.fn(),
    saveTemplate: vi.fn(),
    deleteTemplate: vi.fn(),
    createTabFromTemplate: vi.fn(),
  } satisfies DashboardGateway;
  return { uc: new DashboardUseCases(gateway), gateway };
}

describe('DashboardUseCases', () => {
  it('sorts tabs by position', async () => {
    const { uc } = setup();
    expect((await uc.load()).map((t) => t.id)).toEqual(['a', 'b']);
  });

  it('passes on the tab chosen by rules (#71)', async () => {
    const { uc } = setup();
    const d = await uc.open();
    expect(d.defaultTabId).toBe('b');
    expect(d.tabs.map((t) => t.id)).toEqual(['a', 'b']);
  });

  it('normalises and validates tab rules before saving (#71)', async () => {
    const { uc, gateway } = setup();
    await uc.setRules('a', [
      { days: [5, 1, 5], from: ' 22:00', to: '02:00 ', networks: [' 10.0.0.0/8', ''] },
    ]);
    expect(gateway.setRules).toHaveBeenCalledWith('a', [
      { days: [1, 5], from: '22:00', to: '02:00', networks: ['10.0.0.0/8'] },
    ]);
    await expect(
      uc.setRules('a', [{ days: [], from: '07:00', to: '', networks: [] }]),
    ).rejects.toBeInstanceOf(DashboardValidationError);
    expect(gateway.setRules).toHaveBeenCalledTimes(1);
  });

  it('keeps the zone of a restored or duplicated widget (#619)', async () => {
    const { uc, gateway } = setup();
    const created = { id: 'w9', tabId: 'a', kind: 'notes', config: {}, x: 0, y: 0, w: 4, h: 3 };
    gateway.addWidget.mockResolvedValue(created);
    const moved = { ...created, id: 'w2', zone: 'system' as const };
    expect(await uc.restoreWidget(tab('a', 0), moved)).toEqual({ ...created, zone: 'system' });
    expect(gateway.moveToZone).toHaveBeenCalledWith(created, 'system');
    await uc.duplicateWidget(tab('a', 0), { ...created, id: 'w3' });
    expect(gateway.moveToZone).toHaveBeenCalledTimes(1);
  });

  it('restores a deleted widget at its old place or the first free spot (#93)', async () => {
    const { uc, gateway } = setup();
    const gone = { id: 'w2', tabId: 'a', kind: 'notes', config: { id: 'n1' }, x: 4, y: 0, w: 4, h: 3 };
    await uc.restoreWidget(tab('a', 0), gone);
    expect(gateway.addWidget).toHaveBeenLastCalledWith(
      'a',
      'notes',
      { x: 4, y: 0, w: 4, h: 3 },
      { id: 'n1' },
      undefined,
      undefined,
    );
    const blocker = { id: 'w3', tabId: 'a', kind: 'clock', config: {}, x: 4, y: 0, w: 4, h: 2 };
    await uc.restoreWidget(tab('a', 0, [blocker]), gone);
    expect(gateway.addWidget).toHaveBeenLastCalledWith(
      'a',
      'notes',
      { x: 0, y: 0, w: 4, h: 3 },
      { id: 'n1' },
      undefined,
      undefined,
    );
  });

  it('rejects invalid tab names without calling the backend', async () => {
    const { uc, gateway } = setup();
    await expect(uc.createTab('  ')).rejects.toBeInstanceOf(DashboardValidationError);
    expect(gateway.createTab).not.toHaveBeenCalled();
  });

  it('places new widgets at the first free spot', async () => {
    const { uc, gateway } = setup();
    const t = tab('a', 0, [{ id: 'w', tabId: 'a', kind: 'clock', config: {}, x: 0, y: 0, w: 4, h: 2 }]);
    await uc.addWidget(t, {
      kind: 'weather',
      title: 'Weather',
      description: '',
      defaultSize: { w: 4, h: 3 },
      category: 'information',
      keywords: [],
    });
    expect(gateway.addWidget).toHaveBeenCalledWith(
      'a',
      'weather',
      { x: 4, y: 0, w: 4, h: 3 },
      {},
      undefined,
      true,
    );
  });

  it('adds a widget in the cells of a chosen size (#595)', async () => {
    const { uc, gateway } = setup();
    const type = {
      kind: 'todos',
      title: 'To-dos',
      description: '',
      defaultSize: { w: 4, h: 5 },
      category: 'everyday' as const,
      keywords: [],
    };
    await uc.addWidget(tab('a', 0), type, {}, 'strip');
    expect(gateway.addWidget).toHaveBeenCalledWith(
      'a',
      'todos',
      { x: 0, y: 0, w: 6, h: 1 },
      {},
      'strip',
      false,
    );
  });

  it('gives a new widget a dynamic height unless it fills its box (#1047)', async () => {
    const { uc, gateway } = setup();
    const type = {
      kind: 'embed',
      title: '',
      description: '',
      defaultSize: { w: 6, h: 6 },
      category: 'information' as const,
      keywords: [],
    };
    await uc.addWidget(tab('a', 0), type, {}, 'large');
    expect(gateway.addWidget.mock.lastCall?.slice(4)).toEqual([undefined, true]);
    await uc.addWidget(tab('a', 0), { ...type, autoHeight: false }, {}, 'large');
    expect(gateway.addWidget.mock.lastCall?.slice(4)).toEqual(['large', false]);
  });

  it('gives new widgets the default configuration of their type (#163)', async () => {
    const { uc, gateway } = setup();
    const defaultConfig = { view: 'split' };
    const type = {
      kind: 'calendar',
      title: '',
      description: '',
      defaultSize: { w: 8, h: 5 },
      category: 'information' as const,
      keywords: [],
      defaultConfig,
    };
    await uc.addWidget(tab('a', 0, []), type);
    const config = gateway.addWidget.mock.calls[0]?.[3];
    expect(config).toEqual({ view: 'split' });
    expect(config).not.toBe(defaultConfig);
  });

  it('skips saving unchanged layouts', async () => {
    const { uc, gateway } = setup();
    const items = [{ id: 'w', x: 0, y: 0, w: 1, h: 1 }];
    await uc.saveLayout('a', items, [...items]);
    expect(gateway.saveLayout).not.toHaveBeenCalled();
    await uc.saveLayout('a', items, [{ id: 'w', x: 1, y: 0, w: 1, h: 1 }]);
    expect(gateway.saveLayout).toHaveBeenCalledOnce();
  });

  it('reorders tabs and renumbers positions', async () => {
    const { uc, gateway } = setup();
    const out = await uc.moveTab([tab('a', 0), tab('b', 1), tab('c', 2)], 2, 0);
    expect(out.map((t) => [t.id, t.position])).toEqual([
      ['c', 0],
      ['a', 1],
      ['b', 2],
    ]);
    expect(gateway.reorderTabs).toHaveBeenCalledWith(['c', 'a', 'b']);
  });

  it('duplicates a widget into the first free spot', async () => {
    const { uc, gateway } = setup();
    const w = { id: 'w', tabId: 'a', kind: 'clock', config: { tz: 'UTC' }, x: 0, y: 0, w: 4, h: 2 };
    await uc.duplicateWidget(tab('a', 0, [w]), w);
    expect(gateway.addWidget).toHaveBeenCalledWith(
      'a',
      'clock',
      { x: 4, y: 0, w: 4, h: 2 },
      { tz: 'UTC' },
      undefined,
      undefined,
    );
  });

  it('validates backgrounds and template names', async () => {
    const { uc, gateway } = setup();
    await expect(uc.setBackground('a', 'ftp://x')).rejects.toBeInstanceOf(DashboardValidationError);
    await uc.setBackground('a', ' https://img.example/a.jpg ');
    expect(gateway.setBackground).toHaveBeenCalledWith('a', 'https://img.example/a.jpg');
    await expect(uc.saveTemplate('a', ' ')).rejects.toBeInstanceOf(DashboardValidationError);
    await uc.createTabFromTemplate('t', '');
    expect(gateway.createTabFromTemplate).toHaveBeenCalledWith('t', '');
  });
});

describe('built-in templates (#589)', () => {
  it('lists none and refuses to create without a server', async () => {
    const { uc } = setup();
    expect(await uc.listBuiltinTemplates()).toEqual([]);
    await expect(uc.createTabFromBuiltin('family', '')).rejects.toThrow();
  });

  it('hands the template, a trimmed name and the location on', async () => {
    const { gateway } = setup();
    const create = vi.fn().mockResolvedValue(tab('f', 2));
    const uc = new DashboardUseCases({ ...gateway, createTabFromBuiltin: create });
    const loc = { lat: 53.1, lon: 8.2, label: 'Oldenburg' };
    await uc.createTabFromBuiltin('family', ' Family ', loc);
    expect(create).toHaveBeenCalledWith('family', 'Family', loc, undefined);
    await uc.createTabFromBuiltin('family', 'Family', undefined, { visibility: 'group:g1' });
    expect(create).toHaveBeenLastCalledWith('family', 'Family', undefined, { visibility: 'group:g1' });
  });
});
