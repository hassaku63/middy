import type { Timeline } from '@/shared/api/client';
import type { ChordTones } from '@/shared/lib/rebuildRequest';

/**
 * What a change of chord tones did, in a line (#548, ADR-0080): the
 * engine's own words when tensions were added, and otherwise what came or
 * went, so a choice that changes no sound does not look like a failure.
 */
export function tonesNote(asked: ChordTones | null, timeline: Timeline): string {
  const rhythm = timeline.rhythm;
  if (asked === null) return rhythm?.style?.tensions ?? 'AI の提案どおりのコードで鳴らしています。';
  const restacked = timeline.harmony.some((h) => h.written);
  if (asked === 'triads') {
    return restacked
      ? '7 度の音を外して、三和音で鳴らしています。'
      : 'この例には、7 度の音を外せるコードがありません。';
  }
  if (asked === 'sevenths') {
    return restacked
      ? '7 度の音を足して、七の和音（セブンスコード）で鳴らしています。'
      : 'この例には、7 度の音を足せるコードがありません。';
  }
  // Before the engine's sentence, in its plain style.
  const sevenths = restacked ? '7 度の音を足して、七の和音（セブンスコード）にした。' : '';
  return (
    sevenths + (rhythm?.tensions?.explanation ?? 'この例には、テンションが付くコードがありません。')
  );
}
