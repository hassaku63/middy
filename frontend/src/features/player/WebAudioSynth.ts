import type { Synth } from './TimelinePlayer';
import type { ScheduledNote } from '@/shared/lib/timing';

/** GM percussion channel (0-based). */
export const DRUM_CHANNEL = 9;

/** MIDI note number to frequency in Hz (A4 = 69 = 440 Hz). */
export function midiToHz(pitch: number): number {
  return 440 * 2 ** ((pitch - 69) / 12);
}

/** How the synth voices a GM percussion note. */
export type DrumVoice =
  | { kind: 'kick' }
  | { kind: 'tom'; startHz: number; endHz: number }
  | { kind: 'stick' }
  | { kind: 'snare' }
  | Metal;

/**
 * A hi-hat or a cymbal: filtered noise of some length, with the bell's
 * ping for a ride. Not realistic; enough to tell the lanes apart by ear.
 */
export type Metal = {
  kind: 'hat';
  /** Seconds the noise rings. */
  length: number;
  /** Filter frequency (Hz): high-pass, or band-pass when dark. */
  cutoff: number;
  /** Level against a full-velocity hit. */
  level: number;
  /** A duller, band-passed noise (the foot's closed hi-hat). */
  dark?: boolean;
  /** The pitch (Hz) of a ride's ping under the noise. */
  ping?: number;
};

const CLOSED_HAT: Metal = { kind: 'hat', length: 0.06, cutoff: 7000, level: 0.35 };

/**
 * The metals by GM note (#404 S4): the lanes and the rhythm notes name the
 * crash, the open and the foot's hi-hat and the ride apart, so they sound
 * apart too: the crash rings long, the open hat rings on, the foot's is
 * short and dull, the ride rings with a ping and its bell pings louder.
 */
const METALS: Record<number, Metal> = {
  42: CLOSED_HAT,
  44: { kind: 'hat', length: 0.05, cutoff: 3500, level: 0.25, dark: true },
  46: { kind: 'hat', length: 0.35, cutoff: 6500, level: 0.3 },
  49: { kind: 'hat', length: 1.5, cutoff: 4500, level: 0.4 },
  57: { kind: 'hat', length: 1.5, cutoff: 4500, level: 0.4 },
  51: { kind: 'hat', length: 0.45, cutoff: 8000, level: 0.2, ping: 3200 },
  59: { kind: 'hat', length: 0.45, cutoff: 8000, level: 0.2, ping: 3200 },
  53: { kind: 'hat', length: 0.5, cutoff: 6000, level: 0.15, ping: 2300 },
};

/**
 * The voice for a GM drum note: kicks and toms are pitched membranes (a
 * sine that drops), the side stick a short click, the snare a noise burst
 * with a tone, and the hi-hats and cymbals filtered noise of their own
 * length (METALS; any other note, a closed hi-hat). The toms carry the
 * bodhrán-like pattern, so they must not sound like hats.
 */
export function drumVoice(pitch: number): DrumVoice {
  if (pitch === 35 || pitch === 36) return { kind: 'kick' };
  if (pitch === 37) return { kind: 'stick' };
  if (pitch === 38 || pitch === 40) return { kind: 'snare' };
  // GM toms: 41 low floor .. 50 high tom; higher note, higher drum.
  if ([41, 43, 45, 47, 48, 50].includes(pitch)) {
    const startHz = 80 + (pitch - 41) * 14;
    return { kind: 'tom', startHz, endHz: startHz * 0.6 };
  }
  return METALS[pitch] ?? CLOSED_HAT;
}

/** The instrument families the synth tells apart (BL-110); not a realistic rendering. */
export type InstrumentFamily = 'keys' | 'plucked' | 'organ' | 'strings' | 'flute';

type Wave = { type: OscillatorType; detune: number; level: number };

/** How a family sounds: oscillators, attack (s), the level it decays to, and the decay time (s). */
export type InstrumentVoice = {
  family: InstrumentFamily | 'bass';
  waves: Wave[];
  attack: number;
  sustain: number;
  decay: number;
  /** Low-pass cutoff as a multiple of the note's frequency at the start. */
  brightness: number;
  /** A low-pass fixed in Hz (start, end) instead of one that follows the note. */
  cutoff?: [number, number];
  /** Level against the other voices; 1 when unset. */
  boost?: number;
};

