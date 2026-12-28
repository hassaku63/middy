import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it } from 'vitest';
import type { Timeline } from '@/shared/api/client';
import { BassSelect } from './BassSelect';
import { deepBass } from './bassSound';

const timeline = (bass: boolean) =>
  ({
    tracks: [{ notes: [{ pitch: 40, velocity: 80, start: 0, duration: 480, bass }] }],
  }) as unknown as Timeline;

describe('BassSelect', () => {
  afterEach(() => window.localStorage.clear());

  it('starts at the standard sound and remembers the choice', async () => {
    render(<BassSelect timeline={timeline(true)} />);
    const select = screen.getByRole('combobox', { name: 'ベースの音色' });
    expect(select).toHaveDisplayValue('標準');
    expect(deepBass()).toBe(false);
    await userEvent.selectOptions(select, '太め');
    expect(select).toHaveDisplayValue('太め');
    expect(deepBass()).toBe(true);
    expect(window.localStorage.getItem('middy.deepBass')).toBe('on');
  });

  it('is not shown for an example without a bass line', () => {
    render(<BassSelect timeline={timeline(false)} />);
    expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
  });
});
