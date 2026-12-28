import { describe, expect, it } from 'vitest';
import type { Timeline } from '@/shared/api/client';
import {
  grooveFor,
  rebuildRequest,
  regrooveRequest,
  tonesOf,
  tonesRequest,
} from './rebuildRequest';

const base: Timeline = {
  ppq: 480,
  tempoBpm: 72,
  timeSignature: { numerator: 4, denominator: 4 },
  key: { tonic: 9, mode: 'minor' },
  tracks: [],
  harmony: [
    { start: 0, duration: 1920, chord: { root: 9, quality: 'min' }, romanNumeral: 'i' },
    { start: 1920, duration: 960, chord: { root: 4, quality: 'dom7' }, romanNumeral: 'V7' },
  ],
};

describe('rebuildRequest', () => {
  it('keeps numerals, lengths, tempo, meter and mode, and changes only the tonic', () => {
    expect(rebuildRequest(base, 0)).toEqual({
      key: { tonic: 0, mode: 'minor' },
      tempoBpm: 72,
      timeSignature: { numerator: 4, denominator: 4 },
      progression: [
        { numeral: 'i', beats: 4 },
        { numeral: 'V7', beats: 2 },
      ],
    });
  });

  it('keeps a waltz in 3/4 (ADR-0017)', () => {
    const waltz: Timeline = { ...base, timeSignature: { numerator: 3, denominator: 4 } };
    expect(rebuildRequest(waltz, 5).timeSignature).toEqual({ numerator: 3, denominator: 4 });
  });

  it('counts chord lengths in dotted-quarter beats in 6/8', () => {
    const sixEight: Timeline = {
      ...base,
      timeSignature: { numerator: 6, denominator: 8 },
      harmony: [
        { start: 0, duration: 1440, chord: { root: 9, quality: 'min' }, romanNumeral: 'i' },
        { start: 1440, duration: 720, chord: { root: 4, quality: 'dom7' }, romanNumeral: 'V7' },
      ],
    };
    expect(rebuildRequest(sixEight, 0).progression).toEqual([
      { numeral: 'i', beats: 2 },
      { numeral: 'V7', beats: 1 },
    ]);
  });

  it('carries the style, so the key change keeps its instrument (BL-110)', () => {
    const styled: Timeline = {
      ...base,
      rhythm: { style: { id: 'celtic', name: 'ケルト', instrument: 'ハープ' } },
    };
    expect(rebuildRequest(styled, 2).style).toBe('celtic');
  });

  it('carries the patterns and the feel the timeline was rendered with', () => {
    const grooved: Timeline = {
      ...base,
      rhythm: {
        accompaniment: {
          id: 'arpeggio',
          name: 'アルペジオ',
          description: '',
          hits: 8,
          onBeat: 4,
          offBeat: 4,
          finer: 0,
          syncopated: true,
          explanation: '',
        },
        feel: { id: 'swing', name: 'スウィング', explanation: '' },
      },
    };
    expect(rebuildRequest(grooved, 2)).toMatchObject({
      accompaniment: 'arpeggio',
      feel: 'swing',
    });
    expect(rebuildRequest(grooved, 2)).not.toHaveProperty('drums');
    expect(rebuildRequest(grooved, 2)).not.toHaveProperty('tensions');
    const coloured: Timeline = { ...base, rhythm: { tensions: { id: '9', explanation: 'x' } } };
    expect(rebuildRequest(coloured, 2)).toMatchObject({ tensions: '9' }); // ADR-0037
  });
});

describe('tonesRequest and tonesOf (#548, ADR-0080)', () => {
  const grooved: Timeline = {
    ...base,
    rhythm: {
      feel: { id: 'swing', name: 'x', explanation: 'x' },
      style: { id: 'jazz', name: 'ジャズ' },
      tensions: { id: '9' },
    },
  };
  // As triads: the V7 sounds as V and remembers what was proposed.
  const triads: Timeline = {
    ...base,
    stack: 'triads',
    harmony: [
      base.harmony[0]!,
      { ...base.harmony[1]!, chord: { root: 4, quality: 'maj' }, romanNumeral: 'V', written: 'V7' },
    ],
    rhythm: { tensions: { id: 'none' } },
  };

  it('asks for each rung as a stack and its tensions', () => {
    const same = rebuildRequest(base, 9);
    expect(tonesRequest(base, 'triads')).toEqual({ ...same, stack: 'triads', tensions: 'none' });
    expect(tonesRequest(base, 'sevenths')).toEqual({
      ...same,
      stack: 'sevenths',
      tensions: 'none',
    });
    expect(tonesRequest(base, '9')).toEqual({ ...same, stack: 'sevenths', tensions: '9' });
    expect(tonesRequest(grooved, '9-13')).toMatchObject({ stack: 'sevenths', tensions: '9-13' });
  });

  it('always starts from the progression as proposed', () => {
    expect(tonesRequest(triads, 'sevenths').progression[1]).toEqual({ numeral: 'V7', beats: 2 });
    const back = tonesRequest(triads, null);
    expect(back).not.toHaveProperty('stack');
    expect(back).not.toHaveProperty('tensions');
    expect(back.progression[1]).toEqual({ numeral: 'V7', beats: 2 });
    expect(tonesRequest(grooved, null)).toMatchObject({ style: 'jazz', feel: 'swing' });
  });

  it('keeps the stack across a key change and another style (ADR-0082)', () => {
    expect(rebuildRequest(triads, 0)).toMatchObject({ stack: 'triads', tensions: 'none' });
    const groove = { meter: base.timeSignature, accompaniment: 'comping', feel: 'swing' as const };
    const req = regrooveRequest(triads, 'jazz', groove);
    expect(req).toMatchObject({ stack: 'triads', tensions: 'none', style: 'jazz' });
    expect(req.progression[1]).toEqual({ numeral: 'V7', beats: 2 });
  });

  it('reads the rung back from a timeline', () => {
    expect(tonesOf(base)).toBeUndefined();
    expect(tonesOf(triads)).toBe('triads');
    expect(tonesOf({ ...triads, stack: 'sevenths' })).toBe('sevenths');
    expect(tonesOf({ ...triads, stack: 'sevenths', rhythm: { tensions: { id: '9-13' } } })).toBe(
      '9-13',
    );
    // Kept before chords could be restacked: tensions only.
    expect(tonesOf(grooved)).toBe('9');
    expect(tonesOf({ ...base, rhythm: { tensions: { id: 'none' } } })).toBe('sevenths');
  });
});

