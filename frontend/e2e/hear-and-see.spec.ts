import { expect, test } from '@playwright/test';
import { openExample } from './helpers';

/**
 * The foundation under every example (vision.md S1): hear it, watch the
 * chord and notes light up, read why it works, take the MIDI home. Runs
 * against the real server with the fake LLM, so it also proves the
 * single-binary serving, the API contract and the PWA shell.
 */
test('play an example, follow it, pin a chord, download', async ({ page }) => {
  await page.goto('/');

  // 窓辺の雨: A minor, i - VI - III - VII, 72 BPM, arpeggio and ballad drums.
  const { result } = await openExample(page, '雨の日曜の午後', '窓辺の雨');
  // Patterns are applied server side: the drum lane appears and the roll holds eighth notes.
  await expect(result.getByTestId('drum-lane')).toBeVisible();
  await expect(result.locator('.timeline__note')).toHaveCount(4 * 8);
  await expect(result.getByRole('listbox', { name: 'コード' }).getByRole('option')).toHaveText([
    /i.*Am/,
    /VI.*F/,
    /III.*C/,
    /VII.*G/,
  ]);
  await expect(
    result.getByRole('region', { name: 'コードの解説' }).getByRole('heading', { level: 2 }),
  ).toContainText('i');

  // Play: at 72 BPM a bar lasts 3.3 s; the panel follows into bar 2.
  await page.getByRole('button', { name: '再生' }).click();
  await expect(page.getByLabel('再生位置')).toHaveText(/^2\./, { timeout: 7_000 });
  await expect(result.locator('[role=option][aria-current=true]')).toHaveAttribute(
    'aria-label',
    'VI F',
  );
  await expect(
    result.getByRole('region', { name: 'コードの解説' }).getByRole('heading', { level: 2 }),
  ).toContainText('VI');
  await page.getByRole('button', { name: '停止', exact: true }).click();
  await expect(page.getByLabel('再生位置')).toHaveText('1.1');

  // 遠い記憶: E minor, ending iiø7 - V7 - i. Pin the dominant by clicking it.
  // The whole card opens it (#313): press the card, not a button in it.
  await page.getByRole('article', { name: '遠い記憶' }).click();
  await result.getByRole('option', { name: 'V7 B7' }).click();
  await expect(
    result.getByRole('region', { name: 'コードの解説' }).getByRole('heading', { level: 2 }),
  ).toContainText('V7');
  // Uppercase V in minor is the harmonic-minor dominant.
  await expect(result.locator('.explanation__text').first()).toContainText('和声的短音階');
  await page.getByRole('button', { name: /固定を解除/ }).click();

  // Download the MIDI file with a descriptive name.
  const [download] = await Promise.all([
    page.waitForEvent('download'),
    page.getByRole('button', { name: 'MIDI 書き出し' }).click(),
  ]);
  expect(download.suggestedFilename()).toMatch(/^middy-E-minor-i-iv-VII-III-VI-.*-V7-i\.mid$/);
  expect(await download.path()).not.toBeNull();
});

test('deep links fall back to the app shell and the service worker installs', async ({ page }) => {
  await page.goto('/some/deep/route');
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('middy');
  // `ready` resolves while the worker may still be "activating"; poll until it settles.
  await expect
    .poll(
      () =>
        page.evaluate(async () => {
          const reg = await navigator.serviceWorker.ready;
          return reg.active?.state ?? 'none';
        }),
      { timeout: 10_000 },
    )
    .toBe('activated');
});

test('change the key of an example: the numerals stay, the chords move (BL-078)', async ({
  page,
}) => {
  await page.goto('/');
  const { result } = await openExample(page, '雨の日曜の午後', '窓辺の雨'); // A minor, arpeggio + ballad
  await result.getByLabel('キー').selectOption('0'); // C minor
  const chords = result.getByRole('listbox', { name: 'コード' }).getByRole('option');
  // Spelled for C minor (three flats), not with sharps.
  await expect(chords).toHaveText([/i.*Cm/, /VI.*Ab/, /III.*Eb/, /VII.*Bb/]);
  // The patterns come along: the drum lane is still there.
  await expect(result.getByTestId('drum-lane')).toBeVisible();
  const [download] = await Promise.all([
    page.waitForEvent('download'),
    page.getByRole('button', { name: 'MIDI 書き出し' }).click(),
  ]);
  expect(download.suggestedFilename()).toBe('middy-C-minor-i-VI-III-VII.mid');
});

