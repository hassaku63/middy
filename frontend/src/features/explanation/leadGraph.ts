import type { HarmonyEvent } from '@/shared/api/client';

/** The width of a chord's column, in px. */
export const COLUMN = 68;
/** The height of a semitone, in px. */
const SEMITONE = 8;
/** The row of chord names above the tones. */
const HEAD = 24;
const PAD = 10;
/** The least distance between two names of a chord, so that a second apart does not overlap. */
const NAME_GAP = 12;
/** The room a name takes to each side of its middle: the lines start and end outside it. */
const NAME_HALF = 13;

type Voiced = NonNullable<HarmonyEvent['voicing']>[number];
export type LineKind = Exclude<NonNullable<Voiced['move']>, 'enters'>;

export type GraphColumn = {
  /** The chord's index in the harmony. */
  index: number;
  x: number;
  tones: { name: string; pitch: number; y: number }[];
};
export type GraphLine = { x1: number; y1: number; x2: number; y2: number; kind: LineKind };
export type LeadGraph = {
  width: number;
  height: number;
  columns: GraphColumn[];
  lines: GraphLine[];
};

/**
 * Lays out the picture of how the chords' tones follow each other (#548,
 * ADR-0079): a column per chord, the tones by height, and a line for each
 * voice from the tone it came from. Null when the timeline carries no
 * voicings (saved before them) or has one chord only.
 */
export function layoutLeadGraph(harmony: HarmonyEvent[]): LeadGraph | null {
  const voicings = harmony.map((h) => h.voicing ?? []);
  if (harmony.length < 2 || voicings.some((v) => v.length === 0)) return null;
  const top = Math.max(...voicings.flat().map((t) => t.pitch));
  const columns = voicings.map((voicing, index) => column(index, voicing, top));
  const lines: GraphLine[] = [];
  voicings.forEach((voicing, i) => {
    const before = columns[i - 1];
    const here = columns[i];
    if (!before || !here) return;
    for (const tone of voicing) {
      const from = before.tones.find((t) => t.pitch === tone.from);
      const to = here.tones.find((t) => t.pitch === tone.pitch);
      if (!from || !to || !tone.move || tone.move === 'enters') continue;
      lines.push({
        x1: before.x + NAME_HALF,
        y1: from.y,
        x2: here.x - NAME_HALF,
        y2: to.y,
        kind: tone.move,
      });
    }
  });
  const bottom = Math.max(...columns.flatMap((c) => c.tones.map((t) => t.y)));
  return { width: columns.length * COLUMN, height: bottom + PAD + 6, columns, lines };
}

/** A chord's tones from the highest down, kept at least NAME_GAP apart. */
function column(index: number, voicing: Voiced[], top: number): GraphColumn {
  let last = -Infinity;
  const tones = [...voicing]
    .sort((a, b) => b.pitch - a.pitch)
    .map((t) => {
      const y = Math.max(HEAD + PAD + (top - t.pitch) * SEMITONE, last + NAME_GAP);
      last = y;
      return { name: t.name, pitch: t.pitch, y };
    });
  return { index, x: COLUMN / 2 + index * COLUMN, tones };
}
