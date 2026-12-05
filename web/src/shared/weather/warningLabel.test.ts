import { describe, expect, it } from 'vitest';
import { sentenceCase, warningLabel } from './warningLabel';

describe('warningLabel', () => {
  it('names known DWD events in the interface language', () => {
    expect(warningLabel('STARKWIND')).toBe('Strong wind');
    expect(warningLabel('GLATTEIS')).toBe('Black ice');
    expect(warningLabel('GLÄTTE')).toBe('Icy roads');
    expect(warningLabel('ORKANARTIGE BÖEN')).toBe('Hurricane-force gusts');
    expect(warningLabel('STARKES GEWITTER')).toBe('Thunderstorm');
  });

  it('falls back to the event in sentence case', () => {
    expect(warningLabel('LAWINEN')).toBe('Lawinen');
    expect(warningLabel('Avalanche notice')).toBe('Avalanche notice');
  });
});

describe('sentenceCase', () => {
  it('lowers a title sent in capitals', () => {
    expect(sentenceCase('FROST AND ICE')).toBe('Frost and ice');
  });
  it('keeps a title that already has lower-case letters', () => {
    expect(sentenceCase('Wind warning')).toBe('Wind warning');
  });
});