/**
 * The deep bass a listener may choose for the bass line (ADR-0086): the
 * fundamental, a saw so that small speakers carry it, and the octave.
 */
export const DEEP_BASS: InstrumentVoice = {
  family: 'bass',
  waves: [
    { type: 'sine', detune: 0, level: 1 },
    { type: 'sawtooth', detune: 0, level: 0.45 },
    { type: 'triangle', detune: 1200, level: 0.3 },
  ],
  attack: 0.008,
  sustain: 0.5,
  decay: 0.24,
  brightness: 0,
  cutoff: [1200, 350],
  boost: 1.5,
};

const VOICES: Record<InstrumentFamily, Omit<InstrumentVoice, 'family'>> = {
  keys: {
    waves: [
      { type: 'triangle', detune: 0, level: 1 },
      { type: 'sine', detune: 4, level: 0.5 },
    ],
    attack: 0.01,
    sustain: 0.35,
    decay: 0.25,
    brightness: 6,
  },
  plucked: {
    waves: [
      { type: 'sawtooth', detune: 0, level: 0.6 },
      { type: 'triangle', detune: -3, level: 0.6 },
    ],
    attack: 0.005,
    sustain: 0.08,
    decay: 0.45,
    brightness: 8,
  },
  organ: {
    waves: [
      { type: 'square', detune: 0, level: 0.35 },
      { type: 'sine', detune: 1200, level: 0.4 },
    ],
    attack: 0.03,
    sustain: 0.85,
    decay: 0.1,
    brightness: 5,
  },
  strings: {
    waves: [
      { type: 'sawtooth', detune: -6, level: 0.45 },
      { type: 'sawtooth', detune: 6, level: 0.45 },
    ],
    attack: 0.15,
    sustain: 0.8,
    decay: 0.2,
    brightness: 4,
  },
  flute: {
    waves: [
      { type: 'sine', detune: 0, level: 1 },
      { type: 'triangle', detune: 1200, level: 0.15 },
    ],
    attack: 0.06,
    sustain: 0.85,
    decay: 0.1,
    brightness: 3,
  },
};

/** The family of a GM program (0-based): pianos, guitars and the harp, organs, strings, pipes. */
export function instrumentVoice(program: number): InstrumentVoice {
  let family: InstrumentFamily = 'keys';
  if ((program >= 24 && program <= 31) || program === 46 || (program >= 104 && program <= 107)) {
    family = 'plucked';
  } else if (program >= 16 && program <= 23) {
    family = 'organ';
  } else if ((program >= 40 && program <= 45) || (program >= 48 && program <= 51)) {
    family = 'strings';
  } else if (program >= 72 && program <= 79) {
    family = 'flute';
  }
  return { family, ...VOICES[family] };
}

/**
 * When a note's envelope moves (s): the attack, then the decay to the held
 * level, released at the note's end. A note shorter than its decay (a
 * comping stab) is released at its end, not held through the decay; only
 * the attack is never cut short.
 */
export function envelope(
  inst: InstrumentVoice,
  time: number,
  durationSec: number,
  peak: number,
): { held: number; decayEnd: number; release: number; atRelease: number } {
  const release = Math.max(time + durationSec, time + inst.attack);
  const held = Math.max(peak * inst.sustain, 0.0001);
  const decayEnd = Math.min(time + inst.attack + inst.decay, release);
  return {
    held,
    decayEnd,
    release,
    // A note released at the end of its attack never decayed: it releases
    // from the peak, not with a step down to the held level (a click).
    atRelease: decayEnd > time + inst.attack ? held : peak,
  };
}

/**
 * A small subtractive synth: a couple of oscillators through a low-pass
 * filter, shaped per instrument family (instrumentVoice). Good enough to
 * hear a guitar from an organ; sample-based instruments are a backlog
 * idea, not a requirement.
 */
export class WebAudioSynth implements Synth {
  private readonly master: GainNode;
  private active = new Set<{ oscs: OscillatorNode[]; gain: GainNode; start: number }>();

