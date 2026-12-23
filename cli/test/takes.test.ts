// Planning, generation bookkeeping and import, on a copy of benchmark/ in a temporary
// folder: nothing here touches the real generation/ or .data/.
// The import test writes to a database, so it runs only when MIB_TEST_DATABASE_URL names a
// throwaway one (as in .github/workflows/check.yml).
import { afterAll, beforeAll, expect, test } from 'bun:test';
import { cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { findFile, importOutputs, isWebFormat, measure, plan, prepare, readManifest, toFlac, updateManifest, writeManifest } from '../src/audio.ts';
import { load, releaseBriefs, runSystems, sha256 } from '../src/declarations.ts';
import { closeDb, db, repoRoot } from '../src/env.ts';
import { missingBriefs } from '../src/generate.ts';

const EXP = '2026-12-c1-text-to-song';
const SYSTEM = 'suno/v6';
const testDb = process.env.MIB_TEST_DATABASE_URL;
const before = { root: process.env.MIB_ROOT, media: process.env.MEDIA_DIR, db: process.env.DATABASE_URL };
const real = repoRoot();
const root = mkdtempSync(join(tmpdir(), 'mib-test-'));
const gen = join(root, 'generation', EXP);

function restore(name: string, value: string | undefined) {
	if (value === undefined) delete process.env[name];
	else process.env[name] = value;
}

/** A tone made by ffmpeg, `volume` times full scale. */
function tone(path: string, volume = 0.1, codec = 'pcm_s16le') {
	mkdirSync(dirname(path), { recursive: true });
	const r = Bun.spawnSync(['ffmpeg', '-v', 'error', '-y', '-f', 'lavfi', '-i', `aevalsrc=${volume}*sin(2*PI*440*t):s=44100:d=4`, '-c:a', codec, path]);
	if (r.exitCode) throw new Error(r.stderr.toString());
}

beforeAll(() => {
	cpSync(join(real, 'benchmark'), join(root, 'benchmark'), { recursive: true });
	cpSync(join(real, 'packages'), join(root, 'packages'), { recursive: true });
	const catalog = join(real, '.data', 'catalog.json');
	if (existsSync(catalog)) cpSync(catalog, join(root, '.data', 'catalog.json'));
	process.env.MIB_ROOT = root;
	process.env.MEDIA_DIR = join(root, 'media');
	if (testDb) process.env.DATABASE_URL = testDb;
	plan(EXP, true);
});

afterAll(async () => {
	if (testDb) await closeDb();
	restore('MIB_ROOT', before.root);
	restore('MEDIA_DIR', before.media);
	restore('DATABASE_URL', before.db);
	rmSync(root, { recursive: true, force: true });
});

test('plan lists every take once, and planning again keeps what was made', () => {
	const b = load();
	const e = b.experiments.get(EXP)!;
	const briefs = releaseBriefs(b, b.tasks.get(e.task)!.inputs.brief);
	const m = readManifest(EXP);
	expect(m.outputs.length).toBe(runSystems(e).length * briefs.length * e.outputs_per_brief);
	expect(new Set(m.outputs.map((o) => o.file)).size).toBe(m.outputs.length);

	const first = m.outputs[0];
	updateManifest(EXP, (x) => void (x.outputs[0].status = 'failed'));
	plan(EXP, true);
	expect(readManifest(EXP).outputs.find((o) => o.file === first.file)!.status).toBe('failed');
	updateManifest(EXP, (x) => void (x.outputs[0].status = 'todo'));
});

test('saving one take keeps the takes another run finished meanwhile', () => {
	const mine = readManifest(EXP); // held for minutes by a slow run
	updateManifest(EXP, (m) => void (m.outputs[1].status = 'done'));
	mine.outputs[0].status = 'done';
	writeManifest(mine, [mine.outputs[0]]);
	expect(readManifest(EXP).outputs.slice(0, 2).map((o) => o.status)).toEqual(['done', 'done']);
	updateManifest(EXP, (m) => m.outputs.slice(0, 2).forEach((o) => (o.status = 'todo')));
});

test('a brief stops being missing once its takes are done, failed or saved in any format', () => {
	const mine = () => readManifest(EXP).outputs.filter((o) => o.system === SYSTEM);
	const brief = mine()[0].brief;
	const takes = mine().filter((o) => o.brief === brief);
	expect(missingBriefs(EXP, SYSTEM)).toContain(brief);

	updateManifest(EXP, (m) => void (m.outputs.find((o) => o.file === takes[0].file)!.status = 'failed'));
	const mp3 = join(gen, takes[1].file.replace('.wav', '.mp3'));
	mkdirSync(dirname(mp3), { recursive: true });
	writeFileSync(mp3, '');
	expect(findFile(gen, takes[1].file)).toBe(mp3);
	expect(missingBriefs(EXP, SYSTEM)).not.toContain(brief);

	rmSync(mp3);
	expect(missingBriefs(EXP, SYSTEM)).toContain(brief);
	updateManifest(EXP, (m) => void (m.outputs.find((o) => o.file === takes[0].file)!.status = 'todo'));
});

test('a WAV becomes FLAC with its original hash kept; one FLAC cannot hold stays', async () => {
	const wav = join(root, 'tone.wav');
	tone(wav);
	const hash = sha256(readFileSync(wav));
	const flac = await toFlac(wav);
	expect(flac).toBe(join(root, 'tone.flac'));
	expect(existsSync(wav)).toBe(false);
	expect(JSON.parse(readFileSync(join(root, 'tone.source.json'), 'utf8')).original.sha256).toBe(hash);

	const float = join(root, 'float.wav');
	tone(float, 0.1, 'pcm_f32le');
	await expect(toFlac(float)).rejects.toThrow('cannot become FLAC');
	expect(existsSync(float)).toBe(true);
});

test('listening copies are matched in loudness, never over the peak limit, in one format', async () => {
	const loud = join(root, 'loud.wav');
	const quiet = join(root, 'quiet.wav');
	tone(loud, 0.8);
	tone(quiet, 0.05);
	const [a, b] = await Promise.all([prepare(loud, -16, -1), prepare(quiet, -16, -1)]);
	expect(Math.abs(a.info.lufs! - -16)).toBeLessThan(0.7);
	expect(Math.abs(b.info.lufs! - a.info.lufs!)).toBeLessThan(0.7);
	const copy = join(root, 'copy.m4a');
	writeFileSync(copy, a.bytes);
	expect(await isWebFormat(copy)).toBe(true);

	// A target that would clip: the peak limit wins.
	writeFileSync(copy, (await prepare(quiet, 0, -6)).bytes);
	expect((await measure(copy)).peak_dbfs!).toBeLessThan(-5);
});

test.skipIf(!testDb)('import stores a take once, and records a failed one', async () => {
	const [made, failed] = readManifest(EXP).outputs.filter((o) => o.system === SYSTEM);
	tone(join(gen, made.file));
	updateManifest(EXP, (m) => {
		for (const o of m.outputs) {
			if (o.file === made.file) o.status = 'done';
			if (o.file === failed.file) Object.assign(o, { status: 'failed', notes: 'refused' });
		}
	});
	const mine = (o: { file: string }) => o.file === made.file || o.file === failed.file;
	expect(await importOutputs(EXP, mine)).toEqual({ imported: 1, skipped: 0, failed: 1, missing: 0 });
	expect(await importOutputs(EXP, mine, { sync: false })).toEqual({ imported: 0, skipped: 1, failed: 1, missing: 0 });

	const rows = await db()`SELECT audio_key, lufs FROM outputs WHERE experiment_id = ${EXP}`;
	expect(rows.length).toBe(1);
	expect(existsSync(join(root, 'media', rows[0].audio_key))).toBe(true);
	const notes = await db()`SELECT note FROM output_failures WHERE experiment_id = ${EXP}`;
	expect(notes.map((r) => r.note)).toEqual(['refused']);
	await db()`DELETE FROM outputs WHERE experiment_id = ${EXP}`;
	await db()`DELETE FROM output_failures WHERE experiment_id = ${EXP}`;
}, 60_000);
