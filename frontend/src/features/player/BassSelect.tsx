import type { Timeline } from '@/shared/api/client';
import { useDeepBass } from './bassSound';
import './BassSelect.css';

/**
 * The choice of the bass line's sound (ADR-0086), shown only for an example
 * that has one.
 */
export function BassSelect({ timeline }: { timeline: Timeline }) {
  const bass = useDeepBass();
  if (!timeline.tracks.some((t) => t.notes.some((n) => n.bass))) return null;
  return (
    <label className="bass-select">
      ベースの音色
      <select
        value={bass.on ? 'deep' : 'standard'}
        onChange={(e) => bass.choose(e.target.value === 'deep')}
      >
        <option value="standard">標準</option>
        <option value="deep">太め</option>
      </select>
    </label>
  );
}