  constructor(
    private readonly ctx: AudioContext,
    /** Whether the listener wants the deep bass; read at each note. */
    private readonly deepBass: () => boolean = () => false,
  ) {
    this.master = ctx.createGain();
    this.master.gain.value = 0.25;
    this.master.connect(ctx.destination);
  }

  play(note: ScheduledNote & { time: number }): void {
    if (note.channel === DRUM_CHANNEL) {
      this.playDrum(note);
      return;
    }
    const { time, durationSec } = note;
    const inst = note.bass && this.deepBass() ? DEEP_BASS : instrumentVoice(note.program);
    const peak = (note.velocity / 127) ** 1.5 * (inst.boost ?? 1);
    const { held, decayEnd, release, atRelease } = envelope(inst, time, durationSec, peak);
    const end = time + durationSec;

    const gain = this.ctx.createGain();
    const filter = this.ctx.createBiquadFilter();
    filter.type = 'lowpass';
    const hz = midiToHz(note.pitch);
    const [from, to] = inst.cutoff ?? [Math.min(8000, hz * inst.brightness), Math.max(200, hz * 2)];
    filter.frequency.setValueAtTime(from, time);
    filter.frequency.exponentialRampToValueAtTime(to, end);

    gain.gain.setValueAtTime(0, time);
    gain.gain.linearRampToValueAtTime(peak, time + inst.attack);
    if (decayEnd > time + inst.attack) gain.gain.exponentialRampToValueAtTime(held, decayEnd);
    gain.gain.setValueAtTime(atRelease, release);
    gain.gain.exponentialRampToValueAtTime(0.0001, release + 0.15);

    const oscs = inst.waves.map(({ type, detune, level }) => {
      const osc = this.ctx.createOscillator();
      osc.type = type;
      osc.frequency.value = midiToHz(note.pitch);
      osc.detune.value = detune;
      const level_ = this.ctx.createGain();
      level_.gain.value = level;
      osc.connect(level_).connect(filter);
      osc.start(time);
      osc.stop(release + 0.2);
      return osc;
    });
    filter.connect(gain).connect(this.master);

    const voice = { oscs, gain, start: time };
    this.active.add(voice);
    oscs[0]?.addEventListener('ended', () => this.active.delete(voice));
  }

  /** GM percussion, voiced by drumVoice. */
  private playDrum(note: ScheduledNote & { time: number }): void {
    const { time } = note;
    const level = (note.velocity / 127) ** 1.2;
    const gain = this.drumGain(time);
    const voice = drumVoice(note.pitch);
    switch (voice.kind) {
      case 'kick':
        this.membrane(gain, time, level, 150, 45, 0.25);
        return;
      case 'tom':
        this.membrane(gain, time, level * 0.9, voice.startHz, voice.endHz, 0.3);
        return;
      case 'stick':
        this.click(gain, time, level);
        return;
      case 'snare':
        this.snare(gain, time, level);
        return;
      case 'hat':
        this.metal(gain, time, level, voice);
    }
  }

  /** A hi-hat or a cymbal (Metal): filtered noise, and a ride's ping. */
  private metal(gain: GainNode, time: number, level: number, m: Metal): void {
    const src = this.ctx.createBufferSource();
    src.buffer = this.noise();
    src.loop = m.length > 0.9; // the buffer is one second of noise
    const filter = this.ctx.createBiquadFilter();
    filter.type = m.dark ? 'bandpass' : 'highpass';
    filter.frequency.value = m.cutoff;
    gain.gain.setValueAtTime(level * m.level, time);
    gain.gain.exponentialRampToValueAtTime(0.0001, time + m.length);
    src.connect(filter).connect(gain);
    src.start(time);
    src.stop(time + m.length + 0.02);
    if (m.ping) {
      const ping = this.ctx.createOscillator();
      const pingGain = this.drumGain(time);
      ping.type = 'sine';
      ping.frequency.setValueAtTime(m.ping, time);
      pingGain.gain.setValueAtTime(level * m.level * 0.8, time);
      pingGain.gain.exponentialRampToValueAtTime(0.0001, time + m.length);
      ping.connect(pingGain);
      ping.start(time);
      ping.stop(time + m.length + 0.02);
    }
  }

