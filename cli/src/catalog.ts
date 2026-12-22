// validate / sync / release: the declarative benchmark.
import { copyFileSync, existsSync, mkdirSync, readdirSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { type Benchmark, type Data, catalogCache, load, strip } from './declarations.ts';
import { spawnSync } from 'node:child_process';
import { db, fail, mediaDir, rel, repoRoot } from './env.ts';

/** When each declaration under a folder was first and last committed (ISO 8601 time), from git.
 * The catalog shows what is new without a date field in every file; without git, nothing. */
function gitDates(dir: string): Map<string, { added: string; updated: string }> {
	const out = new Map<string, { added: string; updated: string }>();
	const r = spawnSync('git', ['log', '--name-only', '--format=%x00%cI', '--', dir], { cwd: repoRoot(), encoding: 'utf8', maxBuffer: 64 << 20 });
	if (r.status !== 0) return out;
	// Newest first: the first date seen is the last change, the last one seen is when it was added.
	for (const block of r.stdout.split('\0').slice(1)) {
		const [date, ...files] = block.trim().split('\n');
		for (const f of files.map((x) => x.trim()).filter(Boolean)) {
			const d = out.get(f);
			if (d) d.added = date;
			else out.set(f, { added: date, updated: date });
		}
	}
	return out;
}

export function validate(quiet = false): Benchmark {
	const b = load();
	for (const w of b.warnings) console.log(`warning: ${w}`);
	for (const e of b.errors) console.log(`error:   ${e}`);
	if (b.errors.length) fail(`${b.errors.length} error(s) in benchmark/`);
	if (!quiet) {
		const briefs = [...b.pools.values()].reduce((n, p) => n + p.items.size, 0);
		console.log(
			`ok: ${b.families.size} families, ${b.systems.size} systems, ${b.tasks.size} tasks, ` +
				`${b.experiments.size} experiments, ${briefs} briefs in ${b.pools.size} pools`
		);
	}
	return b;
}

/** Upsert every declaration into the database. YAML stays the source of truth. */
export async function sync() {
	const b = validate(true);
	const sql = db();
	let n = 0;
	// The catalog (vendors, models, services, the capability and licence registries) lives in the
	// database since v0.154, edited in Admin › Catalog or with `mib catalog`. Sync imports it from
	// benchmark/ once, into an empty catalog, and never writes it again.
	const [{ n: owned }] = await sql`SELECT count(*)::int AS n FROM models WHERE doc IS NOT NULL`;
	// An empty catalog (a new database) is filled once: from the YAML before v0.154, or from
	// .data/catalog.json, a copy of a catalog (the site's /api/data/catalog.json).
	const importing = !owned && b.models.size > 0;
	if (owned && b.catalogFrom === 'yaml')
		console.log('note: benchmark/ still has catalog YAML, but the catalog lives in the database now; the files are not read');
	await sql.begin(async (tx) => {
		for (const f of b.families.values()) {
			await tx`INSERT INTO families (code, slug, title, area, status, phase, sort, summary, spec, tracks)
				VALUES (${f.code}, ${f.slug}, ${f.title}, ${f.area}, ${f.status}, ${f.phase}, ${f.order},
					${f.summary.trim()}, ${f.spec}, ${f.tracks ?? []})
				ON CONFLICT (code) DO UPDATE SET slug=EXCLUDED.slug, title=EXCLUDED.title, area=EXCLUDED.area,
					status=EXCLUDED.status, phase=EXCLUDED.phase, sort=EXCLUDED.sort, summary=EXCLUDED.summary,
					spec=EXCLUDED.spec, tracks=EXCLUDED.tracks`;
		}
		if (importing) for (const v of b.vendors.values()) {
			const { id, name, ...meta } = strip(v);
			await tx`INSERT INTO vendors (id, name, meta) VALUES (${id}, ${name}, ${tx.json(meta)})
				ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name, meta=EXCLUDED.meta`;
		}
		const dates = importing ? gitDates('benchmark/models') : new Map<string, { added: string; updated: string }>();
		if (importing) for (const m of b.models.values()) {
			const { id, vendor, name, weights, ...meta } = strip(m);
			const d = dates.get(rel(m._path));
			if (d) Object.assign(meta, { added: d.added, updated: d.updated });
			if (meta.terms) meta.terms = resolveTerms(meta.terms, b.licences);
			await tx`INSERT INTO models (id, vendor_id, name, weights, meta)
				VALUES (${id}, ${vendor}, ${name}, ${weights}, ${tx.json(meta)})
				ON CONFLICT (id) DO UPDATE SET vendor_id=EXCLUDED.vendor_id, name=EXCLUDED.name,
					weights=EXCLUDED.weights, meta=EXCLUDED.meta`;
		}
		if (importing) for (const sv of b.services.values()) {
			const { id, name, offers, ...meta } = strip(sv);
			await tx`INSERT INTO services (id, name, meta) VALUES (${id}, ${name}, ${tx.json(meta)})
				ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name, meta=EXCLUDED.meta`;
			await tx`DELETE FROM service_offers WHERE service_id = ${id}`;
			for (const [i, o] of (offers ?? []).entries()) {
				const { model, ...om } = o;
				await tx`INSERT INTO service_offers (service_id, model_id, sort, meta) VALUES (${id}, ${model}, ${i}, ${tx.json(om)})`;
			}
		}
		if (importing) for (const [table, items] of [['datasets', b.datasets], ['papers', b.papers]] as const) for (const x of items.values()) {
			const { id, name, ...meta } = strip(x);
			await tx`INSERT INTO ${tx(table)} (id, name, meta) VALUES (${id}, ${name}, ${tx.json(meta)})
				ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name, meta=EXCLUDED.meta`;
		}
		if (importing) for (const { id } of await tx`SELECT id FROM services`)
			if (!b.services.has(id)) {
				await tx`DELETE FROM services WHERE id = ${id}`;
				console.log(`removed: services ${id} (no longer in benchmark/)`);
			}
		const reg = b.capabilities;
		if (reg && importing) {
			const groups: Data[] = reg.groups ?? [];
			const caps: [string, Data][] = [
				...(reg.features ?? []).map((x: Data) => ['feature', x] as [string, Data]),
				...(reg.specs ?? []).map((x: Data) => ['spec', x] as [string, Data])
			];
			for (const [i, g] of groups.entries())
				await tx`INSERT INTO capability_groups (id, label, sort) VALUES (${g.id}, ${g.label}, ${i})
					ON CONFLICT (id) DO UPDATE SET label=EXCLUDED.label, sort=EXCLUDED.sort`;
			for (const [i, [kind, c]] of caps.entries())
				await tx`INSERT INTO capabilities (id, kind, grp, label, definition, families, type, unit, sort)
					VALUES (${c.id}, ${kind}, ${c.group}, ${c.label}, ${c.definition.trim()}, ${c.families ?? []}, ${c.type ?? null}, ${c.unit ?? null}, ${i})
					ON CONFLICT (id) DO UPDATE SET kind=EXCLUDED.kind, grp=EXCLUDED.grp, label=EXCLUDED.label,
						definition=EXCLUDED.definition, families=EXCLUDED.families, type=EXCLUDED.type, unit=EXCLUDED.unit, sort=EXCLUDED.sort`;
			// Ids are permanent, but one taken out of the registry leaves the site.
			await tx`DELETE FROM capabilities WHERE NOT (id = ANY(${caps.map(([, c]) => c.id)}))`;
			await tx`DELETE FROM capability_groups WHERE NOT (id = ANY(${groups.map((g) => g.id)}))`;
		}
		if (importing) await importCatalog(tx, b);
		for (const s of b.systems.values()) {
			const { id, name, provider, weights, model, variant, ...meta } = strip(s);
			await tx`INSERT INTO systems (id, name, provider, weights, model_id, variant, meta)
				VALUES (${id}, ${name}, ${provider}, ${weights}, ${model ?? null}, ${variant ?? null}, ${tx.json(meta)})
				ON CONFLICT (id) DO UPDATE SET name=EXCLUDED.name, provider=EXCLUDED.provider,
					weights=EXCLUDED.weights, model_id=EXCLUDED.model_id, variant=EXCLUDED.variant, meta=EXCLUDED.meta`;
		}
		for (const p of b.protocols.values()) {
			await tx`INSERT INTO protocols (id, config) VALUES (${p.id}, ${tx.json(strip(p))})
				ON CONFLICT (id) DO UPDATE SET config=EXCLUDED.config`;
		}
		for (const t of b.tasks.values()) {
			await tx`INSERT INTO tasks (id, family_code, title, protocol, config)
				VALUES (${t.id}, ${t.family}, ${t.title}, ${t.protocol}, ${tx.json(strip(t))})
				ON CONFLICT (id) DO UPDATE SET family_code=EXCLUDED.family_code, title=EXCLUDED.title,
					protocol=EXCLUDED.protocol, config=EXCLUDED.config`;
		}
		for (const pool of b.pools.values()) {
			const pd = pool.data;
			await tx`INSERT INTO brief_pools (id, title, description, owner, source)
				VALUES (${pool.id}, ${pd.title}, ${(pd.description ?? '').trim()}, ${pd.owner ?? ''}, ${tx.json(pd.source ?? {})})
				ON CONFLICT (id) DO UPDATE SET title=EXCLUDED.title, description=EXCLUDED.description,
					owner=EXCLUDED.owner, source=EXCLUDED.source`;
			for (const brief of pool.items.values()) {
				const { id, title, prompt, ...meta } = strip(brief.data);
				await tx`INSERT INTO briefs (id, pool, title, prompt, sha256, meta)
					VALUES (${id}, ${pool.id}, ${title}, ${prompt.trim()}, ${brief.sha256}, ${tx.json(meta)})
					ON CONFLICT (id) DO UPDATE SET pool=EXCLUDED.pool, title=EXCLUDED.title, prompt=EXCLUDED.prompt,
						sha256=EXCLUDED.sha256, meta=EXCLUDED.meta`;
				n++;
			}
			for (const [version, rd] of pool.releases) {
				const ids: string[] = rd.items.map((i: { id: string }) => i.id);
				await tx`INSERT INTO brief_releases (pool, version, frozen, briefs)
					VALUES (${pool.id}, ${version}, ${rd.frozen ?? null}, ${ids})
					ON CONFLICT (pool, version) DO UPDATE SET frozen=EXCLUDED.frozen, briefs=EXCLUDED.briefs`;
			}
		}
		const before = new Map<string, string>();
		for (const r of await tx`SELECT id, systems, status FROM experiments`) before.set(r.id, `${r.status}|${[...r.systems].sort().join(',')}`);
		for (const e of b.experiments.values()) {
			await tx`INSERT INTO experiments (id, task_id, status, systems, config)
				VALUES (${e.id}, ${e.task}, ${e.status}, ${e.systems}, ${tx.json(strip(e))})
				ON CONFLICT (id) DO UPDATE SET task_id=EXCLUDED.task_id, status=EXCLUDED.status,
					systems=EXCLUDED.systems, config=EXCLUDED.config`;
			// Ratings are saved boards, refreshed after votes. A system added, parked or removed, or a
			// status change, changes what the boards should show: queue the same refresh a vote does
			// (it rebuilds the experiment's board and its benchmark's), unless one is already queued.
			const was = before.get(e.id);
			if (was !== undefined && was !== `${e.status}|${[...(e.systems as string[])].sort().join(',')}`) {
				await tx`INSERT INTO jobs (kind, payload)
					SELECT 'ratings', jsonb_build_object('experiment', ${e.id}::text)
					WHERE NOT EXISTS (SELECT 1 FROM jobs WHERE kind = 'ratings' AND status = 'queued' AND payload->>'experiment' = ${e.id}::text)`;
				console.log(`queued: ratings for ${e.id} (its systems or status changed)`);
			}
		}
		// A saved board that still lists a system its experiments no longer run (parked or removed
		// before this check existed) is refreshed the same way.
		const stale = await tx`WITH latest AS (
				SELECT DISTINCT ON (coalesce(experiment_id, family_code), judges) id, rows,
					CASE WHEN experiment_id IS NOT NULL THEN ARRAY[experiment_id] ELSE experiments END AS exps
				FROM leaderboards ORDER BY coalesce(experiment_id, family_code), judges, computed_at DESC)
			SELECT DISTINCT l.exps[1] AS id FROM latest l, jsonb_array_elements(l.rows) r
			WHERE cardinality(l.exps) > 0
				AND NOT EXISTS (SELECT 1 FROM experiments e WHERE e.id = ANY(l.exps) AND r->>'system' = ANY(e.systems))`;
		for (const { id } of stale) {
			if (!b.experiments.has(id)) continue;
			await tx`INSERT INTO jobs (kind, payload)
				SELECT 'ratings', jsonb_build_object('experiment', ${id}::text)
				WHERE NOT EXISTS (SELECT 1 FROM jobs WHERE kind = 'ratings' AND status = 'queued' AND payload->>'experiment' = ${id}::text)`;
			console.log(`queued: ratings for ${id} (a saved board lists a system no longer in it)`);
		}
	});
	// Declarations that exist only in the database. Systems, models and vendors
	// nothing refers to are removed (in that order, so a removed system frees its
	// model); anything with outputs, votes or other rows stays and is reported.
	const declared = { systems: b.systems, families: b.families, experiments: b.experiments };
	const removable = new Set(['systems']);
	for (const [table, ids] of Object.entries(declared)) {
		const col = table === 'families' ? 'code' : 'id';
		for (const row of await sql`SELECT ${sql(col)} AS id FROM ${sql(table)}`) {
			if (ids.has(row.id)) continue;
			if (removable.has(table)) {
				try {
					await sql`DELETE FROM ${sql(table)} WHERE id = ${row.id}`;
					console.log(`removed: ${table} ${row.id} (no longer in benchmark/)`);
					continue;
				} catch (e) {
					if ((e as { code?: string }).code !== '23503') throw e; // only "still referenced" is expected
				}
			}
			console.log(`note: ${table} ${row.id} is in the database but no longer in benchmark/${removable.has(table) ? ' (kept: other rows refer to it)' : ''}`);
		}
	}
	if (importing) console.log(`imported the catalog into the database: ${b.vendors.size} vendors, ${b.models.size} models, ${b.services.size} services, ${b.datasets.size} datasets, ${b.papers.size} papers`);
	if (importing) copyMedia();
	await pullCatalog();
	console.log(`synced ${b.families.size} families, ${b.systems.size} systems, ${b.tasks.size} tasks, ${b.experiments.size} experiments, ${n} briefs`);
}

/** Logos and screenshots, from web/static into the media folder the API serves the catalog's from. */
function copyMedia() {
	let n = 0;
	const copy = (from: string, to: string) => {
		if (!existsSync(from)) return;
		mkdirSync(to, { recursive: true });
		for (const f of readdirSync(from, { withFileTypes: true })) {
			if (f.isDirectory()) copy(join(from, f.name), join(to, f.name));
			else if (!existsSync(join(to, f.name))) {
				copyFileSync(join(from, f.name), join(to, f.name));
				n++;
			}
		}
	};
	copy(join(repoRoot(), 'web/static/logos'), join(mediaDir(), 'catalog/logos'));
	copy(join(repoRoot(), 'web/static/screenshots'), join(mediaDir(), 'catalog/screenshots'));
	console.log(`copied ${n} logos and screenshots to ${mediaDir()}/catalog`);
}

/** Copy the database's catalog to .data/catalog.json, for validate and the commands that read models. */
export async function pullCatalog() {
	const sql = db();
	const out: Record<string, unknown> = {};
	for (const table of ['vendors', 'models', 'services', 'datasets', 'papers'])
		out[table] = (await sql`SELECT doc FROM ${sql(table)} WHERE doc IS NOT NULL ORDER BY id`).map((r: any) => r.doc);
	// A new database has no catalog yet: keep the copy sync will fill it from.
	if (!(out.models as unknown[]).length) return console.log('the database has no catalog yet: .data/catalog.json left as it is');
	const regs = await sql`SELECT id, doc FROM catalog_registries`;
	out.registries = Object.fromEntries(regs.map((r: any) => [r.id, r.doc]));
	const path = catalogCache();
	mkdirSync(dirname(path), { recursive: true });
	writeFileSync(path, JSON.stringify(out));
}

/** Freeze every brief currently in a pool as the next release. */
export function release(poolId: string) {
	const b = load();
	const blocking = b.errors.filter((e) => !e.includes('does not exist yet')); // the release we are creating
	for (const e of blocking) console.log(`error:   ${e}`);
	if (blocking.length) fail(`${blocking.length} error(s) in benchmark/`);
	const pool = b.pools.get(poolId) ?? fail(`unknown pool '${poolId}'`);
	const versions = [...pool.releases.keys()].map((v) => Number(v.slice(1))).sort((a, b) => a - b);
	const version = `v${(versions.at(-1) ?? 0) + 1}`;
	const path = join(pool.dir, 'releases', `${version}.yaml`);
	const lines = [
		'# yaml-language-server: $schema=../../../../packages/schemas/release.json',
		'# Frozen by `mib release`. Never edit: released briefs are immutable.',
		`pool: ${poolId}`,
		`version: ${version}`,
		`frozen: ${new Date().toISOString().slice(0, 10)}`,
		'items:',
		...[...pool.items.values()].sort((a, b) => a.id.localeCompare(b.id)).map((br) => `  - { id: ${br.id}, sha256: ${br.sha256} }`)
	];
	mkdirSync(dirname(path), { recursive: true }); // a new pool has no releases folder yet
	writeFileSync(path, lines.join('\n') + '\n');
	console.log(`released ${poolId}@${version} with ${pool.items.size} briefs → ${rel(path)}`);
}

/**
 * The catalog's move into the database: every vendor, model and service keeps its whole
 * document (as in its YAML), its first and last commit dates, and an 'import' revision; the
 * registries become documents. Runs once, into an empty catalog (see sync).
 */
async function importCatalog(tx: any, b: Benchmark) {
	const sets: [string, string, Map<string, Data>][] = [
		['vendor', 'vendors', b.vendors],
		['model', 'models', b.models],
		['service', 'services', b.services],
		['dataset', 'datasets', b.datasets],
		['paper', 'papers', b.papers]
	];
	for (const [kind, table, items] of sets) {
		const dates = gitDates(`benchmark/${table}`);
		for (const x of items.values()) {
			const doc = strip(x);
			const d = dates.get(rel(x._path));
			const added = d?.added ?? new Date().toISOString();
			const updated = d?.updated ?? added;
			// The derived columns were just written, as sync always did; here, the document and dates.
			await tx`UPDATE ${tx(table)} SET doc = ${tx.json(doc)}, created_at = ${added}, updated_at = ${updated} WHERE id = ${doc.id}`;
			await tx`INSERT INTO catalog_revisions (kind, item_id, action, source, note, after, created_at)
				VALUES (${kind}, ${doc.id}, 'import', ${b.catalogFrom === 'yaml' ? 'git: ' + rel(x._path) : 'copy: .data/catalog.json'}, ${b.catalogFrom === 'yaml' ? 'Imported from git, where its history stays' : 'Imported from a copy of the catalog'}, ${tx.json(doc)}, ${updated})`;
		}
	}
	for (const [id, doc] of [['capabilities', b.capabilities], ['licences', b.licences]] as const) {
		if (!doc) continue;
		await tx`INSERT INTO catalog_registries (id, doc) VALUES (${id}, ${tx.json(strip(doc))})
			ON CONFLICT (id) DO UPDATE SET doc = EXCLUDED.doc, updated_at = now()`;
		await tx`INSERT INTO catalog_revisions (kind, item_id, action, source, note, after)
			VALUES ('registry', ${id}, 'import', ${b.catalogFrom === 'yaml' ? 'git: benchmark/' + id + '.yaml' : 'copy: .data/catalog.json'}, ${b.catalogFrom === 'yaml' ? 'Imported from git, where its history stays' : 'Imported from a copy of the catalog'}, ${tx.json(strip(doc))})`;
	}
}

/**
 * A model's licence terms, resolved for the web: the licence's own answers to each use,
 * in the registry's order, with the model's exceptions in their place (marked, so pages
 * can say which answers come from the maker rather than the licence).
 */
function resolveTerms(t: Data, reg: Data | null): Record<string, unknown> {
	const l = (reg?.licences ?? []).find((x: Data) => x.id === t.licence);
	if (!l) return t;
	const uses = (reg!.uses ?? []).map((u: Data) => {
		const own = t.exceptions?.[u.id];
		return { id: u.id, group: u.group, label: u.label, definition: u.definition.trim(), ...(own ? { ...own, exception: true } : l.terms[u.id]) };
	});
	return {
		licence: { id: l.id, name: l.name, kind: l.kind, url: l.url, summary: l.summary.trim(), conditions: l.conditions ?? [] },
		uses,
		...(t.note ? { note: t.note.trim() } : {}),
		...(t.source ? { source: t.source } : {}),
		as_of: t.as_of ?? l.as_of ?? null
	};
}