test('play the same example in another style: the harmony stays, the groove changes (BL-087)', async ({
  page,
}) => {
  await page.goto('/');
  const { result } = await openExample(page, '雨の日曜の午後', '窓辺の雨'); // A minor, arpeggio + ballad
  const chords = result.getByRole('listbox', { name: 'コード' }).getByRole('option');
  // Named by numeral and chord (the ▶ of the followed chord is no part of it).
  const names = () => chords.evaluateAll((os) => os.map((o) => o.getAttribute('aria-label')));
  const before = await names();
  await result.getByLabel('スタイル').selectOption('jazz');
  await expect(result.getByLabel('スタイル')).toHaveValue('jazz');
  const note = result.getByRole('status').filter({ hasText: '鳴らし直しました' });
  await expect(note).toContainText('ジャズで鳴らし直しました。和声はそのままです。');
  await expect(note).toContainText('伴奏: アルペジオ → 4 ビートのコンピング');
  await expect(note).toContainText('フィール: ストレート → スウィング');
  await expect.poll(names).toEqual(before);
  await expect(result.getByLabel('リズム')).toContainText('スウィング');
});

test('hear the same example as triads, sevenths and with tensions (#548, ADR-0080)', async ({
  page,
}) => {
  await page.goto('/');
  const { result } = await openExample(page, '雨の日曜の午後', '窓辺の雨'); // A minor: i VI III VII
  const chords = result.getByRole('listbox', { name: 'コード' }).getByRole('option');
  const names = () => chords.evaluateAll((os) => os.map((o) => o.getAttribute('aria-label')));
  const tones = result.getByLabel('構成音');
  // The example plays what was proposed, with the style's own tensions.
  await expect(tones).toHaveValue('style');
  // Beside the conversation at 1280 px, the controls stay on one row with play.
  const [play, last] = await Promise.all([
    result.getByRole('button', { name: /再生|一時停止/ }).boundingBox(),
    result.getByRole('button', { name: 'MIDI 書き出し' }).boundingBox(),
  ]);
  if (!play || !last) throw new Error('no toolbar');
  expect(last.y).toBeLessThan(play.y + play.height);
  const proposed = ['i Am', 'VI F', 'III C', 'VII G'];
  await expect.poll(names).toEqual(proposed);

  // Sevenths: each chord takes the key's own seventh, and is explained as what sounds.
  await tones.selectOption('sevenths');
  await expect(tones).toHaveValue('sevenths');
  const note = result.locator('.tension-select').getByRole('status');
  await expect(note).toHaveText('7 度の音を足して、七の和音（セブンスコード）で鳴らしています。');
  const sevenths = ['i7 Am7', 'VImaj7 Fmaj7', 'IIImaj7 Cmaj7', 'VII7 G7'];
  await expect.poll(names).toEqual(sevenths);
  await expect(result.getByLabel('スタイル')).toHaveValue('pop'); // the groove stays

  // Tensions go on top of the sevenths.
  await tones.selectOption('9');
  await expect(note).toContainText('9 度を足して');
  await expect.poll(names).toEqual(sevenths.map((n) => `${n}(9)`));

  // Triads: nothing to take away from this proposal, and it says so.
  await tones.selectOption('triads');
  await expect(note).toHaveText('この例には、7 度の音を外せるコードがありません。');
  await expect.poll(names).toEqual(proposed);

  // Another key keeps the rung, and so does another style (ADR-0082).
  await tones.selectOption('sevenths');
  await expect.poll(names).toEqual(sevenths);
  await result.getByLabel('キー').selectOption({ label: 'C minor' });
  await expect.poll(names).toEqual(['i7 Cm7', 'VImaj7 Abmaj7', 'IIImaj7 Ebmaj7', 'VII7 Bb7']);
  await expect(tones).toHaveValue('sevenths');
  await result.getByLabel('スタイル').selectOption('rock');
  await expect(result.getByLabel('スタイル')).toHaveValue('rock');
  await expect(tones).toHaveValue('sevenths');
  await expect.poll(names).toEqual(['i7 Cm7', 'VImaj7 Abmaj7', 'IIImaj7 Ebmaj7', 'VII7 Bb7']);

  // おまかせ gives the proposal back from any rung.
  await tones.selectOption('9-13');
  await expect(tones).toHaveValue('9-13');
  await tones.selectOption('style');
  await expect(tones).toHaveValue('style');
  await expect.poll(names).toEqual(['i Cm', 'VI Ab', 'III Eb', 'VII Bb']);
});
