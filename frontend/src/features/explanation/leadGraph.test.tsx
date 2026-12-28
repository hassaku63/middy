import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { HarmonyEvent } from '@/shared/api/client';
import { LeadGraph } from './LeadGraph';
import { COLUMN, layoutLeadGraph } from './leadGraph';

const chord = (
  root: HarmonyEvent['chord']['root'],
  voicing: HarmonyEvent['voicing'],
): HarmonyEvent => ({
  start: 0,
  duration: 1920,
  chord: { root, quality: 'maj' },
  romanNumeral: 'I',
  ...(voicing ? { voicing } : {}),
});

/** C (C E G), then G7 as D F G B: G stays, C and E step, B enters. */
const harmony: HarmonyEvent[] = [
  chord(0, [
    { pitch: 60, name: 'C' },
    { pitch: 64, name: 'E' },
    { pitch: 67, name: 'G' },
  ]),
  chord(7, [
    { pitch: 62, name: 'D', from: 60, move: 'wholeTone' },
    { pitch: 65, name: 'F', from: 64, move: 'semitone' },
    { pitch: 67, name: 'G', from: 67, move: 'kept' },
    { pitch: 71, name: 'B', move: 'enters' },
  ]),
];

describe('layoutLeadGraph (#548, ADR-0079)', () => {
  it('puts a chord in each column and a higher tone higher', () => {
    const graph = layoutLeadGraph(harmony);
    if (!graph) throw new Error('no graph');
    expect(graph.width).toBe(2 * COLUMN);
    expect(graph.columns.map((c) => c.tones.map((t) => t.name))).toEqual([
      ['G', 'E', 'C'],
      ['B', 'G', 'F', 'D'],
    ]);
    const [first, second] = graph.columns;
    const y = (name: string, c = first) => c?.tones.find((t) => t.name === name)?.y ?? NaN;
    expect(y('G')).toBeLessThan(y('E'));
    expect(y('E')).toBeLessThan(y('C'));
    // The same pitch is at the same height in every column: a tone that stays is a level line.
    expect(y('G', second)).toBe(y('G'));
    expect(graph.height).toBeGreaterThan(y('D', second));
  });

  it('draws a line along each voice, and none to a tone that enters', () => {
    const graph = layoutLeadGraph(harmony);
    expect(graph?.lines.map((l) => l.kind).sort()).toEqual(['kept', 'semitone', 'wholeTone']);
    const kept = graph?.lines.find((l) => l.kind === 'kept');
    expect(kept?.y1).toBe(kept?.y2);
    const step = graph?.lines.find((l) => l.kind === 'wholeTone');
    expect(step?.y2).toBeLessThan(step?.y1 ?? 0); // C up to D
    expect(kept?.x1).toBeLessThan(kept?.x2 ?? 0);
  });

  it('keeps the names of two tones a semitone apart from overlapping', () => {
    const close = layoutLeadGraph([
      chord(0, [
        { pitch: 71, name: 'B' },
        { pitch: 72, name: 'C' },
      ]),
      chord(0, [
        { pitch: 71, name: 'B', from: 71, move: 'kept' },
        { pitch: 72, name: 'C', from: 72, move: 'kept' },
      ]),
    ]);
    const [c, b] = close?.columns[0]?.tones ?? [];
    expect((b?.y ?? 0) - (c?.y ?? 0)).toBeGreaterThanOrEqual(12);
  });

  it('has nothing to draw for one chord, or for a timeline saved without voicings', () => {
    expect(layoutLeadGraph(harmony.slice(0, 1))).toBeNull();
    expect(layoutLeadGraph([chord(0, undefined), chord(7, undefined)])).toBeNull();
  });
});

describe('LeadGraph (#548, ADR-0079)', () => {
  it('is a picture with a name, marks the chord being explained, and tells the kinds apart', () => {
    render(<LeadGraph harmony={harmony} current={1} />);
    expect(screen.getByRole('img', { name: /ボイスリーディングの図/ })).toBeInTheDocument();
    const kinds = screen.getAllByTestId('lead-line').map((l) => l.getAttribute('data-kind'));
    expect(kinds.sort()).toEqual(['kept', 'semitone', 'wholeTone']);
    expect(screen.getAllByTestId('lead-current')).toHaveLength(1);
  });

  it('draws nothing without voicings', () => {
    render(<LeadGraph harmony={harmony.slice(0, 1)} current={0} />);
    expect(screen.queryByRole('img')).not.toBeInTheDocument();
  });
});
