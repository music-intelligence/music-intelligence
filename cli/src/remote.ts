// remote / deploy: run mib against the server, where the web app, API and the
// real database live, while generation keeps running on this machine.
//
//   mib remote <command…>   runs any mib command with the server's database
//                           (through an SSH tunnel), then uploads new audio and
//                           generation manifests, so `mib remote import <exp>`
//                           publishes what was generated here.
//   mib remote originals    uploads the takes' original files that the server lacks, for the
//                           torrent (mib remote import does it too).
//   mib deploy              updates the server to the latest main and restarts it.
//   mib backup [list|pull|offsite|restore <file>]
//                           the server's database backups (deploy/backup.sh).
//
// Settings come from remote.env at the repository root (git-ignored; see
// remote.env.example). The database password never leaves the server: it is read
// from the server's mib.env over SSH for each run.
import { spawn, spawnSync } from 'node:child_process';
import { existsSync, mkdirSync, readFileSync, statSync } from 'node:fs';
import { createServer, connect } from 'node:net';
import { join } from 'node:path';
import postgres from 'postgres';
import { fail, mediaDir, repoRoot } from './env.ts';

interface Remote {
	ssh: string; // user@host
	dir: string; // the app folder on the server (holds mib.env, repo/, data/)
	url: string; // the public site, e.g. https://musicintelligence.xyz
}

