import type { HarmonyEvent } from '@/shared/api/client';
import { harmonySymbol } from '@/shared/lib/notation';
import { Fold } from '@/shared/ui/Fold';
import { LeadGraph } from './LeadGraph';

type Props = {
  harmony: HarmonyEvent[];
  /** The chord the explanation is on (followed or pinned); -1 for none. */
  current: number;
};

/**
 * How each chord's tones follow from the chord before (#548, ADR-0079):
 * which stay, which step, which leap, as a picture (LeadGraph) and, under
 * it, a line per change of chord in the engine's words. Read once per
 * example at one's own pace, so it is folded at first; the chord being
 * explained is marked in both.
 */
export function LeadNotes({ harmony, current }: Props) {
  if (!harmony.some((h) => h.lead)) return null;
  return (
    <section className="explanation__leads" aria-label="ボイスリーディング">
      <Fold title={<h3>ボイスリーディング</h3>} gist="前のコードから残る音と、動く音">
        <p className="explanation__text">
          ボイスリーディング（声部進行）は、コードが替わるときの、それぞれの音の動き。ここでは、コードの音を前のコードからいちばん動きの少ない並びにして見る。アルペジオのように
          1 音ずつ弾くパターンでは、鳴る高さが違うことがある。
        </p>
        <LeadGraph harmony={harmony} current={current} />
        <p className="lead-graph__legend">
          太い横線は共通音（そのままの音）、斜めの線は順次進行（半音か全音の動き）、破線は跳躍（3
          半音以上の動き）。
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
