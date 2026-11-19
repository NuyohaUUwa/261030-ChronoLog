export type SoundscapeId = 'rain' | 'fire' | 'ocean' | 'cafe';

export interface SoundscapePreset {
  id: SoundscapeId;
  icon: string;
  label: string;
  desc: string;
}

export const SOUNDSCAPE_PRESETS: SoundscapePreset[] = [
  { id: 'rain', icon: '🌧️', label: '江南春雨', desc: '细密雨声伴轻柔檐下滴答' },
  { id: 'fire', icon: '🔥', label: '壁炉篝火', desc: '暖意木柴燃动与轻柔噼啪' },
  { id: 'ocean', icon: '🌊', label: '深夜海浪', desc: '潮汐缓缓涌来又轻柔退去' },
  { id: 'cafe', icon: '☕', label: '咖啡馆微噪', desc: '温和午后室内环境低语声场' },
];

interface ChannelNodes {
  masterGain: GainNode;
  sources: Array<{ stop: () => void; disconnect: () => void }>;
  nodes: AudioNode[];
}

export class AmbientAudioEngine {
  private ctx: AudioContext | null = null;
  private pinkBuffer: AudioBuffer | null = null;
  private brownBuffer: AudioBuffer | null = null;
  private crackleBuffer: AudioBuffer | null = null;
  private channels = new Map<SoundscapeId, ChannelNodes>();

  private ensureContext(): AudioContext | null {
    if (typeof window === 'undefined') return null;
    const AudioCtx = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
    if (!AudioCtx) return null;

    if (!this.ctx || this.ctx.state === 'closed') {
      this.ctx = new AudioCtx();
      this.pinkBuffer = null;
      this.brownBuffer = null;
      this.crackleBuffer = null;
    }
    if (this.ctx.state === 'suspended') {
      void this.ctx.resume().catch(() => {});
    }
    return this.ctx;
  }

  private getPinkBuffer(ctx: AudioContext): AudioBuffer {
    if (this.pinkBuffer) return this.pinkBuffer;
    const length = ctx.sampleRate * 4;
    const buffer = ctx.createBuffer(1, length, ctx.sampleRate);
    const out = buffer.getChannelData(0);
    let b0 = 0;
    let b1 = 0;
    let b2 = 0;
    let b3 = 0;
    let b4 = 0;
    let b5 = 0;
    let b6 = 0;
    for (let i = 0; i < length; i++) {
      const white = Math.random() * 2 - 1;
      b0 = 0.99886 * b0 + white * 0.0555179;
      b1 = 0.99332 * b1 + white * 0.0750759;
      b2 = 0.96900 * b2 + white * 0.1538520;
      b3 = 0.86650 * b3 + white * 0.3104856;
      b4 = 0.55000 * b4 + white * 0.5329522;
      b5 = -0.7616 * b5 - white * 0.0168980;
      out[i] = (b0 + b1 + b2 + b3 + b4 + b5 + b6 + white * 0.5362) * 0.045;
      b6 = white * 0.115926;
    }
    this.pinkBuffer = buffer;
    return buffer;
  }

  private getBrownBuffer(ctx: AudioContext): AudioBuffer {
    if (this.brownBuffer) return this.brownBuffer;
    const length = ctx.sampleRate * 4;
    const buffer = ctx.createBuffer(1, length, ctx.sampleRate);
    const out = buffer.getChannelData(0);
    let lastOut = 0;
    for (let i = 0; i < length; i++) {
      const white = Math.random() * 2 - 1;
      lastOut = (lastOut + 0.02 * white) / 1.02;
      out[i] = lastOut * 2.6;
    }
    this.brownBuffer = buffer;
    return buffer;
  }

  private getCrackleBuffer(ctx: AudioContext): AudioBuffer {
    if (this.crackleBuffer) return this.crackleBuffer;
    const length = ctx.sampleRate * 4;
    const buffer = ctx.createBuffer(1, length, ctx.sampleRate);
    const out = buffer.getChannelData(0);
    let env = 0;
    for (let i = 0; i < length; i++) {
      if (Math.random() < 0.00055) {
        env = 0.4 + Math.random() * 0.6;
      }
      out[i] = env > 0.001 ? (Math.random() * 2 - 1) * env : 0;
      env *= 0.985;
    }
    this.crackleBuffer = buffer;
    return buffer;
  }

