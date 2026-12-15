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

/** The parts of a check, in the order the page offers them. */
export const PARTS = ['stereo', 'headphones', 'compression', 'bass'] as const;
export type Part = (typeof PARTS)[number];

/** What the API saved: kept in this browser, sent with every vote while it counts. */
export interface SetupCheck {
	id: string;
	createdAt: string;
	/** 30 days after the oldest part; after that votes stop carrying it. */
	validUntil: string;
	device: Device;
	/** Per part: null when not run on this device yet. */
	stereo: boolean | null;
	headphones: boolean | null;
	/** Told the 32 kbps copy apart. */
	compression: boolean | null;
	/** The highest bitrate told apart: 32 or 64. */
	compressionKbps: 32 | 64 | null;
	bass: boolean | null;
	/** Right and out of: stereo, headphones, compression32, compression64, bass. */
	scores: Record<string, [number, number]>;
	/** When each part was run. */
	at: Partial<Record<Part, string>>;
}

/** The trials of each part run, kept so a later part can be saved with them. */
export type PartTrials = Partial<Record<Part, unknown[]>>;

interface Stored {
	username: string;
	check: SetupCheck;
	trials: PartTrials;
}

const KEY = 'mib.setupCheck';
const TTL_MS = 30 * 24 * 3600 * 1000;

function readStored(username: string | undefined): Stored | null {
	if (!username || typeof localStorage === 'undefined') return null;
	try {
		const raw = JSON.parse(localStorage.getItem(KEY) ?? 'null');
		if (!raw || raw.username !== username) return null;
		// Before parts (v0.122 and earlier) the check itself was stored, without trials.
		const s: Stored = raw.check ? raw : { username, check: raw, trials: {} };
		const until = s.check.validUntil ?? new Date(Date.parse(s.check.createdAt) + TTL_MS).toISOString();
		if (Date.parse(until) <= Date.now()) return null;
		// Old checks tested only 64 kbps.
		s.check = { ...s.check, at: s.check.at ?? {}, compressionKbps: s.check.compressionKbps ?? (s.check.compression ? 64 : null), validUntil: until };
		return s;
	} catch {
		return null;
	}
}

/** This browser's check for this judge, while it still counts. */
export function loadSetupCheck(username: string | undefined): SetupCheck | null {
	return readStored(username)?.check ?? null;
}

/**
 * The parts this browser has for the judge's current check (trials and times),
 * leaving out any part too old to count.
 */
export function loadParts(username: string | undefined): { check: SetupCheck; trials: PartTrials } | null {
	const s = readStored(username);
	if (!s) return null;
	const trials: PartTrials = {};
	for (const p of PARTS) {
		const at = s.check.at?.[p];
		if (s.trials[p] && at && Date.now() - Date.parse(at) < TTL_MS) trials[p] = s.trials[p];
	}
	return { check: s.check, trials };
}

export function saveSetupCheck(username: string, check: SetupCheck, trials: PartTrials) {
	localStorage.setItem(KEY, JSON.stringify({ username, check, trials } satisfies Stored));
}

const SHORT: Record<Device, string> = {
	wired: 'Wired headphones',
	wireless: 'Bluetooth headphones',
	builtin: 'Built-in speakers',
	speakers: 'External speakers',
	other: 'Other setup'
};

/** A short summary of a check: "Wired headphones · stereo · hears 64 kbps". Parts not run are left out. */
export function setupSummary(c: SetupCheck): string {
	const out = [SHORT[c.device] ?? 'Your setup'];
	if (c.stereo !== null) out.push(c.stereo ? 'stereo' : 'stereo unclear');
	if (c.headphones) out.push('headphone test passed');
	if (c.compression !== null) out.push(c.compressionKbps ? `hears ${c.compressionKbps} kbps` : 'compression not heard');
	return out.join(' · ');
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

export type ClipSet = { ref: AudioBuffer; k32: AudioBuffer; k64: AudioBuffer };

/** Each clip lossless and after 32 and 64 kbps MP3s, all FLAC (cli/remote/setup_check_clips.py). */
export async function loadClips(): Promise<Record<Clip, ClipSet>> {
	const c = audio();
	const get = async (path: string) => c.decodeAudioData(await (await fetch(path)).arrayBuffer());
	const out = {} as Record<Clip, ClipSet>;
	await Promise.all(
		CLIPS.map(async (name) => {
			const [ref, k32, k64] = await Promise.all(['ref', '32k', '64k'].map((v) => get(`/setup-check/${name}-${v}.flac`)));
			out[name] = { ref, k32, k64 };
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
