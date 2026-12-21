import type { Tensions } from '@/shared/lib/rebuildRequest';
import './TensionSelect.css';

type Props = {
  /** The tensions the open example asks for; undefined when the style's rule decides. */
  current: Tensions | undefined;
  busy: boolean;
  error: string | null;
  note: string | null;
  /** null hands the choice back to the style's rule. */
  onChange: (tensions: Tensions | null) => void;
};

/** The style's rule, as a value of the select. */
const BY_STYLE = 'style';

const OPTIONS: { value: Tensions | typeof BY_STYLE; label: string }[] = [
  { value: BY_STYLE, label: 'おまかせ' },
  { value: 'none', label: 'なし' },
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
        テンション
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