describe('regrooveRequest (BL-087)', () => {
  const jazz = {
    id: 'jazz',
    name: 'ジャズ',
    description: '',
    accompaniments: ['comp'],
    drums: ['jazz-ride'],
    feels: ['swing' as const],
    grooves: [
      {
        meter: { numerator: 4, denominator: 4 },
        accompaniment: 'comp',
        drums: 'jazz-ride',
        feel: 'swing' as const,
      },
      {
        meter: { numerator: 6, denominator: 8 },
        accompaniment: 'block',
        feel: 'straight' as const,
      },
    ],
  };

  it("finds the style's groove for the timeline's meter", () => {
    expect(grooveFor(jazz, base)?.accompaniment).toBe('comp');
    const waltz: Timeline = { ...base, timeSignature: { numerator: 3, denominator: 4 } };
    expect(grooveFor(jazz, waltz)).toBeUndefined();
  });

  it('keeps the harmony, key and tempo and swaps only the groove', () => {
    const celtic: Timeline = {
      ...base,
      rhythm: { style: { id: 'celtic', name: 'ケルト', instrument: 'ハープ' } },
    };
    const groove = grooveFor(jazz, celtic);
    if (!groove) throw new Error('no groove');
    expect(regrooveRequest(celtic, 'jazz', groove)).toEqual({
      ...rebuildRequest(base, 9),
      style: 'jazz',
      accompaniment: 'comp',
      drums: 'jazz-ride',
      feel: 'swing',
    });
  });

  it("keeps the chosen tensions, and goes by the style's own rule without a choice (ADR-0082)", () => {
    const coloured: Timeline = { ...base, rhythm: { tensions: { id: '9-13' } } };
    const groove = grooveFor(jazz, coloured);
    if (!groove) throw new Error('no groove');
    expect(regrooveRequest(coloured, 'jazz', groove)).toMatchObject({ tensions: '9-13' });
    const proposed = regrooveRequest(base, 'jazz', groove);
    expect(proposed).not.toHaveProperty('tensions');
    expect(proposed).not.toHaveProperty('stack');
  });

  it('leaves the drums out when the style has none for the meter', () => {
    const sixEight: Timeline = { ...base, timeSignature: { numerator: 6, denominator: 8 } };
    const groove = grooveFor(jazz, sixEight);
    if (!groove) throw new Error('no groove');
    expect(regrooveRequest(sixEight, 'jazz', groove)).not.toHaveProperty('drums');
  });
});

describe('pushes survive a rebuild (BL-085)', () => {
  it('sends a pushed chord back with its push', () => {
    const pushed: Timeline = {
      ...base,
      harmony: [base.harmony[0]!, { ...base.harmony[1]!, push: 'eighth' }],
    };
    expect(rebuildRequest(pushed, 0).progression).toEqual([
      { numeral: 'i', beats: 4 },
      { numeral: 'V7', beats: 2, push: 'eighth' },
    ]);
  });
});

describe('a drum grid survives a rebuild (BL-123)', () => {
  it('sends the grid back instead of the drums id', () => {
    const drumGrid = { division: 2 as const, voices: { kick: 'x... x...', snare: '..x. ..x.' } };
    const gridded: Timeline = {
      ...base,
      rhythm: {
        drums: {
          id: 'grid',
          name: '格子で書いたグルーヴ',
          description: '',
          hits: 4,
          onBeat: 4,
          offBeat: 0,
          finer: 0,
          syncopated: false,
          explanation: '',
        },
        drumGrid,
      },
    };
    const req = rebuildRequest(gridded, 2);
    expect(req.drumGrid).toEqual(drumGrid);
    expect(req).not.toHaveProperty('drums');
  });
});
