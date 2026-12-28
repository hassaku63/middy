import { useCallback, useState } from 'react';
import { createTimelineFromProgression, type Timeline } from '@/shared/api/client';
import { tonesRequest, type ChordTones } from '@/shared/lib/rebuildRequest';
import { tonesNote } from './tensionNote';

export type TensionChange = {
  busy: boolean;
  error: string | null;
  /** What the last change did; null until chord tones are chosen. */
  note: string | null;
  /** Plays `timeline` with `tones` (null: as proposed); resolves to the new timeline, or null on failure. */
  change: (timeline: Timeline, tones: ChordTones | null) => Promise<Timeline | null>;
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

  const change = useCallback(async (timeline: Timeline, tones: ChordTones | null) => {
    // Outside the try: a fault in our own request building is a bug, not a
    // failed change (conventions.md).
    const request = tonesRequest(timeline, tones);
    setBusy(true);
    setError(null);
    let next: Timeline;
    try {
      next = await createTimelineFromProgression(request);
    } catch {
      setError('構成音を変えられませんでした');
      return null;
    } finally {
      setBusy(false);
    }
    setNote(tonesNote(tones, next));
    return next;
  }, []);

  const clear = useCallback(() => {
    setNote(null);
    setError(null);
  }, []);

  return { busy, error, note, change, clear };
}
