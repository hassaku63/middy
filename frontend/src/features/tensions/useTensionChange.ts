import { useCallback, useState } from 'react';
import { createTimelineFromProgression, type Timeline } from '@/shared/api/client';
import { tensionsRequest, type Tensions } from '@/shared/lib/rebuildRequest';
import { tensionNote } from './tensionNote';

export type TensionChange = {
  busy: boolean;
  error: string | null;
  /** What the last change did; null until tensions are chosen. */
  note: string | null;
  /** Plays `timeline` with `tensions` (null: the style's rule); resolves to the new timeline, or null on failure. */
  change: (timeline: Timeline, tensions: Tensions | null) => Promise<Timeline | null>;
  /** Forgets the note and the error, e.g. when another example opens. */
  clear: () => void;
};

/**
 * Re-renders the open example with other tensions through the engine,
 * never the LLM (#548): the same progression, key and groove, to hear what
 * the added notes do.
 */
export function useTensionChange(): TensionChange {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [note, setNote] = useState<string | null>(null);

  const change = useCallback(async (timeline: Timeline, tensions: Tensions | null) => {
    // Outside the try: a fault in our own request building is a bug, not a
    // failed change (conventions.md).
    const request = tensionsRequest(timeline, tensions);
    setBusy(true);
    setError(null);
    let next: Timeline;
    try {
      next = await createTimelineFromProgression(request);
    } catch {
      setError('テンションを変えられませんでした');
      return null;
    } finally {
      setBusy(false);
    }
    setNote(tensionNote(tensions, next.rhythm));
    return next;
  }, []);

  const clear = useCallback(() => {
    setNote(null);
    setError(null);
  }, []);

  return { busy, error, note, change, clear };
}
