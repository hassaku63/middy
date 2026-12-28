import type { Timeline } from '@/shared/api/client';
import { useDeepBass } from './bassSound';
import './BassToggle.css';

/**
 * The choice of the bass line's sound (ADR-0086), shown only for an example
 * that has one.
 */
export function BassToggle({ timeline }: { timeline: Timeline }) {
  const bass = useDeepBass();
  if (!timeline.tracks.some((t) => t.notes.some((n) => n.bass))) return null;
  return (
    <label className="bass-toggle">
      <input type="checkbox" checked={bass.on} onChange={(e) => bass.choose(e.target.checked)} />
      太いベース
    </label>
  );
}
