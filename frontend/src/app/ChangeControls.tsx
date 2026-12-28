import { KeySelect } from '@/features/key-change/KeySelect';
import { StyleSelect } from '@/features/regroove/StyleSelect';
import { TensionSelect } from '@/features/tensions/TensionSelect';
import type { PatternsResponse, Timeline } from '@/shared/api/client';
import { tonesOf } from '@/shared/lib/rebuildRequest';
import type { useExampleChanges } from './useExampleChanges';

type Props = {
  timeline: Timeline;
  styles: PatternsResponse['styles'];
  changes: ReturnType<typeof useExampleChanges>;
};

/**
 * What the engine changes about the open example without the AI, one
 * thing at a time with the rest kept: its key (BL-078), its style (BL-087)
 * and its tensions (#548). While one change is on its way, all three wait.
 */
export function ChangeControls({ timeline, styles, changes }: Props) {
  const { keyChange, regroove, tension, busy } = changes;
  return (
    <>
      <KeySelect
        tonic={timeline.key.tonic}
        mode={timeline.key.mode}
        busy={busy}
        error={keyChange.error}
        onChange={(t) => void changes.changeKey(t)}
      />
      <StyleSelect
        styles={styles}
        current={timeline.rhythm?.style?.id}
        busy={busy}
        error={regroove.error}
        note={regroove.note}
        onChange={(id) => void changes.changeStyle(id)}
      />
      <TensionSelect
        current={tonesOf(timeline)}
        busy={busy}
        error={tension.error}
        note={tension.note}
        onChange={(t) => void changes.changeTensions(t)}
      />
    </>
  );
}
