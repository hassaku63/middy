import type { ReactNode } from 'react';
import type { HarmonyEvent, Timeline } from '@/shared/api/client';
import { isFunctional } from '@/shared/lib/notation';
import { DegreeMap } from '@/shared/ui/DegreeMap';
import { ChordNotes, ChordStatus } from './ChordNotes';
import { CopyButton } from './CopyButton';
import { explainedIndex } from './explainedIndex';
import { OverviewNotes } from './OverviewNotes';
import { LeadNotes } from './LeadNotes';
import { RhythmNotes } from './RhythmNotes';
import './ExplanationPanel.css';

export type ExplanationPanelProps = {
  timeline: Timeline | null;
  /** Playhead position; the panel follows it unless a chord is pinned. */
  positionTick: number;
  /** Index into timeline.harmony pinned by the user, or null to follow playback. */
  selectedHarmony: number | null;
  onClearSelection?: () => void;
  /**
   * False when the chord's explanation has a frame of its own (ChordFrame,
   * BL-185), which also holds the degree map (#360); the panel then keeps
   * the whole and the rhythm.
   */
  chord?: boolean;
  /** The AI's proposal for the open example, ahead of the engine's notes (BL-298). */
  example?: ReactNode;
  /** The explanation as text, for the copy button (BL-300); no button without it. */
  copyText?: string | undefined;
};

/**
 * Shows the example as a whole (mode and flow), then the analysis of one
 * chord and, when patterns were applied, the rhythm notes. All text comes from the backend's deterministic analysis
 * (ADR-0003); this component only lays it out.
 */
export function ExplanationPanel({
  timeline,
  positionTick,
  selectedHarmony,
  onClearSelection,
  chord = true,
  example,
  copyText,
}: ExplanationPanelProps) {
  const harmony = timeline?.harmony ?? [];
  const index = explainedIndex(harmony, positionTick, selectedHarmony);
  const event = index >= 0 ? harmony[index] : undefined;
  const pinned = selectedHarmony !== null && index === selectedHarmony;
  const overview = timeline?.overview;

  return (
    <section className="explanation" aria-label="解説">
      {copyText && <CopyButton text={copyText} />}
      {/* The whole and the flow first; the example's card and the rhythm,
          read once per example, folded below (#511). */}
      {overview && <OverviewNotes overview={overview} />}
      {example}
      {chord && (
        <ExplainedChord
          timeline={timeline}
          event={event}
          pinned={pinned}
          onClearSelection={onClearSelection}
        />
      )}
      <LeadNotes harmony={harmony} current={index} />
      {timeline?.rhythm && <RhythmNotes rhythm={timeline.rhythm} />}
    </section>
  );
}

/**
 * One chord's part of the panel: the degree map, the live line and the
 * notes. In a mode nothing is labelled by function; the chords are named by
 * their role (ADR-0045, 0048).
 */
function ExplainedChord({
  timeline,
  event,
  pinned,
  onClearSelection,
}: {
  timeline: Timeline | null;
  event: HarmonyEvent | undefined;
  pinned: boolean;
  onClearSelection?: (() => void) | undefined;
}) {
  const functional = timeline ? isFunctional(timeline.key.mode) : true;
  return (
    <>
      {timeline?.overview && (
        <DegreeMap
          degrees={timeline.overview.degrees}
          event={event}
          functions={functional}
          roles={!functional}
          pinned={pinned}
        />
      )}
      <ChordStatus event={event} functional={functional} />
      {event ? (
        <ChordNotes
          event={event}
          pinned={pinned}
          onClearSelection={onClearSelection}
          functional={functional}
        />
      ) : (
        <p className="explanation__empty">
          {timeline
            ? '再生するか、コードをクリックすると解説が表示されます。'
            : 'タイムラインがありません。'}
        </p>
      )}
    </>
  );
}
