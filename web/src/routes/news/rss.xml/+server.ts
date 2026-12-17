// News as an RSS 2.0 feed: the latest articles and short news, with each article's whole text.
import { api, NEWS_SECTIONS, type NewsItem } from '#lib/api.ts';
import { inline, markdown, plain } from '#lib/markdown.ts';

const x = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
const cdata = (s: string) => `<![CDATA[${s.replace(/]]>/g, ']]]]><![CDATA[>')}]]>`;

export async function GET({ fetch, url }) {
	const { items } = await api<{ items: NewsItem[] }>('/news?limit=40', {}, fetch);
	// Bodies are only on single pieces: fetch the articles' (few, and served from the API's memory).
	const full = await Promise.all(
		items.map((n) => (n.kind === 'article' || n.words ? api<NewsItem>(`/news/${encodeURIComponent(n.slug)}`, {}, fetch).catch(() => n) : Promise.resolve(n)))
	);
	const origin = url.origin;
	const abs = (html: string) => html.replace(/(href|src)="\//g, `$1="${origin}/`);
	const entries = full.map((n) => {
		const link = `${origin}/news/${n.slug}`;
		const body = n.body ? abs(markdown(n.body).html) : '';
		const source = n.sourceUrl ? `<p>Source: <a href="${x(n.sourceUrl)}">${x(n.sourceName || n.sourceUrl)}</a></p>` : '';
		const content = `${n.dek ? `<p><strong>${abs(inline(n.dek))}</strong></p>` : ''}${body}${source}`;
		return `<item>
<title>${x(n.title)}</title>
<link>${link}</link>
<guid isPermaLink="true">${link}</guid>
<pubDate>${new Date(n.publishedAt!).toUTCString()}</pubDate>
<category>${x(NEWS_SECTIONS[n.section])}</category>
${n.author ? `<dc:creator>${x(n.author.name || '@' + n.author.username)}</dc:creator>` : ''}
<description>${x(n.dek ? plain(n.dek) : n.title)}</description>
<content:encoded>${cdata(content)}</content:encoded>
</item>`;
	});
	const xml = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:atom="http://www.w3.org/2005/Atom">
<channel>
<title>News in AI music · Music Intelligence</title>
<link>${origin}/news</link>
<atom:link href="${origin}/news/rss.xml" rel="self" type="application/rss+xml" />
<description>News in AI music: new models, research, apps, and the deals and rulings that matter, each with its source.</description>
<language>en</language>
${items[0]?.publishedAt ? `<lastBuildDate>${new Date(items[0].publishedAt).toUTCString()}</lastBuildDate>` : ''}
${entries.join('\n')}
</channel>
</rss>`;
	return new Response(xml, { headers: { 'Content-Type': 'application/rss+xml; charset=utf-8', 'Cache-Control': 'public, max-age=300' } });
}