  /** A pitched drum head: a sine falling from startHz to endHz. */
  private membrane(
    gain: GainNode,
    time: number,
    level: number,
    startHz: number,
    endHz: number,
    length: number,
  ): void {
    const osc = this.ctx.createOscillator();
    osc.type = 'sine';
    osc.frequency.setValueAtTime(startHz, time);
    osc.frequency.exponentialRampToValueAtTime(endHz, time + length * 0.5);
    gain.gain.setValueAtTime(level, time);
    gain.gain.exponentialRampToValueAtTime(0.0001, time + length);
    osc.connect(gain);
    osc.start(time);
    osc.stop(time + length + 0.05);
  }

  /** A side stick: a very short, woody tone with a touch of noise. */
  private click(gain: GainNode, time: number, level: number): void {
    const osc = this.ctx.createOscillator();
    osc.type = 'triangle';
    osc.frequency.setValueAtTime(1100, time);
    gain.gain.setValueAtTime(level * 0.6, time);
    gain.gain.exponentialRampToValueAtTime(0.0001, time + 0.04);
    osc.connect(gain);
    osc.start(time);
    osc.stop(time + 0.06);
  }

  /** A snare: band-passed noise and a tone. */
  private snare(gain: GainNode, time: number, level: number): void {
    const length = 0.18;
    const src = this.ctx.createBufferSource();
    src.buffer = this.noise();
    const filter = this.ctx.createBiquadFilter();
    filter.type = 'bandpass';
    filter.frequency.value = 1800;
    gain.gain.setValueAtTime(level * 0.8, time);
    gain.gain.exponentialRampToValueAtTime(0.0001, time + length);
    src.connect(filter).connect(gain);
    src.start(time);
    src.stop(time + length + 0.02);
    const tone = this.ctx.createOscillator();
    const toneGain = this.drumGain(time);
    tone.type = 'triangle';
    tone.frequency.setValueAtTime(190, time);
    toneGain.gain.setValueAtTime(level * 0.4, time);
    toneGain.gain.exponentialRampToValueAtTime(0.0001, time + 0.1);
    tone.connect(toneGain);
    tone.start(time);
    tone.stop(time + 0.12);
  }

  /** Drum gains, kept so 停止 can silence hits already scheduled ahead. */
  private drums: { gain: GainNode; time: number }[] = [];

  /** A gain into the master bus for one drum hit, remembered for allOff. */
  private drumGain(time: number): GainNode {
    const gain = this.ctx.createGain();
    gain.connect(this.master);
    const now = this.ctx.currentTime;
    this.drums = this.drums.filter((d) => d.time > now - 1); // forget hits long gone
    this.drums.push({ gain, time });
    return gain;
  }

  private noiseBuffer: AudioBuffer | null = null;

  /** One second of white noise, reused for every hit. */
  private noise(): AudioBuffer {
    if (!this.noiseBuffer) {
      const rate = this.ctx.sampleRate;
      const buf = this.ctx.createBuffer(1, rate, rate);
      const data = buf.getChannelData(0);
      for (let i = 0; i < data.length; i++) data[i] = Math.random() * 2 - 1;
      this.noiseBuffer = buf;
    }
    return this.noiseBuffer;
  }

  allOff(): void {
    const now = this.ctx.currentTime;
    for (const voice of this.active) {
      voice.gain.gain.cancelScheduledValues(now);
      if (voice.start > now) {
        // Scheduled ahead and not yet sounding: its gain is still the
        // node's default 1, so silence it outright instead of ramping.
        voice.gain.gain.setValueAtTime(0, now);
        for (const osc of voice.oscs) osc.stop(now);
        continue;
      }
      voice.gain.gain.setValueAtTime(voice.gain.gain.value, now);
      voice.gain.gain.linearRampToValueAtTime(0, now + 0.03);
      for (const osc of voice.oscs) osc.stop(now + 0.05);
    }
    this.active.clear();
    for (const { gain } of this.drums) {
      gain.gain.cancelScheduledValues(now);
      gain.gain.setValueAtTime(0, now);
    }
    this.drums = [];
  }
}
