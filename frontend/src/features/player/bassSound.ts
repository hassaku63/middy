import { useCallback, useState } from 'react';

const KEY = 'middy.deepBass';

// The choice for this visit, for a browser that blocks storage.
let chosen: boolean | null = null;

/**
 * Whether the bass line is played with the deep bass (ADR-0086). Off by
 * default; the choice is remembered in this browser.
 */
export function deepBass(): boolean {
  if (chosen !== null) return chosen;
  try {
    return window.localStorage.getItem(KEY) === 'on';
  } catch {
    return false; // storage blocked: the default
  }
}

export function useDeepBass() {
  const [on, setOn] = useState(deepBass);
  const choose = useCallback((next: boolean) => {
    chosen = next;
    setOn(next);
    try {
      window.localStorage.setItem(KEY, next ? 'on' : 'off');
    } catch {
      // storage blocked: the choice lasts for this visit
    }
  }, []);
  return { on, choose };
}
