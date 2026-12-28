import type { ChordTones } from '@/shared/lib/rebuildRequest';
import './TensionSelect.css';

type Props = {
  /** The rung the open example is on; undefined when it plays what was proposed. */
  current: ChordTones | undefined;
  busy: boolean;
  error: string | null;
  note: string | null;
  /** null goes back to the chords as proposed and the style's own tensions. */
  onChange: (tones: ChordTones | null) => void;
};

/** The style's rule, as a value of the select. */
const BY_STYLE = 'style';

// One ladder, from few tones to many (ADR-0080).
const OPTIONS: { value: ChordTones | typeof BY_STYLE; label: string }[] = [
  { value: BY_STYLE, label: 'おまかせ' },
  { value: 'triads', label: '三和音' },
  { value: 'sevenths', label: 'セブンス' },
  { value: '9', label: '9 度' },
  { value: '9-13', label: '9・13 度' },
];

/**
 * Picks the tensions of the open example (#548): the progression and the
 * groove stay, and only the notes added to the chords change, to hear what
 * they do. The current state always shows, so nothing has to be remembered.
 */
export function TensionSelect({ current, busy, error, note, onChange }: Props) {
  return (
    <div className="tension-select">
      <label>
        構成音
        <select
          value={current ?? BY_STYLE}
          disabled={busy}
          onChange={(e) => {
            const chosen = OPTIONS.find((o) => o.value === e.target.value)?.value;
            if (chosen) onChange(chosen === BY_STYLE ? null : chosen);
          }}
        >
          {OPTIONS.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </select>
      </label>
      {error && (
        <span role="alert" className="tension-select__error">
          {error}
        </span>
      )}
      {note && (
        <p role="status" className="tension-select__note">
          {note}
        </p>
      )}
    </div>
  );
}
