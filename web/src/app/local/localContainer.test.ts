import { describe, expect, it } from 'vitest';
import { definitionFor } from '../widgets';
import { MemoryDocumentStore } from '../../shared/local/documentStore';
import { createLocalContainer } from './localContainer';
import { localModules, localWidgetKinds } from './modules';

describe('createLocalContainer', () => {
  it('offers only the modules that work without a server', async () => {
    const c = createLocalContainer(new MemoryDocumentStore());
    const enabled = await c.enabledModules();
    expect([...enabled.modules].sort()).toEqual([...localModules].sort());
    expect(enabled.modules.has('docker')).toBe(false);
    expect(enabled.widgetKinds.has('radar')).toBe(false);
  });

  it('marks itself as local mode, so the UI can say what a server adds (#291)', () => {
    expect(createLocalContainer(new MemoryDocumentStore()).localMode).toBe(true);
  });

  it('signs in as the owner', async () => {
    const c = createLocalContainer(new MemoryDocumentStore());
    expect(await c.auth.currentView()).toBe('app');
    expect(c.auth.admin).toBe(true);
  });
});

describe('local quick commands (#1014)', () => {
  it('capture into the local store', async () => {
    const c = createLocalContainer(new MemoryDocumentStore());
    await c.quickActions.execute({ kind: 'todo', title: 'Water the plants', due: '' });
    await c.quickActions.execute({ kind: 'note', title: 'Wifi code' });
    await c.quickActions.execute({
      kind: 'bookmark',
      url: 'https://example.org',
      title: 'Example',
      folderId: '',
    });
    expect((await c.todos.list(false)).map((t) => t.title)).toEqual(['Water the plants']);
    expect((await c.notes.list('all')).map((n) => n.title)).toEqual(['Wifi code']);
    expect((await c.bookmarks.list()).bookmarks.map((b) => b.title)).toEqual(['Example']);
  });
});

describe('local dashboard', () => {
  it('loads without a server', async () => {
    const c = createLocalContainer(new MemoryDocumentStore());
    expect((await c.dashboard.load())[0]?.name).toBe('Home');
  });
});

describe('local widget kinds', () => {
  it('are all registered widgets', () => {
    for (const kind of localWidgetKinds) expect(definitionFor(kind), kind).toBeDefined();
  });
});
