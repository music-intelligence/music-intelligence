// mib catalog: read and edit the catalog (vendors, models, services, datasets, papers, the capability and
// licence registries) through the API, which checks every save and records it in the
// public history. Run it as `mib remote catalog …` for the site.
//
// Saving needs a catalog key: `mib catalog key <name>` makes a service account with one
// and keeps it in editor.env (git-ignored), one line per site: <host>=<key>.
import { spawnSync } from 'node:child_process';
import { randomBytes, createHash } from 'node:crypto';
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import { basename, join } from 'node:path';
import YAML from 'yaml';
import { db, fail, repoRoot } from './env.ts';
import { pullCatalog } from './catalog.ts';

const KINDS = ['vendor', 'model', 'service', 'dataset', 'paper', 'registry'];

/** The site this run talks to: the server's under `mib remote`, else the local one. */
function site(): string {
	return (process.env.MIB_PUBLIC_URL || process.env.MIB_API_URL || 'http://localhost:5173').replace(/\/$/, '');
}

const editorEnv = () => join(repoRoot(), 'editor.env');

function keys(): Record<string, string> {
	if (!existsSync(editorEnv())) return {};
	const out: Record<string, string> = {};
	for (const line of readFileSync(editorEnv(), 'utf8').split('\n')) {
		const m = line.match(/^\s*([^#=\s]+)\s*=\s*(\S+)/);
		if (m) out[m[1]] = m[2];
	}
	return out;
}

function key(): string {
	const host = new URL(site()).host;
	return process.env.MIB_EDITOR_KEY || keys()[host] || fail(`No catalog key for ${host}: make one with mib ${process.env.MIB_TARGET ? 'remote ' : ''}catalog key <name>.`);
}

async function api(method: string, path: string, body?: unknown): Promise<any> {
	const init: RequestInit = { method, headers: { authorization: `Bearer ${key()}` } };
	if (body instanceof FormData) init.body = body;
	else if (body !== undefined) {
		init.body = JSON.stringify(body);
		(init.headers as Record<string, string>)['content-type'] = 'application/json';
	}
	const res = await fetch(site() + path, init);
	const text = await res.text();
	const data = text ? JSON.parse(text) : null;
	if (!res.ok && !(res.status === 400 && data?.errors)) fail(typeof data?.error === 'string' ? data.error : `${res.status}: ${text}`);
	return data;
}

const path = (kind: string, id: string) => {
	if (!KINDS.includes(kind)) fail(`kind is one of ${KINDS.join(', ')}`);
	return `/api/admin/catalog/${kind}/${id}`;
};

/** mib catalog get <kind> <id>: the document as YAML (edit it and put it back). */
export async function get(kind: string, id: string) {
	const r = await api('GET', path(kind, id));
	console.log(`# ${kind} ${id}, last changed ${r.updatedAt}`);
	process.stdout.write(YAML.stringify(r.doc, { lineWidth: 0 }));
}

/** mib catalog list: every entry, newest change first. */
export async function list() {
	const r = await api('GET', '/api/admin/catalog');
	for (const it of r.items) console.log(`${it.updatedAt.slice(0, 10)}  ${it.kind.padEnd(8)} ${it.id}`);
}

/** mib catalog put <kind> <id> <file> --source <url> [--note] [--check]: create or replace an entry. */
export async function put(kind: string, id: string, file: string, o: { source?: string; note?: string; check?: boolean }) {
	const text = file === '-' ? await Bun.stdin.text() : readFileSync(file, 'utf8');
	const doc = file.endsWith('.json') ? JSON.parse(text) : YAML.parse(text);
	if (!doc || typeof doc !== 'object') fail(`${file}: not a document`);
	const r = await api('PUT', path(kind, id), { doc, source: o.source ?? '', note: o.note ?? '', check: !!o.check });
	for (const e of r.errors ?? []) console.log(`error:   ${e}`);
	for (const w of r.warnings ?? []) console.log(`warning: ${w}`);
	if (r.errors?.length) fail(`${kind} ${id}: not saved, ${r.errors.length} error(s)`);
	console.log(o.check ? `${kind} ${id}: fine` : `${kind} ${id}: ${{ create: 'created', update: 'saved', unchanged: 'unchanged, nothing saved' }[r.action as string]} → ${site()}`);
	if (!o.check) await pullCatalog().catch(() => {}); // keep the local copy current when the database is reachable
}

/** mib catalog delete <kind> <id> [--note]. */
export async function remove(kind: string, id: string, note = '') {
	await api('DELETE', path(kind, id), { note });
	console.log(`${kind} ${id}: deleted`);
}

/** What is wrong with a logo at the size lists show it (about 20 px, square), or null. A long
 *  wordmark becomes a thin strip there, and PNGs get no tile, so a dark one on a transparent
 *  background disappears in dark mode. */
export function logoProblem(file: string): string | null {
	let w = 0;
	let h = 0;
	const svg = /\.svg$/i.test(file);
	if (svg) {
		const tag = /<svg\b[^>]*>/i.exec(readFileSync(file, 'utf8'))?.[0] ?? '';
		const box = /viewBox=["']\s*[-\d.]+[\s,]+[-\d.]+[\s,]+([\d.]+)[\s,]+([\d.]+)/i.exec(tag);
		w = Number(box?.[1] ?? /\swidth=["']([\d.]+)/i.exec(tag)?.[1] ?? 0);
		h = Number(box?.[2] ?? /\sheight=["']([\d.]+)/i.exec(tag)?.[1] ?? 0);
	} else {
		const r = spawnSync('ffprobe', ['-v', 'error', '-select_streams', 'v:0', '-show_entries', 'stream=width,height', '-of', 'csv=p=0', file], { encoding: 'utf8' });
		[w = 0, h = 0] = (r.stdout ?? '').trim().split(',').map(Number);
	}
	if (!w || !h) return 'its size could not be read';
	if (Math.max(w, h) / Math.min(w, h) > 1.5) return `it is ${Math.round(w)}×${Math.round(h)}, a long wordmark: unreadable at 20 px`;
	if (svg) return null; // shown on a white tile
	if (Math.min(w, h) < 64) return `it is only ${w}×${h}: at least 64×64`;
	for (const [mode, bg] of [['dark', 0x10], ['light', 0xff]] as const) {
		const hex = bg.toString(16).padStart(2, '0').repeat(3);
		const r = spawnSync('ffmpeg', ['-v', 'error', '-i', file, '-filter_complex', `[0]format=rgba,scale=32:32[l];color=0x${hex}:s=32x32[b];[b][l]overlay=shortest=1,format=gray`, '-frames:v', '1', '-f', 'rawvideo', '-']);
		const px = [...(r.stdout ?? [])];
		if (!px.length) return 'it could not be read as an image';
		if (px.filter((v) => Math.abs(v - bg) > 40).length < px.length * 0.04) return `it disappears on a ${mode} background: put it on a white or coloured square`;
	}
	return null;
}

/** mib catalog upload logo <file> | screenshot <service> <file>: prints the name to put in the document. */
export async function upload(what: string, a: string, b?: string) {
	const file = what === 'screenshot' ? b : a;
	if (!file || (what !== 'logo' && what !== 'screenshot')) fail('usage: mib catalog upload logo <file> | screenshot <service> <file>');
	const bad = what === 'logo' ? logoProblem(file) : null;
	if (bad) fail(`Not uploaded: ${basename(file)}: ${bad}.\nUse the maker's square symbol or app icon, from its own site. If it has none, leave logo: out: the page shows the first letter.`);
	const form = new FormData();
	form.set('kind', what);
	if (what === 'screenshot') form.set('service', a);
	form.set('file', new Blob([readFileSync(file)]), basename(file));
	const r = await api('POST', '/api/admin/catalog-media', form);
	console.log(`${r.file}  (${site()}${r.url})`);
}

/** mib catalog history <kind> <id>. */
export async function history(kind: string, id: string) {
	const res = await fetch(`${site()}/api/catalog/history?kind=${kind}&id=${encodeURIComponent(id)}`);
	const r = await res.json();
	for (const x of r.items) {
		const who = x.byName || x.by || 'import';
		console.log(`${x.at.slice(0, 16).replace('T', ' ')}  ${x.action.padEnd(6)} ${who.padEnd(16)} ${x.changed.join(', ')}${x.source ? `  ← ${x.source}` : ''}${x.note ? `\n${' '.repeat(18)}${x.note}` : ''}`);
	}
}

/** mib catalog key <name>: a service account that may edit the catalog, and its key in editor.env. */
export async function makeKey(name: string) {
	if (!/^[a-z0-9][a-z0-9-]{1,30}$/.test(name)) fail('A name is 2–31 lowercase letters, digits and hyphens, e.g. news-desk.');
	const sql = db();
	let [u] = await sql`SELECT id, kind FROM users WHERE lower(username) = lower(${name})`;
	if (u && u.kind !== 'service') fail(`${name} is a person's account: pick another name.`);
	if (!u) [u] = await sql`INSERT INTO users (username, webauthn_id, kind, note) VALUES (${name}, ${randomBytes(32)}, 'service', 'Edits the catalog (mib catalog)') RETURNING id`;
	const k = 'mib_' + randomBytes(32).toString('base64url');
	await sql`INSERT INTO api_keys (user_id, key_hash, prefix, scope) VALUES (${u.id}, ${createHash('sha256').update(k).digest()}, ${k.slice(0, 10)}, 'catalog')`;
	const host = new URL(site()).host;
	const all = { ...keys(), [host]: k };
	writeFileSync(editorEnv(), '# Catalog keys for mib catalog, one per site (git-ignored). Revoke in Admin › Users.\n' + Object.entries(all).map(([h, v]) => `${h}=${v}`).join('\n') + '\n', { mode: 0o600 });
	console.log(`${name} may edit the catalog on ${host}; its key is in editor.env`);
}
