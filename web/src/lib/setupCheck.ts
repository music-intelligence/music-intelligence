// Setup check (spec: listening arena, setup check): the sounds it plays, made in
// the browser with Web Audio, and the check this browser remembers. The API
// scores the trials (api/internal/server/setup.go); this file only plays them.

export type Device = 'wired' | 'wireless' | 'builtin' | 'speakers' | 'other';

export const DEVICES: { value: Device; label: string; hint: string }[] = [
	{ value: 'wired', label: 'Wired headphones', hint: 'Over-ear, on-ear or earbuds on a cable' },
	{ value: 'wireless', label: 'Bluetooth headphones or earbuds', hint: 'AirPods and other wireless ones' },
	{ value: 'builtin', label: 'Built-in speakers', hint: 'Your phone, tablet or laptop' },
	{ value: 'speakers', label: 'External speakers', hint: 'Monitors, a hi-fi or desk speakers' },
	{ value: 'other', label: 'Something else', hint: 'A car, a TV or a mix of these' }
];

/** What the API saved: kept in this browser, sent with every vote for 30 days. */
export interface SetupCheck {
	id: string;
	createdAt: string;
	device: Device;
	stereo: boolean;
	headphones: boolean;
	compression: boolean;
	bass: boolean | null;
	scores: Record<string, [number, number]>;
}

const KEY = 'mib.setupCheck';
const TTL_MS = 30 * 24 * 3600 * 1000;

/** This browser's check for this judge, unless it is older than 30 days. */
export function loadSetupCheck(username: string | undefined): SetupCheck | null {
	if (!username || typeof localStorage === 'undefined') return null;
	try {
		const saved = JSON.parse(localStorage.getItem(KEY) ?? 'null') as (SetupCheck & { username: string }) | null;
		if (!saved || saved.username !== username || Date.now() - Date.parse(saved.createdAt) > TTL_MS) return null;
		return saved;
	} catch {
		return null;
	}
}

export function saveSetupCheck(username: string, c: SetupCheck) {
	localStorage.setItem(KEY, JSON.stringify({ ...c, username }));
}

const SHORT: Record<Device, string> = {
	wired: 'Wired headphones',
	wireless: 'Bluetooth headphones',
	builtin: 'Built-in speakers',
	speakers: 'External speakers',
	other: 'Other setup'
};

/** A short summary of a check: "Wired headphones · stereo · hears compression". */
export function setupSummary(c: SetupCheck): string {
	return [SHORT[c.device] ?? 'Your setup', c.stereo ? 'stereo' : 'stereo unclear', c.compression ? 'hears compression' : 'compression not heard'].join(' · ');
}

// --- Sounds -----------------------------------------------------------------

let ctx: AudioContext | null = null;

/** One shared context, made on the first click (browsers need a gesture). */
export function audio(): AudioContext {
	if (!ctx) ctx = new AudioContext();
	if (ctx.state === 'suspended') void ctx.resume();
	return ctx;
}

const db = (x: number) => 10 ** (x / 20);

/** A buffer of `seconds` with fades, from a per-sample function of (time, channel). */
function render(seconds: number, fill: (t: number, ch: number) => number): AudioBuffer {
	const c = audio();
	const n = Math.round(seconds * c.sampleRate);
	const buf = c.createBuffer(2, n, c.sampleRate);
	const fade = Math.round(0.02 * c.sampleRate);
	for (let ch = 0; ch < 2; ch++) {
		const d = buf.getChannelData(ch);
		for (let i = 0; i < n; i++) {
			const env = Math.min(1, i / fade, (n - 1 - i) / fade);
			d[i] = fill(i / c.sampleRate, ch) * env;
		}
	}
	return buf;
}

let playing: AudioBufferSourceNode | null = null;

// Every source this module starts, trial sounds and music loops alike, so that
// leaving a step or the page can silence all of them, whoever started them.
const live = new Set<AudioBufferSourceNode>();
function track(src: AudioBufferSourceNode): AudioBufferSourceNode {
	live.add(src);
	src.addEventListener('ended', () => live.delete(src));
	return src;
}

