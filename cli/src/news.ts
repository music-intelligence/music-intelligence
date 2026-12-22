// News drafts from the command line, for the news-desk skill: `mib news recent` lists what
// News already has (to skip duplicates), `mib news draft <file.json>` saves checked stories
// as drafts. Nothing here publishes: an editor reviews each draft in Admin › News. Run with
// `mib remote news …` to work on the server's database.
import { readFileSync } from 'node:fs';
import { closeDb, db, fail } from './env.ts';

const SECTIONS = new Set(['models', 'research', 'apps', 'industry', 'rights', 'culture']);
const BRIEF_MAX = 1000;
const LINK = /\[([^\]]+)\]\(([^)\s]+)\)/g;
const RELATED = /^\/(models\/[a-z0-9._-]+\/[a-z0-9._-]+|(vendors|services|apps|hardware|datasets|papers|model-families|benchmarks)\/[a-z0-9._-]+)$/;

/** What a reader sees: a link counts by its words, not its address (as the API counts). */
const visible = (s: string) => [...s.replace(LINK, '$1')].length;

/** The same addresses the API makes from a headline. */
export function slugOf(title: string): string {
	let s = title
		.toLowerCase()
		.normalize('NFKD')
		.replace(/[̀-ͯ'’]/g, '')
		.replace(/[^a-z0-9]+/g, '-')
		.replace(/^-+|-+$/g, '');
	if (s.length > 80) {
		s = s.slice(0, 80).replace(/-+$/, '');
		const i = s.lastIndexOf('-');
		if (i > 40) s = s.slice(0, i);
	}
	return s;
}

export interface Draft {
	title: string;
	text: string; // the story, Markdown links allowed
	line?: string; // an optional line under it
	section: string;
	source_name: string;
	source_url: string;
	related?: string[]; // catalogue pages the story is about: its logos and cards
	when?: string; // when it happened, ISO 8601; the editor may change it
	slug?: string;
}

/** Problems with a draft; empty when it can be saved. */
export function check(d: Draft): string[] {
	const p: string[] = [];
	const title = (d.title ?? '').trim();
	if ([...title].length < 4 || [...title].length > 110) p.push('the headline is 4 to 110 characters');
	if (!SECTIONS.has(d.section)) p.push(`section is one of ${[...SECTIONS].join(', ')}`);
	if (!d.text?.trim()) p.push('a story needs its text');
	if (visible(d.text ?? '') > 600 || [...(d.text ?? '')].length > 2000) p.push('the text is at most 600 characters (link addresses do not count)');
	if (visible(d.text ?? '') + visible(d.line ?? '') > BRIEF_MAX) p.push(`text and line together are at most ${BRIEF_MAX} characters`);
	if (!/^https?:\/\//.test(d.source_url ?? '')) p.push('source_url is the https:// address of the source');
	if (!d.source_name?.trim() || d.source_name.length > 80) p.push('source_name is the source, in a few words');
	if ((d.related ?? []).length > 8) p.push('at most eight related pages');
	for (const r of d.related ?? []) if (!RELATED.test(r)) p.push(`related ${r} is not a catalogue page (/models/…, /vendors/…, /services/…, /apps/…, /hardware/…, /datasets/…, /papers/…)`);
	for (const [, , href] of (d.text + ' ' + (d.line ?? '')).matchAll(LINK)) {
		if (!href.startsWith('/') && !/^https?:\/\//.test(href)) p.push(`link ${href} is neither a page of this site nor https://`);
	}
	if (d.when && Number.isNaN(Date.parse(d.when))) p.push('when is a date and time, ISO 8601');
	return p;
}

/** Catalogue pages a story names, in its related list or its links, that the catalogue lacks. */
async function missingPages(d: Draft): Promise<string[]> {
	const sql = db();
	const pages = new Set([...(d.related ?? []), ...[...(d.text + ' ' + (d.line ?? '')).matchAll(LINK)].map((m) => m[2]).filter((h) => RELATED.test(h))]);
	const missing: string[] = [];
	for (const page of pages) {
		const [kind, ...rest] = page.slice(1).split('/');
		const id = rest.join('/');
		const table = kind === 'models' ? 'models' : kind === 'vendors' ? 'vendors' : kind === 'datasets' || kind === 'papers' ? kind : kind === 'services' || kind === 'apps' || kind === 'hardware' ? 'services' : null;
		if (!table) continue;
		const [row] = await sql`SELECT 1 FROM ${sql(table)} WHERE id = ${id}`;
		if (!row) missing.push(page);
	}
	return missing;
}

/** What News already has, newest first: to skip stories that are already covered or drafted. */
export async function recent(days = 45) {
	const rows = await db()`
		SELECT slug, status, coalesce(published_at, created_at) AS at, title, source_url, related
		FROM news WHERE coalesce(published_at, created_at) > now() - make_interval(days => ${days})
		ORDER BY coalesce(published_at, created_at) DESC`;
	for (const r of rows) console.log(JSON.stringify({ ...r, at: new Date(r.at).toISOString() }));
	const links = await db()`
		SELECT id, url, title, status, (SELECT count(*)::int FROM news_link_votes v WHERE v.link_id = l.id) AS votes
		FROM news_links l WHERE deleted_at IS NULL AND status = 'open' AND created_at > now() - interval '14 days'
		ORDER BY votes DESC, created_at DESC LIMIT 20`;
	for (const l of links) console.log(JSON.stringify({ link: l.id, url: l.url, title: l.title, votes: l.votes }));
	await closeDb();
}

/** Saves each draft in the file (one object, or a list) unless it fails its checks or repeats a story. */
export async function draft(file: string, dryRun = false) {
	let input: Draft | Draft[];
	try {
		input = JSON.parse(readFileSync(file, 'utf8'));
	} catch (e) {
		fail(`${file}: ${(e as Error).message}`);
	}
	const drafts = Array.isArray(input) ? input : [input];
	const sql = db();
	// The news desk's own account when there is one (mib catalog key news-desk), so its drafts say who wrote them.
	const [author] = await sql`SELECT id FROM users WHERE username = 'news-desk' OR is_admin ORDER BY (username = 'news-desk') DESC, id LIMIT 1`;
	let saved = 0;
	for (const d of drafts) {
		const slug = slugOf(d.slug || d.title || '');
		const problems = check(d);
		if (!slug || slug === 'links') problems.push('the headline needs letters or digits');
		if (problems.length) {
			console.log(`✗ ${d.title}: ${problems.join('; ')}`);
			process.exitCode = 1;
			continue;
		}
		const [dupe] = await sql`
			SELECT slug, status FROM news
			WHERE slug = ${slug} OR (source_url <> '' AND rtrim(source_url, '/') = rtrim(${d.source_url}, '/'))`;
		if (dupe) {
			console.log(`· ${d.title}: already in News as ${dupe.slug} (${dupe.status}), skipped`);
			continue;
		}
		const missing = await missingPages(d);
		if (dryRun) {
			console.log(`✓ ${slug} would be saved${missing.length ? `; not in this catalogue yet: ${missing.join(', ')}` : ''}`);
			continue;
		}
		await sql`
			INSERT INTO news (kind, slug, title, dek, body, section, source_name, source_url, related, status, published_at, author_id)
			VALUES ('brief', ${slug}, ${d.title.trim()}, ${d.text.trim()}, ${(d.line ?? '').trim()}, ${d.section},
				${d.source_name.trim()}, ${d.source_url.trim()}, ${d.related ?? []}, 'draft',
				${d.when ? new Date(d.when) : null}, ${author?.id ?? null})`;
		saved++;
		console.log(`✓ ${slug} saved as a draft${missing.length ? `; publishing waits for these catalogue pages: ${missing.join(', ')}` : ''}`);
	}
	if (!dryRun) console.log(`${saved} of ${drafts.length} saved as drafts; review them in Admin › News.`);
	await closeDb();
}
