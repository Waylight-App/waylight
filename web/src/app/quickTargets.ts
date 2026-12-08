import type { QuickTargets } from '../features/quickactions/usecase/quickActionsUseCases';
import type { Container } from './container';

/**
 * The features a quick command can reach (composition root, #105). They are
 * read at call time, so a container that replaces them is followed.
 */
type Features = Pick<Container, 'todos' | 'notes' | 'bookmarks' | 'services' | 'use'>;

/** Adapts the feature use cases to the quick actions port. */
export function quickTargets(f: Features): QuickTargets {
  return {
    addTodo: (title, due) => f.todos.add(due ? `${title} @${due}` : title),
    deleteTodo: (id) => f.todos.delete(id),
    addNote: (title) => f.notes.save({ title, body: '', pinned: false }),
    deleteNote: (id) => f.notes.delete(id),
    addBookmark: (url, title, folderId = '') =>
      f.bookmarks.save({ folderId, title, url, description: '', tags: [] }),
    deleteBookmark: (id) => f.bookmarks.delete(id),
    restartableContainers: async () => {
      const a = await (await f.use('docker')).actions();
      return a.enabled ? a.containers : [];
    },
    restartContainer: async (name) => (await f.use('docker')).restart(name),
    wakeableServices: async () =>
      (await f.services.list()).filter((s) => s.mac !== '').map((s) => ({ id: s.id, name: s.name })),
    wakeService: (id) => f.services.wake(id),
  };
}