  private buildChannel(ctx: AudioContext, id: SoundscapeId, volume: number): ChannelNodes {
    const masterGain = ctx.createGain();
    masterGain.gain.setValueAtTime(Math.max(0, Math.min(1, volume / 100)) * 0.85, ctx.currentTime);
    masterGain.connect(ctx.destination);

    const sources: Array<{ stop: () => void; disconnect: () => void }> = [];
    const nodes: AudioNode[] = [masterGain];

    if (id === 'rain') {
      const rainSrc = ctx.createBufferSource();
      rainSrc.buffer = this.getPinkBuffer(ctx);
      rainSrc.loop = true;

      const bp = ctx.createBiquadFilter();
      bp.type = 'bandpass';
      bp.frequency.value = 1150;
      bp.Q.value = 0.55;

      const high = ctx.createBiquadFilter();
      high.type = 'lowpass';
      high.frequency.value = 3400;

      const rainGain = ctx.createGain();
      rainGain.gain.value = 0.9;

      rainSrc.connect(bp);
      bp.connect(high);
      high.connect(rainGain);
      rainGain.connect(masterGain);
      rainSrc.start();

      const bodySrc = ctx.createBufferSource();
      bodySrc.buffer = this.getBrownBuffer(ctx);
      bodySrc.loop = true;
      const bodyLp = ctx.createBiquadFilter();
      bodyLp.type = 'lowpass';
      bodyLp.frequency.value = 260;
      const bodyGain = ctx.createGain();
      bodyGain.gain.value = 0.35;

      bodySrc.connect(bodyLp);
      bodyLp.connect(bodyGain);
      bodyGain.connect(masterGain);
      bodySrc.start();

      sources.push(rainSrc, bodySrc);
      nodes.push(bp, high, rainGain, bodyLp, bodyGain);
    } else if (id === 'fire') {
      const rumbleSrc = ctx.createBufferSource();
      rumbleSrc.buffer = this.getBrownBuffer(ctx);
      rumbleSrc.loop = true;

      const rumbleLp = ctx.createBiquadFilter();
      rumbleLp.type = 'lowpass';
      rumbleLp.frequency.value = 240;

      const rumbleGain = ctx.createGain();
      rumbleGain.gain.value = 0.75;

      rumbleSrc.connect(rumbleLp);
      rumbleLp.connect(rumbleGain);
      rumbleGain.connect(masterGain);
      rumbleSrc.start();

      const crackleSrc = ctx.createBufferSource();
      crackleSrc.buffer = this.getCrackleBuffer(ctx);
      crackleSrc.loop = true;

      const crackleBp = ctx.createBiquadFilter();
      crackleBp.type = 'bandpass';
      crackleBp.frequency.value = 2300;
      crackleBp.Q.value = 1.2;

      const crackleGain = ctx.createGain();
      crackleGain.gain.value = 0.65;

      crackleSrc.connect(crackleBp);
      crackleBp.connect(crackleGain);
      crackleGain.connect(masterGain);
      crackleSrc.start();

      sources.push(rumbleSrc, crackleSrc);
      nodes.push(rumbleLp, rumbleGain, crackleBp, crackleGain);
    } else if (id === 'ocean') {
      const waveSrc = ctx.createBufferSource();
      waveSrc.buffer = this.getPinkBuffer(ctx);
      waveSrc.loop = true;

      const waveLp = ctx.createBiquadFilter();
      waveLp.type = 'lowpass';
      waveLp.frequency.value = 460;

      const waveGain = ctx.createGain();
      waveGain.gain.value = 0.55;

      const lfo = ctx.createOscillator();
      lfo.type = 'sine';
      lfo.frequency.value = 0.11;

      const filterDepth = ctx.createGain();
      filterDepth.gain.value = 300;

      const ampDepth = ctx.createGain();
      ampDepth.gain.value = 0.35;

      lfo.connect(filterDepth);
      filterDepth.connect(waveLp.frequency);
      lfo.connect(ampDepth);
      ampDepth.connect(waveGain.gain);

      waveSrc.connect(waveLp);
      waveLp.connect(waveGain);
      waveGain.connect(masterGain);

      waveSrc.start();
      lfo.start();

      sources.push(waveSrc, lfo);
      nodes.push(waveLp, waveGain, filterDepth, ampDepth);
    } else {
      const murmurSrc = ctx.createBufferSource();
      murmurSrc.buffer = this.getPinkBuffer(ctx);
      murmurSrc.loop = true;

      const bp = ctx.createBiquadFilter();
      bp.type = 'bandpass';
      bp.frequency.value = 520;
      bp.Q.value = 0.5;

      const lp = ctx.createBiquadFilter();
      lp.type = 'lowpass';
      lp.frequency.value = 1350;

      const murmurGain = ctx.createGain();
      murmurGain.gain.value = 0.72;

      const lfo = ctx.createOscillator();
      lfo.type = 'sine';
      lfo.frequency.value = 0.21;
      const lfoDepth = ctx.createGain();
      lfoDepth.gain.value = 0.12;
      lfo.connect(lfoDepth);
      lfoDepth.connect(murmurGain.gain);

      murmurSrc.connect(bp);
      bp.connect(lp);
      lp.connect(murmurGain);
      murmurGain.connect(masterGain);

      murmurSrc.start();
      lfo.start();

      sources.push(murmurSrc, lfo);
      nodes.push(bp, lp, murmurGain, lfoDepth);
    }

    return { masterGain, sources, nodes };
  }

