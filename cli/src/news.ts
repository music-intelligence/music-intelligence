// News drafts from the command line, for the news-desk skill: `mib news recent` lists what
// News already has (to skip duplicates), `mib news draft <file.json>` saves checked stories
// as drafts, and `mib news publish <file.json>` puts them live at once, except those that say
// why they need an editor ("review"): these wait in Admin › News, and the API tells the editor.
// Neither touches a story News already has. Run with `mib remote news …` for the server's database.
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
	social?: string; // the post for X and other networks, without the link; needed to go live
	review?: string; // why an editor must see it first; it is then kept as a draft
	lead?: number; // the posted link it came from (news recent), whose judge is credited
}

/** Room for a post on X: 280, less the short link and the blank line before it. */
const SOCIAL_MAX = 240;
/** As X counts: wide characters and emoji twice, and a name that looks like an address 23 (as in the API). */
const socialLen = (s: string) =>
	[...s].reduce((n, c) => n + (c.codePointAt(0)! > 4351 && !(c >= '\u2000' && c <= '\u2037') ? 2 : 1), 0) +
	(s.match(/\b[a-z0-9-]+(\.[a-z0-9-]+)*\.(ai|com|org|net|io|fm|xyz|co|app|dev|me|tv|ly|music)\b/gi) ?? []).reduce((n, m) => n + 23 - m.length, 0);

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
	if (d.social !== undefined) {
		const post = d.social.trim();
		if (socialLen(post) > SOCIAL_MAX) p.push(`social is ${socialLen(post)} long; at most ${SOCIAL_MAX}, the link needs the rest`);
		if (/https?:\/\/|\]\(|(^|\s)[#@]\w/.test(post)) p.push('social has no links, hashtags or @names: the link is added');
		if (/(…|\.\.\.)$/.test(post)) p.push('social ends with a whole sentence');
	}
	if ([...(d.review ?? '')].length > 800) p.push('review is at most 800 characters');
	if (d.lead !== undefined && !Number.isInteger(d.lead)) p.push('lead is the number of a posted link');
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

const DAY = 86_400_000;

/** Why a story needs an editor before it goes live; empty when it doesn't. */
export function holds(d: Draft, now = Date.now()): string[] {
	const h: string[] = [];
	if (d.review?.trim()) h.push(d.review.trim());
	const at = d.when ? Date.parse(d.when) : NaN;
	if (Number.isNaN(at)) h.push('No confirmed date.');
	else if (at > now + DAY) h.push('Its date is in the future.');
	else if (at < now - 7 * DAY) h.push('It happened more than 7 days ago.');
	return h;
}

/** Saves each story in the file (one object, or a list) unless it fails its checks or repeats a
 *  story: as a draft, or live with `publish` when nothing holds it back. */
export async function draft(file: string, dryRun = false, publish = false) {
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
	// Until its migration is on the server, there is nowhere to keep a reason (0040) or a post (0041).
	const has = async (column: string) => (await sql`SELECT 1 FROM information_schema.columns WHERE table_name = 'news' AND column_name = ${column}`).length > 0;
	const [canNote, canPost] = [await has('review_note'), await has('social')];
	let saved = 0;
	let live = 0;
	for (const d of drafts) {
		const slug = slugOf(d.slug || d.title || '');
		const problems = check(d);
		if (publish && !d.social?.trim()) problems.push('a story that goes live needs its social post');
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
		const held = publish ? holds(d) : [];
		const goLive = publish && !held.length;
		if (goLive && (missing.length || d.related?.some((r) => r.startsWith('/datasets/')))) {
			console.log(`✗ ${slug} not saved: ${missing.length ? `add these to the catalogue, then run this again: ${missing.join(', ')}` : 'dataset pages are not public, leave them out of related'}`);
			process.exitCode = 1;
			continue;
		}
		if (dryRun && publish) {
			console.log(goLive ? `✓ ${slug} would be published` : `✓ ${slug} would be kept as a draft: ${held.join(' ')}`);
			continue;
		}
		if (dryRun) {
			console.log(`✓ ${slug} would be saved${missing.length ? `; not in this catalogue yet: ${missing.join(', ')}` : ''}`);
			continue;
		}
		// A time later today (noon, when only the day is known) must not hide a live story until then.
		const when = d.when ? new Date(goLive ? Math.min(Date.parse(d.when), Date.now()) : d.when) : null;
		const [row] = await sql`
			INSERT INTO news (kind, slug, title, dek, body, section, source_name, source_url, related, status, published_at, author_id)
			VALUES ('brief', ${slug}, ${d.title.trim()}, ${d.text.trim()}, ${(d.line ?? '').trim()}, ${d.section},
				${d.source_name.trim()}, ${d.source_url.trim()}, ${d.related ?? []}, ${goLive ? 'published' : 'draft'},
				${when}, ${author?.id ?? null}) RETURNING id`;
		if (d.social && canPost) await sql`UPDATE news SET social = ${d.social.trim()} WHERE id = ${row.id}`;
		if (held.length && canNote) await sql`UPDATE news SET review_note = ${held.join(' ')} WHERE id = ${row.id}`;
		// The API credits the link's judge once the story is live.
		if (d.lead) await sql`UPDATE news_links SET news_id = ${row.id}, status = 'drafted' WHERE id = ${d.lead} AND status = 'open' AND deleted_at IS NULL`;
		saved++;
		if (goLive) {
			live++;
			console.log(`✓ ${slug} published: /news/${slug}`);
		} else if (publish) console.log(`✓ ${slug} kept as a draft for the editor: ${held.join(' ')}`);
		else console.log(`✓ ${slug} saved as a draft${missing.length ? `; publishing waits for these catalogue pages: ${missing.join(', ')}` : ''}`);
	}
	if (!dryRun) console.log(`${live ? `${live} published, ` : ''}${saved - live} of ${drafts.length} saved as drafts; review them in Admin › News.`);
	await closeDb();
}
