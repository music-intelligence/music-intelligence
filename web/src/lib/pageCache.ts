// What pages load from the API, kept in the browser between pages. The API's public
// answers change little, but each one costs a round trip, which far from the server is
// most of the wait. So a page opened again, or built from a list another page already
// loaded (the catalogue is behind half of them), opens without waiting for the network.
//
// Only reads made by a page's `load` are kept (see api() in api.ts), and only in the
// browser: on the server one visitor's answer could reach another.
import { browser } from '$app/env';

/** Answers worth keeping. Not here: /me, battles, judges, chat, comments, profiles and the posted links
 *  (except the few on the News page), which must be live. */
const KEEP = /^\/(families|experiments|leaderboards|vendors|services|datasets|papers|models|catalog|capabilities|speed|news|links\?limit=8|ideas|search\.json)(?=[/?]|$)(?!.*\/comments)/;
/** Used as it is for this long. */
const FRESH_MS = 60_000;
/** After that still shown at once, while a new copy loads for the next page; older than this, the page waits for a new one. */
const STALE_MS = 10 * 60_000;
const MAX = 150;

type Entry = { text: string; at: number };
type Get = () => Promise<string>;

const kept = new Map<string, Entry>();
const loading = new Map<string, Promise<string>>();
/** Raised by forget(), so an answer asked for before a change is not kept after it. */
let era = 0;

export const keeps = (path: string) => browser && KEEP.test(path);

function refresh(path: string, get: Get): Promise<string> {
	const busy = loading.get(path);
	if (busy) return busy;
	const asked = era;
	const p = get()
		.then((text) => {
			if (asked === era) {
				kept.delete(path); // to the end: the oldest goes first
				kept.set(path, { text, at: Date.now() });
				if (kept.size > MAX) kept.delete(kept.keys().next().value!);
			}
			return text;
		})
		.finally(() => {
			if (loading.get(path) === p) loading.delete(path);
		});
	loading.set(path, p);
	return p;
}

/** The answer's text, from memory when it is recent enough. Text, not the parsed object, so no page can change another's copy. */
export async function keptText(path: string, get: Get): Promise<string> {
	const e = kept.get(path);
	const age = e ? Date.now() - e.at : Infinity;
	if (e && age < STALE_MS) {
		if (age > FRESH_MS) refresh(path, get).catch(() => {}); // a failed refresh keeps the copy it had
		return e.text;
	}
	return refresh(path, get);
}

/** Drop everything: the visitor changed something, or signed in or out. */
export function forget() {
	era++;
	kept.clear();
	loading.clear();
}