/** Stop every sound this module started. */
export function stopAll() {
	for (const s of live) {
		try {
			s.stop();
		} catch {
			/* not started yet or already stopped */
		}
	}
	live.clear();
	playing = null;
}

/** Leaving the page: stop everything and pause the audio context (the next sound resumes it). */
export function release() {
	stopAll();
	if (ctx?.state === 'running') void ctx.suspend();
}

/** Play a buffer, stopping whatever this module played before; resolves when it ends. */
export function play(buf: AudioBuffer): Promise<void> {
	stop();
	const c = audio();
	const src = track(c.createBufferSource());
	src.buffer = buf;
	src.connect(c.destination);
	playing = src;
	return new Promise((done) => {
		src.onended = () => {
			if (playing === src) playing = null;
			done();
		};
		src.start();
	});
}

export function stop() {
	try {
		playing?.stop();
	} catch {
		/* already stopped */
	}
	playing = null;
}

/** Stereo trial: three rising notes in one ear only. */
export function sideCue(side: 'left' | 'right'): AudioBuffer {
	const want = side === 'left' ? 0 : 1;
	const notes = [523.25, 659.25, 783.99];
	return render(1.2, (t, ch) => {
		if (ch !== want) return 0;
		const k = Math.min(2, Math.floor(t / 0.4));
		const local = t - k * 0.4;
		const env = Math.min(1, local / 0.01) * Math.exp(-local * 5);
		const f = notes[k];
		return db(-18) * env * (Math.sin(2 * Math.PI * f * t) + 0.3 * Math.sin(4 * Math.PI * f * t));
	});
}

/** Bass trial: a 50 Hz tone, or silence, for 1.5 s. */
export function bassTone(on: boolean): AudioBuffer {
	return render(1.5, (t) => (on ? db(-14) * Math.sin(2 * Math.PI * 50 * t) : 0));
}

// In-place radix-2 FFT (inverse when inv), on separate real and imaginary arrays.
function fft(re: Float64Array, im: Float64Array, inv: boolean) {
	const n = re.length;
	for (let i = 1, j = 0; i < n; i++) {
		let bit = n >> 1;
		for (; j & bit; bit >>= 1) j ^= bit;
		j ^= bit;
		if (i < j) {
			[re[i], re[j]] = [re[j], re[i]];
			[im[i], im[j]] = [im[j], im[i]];
		}
	}
	for (let len = 2; len <= n; len <<= 1) {
		const ang = ((inv ? 2 : -2) * Math.PI) / len;
		const wr = Math.cos(ang);
		const wi = Math.sin(ang);
		for (let i = 0; i < n; i += len) {
			let cr = 1;
			let ci = 0;
			for (let k = 0; k < len / 2; k++) {
				const a = i + k;
				const b = a + len / 2;
				const xr = re[b] * cr - im[b] * ci;
				const xi = re[b] * ci + im[b] * cr;
				re[b] = re[a] - xr;
				im[b] = im[a] - xi;
				re[a] += xr;
				im[a] += xi;
				const t = cr * wr - ci * wi;
				ci = cr * wi + ci * wr;
				cr = t;
			}
		}
	}
}

function gauss() {
	return Math.sqrt(-2 * Math.log(1 - Math.random())) * Math.cos(2 * Math.PI * Math.random());
}

/**
 * Headphone test (Huggins pitch; Milne et al. 2021, Behavior Research Methods):
 * three 1-second white noises with half-second gaps. In the target one, the
 * right ear's noise is phase-inverted in a narrow band around 600 Hz: through
 * headphones that sounds like a faint tone inside the noise, over speakers the
 * ears hear both channels mixed and the tone disappears.
 */
