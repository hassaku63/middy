import { act, render, renderHook, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Timeline } from '@/shared/api/client';
import { TensionSelect } from './TensionSelect';
import { tonesNote } from './tensionNote';
import { useTensionChange } from './useTensionChange';

const timeline: Timeline = {
  ppq: 480,
  tempoBpm: 90,
  timeSignature: { numerator: 4, denominator: 4 },
  key: { tonic: 0, mode: 'major' },
  tracks: [],
  harmony: [
    { start: 0, duration: 1920, chord: { root: 0, quality: 'maj7' }, romanNumeral: 'Imaj7' },
  ],
};

const json = (status: number, body: unknown) => new Response(JSON.stringify(body), { status });

const restacked: Timeline = {
  ...timeline,
  stack: 'sevenths',
  harmony: [{ ...timeline.harmony[0]!, written: 'I' }],
};

describe('tonesNote (#548, ADR-0080)', () => {
  it("says what was added in the engine's words", () => {
    const rhythm = { tensions: { id: '9' as const, explanation: '七の和音に 9 度を足した。' } };
    expect(tonesNote('9', { ...timeline, rhythm })).toBe('七の和音に 9 度を足した。');
    expect(tonesNote('9', { ...restacked, rhythm })).toBe(
      '7 度の音を足して、七の和音（セブンスコード）にした。七の和音に 9 度を足した。',
    );
  });

  it('says so when no chord changes, rather than look like a failure', () => {
    const none = { tensions: { id: '9-13' as const } };
    expect(tonesNote('9-13', { ...timeline, rhythm: none })).toMatch(/付くコードがありません/);
    expect(tonesNote('triads', timeline)).toMatch(/外せるコードがありません/);
    expect(tonesNote('sevenths', timeline)).toMatch(/足せるコードがありません/);
  });

  it('says whether the seventh came or went', () => {
    expect(tonesNote('triads', { ...restacked, stack: 'triads' })).toMatch(/外して、三和音で/);
    expect(tonesNote('sevenths', restacked)).toMatch(/足して、七の和音/);
  });

  it("says what the style's rule did when the proposal is back", () => {
    const jazz = { style: { id: 'jazz', name: 'ジャズ', tensions: 'ジャズは 9 度を足す。' } };
    expect(tonesNote(null, { ...timeline, rhythm: jazz })).toBe('ジャズは 9 度を足す。');
    expect(tonesNote(null, timeline)).toMatch(/提案どおり/);
  });
});

describe('useTensionChange (#548)', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('asks the engine for the same example with the tensions, and says what they did', async () => {
    const next: Timeline = {
      ...timeline,
      rhythm: { tensions: { id: '9', explanation: '足した。' } },
    };
    const fetch = vi.fn().mockResolvedValue(json(200, { timeline: next }));
    vi.stubGlobal('fetch', fetch);
    const { result } = renderHook(() => useTensionChange());
    let got: Timeline | null = null;
    await act(async () => {
      got = await result.current.change(timeline, '9');
    });
    expect(got).toEqual(next);
    expect(result.current.note).toBe('足した。');
    expect(result.current.busy).toBe(false);
    const sent = JSON.parse((fetch.mock.calls[0]?.[1] as RequestInit).body as string) as unknown;
    expect(sent).toMatchObject({
      stack: 'sevenths',
      tensions: '9',
      progression: [{ numeral: 'Imaj7', beats: 4 }],
    });
  });

  it('turns an API failure into the error state, and forgets it on clear', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(json(500, { code: 'x', detail: 'x' })));
    const { result } = renderHook(() => useTensionChange());
    let got: Timeline | null = timeline;
    await act(async () => {
      got = await result.current.change(timeline, 'triads');
    });
    expect(got).toBeNull();
    expect(result.current.error).toBe('構成音を変えられませんでした');
    expect(result.current.note).toBeNull();
    act(() => result.current.clear());
    expect(result.current.error).toBeNull();
  });
});

describe('TensionSelect (#548)', () => {
  it('shows おまかせ when the example plays what was proposed, and hands a choice on', async () => {
    const onChange = vi.fn();
    render(
      <TensionSelect
        current={undefined}
        busy={false}
        error={null}
        note={null}
        onChange={onChange}
      />,
    );
    const select = screen.getByLabelText('構成音');
    expect(select).toHaveValue('style');
    await userEvent.selectOptions(select, '三和音');
    expect(onChange).toHaveBeenLastCalledWith('triads');
    await userEvent.selectOptions(select, 'セブンス');
    expect(onChange).toHaveBeenLastCalledWith('sevenths');
    await userEvent.selectOptions(select, '9・13 度');
    expect(onChange).toHaveBeenLastCalledWith('9-13');
  });

  it('shows the rung the example is on, and hands the proposal back', async () => {
    const onChange = vi.fn();
    render(
      <TensionSelect current="9" busy={false} error={null} note="足した。" onChange={onChange} />,
    );
    const select = screen.getByLabelText('構成音');
    expect(select).toHaveValue('9');
    expect(screen.getByRole('status')).toHaveTextContent('足した。');
    await userEvent.selectOptions(select, 'おまかせ');
    expect(onChange).toHaveBeenLastCalledWith(null);
  });

  it('waits while a change is on its way, and shows a failure', () => {
    render(
      <TensionSelect
        current="triads"
        busy
        error="構成音を変えられませんでした"
        note={null}
        onChange={vi.fn()}
      />,
    );
    expect(screen.getByLabelText('構成音')).toBeDisabled();
    expect(screen.getByRole('alert')).toHaveTextContent('変えられませんでした');
  });
});
