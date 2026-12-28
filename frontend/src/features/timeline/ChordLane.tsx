import { memo, useRef } from 'react';
import type { HarmonyEvent } from '@/shared/api/client';
import { harmonySymbol } from '@/shared/lib/notation';
import { CHORD_LANE_HEIGHT, type Layout } from './layout';
import { useFocusFollows } from './useFocusFollows';

type Props = {
  harmony: HarmonyEvent[];
  layout: Layout;
  activeIndex: number;
  selectedIndex: number | null;
  onSelect?: ((index: number) => void) | undefined;
  /** False for a duplicate drawing hidden from assistive tech: clickable, but no tab stop. */
  focusable?: boolean;
  /**
   * Mark the chord the explanation follows with ▶ and the pinned one with ■,
   * so pinning shows without colour (WCAG 1.4.1, BL-185).
   */
  marks?: boolean | undefined;
  /** Ticks per quarter note, to draw where a pushed chord starts to sound. */
  ppq: number;
};

/**
 * How early a pushed chord sounds (BL-085): its notes start before its
 * block, which the analysis keeps on the bar line (domain-model, Push).
 */
/**
 * What the grey tab says to those who do not see it (ui-review): the name
 * starts with the visible text (WCAG 2.5.3) and adds how early the chord
 * comes in, in the words of the explanation.
 */
function pushName(h: HarmonyEvent): string {
  if (h.push === 'eighth') return '、8 分音符ひとつ早く入る（アンティシペーション）';
  if (h.push === 'sixteenth') return '、16 分音符ひとつ早く入る（アンティシペーション）';
  return '';
}

function pushTicks(h: HarmonyEvent, ppq: number): number {
  if (h.push === 'eighth') return ppq / 2;
  if (h.push === 'sixteenth') return ppq / 4;
  return 0;
}

/**
 * One clickable block per harmony event, with roman numeral and chord
 * symbol. Drawn again when the sounding chord changes, not on every move of
 * the playhead (#500). One tab stop for the whole lane, as the APG's
 * listbox (#500): the pinned chord, else the sounding one, else the first.
 * Inside, ← → (useChordKeys) and Home / End move the pin, and the focus
 * goes with it.
 */
export const ChordLane = memo(function ChordLane({
  harmony,
  layout,
  activeIndex,
  selectedIndex,
  onSelect,
  focusable = true,
  marks = false,
  ppq,
}: Props) {
  const lane = useRef<SVGGElement>(null);
  useFocusFollows(lane, selectedIndex);
  const stop = selectedIndex ?? (activeIndex >= 0 ? activeIndex : 0);
  const tabbable = onSelect !== undefined && focusable;
  return (
    <g
      ref={lane}
      aria-label="コード"
      role="listbox"
      transform={`translate(0 ${String(layout.chordTop)})`}
    >
      {harmony.map((h, i) => {
        const active = i === activeIndex;
        const selected = i === selectedIndex;
        const x = layout.x(h.start);
        const width = layout.x(h.duration) - layout.labelWidth;
        const mark = selected ? '■' : active && selectedIndex === null ? '▶' : null;
        const early = pushTicks(h, ppq);
        return (
          <g
            key={i}
            role="option"
            aria-label={`${h.romanNumeral} ${harmonySymbol(h)}${pushName(h)}`}
            aria-current={active ? 'true' : undefined}
            aria-selected={selected}
            className={`timeline__chord${active ? ' is-active' : ''}${selected ? ' is-selected' : ''}`}
            onClick={() => onSelect?.(i)}
            tabIndex={tabbable ? (i === stop ? 0 : -1) : undefined}
            onKeyDown={(e) => {
              const to =
                e.key === 'Enter' || e.key === ' '
                  ? i
                  : e.key === 'Home'
                    ? 0
                    : e.key === 'End'
                      ? harmony.length - 1
                      : null;
              if (to === null) return;
              e.preventDefault(); // Space would also scroll the page
              onSelect?.(to);
            }}
          >
            <rect x={x} y={2} width={width} height={CHORD_LANE_HEIGHT - 4} rx={4} />
            {/* A pushed chord sounds before its block (#385): a tab from where
                its notes start to the block, so the early notes have a chord. */}
            {early > 0 && (
              <rect
                className="timeline__push"
                x={layout.x(h.start - early)}
                y={CHORD_LANE_HEIGHT - 10}
                width={x - layout.x(h.start - early)}
                height={6}
                aria-hidden="true"
              />
            )}
            {/* One text with a space between the lines, so the visible text
                reads "V7 B7" like the option's name (WCAG 2.5.3, BL-162). */}
            <text>
              <tspan x={x + 6} y={18} className="timeline__numeral">
                {h.romanNumeral}
              </tspan>{' '}
              <tspan x={x + 6} y={36} className="timeline__symbol">
                {harmonySymbol(h)}
              </tspan>
            </text>
            {marks && mark && (
              <text
                x={x + width - 6}
                y={18}
                textAnchor="end"
                className="timeline__mark"
                aria-hidden="true"
              >
                {mark}
              </text>
            )}
          </g>
        );
      })}
    </g>
  );
});
