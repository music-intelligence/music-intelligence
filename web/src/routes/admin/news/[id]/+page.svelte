<script lang="ts">
	// Writing a story for News: the form on the left, the story as readers will see it on the right.
	import { goto, beforeNavigate, invalidateAll } from '$app/navigation';
	import PageHead from '#lib/components/admin/PageHead.svelte';
	import Select from '#lib/components/ui/Select.svelte';
	import Switch from '#lib/components/ui/Switch.svelte';
	import NewsProse from '#lib/components/news/NewsProse.svelte';
	import NewsRelatedField from '#lib/components/news/NewsRelatedField.svelte';
	import NewsPlate from '#lib/components/news/NewsPlate.svelte';
	import { inline, markdown, plain } from '#lib/markdown.ts';
	import { api, ApiError, NEWS_SECTIONS, NEWS_TONE, readingMinutes, type NewsItem, type NewsKind, type NewsSection } from '#lib/api.ts';

	let { data } = $props();

	// The form, from the story (or empty for a new one).
	const toLocal = (iso: string | null | undefined) => {
		if (!iso) return '';
		const d = new Date(iso);
		return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
	};
	function fromItem(n: NewsItem | null, kind: NewsKind) {
		return {
			kind: n?.kind ?? kind,
			title: n?.title ?? '',
			slug: n?.slug ?? '',
			dek: n?.dek ?? '',
			body: n?.body ?? '',
			section: (n?.section ?? 'models') as NewsSection,
			sourceName: n?.sourceName ?? (n ? '' : (data.lead?.site ?? '')),
			sourceUrl: n?.sourceUrl ?? (n ? '' : (data.lead?.url ?? '')),
			related: [...(n?.related ?? [])],
			imageUrl: n?.imageUrl ?? '',
			imageCaption: n?.imageCaption ?? '',
			featured: n?.featured ?? false,
			status: n?.status ?? ('draft' as 'draft' | 'published'),
			when: toLocal(n?.publishedAt)
		};
	}
	// svelte-ignore state_referenced_locally
	let f = $state(fromItem(data.item, data.kind));
	// svelte-ignore state_referenced_locally
	let saved = $state(JSON.stringify(f));
	// svelte-ignore state_referenced_locally
	let slugTouched = $state(!!data.item);
	$effect(() => {
		// From the plain object, so this effect reads only the loaded story, never the form.
		const next = fromItem(data.item, data.kind);
		f = next;
		saved = JSON.stringify(next);
		slugTouched = !!data.item;
	});
	const dirty = $derived(JSON.stringify(f) !== saved);
	const article = $derived(f.kind === 'article');
	// A short story's text and the line under it, together; the API holds it to this.
	const BRIEF_MAX = 1000;
	const briefLength = $derived(plain(f.dek.trim()).length + plain(f.body.trim()).length);

	const autoSlug = (t: string) =>
		t
			.toLowerCase()
			.normalize('NFKD')
			.replace(/[̀-ͯ]/g, '')
			.replace(/['’]/g, '')
			.replace(/[^a-z0-9]+/g, '-')
			.replace(/^-|-$/g, '')
			.slice(0, 80)
			.replace(/-[^-]*$/, (m) => (m.length > 1 ? m : ''));
	$effect(() => {
		if (!slugTouched) f.slug = autoSlug(f.title);
	});

	const rendered = $derived(markdown(f.body));
	const words = $derived(f.body.trim() ? f.body.trim().split(/\s+/).length : 0);
	const sections = Object.entries(NEWS_SECTIONS).map(([value, label]) => ({ value, label }));

	let busy = $state(false);
	let problem = $state('');
	let note = $state('');

	async function save(status?: 'draft' | 'published') {
		problem = '';
		note = '';
		busy = true;
		const next = { ...f, status: status ?? f.status };
		try {
			const body = {
				kind: next.kind,
				slug: next.slug,
				title: next.title,
				dek: next.dek,
				body: next.body,
				section: next.section,
				sourceName: next.sourceName,
				sourceUrl: next.sourceUrl,
				related: next.related,
				imageUrl: next.imageUrl,
				imageCaption: next.imageCaption,
				featured: next.featured,
				status: next.status,
				publishedAt: next.when ? new Date(next.when).toISOString() : null,
				lead: data.item ? undefined : data.lead?.id
			};
			const n = data.item
				? await api<NewsItem>(`/admin/news/${data.item.id}`, { method: 'PUT', json: body })
				: await api<NewsItem>('/admin/news', { method: 'POST', json: body });
			const stored = fromItem(n, n.kind);
			f = stored;
			saved = JSON.stringify(stored);
			slugTouched = true;
			note = n.status === 'published' ? (n.publishedAt && +new Date(n.publishedAt) > Date.now() ? 'Scheduled.' : 'Published.') : 'Draft saved.';
			if (!data.item) await goto(`/admin/news/${n.id}`, { replaceState: true, invalidateAll: true });
			else await invalidateAll();
		} catch (e) {
			if (!(e instanceof ApiError)) console.error(e);
			problem = e instanceof ApiError ? e.message : 'Could not save. Try again.';
		} finally {
			busy = false;
		}
	}

	async function remove() {
		if (!data.item || !confirm(`Delete “${data.item.title}”? This cannot be undone.`)) return;
		await api(`/admin/news/${data.item.id}`, { method: 'DELETE' });
		saved = JSON.stringify(f);
		await goto('/admin/news', { invalidateAll: true });
	}

	beforeNavigate(({ cancel, type }) => {
		if (dirty && !busy && type !== 'leave' && !confirm('Leave without saving your changes?')) cancel();
	});
	function keys(e: KeyboardEvent) {
		if ((e.metaKey || e.ctrlKey) && e.key === 's') {
			e.preventDefault();
			if (!busy) save();
		}
	}

	const scheduled = $derived(f.status === 'published' && f.when && +new Date(f.when) > Date.now());
	const live = $derived(data.item?.status === 'published' && !scheduled);
	let showHelp = $state(false);
</script>

<svelte:window onkeydown={keys} onbeforeunload={(e) => dirty && e.preventDefault()} />
<svelte:head><title>Admin · {data.item ? 'Edit story' : 'New story'} · Music Intelligence</title></svelte:head>

<div class="a-page">
	<PageHead title={data.item ? 'Edit story' : article ? 'New long read' : 'New short story'} crumbs={[{ href: '/admin/news', label: 'News' }]}>
		{#snippet actions()}
			<span class="state mono" class:dirty>{dirty ? 'Unsaved changes' : data.item ? (f.status === 'draft' ? 'Draft' : scheduled ? 'Scheduled' : 'Published') : 'Not saved yet'}</span>
			{#if live}<a class="btn btn-sm" href="/news/{f.slug}" target="_blank" rel="noopener">View</a>{/if}
		{/snippet}
	</PageHead>
	{#if data.lead}
		<p class="from-lead">From a link <a href="/u/{encodeURIComponent(data.lead.author.username)}">@{data.lead.author.username}</a> posted: <a href={data.lead.url} target="_blank" rel="noopener noreferrer">{data.lead.title}</a>. Publishing credits them under the story and gives them XP.</p>
	{/if}

	<div class="desk">
		<form class="form" onsubmit={(e) => (e.preventDefault(), save())}>
			<div class="kinds" role="radiogroup" aria-label="Kind">
				<button type="button" role="radio" aria-checked={!article} class:on={!article} onclick={() => ((f.kind = 'brief'), (f.featured = false))}>
					<b>Short story</b><span>A few lines and its source, read whole in the feed</span>
				</button>
				<button type="button" role="radio" aria-checked={article} class:on={article} onclick={() => (f.kind = 'article')}>
					<b>Long read</b><span>An article with a body, opened on its own page</span>
				</button>
			</div>

			<label class="fld">
				<span class="lab">Headline <em class="mono" class:over={f.title.length > 160}>{f.title.length}/160</em></span>
				<input type="text" class="hl" bind:value={f.title} placeholder={article ? 'What the story says, in a line' : 'What happened'} maxlength="200" />
			</label>

			<label class="fld">
				<span class="lab">
					{article ? 'Standfirst' : 'Text'}
					{#if article}<em class="mono" class:over={plain(f.dek).length > 600}>{plain(f.dek).length}/600</em>{:else}<em class="mono" class:over={briefLength > BRIEF_MAX}>{briefLength}/{BRIEF_MAX.toLocaleString('en-GB')}</em>{/if}
				</span>
				<textarea rows={article ? 3 : 5} bind:value={f.dek} placeholder={article ? 'Two sentences under the headline: why it matters' : 'What happened, who did it, and why it matters, in two to four sentences. Link what you name: [Lyria 4](/models/google/lyria-4), [the paper](https://…)'}></textarea>
			</label>

			<div class="row2">
				<Select label="Section" value={f.section} options={sections} onchange={(v) => (f.section = v as NewsSection)} />
				<label class="fld">
					<span class="lab">Address</span>
					<span class="slug"><span class="mono">/news/</span><input type="text" bind:value={f.slug} oninput={() => (slugTouched = true)} /></span>
				</label>
			</div>

			<label class="fld">
				<span class="lab">
					{article ? 'Body' : 'A line under it (optional)'}
					<em class="mono">{words} words{article && words ? ` · ${readingMinutes(words)} min read` : ''}</em>
					<button type="button" class="help-t" onclick={() => (showHelp = !showHelp)}>{showHelp ? 'Hide formatting' : 'Formatting'}</button>
				</span>
				{#if showHelp}
					<div class="help mono">
						<span>## Heading</span><span>### Subheading</span><span>**bold** *italic*</span><span>[link](https://…)</span>
						<span>- list item</span><span>1. numbered</span><span>&gt; pull quote</span><span>&gt; — Who said it</span>
						<span>![alt](/img.png "Caption")</span><span>---</span><span>`code`</span>
					</div>
				{/if}
				<textarea class="body mono" rows={article ? 22 : 2} bind:value={f.body} placeholder={article ? 'Write in Markdown. A first paragraph that earns the second.' : 'A link to try it, or one more fact: [Try it](https://…)'}></textarea>
			</label>

			<fieldset>
				<legend>Source</legend>
				<div class="row2">
					<label class="fld"><span class="lab">Name</span><input type="text" bind:value={f.sourceName} placeholder="The Verge" /></label>
					<label class="fld"><span class="lab">Link</span><input type="text" bind:value={f.sourceUrl} placeholder="https://…" /></label>
				</div>
			</fieldset>

			<fieldset>
				<legend>In the catalogue</legend>
				<p class="hint">The models, makers and apps the story is about: shown as cards under it. If one is missing, add it to the catalogue first.</p>
				<NewsRelatedField bind:value={f.related} />
			</fieldset>

			{#if article}
				<fieldset>
					<legend>Cover</legend>
					<div class="row2">
						<label class="fld"><span class="lab">Image</span><input type="text" bind:value={f.imageUrl} placeholder="https://… or /… (empty: drawn waveforms)" /></label>
						<label class="fld"><span class="lab">Caption</span><input type="text" bind:value={f.imageCaption} placeholder="What it shows, and its credit" /></label>
					</div>
					<div class="sw"><Switch bind:checked={f.featured} label="Lead story: the big one on the front page while it is the newest lead" /></div>
				</fieldset>
			{/if}

			<fieldset>
				<legend>Publishing</legend>
				<label class="fld when">
					<span class="lab">Date and time</span>
					<input type="datetime-local" bind:value={f.when} />
					<span class="hint">Empty: now, when you publish. In the future: it appears then.</span>
				</label>
			</fieldset>

			{#if problem}<p class="error">{problem}</p>{/if}
			<div class="actions">
				{#if data.item}<button type="button" class="btn btn-sm btn-ghost danger" onclick={remove} disabled={busy}>Delete</button>{/if}
				<span class="note mono">{note}</span>
				{#if f.status === 'published' && data.item}
					<button type="button" class="btn" onclick={() => save('draft')} disabled={busy}>Unpublish</button>
					<button type="submit" class="btn btn-signal" disabled={busy || !dirty}>{busy ? 'Saving…' : 'Update'}</button>
				{:else}
					<button type="submit" class="btn" disabled={busy}>{busy ? 'Saving…' : 'Save draft'}</button>
					<button type="button" class="btn btn-signal" onclick={() => save('published')} disabled={busy}>{f.when && +new Date(f.when) > Date.now() ? 'Schedule' : 'Publish'}</button>
				{/if}
			</div>
			<p class="hint">⌘S saves.</p>
		</form>

		<section class="preview" aria-label="Preview" style:--tone={NEWS_TONE[f.section]}>
			<p class="pv-h mono">Preview</p>
			<div class="pv">
				<p class="pv-sec mono">{NEWS_SECTIONS[f.section]}{article ? ' · Long read' : ' · Short story'}</p>
				<h2 class:brief={!article}>{f.title || 'Headline'}</h2>
				{#if article}
					{#if f.dek}<p class="pv-dek">{@html inline(f.dek)}</p>{/if}
					<div class="pv-cover">
						{#if f.imageUrl}<img src={f.imageUrl} alt="" />{:else}<NewsPlate seed={f.slug || 'preview'} tone={NEWS_TONE[f.section]} ratio="21 / 9" size="sm" />{/if}
					</div>
				{:else if f.dek}
					<p class="pv-lede">{@html inline(f.dek)}</p>
				{/if}
				{#if rendered.html}<NewsProse html={rendered.html} drop={article} small={!article} />{:else if article}<p class="muted">The body appears here as you write it.</p>{/if}
			</div>
		</section>
	</div>
</div>

<style>
	.from-lead {
		margin: 0 0 18px;
		padding: 10px 14px;
		border-radius: 10px;
		background: var(--signal-soft);
		color: var(--ink-2);
		font-size: 0.88rem;
	}
	.from-lead a {
		color: var(--ink);
	}
	.desk {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		gap: 36px;
		align-items: start;
	}
	.form {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.kinds {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 8px;
	}
	.kinds button {
		display: flex;
		flex-direction: column;
		gap: 3px;
		padding: 11px 14px;
		border: 1px solid var(--line-strong);
		border-radius: 10px;
		background: var(--bg);
		color: var(--ink);
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.kinds button span {
		font-size: 0.8rem;
		color: var(--muted);
	}
	.kinds button.on {
		border-color: var(--signal);
		box-shadow: 0 0 0 3px color-mix(in srgb, var(--signal) 15%, transparent);
	}
	.fld {
		display: flex;
		flex-direction: column;
		gap: 6px;
		margin: 0;
	}
	.lab {
		display: flex;
		align-items: baseline;
		gap: 10px;
		font-size: 0.84rem;
		font-weight: 560;
		color: var(--ink-2);
	}
	.lab em {
		font-style: normal;
		font-weight: 400;
		font-size: 0.7rem;
		color: var(--muted);
	}
	.lab em.over {
		color: var(--bad);
	}
	.hl {
		font-size: 1.15rem;
		font-weight: 600;
	}
	.row2 {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 12px;
		align-items: end;
	}
	.slug {
		display: flex;
		align-items: center;
		border: 1px solid var(--line-strong);
		border-radius: 9px;
		background: var(--bg);
		overflow: hidden;
	}
	.slug .mono {
		padding-left: 12px;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.slug input {
		border: 0;
		padding-left: 2px;
		box-shadow: none;
	}
	textarea.body {
		font-size: 0.86rem;
		line-height: 1.6;
		resize: vertical;
	}
	.help-t {
		margin-left: auto;
		padding: 0;
		border: 0;
		background: none;
		color: var(--signal-ink);
		font: inherit;
		font-weight: 500;
		font-size: 0.78rem;
		cursor: pointer;
	}
	.help {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 14px;
		padding: 10px 12px;
		border-radius: 8px;
		background: var(--surface-2);
		font-size: 0.74rem;
		color: var(--ink-2);
	}
	fieldset {
		margin: 0;
		padding: 14px 0 0;
		border: 0;
		border-top: 1px solid var(--line);
	}
	legend {
		padding: 0 0 8px;
		font: 500 0.66rem/1 var(--font-mono);
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.sw {
		margin-top: 12px;
	}
	input[type='datetime-local'] {
		width: fit-content;
		padding: 9px 12px;
		border: 1px solid var(--line-strong);
		border-radius: 9px;
		background: var(--bg);
		color: var(--ink);
		font: inherit;
	}
	.when .hint {
		margin: 0;
	}
	.actions {
		display: flex;
		align-items: center;
		gap: 10px;
		padding-top: 14px;
		border-top: 1px solid var(--line);
	}
	.note {
		flex: 1;
		font-size: 0.74rem;
		color: var(--ok);
	}
	.danger {
		color: var(--bad);
	}
	.state {
		font-size: 0.72rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.state.dirty {
		color: var(--signal-ink);
	}
	/* Preview */
	.preview {
		position: sticky;
		top: 80px;
		max-height: calc(100vh - 100px);
		overflow: auto;
		border: 1px solid var(--line);
		background: var(--bg);
	}
	.pv-h {
		position: sticky;
		top: 0;
		z-index: 1;
		margin: 0;
		padding: 9px 16px;
		border-bottom: 1px solid var(--line);
		background: var(--chrome);
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.pv {
		padding: 22px 26px 30px;
	}
	.pv-sec {
		margin: 0;
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: color-mix(in srgb, var(--tone) 85%, var(--ink));
	}
	.pv h2 {
		margin: 12px 0 0;
		font-size: 2.1rem;
		font-weight: 760;
		line-height: 1.04;
		letter-spacing: -0.04em;
		text-wrap: balance;
	}
	.pv h2.brief {
		font-size: 1.6rem;
	}
	.pv-dek {
		margin: 14px 0 0;
		font-size: 1.1rem;
		line-height: 1.5;
		color: var(--ink-2);
	}
	.pv-lede {
		margin: 16px 0 0;
		font-size: 1.1rem;
		line-height: 1.6;
	}
	.pv-cover {
		margin: 20px 0 24px;
	}
	.pv-cover img {
		display: block;
		width: 100%;
		aspect-ratio: 21 / 9;
		object-fit: cover;
	}
	.muted {
		color: var(--muted);
	}
	@media (max-width: 1100px) {
		.desk {
			grid-template-columns: 1fr;
		}
		.preview {
			position: static;
			max-height: none;
		}
	}
</style>
