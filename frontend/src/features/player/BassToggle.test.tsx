import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it } from 'vitest';
import type { Timeline } from '@/shared/api/client';
import { BassToggle } from './BassToggle';
import { deepBass } from './bassSound';

const timeline = (bass: boolean) =>
  ({
    tracks: [{ notes: [{ pitch: 40, velocity: 80, start: 0, duration: 480, bass }] }],
  }) as unknown as Timeline;

describe('BassToggle', () => {
  afterEach(() => window.localStorage.clear());

  it('is off by default and remembers the choice', async () => {
    render(<BassToggle timeline={timeline(true)} />);
    const box = screen.getByRole('checkbox', { name: '太いベース' });
    expect(box).not.toBeChecked();
    expect(deepBass()).toBe(false);
    await userEvent.click(box);
    expect(box).toBeChecked();
    expect(deepBass()).toBe(true);
    expect(window.localStorage.getItem('middy.deepBass')).toBe('on');
  });

  it('is not shown for an example without a bass line', () => {
    render(<BassToggle timeline={timeline(false)} />);
    expect(screen.queryByRole('checkbox')).not.toBeInTheDocument();
  });
});
