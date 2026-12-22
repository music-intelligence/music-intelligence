// How a song pulses, for the glow behind the track that plays (Player.svelte):
// 30 times a second, how strong its bass and its overall sound are. Worked out
// from a copy of the downloaded file, so playback is never touched, and relative
// to the song's own loudest moments: a louder master doesn't glow brighter.

export const PULSE_FPS = 30;
/** Per frame: bass, then level, each 0 to 1. */
export type Pulse = Float32Array;

const RATE = 8000;

/** Null when the browser can't decode the file here. */
export async function pulseOf(file: Blob): Promise<Pulse | null> {
	let song: AudioBuffer;
	try {
		song = await new OfflineAudioContext(1, 1, RATE).decodeAudioData(await file.arrayBuffer());
	} catch {
		return null;
	}
	const left = song.getChannelData(0);
	const right = song.numberOfChannels > 1 ? song.getChannelData(1) : left;
	const hop = RATE / PULSE_FPS;
	const frames = Math.max(1, Math.ceil(left.length / hop));
	const out = new Float32Array(frames * 2);
	const k = 1 - Math.exp((-2 * Math.PI * 140) / RATE); // keeps what is below about 140 Hz
	let low = 0;
	let lower = 0;
	for (let f = 0, i = 0; f < frames; f++) {
		const start = i;
		const end = Math.min(left.length, Math.round((f + 1) * hop));
		let bass = 0;
		let all = 0;
		for (; i < end; i++) {
			const x = (left[i] + right[i]) / 2;
			low += k * (x - low);
			lower += k * (low - lower);
			bass += lower * lower;
			all += x * x;
		}
		const n = Math.max(1, end - start);
		out[f * 2] = Math.sqrt(bass / n);
		out[f * 2 + 1] = Math.sqrt(all / n);
	}
	for (const c of [0, 1]) {
		const sorted = new Float32Array(frames);
		for (let f = 0; f < frames; f++) sorted[f] = out[f * 2 + c];
		sorted.sort();
		const top = sorted[Math.floor((frames - 1) * 0.97)] || 1;
		for (let f = 0; f < frames; f++) out[f * 2 + c] = Math.min(1, out[f * 2 + c] / top);
	}
	return out;
}