export function hugginsTrial(target: 1 | 2 | 3): AudioBuffer {
	const c = audio();
	const sr = c.sampleRate;
	const N = 1 << 16;
	const seg = Math.round(1.0 * sr);
	const gap = Math.round(0.5 * sr);
	const buf = c.createBuffer(2, seg * 3 + gap * 2, sr);
	const L = buf.getChannelData(0);
	const R = buf.getChannelData(1);
	const lo = Math.round(((600 * 0.94) / sr) * N);
	const hi = Math.round(((600 * 1.06) / sr) * N);
	const fade = Math.round(0.02 * sr);
	for (let k = 1; k <= 3; k++) {
		const re = new Float64Array(N);
		const im = new Float64Array(N);
		for (let i = 1; i < N / 2; i++) {
			re[i] = gauss();
			im[i] = gauss();
			re[N - i] = re[i];
			im[N - i] = -im[i];
		}
		const rRe = re.slice();
		const rIm = im.slice();
		if (k === target) {
			for (let i = lo; i <= hi; i++) {
				rRe[i] = -rRe[i];
				rIm[i] = -rIm[i];
				rRe[N - i] = -rRe[N - i];
				rIm[N - i] = -rIm[N - i];
			}
		}
		fft(re, im, true);
		fft(rRe, rIm, true);
		let sum = 0;
		for (let i = 0; i < seg; i++) sum += re[i] * re[i];
		const scale = db(-24) / Math.sqrt(sum / seg);
		const at = (k - 1) * (seg + gap);
		for (let i = 0; i < seg; i++) {
			const env = Math.min(1, i / fade, (seg - 1 - i) / fade);
			L[at + i] = re[i] * scale * env;
			R[at + i] = rRe[i] * scale * env;
		}
	}
	return buf;
}

// --- Compression clips -------------------------------------------------------

export const CLIPS = ['groove', 'baroque', 'acoustic'] as const;
export type Clip = (typeof CLIPS)[number];

/** Each clip lossless and after a 64 kbps MP3, both FLAC (cli/remote/setup_check_clips.py). */
export async function loadClips(): Promise<Record<Clip, { ref: AudioBuffer; low: AudioBuffer }>> {
	const c = audio();
	const get = async (path: string) => c.decodeAudioData(await (await fetch(path)).arrayBuffer());
	const out = {} as Record<Clip, { ref: AudioBuffer; low: AudioBuffer }>;
	await Promise.all(
		CLIPS.map(async (name) => {
			const [ref, low] = await Promise.all([get(`/setup-check/${name}-ref.flac`), get(`/setup-check/${name}-64k.flac`)]);
			out[name] = { ref, low };
		})
	);
	return out;
}

/**
 * Two versions of one clip playing in sync and looping; `show` switches which
 * one is heard instantly, at the same point, so only the sound differs.
 */
export class Switcher {
	private srcs: AudioBufferSourceNode[] = [];
	private gains: GainNode[] = [];
	private startedAt = 0;
	current: 'a' | 'b' | null = null;

	constructor(
		private a: AudioBuffer,
		private b: AudioBuffer
	) {}

	show(side: 'a' | 'b') {
		const c = audio();
		if (!this.srcs.length) {
			stop();
			const at = c.currentTime + 0.05;
			this.startedAt = at;
			for (const buf of [this.a, this.b]) {
				const src = track(c.createBufferSource());
				src.buffer = buf;
				src.loop = true;
				const g = c.createGain();
				g.gain.value = 0;
				src.connect(g).connect(c.destination);
				src.start(at);
				this.srcs.push(src);
				this.gains.push(g);
			}
		}
		const t = c.currentTime;
		this.gains.forEach((g, i) => {
			g.gain.cancelScheduledValues(t);
			g.gain.setTargetAtTime((side === 'a') === (i === 0) ? 1 : 0, t, 0.004);
		});
		this.current = side;
	}

	/** Where the loop is now, 0–1 (the same point in A and B). */
	position(): number {
		if (!this.srcs.length) return 0;
		const t = audio().currentTime - this.startedAt;
		return t <= 0 ? 0 : (t / this.a.duration) % 1;
	}

	stop() {
		for (const s of this.srcs) {
			try {
				s.stop();
			} catch {
				/* not started */
			}
		}
		this.srcs = [];
		this.gains = [];
		this.current = null;
	}
}
