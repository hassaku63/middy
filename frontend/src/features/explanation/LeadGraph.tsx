import { useEffect, useMemo, useRef } from 'react';
import type { HarmonyEvent } from '@/shared/api/client';
import { harmonySymbol } from '@/shared/lib/notation';
import { COLUMN, layoutLeadGraph } from './leadGraph';
import './LeadGraph.css';

type Props = {
  harmony: HarmonyEvent[];
  /** The chord the explanation is on; -1 for none. */
  current: number;
};

/**
 * The picture of the lines below it (#548, ADR-0079): the chords side by
 * side, each tone at its height, and a line along each voice. A level line
 * is a tone that stays, a slanted one a step, a dashed one a leap; a tone
 * with no line to it enters, one with none from it leaves. The kinds differ
 * by weight and dashes, not by colour (WCAG 1.4.1). A picture only: the
 * list says the same in words, so assistive tech gets the list.
 */
export function LeadGraph({ harmony, current }: Props) {
  const graph = useMemo(() => layoutLeadGraph(harmony), [harmony]);
  const box = useRef<HTMLDivElement>(null);
  // Where the picture is wider than its box, the chord being explained is
  // brought to the middle, as the timeline follows the playhead. Only the
  // box scrolls, never the page.
  useEffect(() => {
    const el = box.current;
    const column = graph?.columns[current];
    if (!el || !column || el.scrollWidth <= el.clientWidth) return;
    el.scrollLeft = column.x - el.clientWidth / 2;
  }, [graph, current]);
  if (!graph) return null;
  return (
    // Wider than a phone with more than four chords: it scrolls sideways,
    // and the keyboard can reach it to scroll (WCAG 2.1.1).
    <div
      ref={box}
      className="lead-graph"
      role="img"
      aria-label="コードごとのボイスリーディングの図。内容は下の文と同じ。"
      tabIndex={0}
    >
      <svg
        width={graph.width}
        height={graph.height}
        viewBox={`0 0 ${graph.width} ${graph.height}`}
        aria-hidden="true"
      >
        {graph.columns.map((c) => (
          <g key={c.index} className={c.index === current ? 'is-current' : undefined}>
            {c.index === current && (
              <rect
                data-testid="lead-current"
                className="lead-graph__current"
                x={c.x - COLUMN / 2 + 2}
                y={2}
                width={COLUMN - 4}
                height={graph.height - 4}
                rx={6}
              />
            )}
            <text className="lead-graph__chord" x={c.x} y={16} textAnchor="middle">
              {symbolOf(harmony, c.index)}
            </text>
            {c.tones.map((t) => (
              <text
                key={t.pitch}
                className="lead-graph__tone"
                x={c.x}
                y={t.y}
                textAnchor="middle"
                dominantBaseline="central"
              >
                {t.name}
              </text>
            ))}
          </g>
        ))}
        {graph.lines.map((l, i) => (
          <line
            key={i}
            data-testid="lead-line"
            data-kind={l.kind}
            className={`lead-graph__line is-${l.kind}`}
            x1={l.x1}
            y1={l.y1}
            x2={l.x2}
            y2={l.y2}
          />
        ))}
      </svg>
    </div>
  );
}

function symbolOf(harmony: HarmonyEvent[], index: number): string {
  const h = harmony[index];
  return h ? harmonySymbol(h) : '';
}
