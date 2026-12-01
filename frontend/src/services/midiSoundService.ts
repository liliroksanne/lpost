// Web Audio API MIDI-style synthesizer producing tactile, musical UX feedback tones with zero external assets.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01

export type MidiCue = 'click' | 'toggle' | 'send' | 'success' | 'error' | 'drop' | 'save' | 'delete';

interface MidiStep {
  note: number;
  offsetSec: number;
  durationSec: number;
  wave: OscillatorType;
  gain: number;
}

const CUE_PATTERNS: Record<MidiCue, MidiStep[]> = {
  click: [{ note: 76, offsetSec: 0, durationSec: 0.045, wave: 'triangle', gain: 0.06 }],
  toggle: [
    { note: 69, offsetSec: 0, durationSec: 0.04, wave: 'triangle', gain: 0.055 },
    { note: 76, offsetSec: 0.04, durationSec: 0.055, wave: 'triangle', gain: 0.065 },
  ],
  send: [
    { note: 64, offsetSec: 0, durationSec: 0.055, wave: 'triangle', gain: 0.06 },
    { note: 71, offsetSec: 0.05, durationSec: 0.055, wave: 'triangle', gain: 0.065 },
    { note: 76, offsetSec: 0.1, durationSec: 0.09, wave: 'sine', gain: 0.07 },
  ],
  success: [
    { note: 72, offsetSec: 0, durationSec: 0.08, wave: 'triangle', gain: 0.065 },
    { note: 76, offsetSec: 0.065, durationSec: 0.08, wave: 'triangle', gain: 0.07 },
    { note: 79, offsetSec: 0.13, durationSec: 0.1, wave: 'sine', gain: 0.075 },
    { note: 84, offsetSec: 0.19, durationSec: 0.16, wave: 'sine', gain: 0.08 },
  ],
  error: [
    { note: 64, offsetSec: 0, durationSec: 0.11, wave: 'sawtooth', gain: 0.045 },
    { note: 60, offsetSec: 0.1, durationSec: 0.18, wave: 'triangle', gain: 0.07 },
  ],
  drop: [
    { note: 67, offsetSec: 0, durationSec: 0.04, wave: 'triangle', gain: 0.06 },
    { note: 79, offsetSec: 0.035, durationSec: 0.07, wave: 'sine', gain: 0.07 },
  ],
  save: [
    { note: 74, offsetSec: 0, durationSec: 0.05, wave: 'sine', gain: 0.055 },
    { note: 81, offsetSec: 0.05, durationSec: 0.09, wave: 'sine', gain: 0.065 },
  ],
  delete: [
    { note: 57, offsetSec: 0, durationSec: 0.07, wave: 'triangle', gain: 0.06 },
    { note: 52, offsetSec: 0.065, durationSec: 0.12, wave: 'triangle', gain: 0.06 },
  ],
};

let audioCtx: AudioContext | null = null;
let enabled = true;

// midiNoteToFreq converts a standard MIDI note number (69 = A4 = 440Hz) to frequency in Hz.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function midiNoteToFreq(note: number): number {
  return 440 * Math.pow(2, (note - 69) / 12);
}

// getAudioContext lazily initializes and resumes a shared Web Audio context.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
function getAudioContext(): AudioContext | null {
  if (typeof window === 'undefined') return null;
  const Ctor = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
  if (!Ctor) return null;
  if (!audioCtx) {
    audioCtx = new Ctor();
  }
  if (audioCtx.state === 'suspended') {
    void audioCtx.resume().catch(() => {});
  }
  return audioCtx;
}

// midiSound provides lightweight MIDI UX feedback audio controls across the workspace.
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01
export const midiSound = {
  isEnabled(): boolean {
    return enabled;
  },

  setEnabled(value: boolean): void {
    enabled = value;
  },

  play(cue: MidiCue): void {
    if (!enabled) return;
    const ctx = getAudioContext();
    if (!ctx) return;

    const steps = CUE_PATTERNS[cue];
    if (!steps) return;

    const base = ctx.currentTime + 0.005;
    for (const step of steps) {
      try {
        const osc = ctx.createOscillator();
        const gainNode = ctx.createGain();
        osc.type = step.wave;
        osc.frequency.setValueAtTime(midiNoteToFreq(step.note), base + step.offsetSec);

        const start = base + step.offsetSec;
        const end = start + step.durationSec;
        // Soft attack and exponential release prevent speaker clicks.
        gainNode.gain.setValueAtTime(0.0001, start);
        gainNode.gain.linearRampToValueAtTime(step.gain, start + 0.008);
        gainNode.gain.exponentialRampToValueAtTime(0.0001, end);

        osc.connect(gainNode);
        gainNode.connect(ctx.destination);
        osc.start(start);
        osc.stop(end + 0.01);
      } catch {
        // Never interrupt UX flow if audio hardware is unavailable.
      }
    }
  },
};
