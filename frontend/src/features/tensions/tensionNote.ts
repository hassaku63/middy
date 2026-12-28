import type { Timeline } from '@/shared/api/client';
import type { Tensions } from '@/shared/lib/rebuildRequest';

/**
 * What a change of tensions did, in a line (#548): the engine's own words
 * when notes were added, and otherwise that nothing was, so a choice that
 * changes no sound does not look like a failure.
 */
export function tensionNote(asked: Tensions | null, rhythm: Timeline['rhythm']): string {
  if (asked === null) return rhythm?.style?.tensions ?? 'スタイルの決まりどおりに鳴らしています。';
  if (asked === 'none') return 'テンションを足さずに鳴らしています。';
  return rhythm?.tensions?.explanation ?? 'この例には、テンションが付くコードがありません。';
}
