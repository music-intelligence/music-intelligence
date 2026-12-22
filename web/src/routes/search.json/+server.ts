// The command palette's index: every page worth jumping to, as one small list.
// Built from the API (cached for a minute), so new models and judges appear
// without a deploy; specification pages come from the build.
import { PUBLIC_SPEC_URL } from '$app/env/public';
import { APP_TYPE, AREA_LABEL, DEVICE_STATUS, DEVICE_TYPE, NEWS_SECTIONS, SERVICE_KIND, api, hardwareListed, isDevice, isLocalService, seriesHref, serviceHref, type NewsItem } from '#lib/api.ts';
import { CONTENT, datasetSize } from '#lib/datasets.ts';
import { TOPIC } from '#lib/papers.ts';
import { plain } from '#lib/markdown.ts';
import { siteData } from '#lib/server/site.ts';
import type { SearchItem } from '#lib/search.ts';
import { DISCORD_URL } from '#lib/components/Seo.svelte';

const KIND: Record<string, string> = { model: 'Model', library: 'Library' };

export async function GET({ fetch }) {
	const d = await siteData(fetch);
	const title = new Map(d.families.map((f) => [f.code, f.title]));
	const items: SearchItem[] = [];

	const page = (t: string, href: string, sub: string, terms = '') => items.push({ kind: 'page', title: t, href, sub, terms });
	page('Battle', '/battle', 'Listen to two tracks and vote', 'vote listen arena play');
	page('News', '/news', 'Short news on music AI, each story with its source', 'news articles stories press journal newspaper rss feed headlines');
	page('Links', '/news/links', 'What users found about music AI, voted up; the best become News stories', 'links submit post vote hacker news tips leads');
	page('Benchmarks', '/benchmarks', 'All benchmarks and their leaderboards', 'leaderboards rankings');
	page('Benchmarks elsewhere', '/benchmarks/elsewhere', 'Music AI benchmarks run by others: what each measures and how it is scored', 'other external third party benchmarks wildsongbench groovascore songeval muchomusic mmau marble musdb moisesdb leaderboards');
	page('Directory', '/directory', 'Explore music AI models, makers, services and apps', 'catalog overview tools services software libraries vendors');
	page('Models', '/models', 'Every music AI model and library', 'catalog list libraries');
	page('Services', '/services', 'Where to use the models online: services and APIs, with prices', 'services providers api apis platforms aggregators pricing price buy online where');
	page('Apps', '/apps', 'Software to run the models on your own machine', 'local offline desktop plugins vst daw studios engines install run');
	if (hardwareListed(d.services.filter(isDevice).length)) page('Hardware', '/hardware', 'Synths, samplers, pedals and other music gear with AI in it', 'devices gear synthesizer eurorack pedal amp guitar groovebox keyboard');
	if (d.datasets.length) page('Datasets', '/datasets', 'What music AI is trained and tested on, and where that music comes from', 'dataset training data corpus stems midi licence scraped');
	if (d.papers.length) page('Papers', '/papers', 'Research on music AI in plain words', 'paper research arxiv study preprint');
	page('Setup check', '/setup-check', 'Check your headphones or speakers before judging', 'headphones speakers stereo audio test bass compression');
	page('Compare', '/compare', 'Models side by side', 'versus vs');
	page('Judges', '/judges', 'The judges leaderboard, XP, the Discord and how to take part', 'judges leaderboard xp discord people join');
	page('Makers', '/vendors', 'Companies and labs behind the models', 'vendors companies');
	page('Ideas', '/ideas', 'Ideas for what Music Intelligence should build next: share one, upvote others', 'feature request requests suggest suggestion vote roadmap feedback wishlist');
	page('Rules', '/rules', 'How voting works and what counts', 'guidelines');
	page('Chat', '/chat', 'Talk with other judges, bridged with the Discord', 'chat talk messages channel public discord community conversation');
	page('Our mission', '/about', 'Why we built Music Intelligence and where we’re headed', 'about us mission vision future project roadmap independent');
	page('Brand', '/brand', 'The logo, its colours and the files to download', 'brand logo logos mark press kit media assets colours colors download banner');
	page('Changelog', '/changelog', "What's new on the site, version by version", 'whats new updates release notes version');
	page('Settings', '/settings', 'Your account and preferences', 'account profile');
	page('Home', '/', 'Leaderboards, latest results and how Music Intelligence works', 'start front main');
	page('Inference', '/inference', 'Running the open models: speed, hardware, GPU memory', 'speed fast time realtime gpu memory vram hardware open weights local inference performance');
	page('Data', '/data', 'Open data: votes, results and downloads', 'statistics stats numbers csv json download open aggregates');
	page('Your battles', '/battles', 'Every battle you voted in', 'history votes my');
	page('Your XP', '/xp', 'Your level, achievements and rewards', 'experience level achievements points');
	page('Sign in', '/signin', 'With a passkey or a linked account', 'log in login');
	page('Join', '/signup', 'Create an account so your votes count', 'sign up register account');
	// Personal and admin pages are added in the browser, from the signed-in account.
	items.push({ kind: 'page', title: 'Specification', href: PUBLIC_SPEC_URL.replace(/\/spec\/?$/, '') || PUBLIC_SPEC_URL, sub: 'The open specification: methods, benchmarks and rules', terms: 'specification spec methodology method docs documentation', external: true });
	items.push({ kind: 'page', title: 'Source code', href: 'https://github.com/music-intelligence/music-intelligence', sub: 'On GitHub, MIT licence', terms: 'github code repository open source', external: true });
	items.push({ kind: 'page', title: 'Discord', href: DISCORD_URL, sub: 'Talk to the editors and other judges', terms: 'chat community help', external: true });

	// News stories, newest first: found by their headline, standfirst and section.
	const news = await api<{ items: NewsItem[] }>('/news?limit=80', {}, fetch).catch(() => ({ items: [] as NewsItem[] }));
	for (const n of news.items) {
		const date = n.publishedAt ? new Date(n.publishedAt).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' }) : '';
		items.push({
			kind: 'page',
			title: n.title,
			href: `/news/${n.slug}`,
			sub: ['News', NEWS_SECTIONS[n.section], date].filter(Boolean).join(' · '),
			terms: `news ${n.kind === 'article' ? 'article' : 'brief'} ${plain(n.dek)}`.slice(0, 400)
		});
	}

	for (const f of d.families) {
		const board = d.boards.find((b) => b.family.code === f.code)?.board;
		items.push({
			kind: 'benchmark',
			title: f.title,
			href: `/benchmarks/${f.slug}`,
			code: f.code,
			area: f.area,
			sub: `${AREA_LABEL[f.area]} · ${f.status === 'active' ? `live${board ? `, ${board.rows.length} systems` : ''}` : 'in preparation'}`,
			terms: 'benchmark leaderboard ranking',
			boost: f.status === 'active' ? 10 : 0
		});
	}

	for (const e of d.catalog) {
		const best = Object.entries(e.ratings).sort((a, b) => b[1].rating - a[1].rating)[0];
		const rank = best && best[1].rank ? `#${best[1].rank} in ${title.get(best[0]) ?? best[0]}` : '';
		items.push({
			kind: 'model',
			title: e.name,
			href: `/models/${e.id}`,
			logo: e.logo,
			sub: [e.vendorName, KIND[e.kind] ?? e.kind, rank || (e.status === 'announced' ? 'Announced' : '')].filter(Boolean).join(' · '),
			terms: [e.vendorName, e.vendor, e.id, e.meta.series, e.weights === 'open' ? 'open weights' : '', ...e.capabilities.map((c) => title.get(c) ?? '')].join(' '),
			boost: best ? 20 - Math.min(best[1].rank ?? 20, 20) + 5 : 0
		});
	}

	// Services and apps: found by their name, what they are and the models they offer,
	// so "suno" also finds the places that offer Suno.
	for (const s of d.services) {
		const dv = s.meta.device;
		if (dv) {
			items.push({
				kind: 'hardware',
				title: s.name,
				href: serviceHref(s),
				logo: s.logo,
				sub: `${DEVICE_TYPE[dv.type].label} · ${DEVICE_STATUS[dv.status].label}`,
				terms: [s.id, ...(s.meta.authors ?? []).map((a) => a.name), ...(dv.models ?? []), dv.engine ?? '', s.meta.description, dv.ai, DEVICE_TYPE[dv.type].words, 'hardware device gear'].join(' ')
			});
			continue;
		}
		const local = isLocalService(s);
		const models = [...new Set(s.offers.filter((o) => o.meta.status !== 'removed').map((o) => o.modelName))];
		const makers = [...new Set(s.offers.map((o) => o.vendorName))];
		const what = local
			? (s.meta.app_type ? APP_TYPE[s.meta.app_type].label : 'App')
			: s.meta.kinds.filter((k) => k !== 'local' && k !== 'hybrid' && k !== 'installed').map((k) => SERVICE_KIND[k]?.label ?? k).join(', ');
		items.push({
			kind: local ? 'app' : 'service',
			title: s.name,
			href: serviceHref(s),
			logo: s.logo,
			sub: [what, models.length ? `${models.length} model${models.length === 1 ? '' : 's'}` : ''].filter(Boolean).join(' · '),
			terms: [s.id, ...makers, ...models, ...(s.meta.access ?? []), s.meta.access?.includes('plugin') ? 'vst au daw' : '', local ? 'app local' : 'service provider online'].join(' '),
			boost: Math.min(models.length, 5)
		});
	}

	for (const x of d.datasets) {
		items.push({
			kind: 'dataset',
			title: x.name,
			href: `/datasets/${x.id}`,
			logo: x.logo,
			sub: [x.meta.contents.map((c) => CONTENT[c].label).join(', '), datasetSize(x)].filter(Boolean).join(' · '),
			terms: [x.id, x.meta.publisher, x.vendorName ?? '', x.meta.description, 'dataset training data'].join(' '),
			boost: Math.min(x.models, 5)
		});
	}

	for (const x of d.papers) {
		items.push({
			kind: 'paper',
			title: x.meta.headline,
			href: `/papers/${x.id}`,
			logo: x.logo,
			sub: [x.meta.short, x.meta.topics.map((t) => TOPIC[t].label).join(', ')].join(' · '),
			terms: [x.id, x.name, ...x.meta.authors, ...(x.meta.labs ?? []), x.meta.summary, 'paper research'].join(' ')
		});
	}

	// Benchmark tasks, on their benchmark's page.
	for (const e of d.experiments.filter((e) => e.status !== 'draft')) {
		items.push({
			kind: 'task',
			title: e.task,
			href: `/benchmarks/${e.familySlug}#${e.id}`,
			code: e.family,
			area: d.families.find((f) => f.code === e.family)?.area,
			sub: `${title.get(e.family) ?? e.family} · ${e.status === 'active' ? 'collecting votes' : e.status}`,
			terms: `${e.id} ${e.taskId} task benchmark`
		});
	}

	const series = new Map<string, typeof d.catalog>();
	for (const e of d.catalog) if (e.meta.series) series.set(e.meta.series, [...(series.get(e.meta.series) ?? []), e]);
	for (const [name, es] of series) {
		if (es.length < 2) continue; // a family of one is just its model
		const makers = [...new Set(es.map((e) => e.vendorName))];
		items.push({
			kind: 'family',
			title: name,
			href: seriesHref(name),
			logo: es[0].logo,
			sub: `${makers.join(' & ')} · ${es.length} models`,
			terms: [...makers, ...es.map((e) => e.name)].join(' '),
			boost: es.some((e) => Object.keys(e.ratings).length) ? 10 : 0
		});
	}

	for (const v of d.vendors) {
		items.push({
			kind: 'maker',
			title: v.name,
			href: `/vendors/${v.id}`,
			logo: v.meta?.logo ?? null,
			sub: `${v.models} model${v.models === 1 ? '' : 's'}`,
			terms: v.id
		});
	}

	for (const j of d.judges.filter((j) => j.battles > 0)) {
		items.push({ kind: 'judge', title: j.username, href: `/u/${j.username}`, sub: `${j.ai ? 'AI judge' : 'Judge'} · ${j.battles} battle${j.battles === 1 ? '' : 's'}`, terms: j.ai ? `ai judge ${j.note ?? ''}` : 'judge' });
	}

	for (const doc of __MIB_SPEC_DOCS__) {
		items.push({ kind: 'spec', title: doc.title, href: `${PUBLIC_SPEC_URL}/${doc.id}`, sub: doc.description, terms: 'specification spec', external: true });
	}

	return new Response(JSON.stringify(items), {
		headers: { 'Content-Type': 'application/json; charset=utf-8', 'Cache-Control': 'public, max-age=60' }
	});
}
