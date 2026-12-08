import { describe, expect, it } from 'vitest';
import { addedDay, connectionDraft, readProblem, resultId, validateSetup } from './paperless';

describe('paperless domain', () => {
  it('checks the setup form', () => {
    expect(validateSetup({ url: 'http://paperless.example.lan:8000', token: 'abc' })).toBeNull();
    expect(validateSetup({ url: 'paperless.example.lan', token: 'abc' })).not.toBeNull();
    expect(validateSetup({ url: 'http://paperless.example.lan', token: ' ' })).not.toBeNull();
  });

  it('takes a pasted address and a free name', () => {
    const url = (raw: string) => connectionDraft({ url: raw, token: 'abc' }, []).url;
    expect(url('http://paperless.example.lan:8000/documents?sort=added&page=1')).toBe(
      'http://paperless.example.lan:8000',
    );
    expect(url('https://example.lan/documents/')).toBe('https://example.lan/documents');
    expect(url('http://documents:8000/#top')).toBe('http://documents:8000');
    expect(connectionDraft({ url: 'http://a', token: ' abc ' }, ['paperless-ngx'])).toMatchObject({
      name: 'Paperless-ngx 2',
      credential: { token: 'abc' },
    });
  });

  it('reports a first read that failed', () => {
    const inbox = { sources: [{ name: 'a', failed: false }], documents: [], count: 0 };
    expect(readProblem(inbox)).toBeNull();
    expect(readProblem({ ...inbox, sources: [{ name: 'a', failed: true }] })).not.toBeNull();
  });

  it('keeps two results for the same document apart', () => {
    const doc = { source: 'a', title: 't', added: '', url: 'http://a/documents/1/details' };
    expect(resultId(doc, 0)).not.toBe(resultId(doc, 1));
  });

  it('leaves an unknown day empty', () => {
    const doc = { source: '', title: '', url: '', added: '' };
    expect(addedDay(doc, 'en')).toBe('');
    expect(addedDay({ ...doc, added: '2026-03-05T12:00:00Z' }, 'en')).toBe('Mar 5');
  });
});