  setChannelActive(id: SoundscapeId, active: boolean, volume: number) {
    if (!active) {
      this.stopChannel(id);
      return;
    }
    const ctx = this.ensureContext();
    if (!ctx) return;
    if (this.channels.has(id)) {
      this.setChannelVolume(id, volume);
      return;
    }
    const channel = this.buildChannel(ctx, id, volume);
    this.channels.set(id, channel);
  }

  setChannelVolume(id: SoundscapeId, volume: number) {
    const channel = this.channels.get(id);
    if (!channel || !this.ctx || this.ctx.state === 'closed') return;
    const normalized = Math.max(0, Math.min(1, volume / 100)) * 0.85;
    channel.masterGain.gain.setTargetAtTime(normalized, this.ctx.currentTime, 0.05);
  }

  stopChannel(id: SoundscapeId) {
    const channel = this.channels.get(id);
    if (!channel) return;
    for (const src of channel.sources) {
      try {
        src.stop();
      } catch {
        // ignore if already stopped
      }
      try {
        src.disconnect();
      } catch {
        // ignore
      }
    }
    for (const node of channel.nodes) {
      try {
        node.disconnect();
      } catch {
        // ignore
      }
    }
    this.channels.delete(id);
  }

  stopAllChannels() {
    for (const id of Array.from(this.channels.keys())) {
      this.stopChannel(id);
    }
  }

  playCompletionChime() {
    const ctx = this.ensureContext();
    if (!ctx) return;
    const now = ctx.currentTime;
    const freqs = [528, 792];
    freqs.forEach((freq, idx) => {
      const osc = ctx.createOscillator();
      const gain = ctx.createGain();
      osc.type = 'sine';
      osc.frequency.setValueAtTime(freq, now + idx * 0.14);
      gain.gain.setValueAtTime(0.0001, now + idx * 0.14);
      gain.gain.exponentialRampToValueAtTime(0.14, now + idx * 0.14 + 0.04);
      gain.gain.exponentialRampToValueAtTime(0.0001, now + idx * 0.14 + 1.5);
      osc.connect(gain);
      gain.connect(ctx.destination);
      osc.start(now + idx * 0.14);
      osc.stop(now + idx * 0.14 + 1.55);
    });
  }

  async dispose() {
    this.stopAllChannels();
    this.pinkBuffer = null;
    this.brownBuffer = null;
    this.crackleBuffer = null;
    if (this.ctx && this.ctx.state !== 'closed') {
      try {
        await this.ctx.close();
      } catch {
        // ignore close errors
      }
    }
    this.ctx = null;
  }
}