function config(): Remote {
	const path = join(repoRoot(), 'remote.env');
	const vars: Record<string, string> = {};
	if (existsSync(path)) {
		for (const line of readFileSync(path, 'utf8').split('\n')) {
			const m = line.match(/^\s*([A-Z_]+)\s*=\s*(.*?)\s*$/);
			if (m) vars[m[1]] = m[2].replace(/^['"]|['"]$/g, '');
		}
	}
	const ssh = process.env.MIB_REMOTE_SSH || vars.MIB_REMOTE_SSH;
	const dir = process.env.MIB_REMOTE_DIR || vars.MIB_REMOTE_DIR;
	if (!ssh || !dir) fail('Set MIB_REMOTE_SSH and MIB_REMOTE_DIR in remote.env (see remote.env.example).');
	const url = (process.env.MIB_REMOTE_URL || vars.MIB_REMOTE_URL || 'https://musicintelligence.xyz').replace(/\/$/, '');
	return { ssh, dir, url };
}

/** The public site of the server (MIB_REMOTE_URL in remote.env). */
export const remoteUrl = () => config().url;

/** Run a bash script on the server; returns stdout. */
function onServer(r: Remote, script: string, inherit = false): string {
	const res = spawnSync('ssh', ['-o', 'BatchMode=yes', r.ssh, 'bash', '-s'], {
		input: script,
		encoding: 'utf8',
		stdio: inherit ? ['pipe', 'inherit', 'inherit'] : ['pipe', 'pipe', 'pipe']
	});
	if (res.status !== 0) fail(`ssh ${r.ssh} failed${res.stderr ? `: ${res.stderr.trim()}` : ''}`);
	return res.stdout ?? '';
}

/** The server's settings (mib.env), read fresh each time. */
function serverEnv(r: Remote): Record<string, string> {
	const out = onServer(r, `cat ${JSON.stringify(r.dir + '/mib.env')}`);
	const vars: Record<string, string> = {};
	for (const line of out.split('\n')) {
		const m = line.match(/^\s*([A-Z_]+)\s*=\s*(.*?)\s*$/);
		if (m) vars[m[1]] = m[2].replace(/^['"]|['"]$/g, '');
	}
	return vars;
}

const freePort = () =>
	new Promise<number>((res) => {
		const s = createServer();
		s.listen(0, '127.0.0.1', () => {
			const port = (s.address() as { port: number }).port;
			s.close(() => res(port));
		});
	});

const reachable = (port: number) =>
	new Promise<boolean>((res) => {
		const c = connect(port, '127.0.0.1');
		c.once('connect', () => (c.destroy(), res(true)));
		c.once('error', () => res(false));
	});

/** Commands that can write audio or manifests, whose files must follow to the server. */
const UPLOADS = new Set(['import', 'brief', 'plan']);

/** publicUrl: where links the command prints should point (default: the server's PUBLIC_URL). */
export async function remote(args: string[], o: { publicUrl?: string } = {}) {
	if (!args.length) fail('usage: mib remote <command…>, e.g. mib remote import <experiment>');
	const r = config();
	const env = serverEnv(r);
	const url = new URL(env.DATABASE_URL ?? fail(`DATABASE_URL missing in ${r.dir}/mib.env`));
	const port = await freePort();
	const tunnel = spawn('ssh', ['-N', '-o', 'BatchMode=yes', '-o', 'ExitOnForwardFailure=yes', '-L', `${port}:${url.hostname}:${url.port || 5432}`, r.ssh], {
		stdio: 'ignore'
	});
	try {
		for (let i = 0; !(await reachable(port)); i++) {
			if (i > 50 || tunnel.exitCode !== null) fail('could not open the SSH tunnel to the server database');
			await Bun.sleep(200);
		}
		url.hostname = '127.0.0.1';
		url.port = String(port);
		console.error(`→ ${r.ssh} (${env.PUBLIC_URL ?? 'server'}): mib ${args.join(' ')}`);
		if (args[0] === 'originals') return await uploadOriginals(r, env, url.toString());
		const child = spawnSync('bun', [join(import.meta.dir, 'main.ts'), ...args], {
			stdio: 'inherit',
			env: { ...process.env, DATABASE_URL: url.toString(), MIB_PUBLIC_URL: o.publicUrl ?? env.PUBLIC_URL ?? '', MIB_TARGET: r.ssh }
		});
		if (UPLOADS.has(args[0])) upload(r);
		if (args[0] === 'import') await uploadOriginals(r, env, url.toString());
		if (child.status) process.exitCode = child.status;
	} finally {
		tunnel.kill();
	}
}

/** Audio is named by content hash, so the upload only adds files; manifests and
 * records (not the raw generated audio) let editors see takes not imported yet. */
function upload(r: Remote) {
	const root = repoRoot();
	const steps: [string, string[]][] = [
		['audio', ['-a', '--ignore-existing', `${mediaDir()}/audio/`, `${r.ssh}:${r.dir}/data/media/audio/`]],
		['generation records', ['-a', '--exclude=.mib-hashes.json', '--include=*/', '--include=*.yaml', '--include=*.json', '--exclude=*', '--prune-empty-dirs', `${root}/generation/`, `${r.ssh}:${r.dir}/data/generation/`]]
	];
	for (const [what, a] of steps) {
		if (!existsSync(a.at(-2)!.replace(/\/$/, ''))) continue;
		const res = spawnSync('rsync', a, { stdio: ['ignore', 'ignore', 'inherit'] });
		console.log(res.status === 0 ? `uploaded ${what}` : `warning: uploading ${what} failed`);
		if (res.status !== 0) process.exitCode = 1;
	}
}

/** The originals of the takes in the server's database, for the torrent (api/internal/exports).
 *  Only files the server lacks are sent, and only if its disk keeps room to spare. */
async function uploadOriginals(r: Remote, env: Record<string, string>, databaseUrl: string) {
	const from = join(repoRoot(), 'generation');
	const to = env.ORIGINALS_DIR || env.GENERATION_DIR || `${r.dir}/data/generation`;
	const sql = postgres(databaseUrl, { max: 1 });
	let files: string[];
	try {
		files = (await sql`SELECT experiment_id || '/' || (meta->>'source_file') AS file FROM outputs WHERE meta ? 'source_file' ORDER BY 1`).map((x) => x.file as string);
	} finally {
		await sql.end();
	}
	const q = JSON.stringify(to);
	const there = new Map(
		onServer(r, `mkdir -p ${q} && cd ${q} && find -L . -type f \\( -name '*.flac' -o -name '*.mp3' -o -name '*.m4a' -o -name '*.wav' -o -name '*.ogg' \\) -printf '%s %P\\n'`)
			.split('\n').filter(Boolean).map((l) => [l.slice(l.indexOf(' ') + 1), Number(l.slice(0, l.indexOf(' ')))] as const)
	);
	const here = files.filter((f) => existsSync(join(from, f)));
	const send = here.filter((f) => there.get(f) !== statSync(join(from, f)).size);
	const lost = files.filter((f) => !there.has(f) && !here.includes(f)).length;
	if (lost) console.log(`warning: ${lost} originals are neither here nor on the server`);
	if (!send.length) return console.log(`originals: all ${there.size} on the server`);
	const need = send.reduce((a, f) => a + statSync(join(from, f)).size, 0);
	const free = Number(onServer(r, `df -B1 --output=avail ${q} | tail -1`).trim());
	const gb = (n: number) => `${(n / 1e9).toFixed(1)} GB`;
	if (need + 5e9 > free) {
		console.log(`warning: ${send.length} originals not uploaded: they need ${gb(need)} and ${to} has ${gb(free)} free (5 GB must stay free)`);
		process.exitCode = 1;
		return;
	}
	console.log(`uploading ${send.length} originals, ${gb(need)}`);
	const res = spawnSync('rsync', ['-a', '--partial', '--files-from=-', `${from}/`, `${r.ssh}:${to}/`], { input: send.join('\n') + '\n', stdio: ['pipe', 'ignore', 'inherit'] });
	console.log(res.status === 0 ? 'uploaded originals' : 'warning: uploading originals failed');
	if (res.status !== 0) process.exitCode = 1;
}

/** Bring the server to the latest main: pull, build, migrate, sync, restart. */
export function deploy() {
	const r = config();
	console.error(`→ deploying main to ${r.ssh}:${r.dir}`);
	// Pull first, so the deploy.sh that runs is the new one (bash reads a script as it goes,
	// so one that pulls a new copy of itself would go on with the old).
	const repo = JSON.stringify(r.dir + '/repo');
	onServer(r, `set -e; git -C ${repo} fetch --quiet origin main && git -C ${repo} reset --quiet --hard origin/main\nexec bash ${JSON.stringify(r.dir + '/repo/deploy/deploy.sh')}`, true);
}

/** The server's database backups (deploy/backup.sh; the mib-backup timer makes one daily).
 *  No argument backs up now; list lists them; pull copies the newest (or a named one) to
 *  .data/backups here; offsite copies every backup and all media here; restore <file> restores one on the server, after asking. */
export function backup(args: string[]) {
	const r = config();
	const script = r.dir + '/repo/deploy/backup.sh';
	const [what, file] = args;
	if (!what || what === 'now') {
		console.error(`→ backing up the database on ${r.ssh}`);
		onServer(r, `exec bash ${JSON.stringify(script)}`, true);
	} else if (what === 'list') {
		onServer(r, `exec bash ${JSON.stringify(script)} list`, true);
	} else if (what === 'pull') {
		const dir = r.dir + '/data/backups';
		const name = file || onServer(r, `ls -1t ${JSON.stringify(dir)}/mib-*.dump.zst 2>/dev/null | head -1 | xargs -r basename`).trim();
		if (!name || !/^mib-[\w.:-]+\.dump\.zst$/.test(name)) fail(name ? `not a backup name: ${name}` : 'no backups on the server yet: mib backup');
		const to = join(repoRoot(), '.data', 'backups');
		mkdirSync(to, { recursive: true });
		const res = spawnSync('rsync', ['-a', '--partial', `${r.ssh}:${dir}/${name}`, `${to}/`], { stdio: 'inherit' });
		if (res.status !== 0) fail('copying the backup failed');
		console.log(`pulled ${join(to, name)}`);
	} else if (what === 'offsite') {
		// A copy of everything that only the server holds. It only adds files: a backup the
		// server has pruned since, or a file deleted there, stays here.
		const steps: [string, string, string, string[]][] = [
			['database backups', `${r.dir}/data/backups/`, join(repoRoot(), '.data', 'backups'), ['--include=mib-*.dump.zst', '--exclude=*']],
			['media', `${r.dir}/data/media/`, mediaDir(), []]
		];
		for (const [label, from, to, filter] of steps) {
			mkdirSync(to, { recursive: true });
			const res = spawnSync('rsync', ['-a', '--ignore-existing', '--partial', '--stats', ...filter, `${r.ssh}:${from}`, `${to}/`], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] });
			if (res.status !== 0) fail(`copying the ${label} failed`);
			const n = /files transferred:\s*([\d,.]+)/.exec(res.stdout ?? '')?.[1] ?? '?';
			console.log(`${label}: ${n} new → ${to}`);
		}
	} else if (what === 'restore') {
		if (!file) fail('which backup? mib backup list');
		// A terminal, so backup.sh can ask before it replaces the database.
		const res = spawnSync('ssh', ['-t', r.ssh, 'bash', script, 'restore', file], { stdio: 'inherit' });
		if (res.status !== 0) process.exitCode = res.status ?? 1;
	} else fail('usage: mib backup [list | pull [file] | offsite | restore <file>]');
}
