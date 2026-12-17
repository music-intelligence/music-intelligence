// A small Markdown renderer for News (articles are written by the team in /admin/news).
// Everything is escaped first, then only these forms become HTML, so a piece can never
// carry markup of its own:
//   ## Heading, ### Subheading        > A pull quote (— Attribution on its last line)
//   - or * list items, 1. numbered     --- a rule
//   ![Alt text](/image.png "Caption")  on its own line: a figure with its caption
//   ``` fenced code ```                **bold**, *italic*, `code`, [a link](https://…)
// Links go to http(s), mailto or a path on this site; anything else stays text.

const esc = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

function safeUrl(raw: string): string | null {
	const u = raw.trim();
	if (/^(https?:\/\/|mailto:)/i.test(u) || (u.startsWith('/') && !u.startsWith('//')) || u.startsWith('#')) return u;
	return null;
}

/** Inline forms, on text that is not yet escaped. */
export function inline(text: string): string {
	// Code spans first, kept aside so nothing inside them is touched.
	const codes: string[] = [];
	let s = text.replace(/`([^`]+)`/g, (_, c: string) => `\u0000${codes.push(`<code>${esc(c)}</code>`) - 1}\u0000`);
	const links: string[] = [];
	s = s.replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, (m, label: string, href: string) => {
		const url = safeUrl(href);
		if (!url) return m;
		const external = /^https?:\/\//i.test(url);
		const attrs = external ? ' target="_blank" rel="noopener noreferrer"' : '';
		return `\u0001${links.push(`<a href="${esc(url)}"${attrs}>${emph(esc(label))}</a>`) - 1}\u0001`;
	});
	s = emph(esc(s));
	s = s.replace(/\u0001(\d+)\u0001/g, (_, i) => links[+i]).replace(/\u0000(\d+)\u0000/g, (_, i) => codes[+i]);
	return s;
}

/** The same text without its marks: links become their words, emphasis and code their text.
 *  For where only plain text goes: search, link previews, feed summaries, the length count. */
export function plain(text: string): string {
	return text
		.replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, '$1')
		.replace(/`([^`]+)`/g, '$1')
		.replace(/\*\*(?=\S)([\s\S]*?\S)\*\*/g, '$1')
		.replace(/(^|[^*\w])\*(?=\S)([^*]*?\S)\*(?!\w)/g, '$1$2')
		.replace(/(^|[^_\w])_(?=\S)([^_]*?\S)_(?!\w)/g, '$1$2');
}

function emph(s: string): string {
	return s
		.replace(/\*\*(?=\S)([\s\S]*?\S)\*\*/g, '<strong>$1</strong>')
		.replace(/(^|[^*\w])\*(?=\S)([^*]*?\S)\*(?!\w)/g, '$1<em>$2</em>')
		.replace(/(^|[^_\w])_(?=\S)([^_]*?\S)_(?!\w)/g, '$1<em>$2</em>')
		.replace(/ -- /g, ' – ');
}

const slugify = (s: string) =>
	s
		.toLowerCase()
		.replace(/[^a-z0-9]+/g, '-')
		.replace(/^-|-$/g, '');

export interface Rendered {
	html: string;
	/** The ## headings, for a contents list. */
	headings: { id: string; text: string }[];
}

export function markdown(src: string): Rendered {
	const lines = src.replace(/\r\n/g, '\n').split('\n');
	const out: string[] = [];
	const headings: Rendered['headings'] = [];
	const used = new Set<string>();
	let i = 0;
	const isBlank = (l: string) => !l.trim();
	const startsBlock = (l: string) => /^(#{2,3}\s|>\s?|[-*]\s|\d+\.\s|---\s*$|```|!\[)/.test(l);

	while (i < lines.length) {
		const line = lines[i];
		if (isBlank(line)) {
			i++;
			continue;
		}
		// Fenced code.
		if (line.startsWith('```')) {
			const code: string[] = [];
			i++;
			while (i < lines.length && !lines[i].startsWith('```')) code.push(lines[i++]);
			i++;
			out.push(`<pre><code>${esc(code.join('\n'))}</code></pre>`);
			continue;
		}
		const h = line.match(/^(#{2,3})\s+(.+)$/);
		if (h) {
			const text = h[2].trim();
			let id = slugify(text) || 'section';
			for (let n = 2; used.has(id); n++) id = `${slugify(text)}-${n}`;
			used.add(id);
			if (h[1].length === 2) headings.push({ id, text });
			out.push(`<h${h[1].length} id="${id}">${inline(text)}</h${h[1].length}>`);
			i++;
			continue;
		}
		if (/^---\s*$/.test(line)) {
			out.push('<hr />');
			i++;
			continue;
		}
		const img = line.match(/^!\[([^\]]*)\]\(([^)\s]+)(?:\s+"([^"]*)")?\)\s*$/);
		if (img) {
			const url = safeUrl(img[2]);
			if (url) {
				const cap = img[3] ?? '';
				out.push(`<figure><img src="${esc(url)}" alt="${esc(img[1])}" loading="lazy" />${cap ? `<figcaption>${inline(cap)}</figcaption>` : ''}</figure>`);
			}
			i++;
			continue;
		}
		if (/^>\s?/.test(line)) {
			const q: string[] = [];
			while (i < lines.length && /^>\s?/.test(lines[i])) q.push(lines[i++].replace(/^>\s?/, ''));
			let cite = '';
			const last = q[q.length - 1]?.match(/^\s*(?:—|--)\s*(.+)$/);
			if (last && q.length > 1) {
				cite = `<cite>${inline(last[1])}</cite>`;
				q.pop();
			}
			const paras = q.join('\n').split(/\n\s*\n/).map((p) => `<p>${inline(p.replace(/\n/g, ' '))}</p>`);
			out.push(`<blockquote>${paras.join('')}${cite}</blockquote>`);
			continue;
		}
		const ul = /^[-*]\s+/;
		const ol = /^\d+\.\s+/;
		if (ul.test(line) || ol.test(line)) {
			const re = ul.test(line) ? ul : ol;
			const tag = re === ul ? 'ul' : 'ol';
			const items: string[] = [];
			while (i < lines.length && (re.test(lines[i]) || (/^\s{2,}\S/.test(lines[i]) && items.length))) {
				if (re.test(lines[i])) items.push(lines[i].replace(re, ''));
				else items[items.length - 1] += ' ' + lines[i].trim();
				i++;
			}
			out.push(`<${tag}>${items.map((t) => `<li>${inline(t)}</li>`).join('')}</${tag}>`);
			continue;
		}
		const para: string[] = [];
		while (i < lines.length && !isBlank(lines[i]) && !(para.length && startsBlock(lines[i]))) para.push(lines[i++]);
		out.push(`<p>${inline(para.join(' '))}</p>`);
	}
	return { html: out.join('\n'), headings };
}
