import type { HarmonyEvent } from '@/shared/api/client';
import { harmonySymbol } from '@/shared/lib/notation';
import { Fold } from '@/shared/ui/Fold';

type Props = {
  harmony: HarmonyEvent[];
  /** The chord the explanation is on (followed or pinned); -1 for none. */
  current: number;
};

/**
 * How each chord's tones follow from the chord before (#548, ADR-0079):
 * which stay, which step, which leap, a line per change of chord, in the
 * engine's words. Read once per example at one's own pace, so it is folded
 * at first; the line of the chord being explained is marked.
 */
export function LeadNotes({ harmony, current }: Props) {
  if (!harmony.some((h) => h.lead)) return null;
  return (
    <section className="explanation__leads" aria-label="音のつながり">
      <Fold title={<h3>音のつながり</h3>} gist="前の和音から残る音と、動く音">
        <p className="explanation__text">
          和音の音を、前の和音からいちばん動きの少ない並びにしたときのつながり。アルペジオのように 1
          音ずつ弾く型では、鳴る高さが違うことがある。
        </p>
        <ol className="explanation__lead-list">
          {harmony.map((h, i) => {
            const before = harmony[i - 1];
            if (!h.lead || !before) return null;
            return (
              <li
                key={i}
                className="explanation__lead"
                aria-current={i === current ? 'true' : undefined}
              >
                <span className="explanation__lead-chords">
                  {harmonySymbol(before)} → {harmonySymbol(h)}
                </span>
                <span className="explanation__lead-text">{h.lead}</span>
              </li>
            );
          })}
        </ol>
      </Fold>
    </section>
  );
}
