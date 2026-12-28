import type {
  FromProgressionRequest,
  PatternsResponse,
  PitchClass,
  Timeline,
} from '@/shared/api/client';
import { ticksPerBeat } from '@/shared/lib/timing';

/**
 * The request that renders the same example in another key (BL-078): the
 * timeline's own numerals, chord lengths, tempo, meter, mode and patterns,
 * with a new tonic. The engine guarantees the numerals read back as the same
 * chords (music.TestHarmonyLabelsReadBackAsTheSameChords).
 */
export function rebuildRequest(timeline: Timeline, tonic: PitchClass): FromProgressionRequest {
  const req = sameHarmony(timeline, tonic);
  const rhythm = timeline.rhythm;
  if (rhythm?.accompaniment) req.accompaniment = rhythm.accompaniment.id;
  // A grid is sent back as written; its drums id ("grid") is not in the catalogue (BL-123).
  if (rhythm?.drumGrid) req.drumGrid = rhythm.drumGrid;
  else if (rhythm?.drums) req.drums = rhythm.drums.id;
  if (rhythm?.feel) req.feel = rhythm.feel.id;
  if (rhythm?.style) req.style = rhythm.style.id; // keeps the style's instrument (BL-110)
  if (rhythm?.tensions) req.tensions = rhythm.tensions.id; // the colour asked for (ADR-0037)
  if (timeline.stack) req.stack = timeline.stack; // triads or sevenths (ADR-0080)
  return req;
}

/**
 * How many tones the chords take, as one ladder (ADR-0080): triads,
 * sevenths, and sevenths with tensions on top.
 */
export type ChordTones = 'triads' | 'sevenths' | '9' | '9-13';

const ASKS: Record<ChordTones, Pick<FromProgressionRequest, 'stack' | 'tensions'>> = {
  triads: { stack: 'triads', tensions: 'none' },
  sevenths: { stack: 'sevenths', tensions: 'none' },
  '9': { stack: 'sevenths', tensions: '9' },
  '9-13': { stack: 'sevenths', tensions: '9-13' },
};

/**
 * The request that plays the same example with other chord tones (#548):
 * the progression as proposed, the key and the groove stay; null plays
 * the chords as proposed with the style's own tensions again.
 */
export function tonesRequest(timeline: Timeline, tones: ChordTones | null): FromProgressionRequest {
  const req = rebuildRequest(timeline, timeline.key.tonic);
  delete req.stack;
  delete req.tensions;
  return tones ? { ...req, ...ASKS[tones] } : req;
}

/** The rung of the ladder the timeline is on; undefined when it plays what was proposed. */
export function tonesOf(timeline: Timeline): ChordTones | undefined {
  const tensions = timeline.rhythm?.tensions?.id;
  if (!timeline.stack && !tensions) return undefined;
  if (tensions === '9' || tensions === '9-13') return tensions;
  if (timeline.stack) return timeline.stack;
  // Kept before chords could be restacked: no tensions, chords as written.
  return timeline.harmony.some((h) => h.chord.quality.includes('7')) ? 'sevenths' : 'triads';
}

type Style = PatternsResponse['styles'][number];
export type Groove = Style['grooves'][number];

/** The style's groove in the timeline's meter (BL-087); undefined when the style lists none. */
export function grooveFor(style: Style, timeline: Timeline): Groove | undefined {
  const ts = timeline.timeSignature;
  return style.grooves.find(
    (g) => g.meter.numerator === ts.numerator && g.meter.denominator === ts.denominator,
  );
}

/**
 * The request that plays the same harmony in another style (BL-087): the
 * numerals, lengths, key, tempo and meter stay, and the groove is the one
 * the engine lists for the style in this meter. The chord tones stay on the
 * rung the select shows (ADR-0082); without one, the style's own rule goes.
 */
export function regrooveRequest(
  timeline: Timeline,
  style: string,
  groove: Groove,
): FromProgressionRequest {
  const req = sameHarmony(timeline, timeline.key.tonic);
  req.style = style;
  req.accompaniment = groove.accompaniment;
  req.feel = groove.feel;
  if (groove.drums) req.drums = groove.drums;
  if (timeline.stack) req.stack = timeline.stack;
  if (timeline.rhythm?.tensions) req.tensions = timeline.rhythm.tensions.id;
  return req;
}

/** The timeline's harmony as a request in `tonic`, without patterns. */
function sameHarmony(timeline: Timeline, tonic: PitchClass): FromProgressionRequest {
  const beat = ticksPerBeat(timeline.ppq, timeline.timeSignature);
  return {
    key: { tonic, mode: timeline.key.mode },
    tempoBpm: timeline.tempoBpm,
    timeSignature: timeline.timeSignature,
    progression: timeline.harmony.map((h) => ({
      numeral: h.written ?? h.romanNumeral, // as proposed, not as restacked (ADR-0080)
      beats: Math.round(h.duration / beat),
      ...(h.push ? { push: h.push } : {}), // a pushed chord stays pushed (BL-085)
    })),
  };
}
