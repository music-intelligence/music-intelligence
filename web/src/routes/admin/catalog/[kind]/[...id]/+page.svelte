<script lang="ts">
	// One catalog entry as YAML, checked as you type (the same checks as a save), with its
	// logo or screenshots and its history beside it. A new entry starts from a skeleton.
	import { goto, beforeNavigate } from '$app/navigation';
	import YAML from 'yaml';
	import PageHead from '#lib/components/admin/PageHead.svelte';
	import Ago from '#lib/components/Ago.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import { api, ApiError, CATALOG_KINDS, catalogPage, screenshotSrc, type CatalogRevision } from '#lib/api.ts';

	let { data } = $props();

	const today = () => new Date().toISOString().slice(0, 10);
	const SKELETON: Record<string, () => Record<string, unknown>> = {
		vendor: () => ({ id: 'maker-id', name: 'Maker', url: 'https://' }),
		model: () => ({ id: 'vendor-id/model-id', vendor: 'vendor-id', name: 'Model name', kind: 'model', status: 'available', weights: 'closed', capabilities: ['C1'], released: today(), description: 'What it does, in a few sentences.' }),
		service: () => ({ id: 'service-id', name: 'Service', url: 'https://', kinds: ['app'], description: 'What it is and who runs it.', verified: today(), offers: [] }),
		dataset: () => ({ id: 'dataset-id', name: 'Dataset', url: 'https://', publisher: 'Who published it', description: 'What is in it and what it is known for.', used_for: ['training'], contents: ['recordings'], verified: today() }),
		paper: () => ({ id: 'paper-id', name: 'The paper’s full title', short: 'What it introduces', headline: 'What it is about, in one plain line', url: 'https://arxiv.org/abs/', authors: ['First Author'], published: today(), topics: ['generation'], summary: 'What it does and why it matters, in plain words.', verified: today() })
	};
	const toYAML = (d: Record<string, unknown>) => YAML.stringify(d, { lineWidth: 0 });
	const initial = () => toYAML(data.doc ?? SKELETON[data.kind]?.() ?? {});

	// svelte-ignore state_referenced_locally
	let text = $state(initial());
	// svelte-ignore state_referenced_locally
	let saved = $state(initial());
	// svelte-ignore state_referenced_locally
	let base = $state(data.updatedAt);
	let source = $state('');
	let note = $state('');
	$effect(() => {
		const t = initial();
		text = t;
		saved = t;
		base = data.updatedAt;
		source = '';
		note = '';
	});
	const dirty = $derived(text !== saved);
	beforeNavigate((nav) => {
		if (dirty && !busy && !confirm('Leave without saving your changes?')) nav.cancel();
	});

	// The document as parsed, or why it does not parse.
	const parsed = $derived.by((): { doc?: Record<string, unknown>; error?: string } => {
		try {
			const d = YAML.parse(text);
			return d && typeof d === 'object' && !Array.isArray(d) ? { doc: d } : { error: 'The entry is a mapping of fields.' };
		} catch (e) {
			return { error: (e as Error).message.split('\n')[0] };
		}
	});
	const id = $derived(data.kind === 'registry' ? data.id : String(parsed.doc?.id ?? ''));

	// Checked a moment after typing stops.
	let errors = $state<string[]>([]);
	let warnings = $state<string[]>([]);
	let checking = $state(false);
	let timer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		const doc = parsed.doc;
		const at = id;
		clearTimeout(timer);
		if (!doc || !at) return;
		timer = setTimeout(async () => {
			checking = true;
			try {
				const r = await api<{ errors: string[]; warnings: string[] }>(`/admin/catalog/${data.kind}/${at}`, { method: 'PUT', json: { doc, check: true } });
				errors = r.errors;
				warnings = r.warnings;
			} catch (e) {
				errors = [e instanceof ApiError ? e.message : 'Could not check it.'];
			} finally {
				checking = false;
			}
		}, 500);
	});

	let busy = $state(false);
	let problem = $state('');
	async function save() {
		if (!parsed.doc) return;
		busy = true;
		problem = '';
		try {
			const r = await api<{ action: string; warnings: string[] }>(`/admin/catalog/${data.kind}/${id}`, {
				method: 'PUT',
				json: { doc: parsed.doc, source: source.trim(), note: note.trim(), base: data.id ? base : undefined }
			});
			saved = text;
			if (r.action === 'create' || id !== data.id) await goto(`/admin/catalog/${data.kind}/${id}`, { invalidateAll: true });
			else await goto(location.pathname, { invalidateAll: true });
		} catch (e) {
			problem = e instanceof ApiError ? e.message : 'Could not save it. Try again.';
		} finally {
			busy = false;
		}
	}
	async function remove() {
		const why = prompt(`Delete ${data.kind} ${data.id}? It stays in the history. Say why (optional):`);
		if (why === null) return;
		busy = true;
		problem = '';
		try {
			await api(`/admin/catalog/${data.kind}/${data.id}`, { method: 'DELETE', json: { note: why } });
			saved = text;
			await goto('/admin/catalog', { invalidateAll: true });
		} catch (e) {
			problem = e instanceof ApiError ? e.message : 'Could not delete it.';
		} finally {
			busy = false;
		}
	}

	// Pictures: upload, then name the file in the entry.
	let uploading = $state(false);
	async function upload(what: 'logo' | 'screenshot', files: FileList | null) {
		const file = files?.[0];
		if (!file || !parsed.doc) return;
		uploading = true;
		problem = '';
		try {
			const form = new FormData();
			form.set('kind', what);
			form.set('file', file);
			if (what === 'screenshot') form.set('service', id);
			const r = await api<{ file: string }>('/admin/catalog-media', { method: 'POST', body: form });
			const doc = { ...parsed.doc };
			if (what === 'logo') doc.logo = r.file;
			else doc.screenshots = [...((doc.screenshots as unknown[]) ?? []), { file: r.file, caption: 'What it shows', source: String(doc.url ?? 'https://') }];
			text = toYAML(doc);
		} catch (e) {
			problem = e instanceof ApiError ? e.message : 'The upload did not work.';
		} finally {
			uploading = false;
		}
	}
	const logo = $derived(typeof parsed.doc?.logo === 'string' ? parsed.doc.logo : null);
	const shots = $derived((parsed.doc?.screenshots as { file: string; caption: string }[] | undefined) ?? []);

	// History: open one revision to see what changed.
	let open = $state<number | null>(null);
	let detail = $state<CatalogRevision | null>(null);
	async function show(r: CatalogRevision) {
		if (open === r.id) {
			open = null;
			return;
		}
		open = r.id;
		detail = null;
		detail = await api<CatalogRevision>(`/catalog/revisions/${r.id}`);
	}
	const field = (v: unknown) => (v === undefined ? '—' : YAML.stringify(v, { lineWidth: 0 }).trim());
	const who = (r: CatalogRevision) => r.byName || r.by || (r.action === 'import' ? 'git' : 'someone');
	const ACTION = { create: 'Added', update: 'Changed', delete: 'Deleted', import: 'Imported' };
	const page = $derived(data.id ? catalogPage(data.kind, data.id) : null);
	const title = $derived(data.id ? String(data.doc?.name ?? data.id) : `New ${CATALOG_KINDS[data.kind].toLowerCase()}`);
	const canSave = $derived(!!parsed.doc && !!id && !errors.length && dirty && !checking && (data.kind === 'registry' || !!source.trim()));
</script>

<svelte:head><title>{title} · Catalog · Admin</title></svelte:head>

<div class="a-page">
	<PageHead {title} crumbs={[{ href: '/admin/catalog', label: 'Catalog' }]} summary={data.id ? `${CATALOG_KINDS[data.kind]} ${data.id}` : 'Fill in the skeleton; the id is permanent once saved.'}>
		{#snippet actions()}
			{#if page}<a class="btn btn-sm" href={page}>Open page</a>{/if}
			{#if data.id && data.kind !== 'registry'}<button class="btn btn-sm" onclick={remove} disabled={busy}>Delete</button>{/if}
		{/snippet}
	</PageHead>

	<div class="frame"><div class="grid">
		<section class="edit">
			<textarea class="yaml" bind:value={text} spellcheck="false" autocapitalize="off" aria-label="The entry as YAML" rows="30"></textarea>
			<div class="checks" aria-live="polite">
				{#if parsed.error}
					<p class="err">YAML: {parsed.error}</p>
				{:else}
					{#each errors as e, i (i)}<p class="err">{e}</p>{/each}
					{#each warnings as w, i (i)}<p class="warn">{w}</p>{/each}
					{#if !errors.length && !warnings.length && !checking}<p class="ok">Checks pass.</p>{/if}
				{/if}
			</div>
			<div class="save">
				<label class="grow">
					<span>Source {#if data.kind !== 'registry'}<b>needed</b>{/if}</span>
					<input bind:value={source} placeholder="The page this comes from, or a few words" maxlength="2000" />
				</label>
				<label class="grow">
					<span>Note</span>
					<input bind:value={note} placeholder="What changed and why (optional)" maxlength="1000" />
				</label>
				<button class="btn btn-signal" onclick={save} disabled={!canSave || busy}>{busy ? 'Saving…' : data.id ? 'Save' : 'Create'}</button>
			</div>
			{#if problem}<p class="err">{problem}</p>{/if}
		</section>

		<aside>
			{#if data.kind !== 'registry' && data.kind !== 'dataset' && data.kind !== 'paper'}
				<h2>Logo</h2>
				<div class="logo-row">
					{#if logo}<MakerLogo {logo} name={String(parsed.doc?.name ?? '')} size={44} /><span class="mono muted">{logo}</span>{:else}<span class="muted">None{data.kind === 'model' ? ': the vendor’s is used' : ''}</span>{/if}
				</div>
				<label class="btn btn-sm upload">
					{uploading ? 'Uploading…' : logo ? 'Replace logo' : 'Upload logo'}
					<input type="file" accept="image/svg+xml,image/png,image/webp" onchange={(e) => upload('logo', e.currentTarget.files)} disabled={uploading || !parsed.doc} hidden />
				</label>
				<p class="hint muted">The maker’s own mark: SVG, or a square PNG or WebP of 128 px or more.</p>
			{/if}
			{#if data.kind === 'service'}
				<h2>Screenshots</h2>
				<div class="shots">
					{#each shots as s (s.file)}<figure><img src={screenshotSrc(id, s.file)} alt="" loading="lazy" /><figcaption class="muted">{s.caption}</figcaption></figure>{/each}
				</div>
				<label class="btn btn-sm upload">
					Add a screenshot
					<input type="file" accept="image/png,image/webp,image/jpeg" onchange={(e) => upload('screenshot', e.currentTarget.files)} disabled={uploading || !data.id} hidden />
				</label>
				{#if !data.id}<p class="hint muted">Create the service first.</p>{/if}
			{/if}

			{#if data.history.length}
				<h2>History</h2>
				<ol class="hist">
					{#each data.history as r (r.id)}
						<li>
							<button class="rev" onclick={() => show(r)} aria-expanded={open === r.id}>
								<span>{ACTION[r.action]} by {who(r)}</span>
								<span class="mono muted"><Ago at={r.at} /></span>
							</button>
							{#if r.changed.length && r.action === 'update'}<p class="muted chg">{r.changed.join(', ')}</p>{/if}
							{#if r.note}<p class="note">{r.note}</p>{/if}
							{#if r.source}<p class="src muted">{#if /^https?:\/\//.test(r.source)}<a href={r.source} target="_blank" rel="noopener noreferrer">{r.source}</a>{:else}{r.source}{/if}</p>{/if}
							{#if open === r.id}
								{#if !detail}<p class="muted">Loading…</p>
								{:else if detail.action === 'update'}
									{#each detail.changed as k (k)}
										<div class="diff"><b class="mono">{k}</b><pre class="was">{field(detail.before?.[k])}</pre><pre class="now">{field(detail.after?.[k])}</pre></div>
									{/each}
								{:else}<p class="muted">The whole entry, as it was then.</p><pre class="whole">{field(detail.after ?? detail.before)}</pre>{/if}
							{/if}
						</li>
					{/each}
				</ol>
			{/if}
		</aside>
	</div></div>
</div>

<style>
	.grid {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 340px;
		gap: 36px;
		align-items: start;
	}
	.frame {
		container: cat / inline-size;
	}
	@container cat (max-width: 960px) {
		.grid {
			grid-template-columns: 1fr;
		}
	}
	.yaml {
		width: 100%;
		min-height: 60vh;
		padding: 14px 16px;
		border: 1px solid var(--line-strong);
		border-radius: 8px;
		background: var(--bg-2, var(--bg));
		color: var(--ink);
		font: 0.82rem/1.55 var(--font-mono);
		tab-size: 2;
		resize: vertical;
	}
	.checks {
		margin: 8px 0 14px;
		font-size: 0.84rem;
	}
	.checks p {
		margin: 3px 0;
	}
	.err {
		color: var(--bad);
	}
	.warn {
		color: var(--warn, var(--muted));
	}
	.ok {
		color: var(--ok);
	}
	.save {
		display: flex;
		flex-wrap: wrap;
		gap: 10px 14px;
		align-items: end;
	}
	.save label {
		display: flex;
		flex-direction: column;
		gap: 4px;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.save label b {
		font-weight: 500;
		color: var(--signal-ink);
	}
	.save .grow {
		flex: 1 1 240px;
	}
	aside h2 {
		margin: 4px 0 10px;
		font-size: 1rem;
	}
	aside h2:not(:first-child) {
		margin-top: 28px;
	}
	.logo-row {
		display: flex;
		align-items: center;
		gap: 12px;
		margin-bottom: 10px;
		font-size: 0.8rem;
	}
	.upload {
		cursor: pointer;
	}
	.hint {
		margin: 6px 0 0;
		font-size: 0.76rem;
	}
	.shots {
		display: grid;
		gap: 10px;
		margin-bottom: 10px;
	}
	.shots figure {
		margin: 0;
	}
	.shots img {
		width: 100%;
		border-radius: 6px;
		border: 1px solid var(--line);
	}
	.shots figcaption {
		font-size: 0.74rem;
	}
	.hist {
		margin: 0;
		padding: 0;
		list-style: none;
		font-size: 0.82rem;
	}
	.hist li {
		padding: 8px 0;
		border-top: 1px solid var(--line);
	}
	.rev {
		display: flex;
		width: 100%;
		justify-content: space-between;
		gap: 10px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--ink);
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.rev .mono {
		font-size: 0.7rem;
	}
	.chg,
	.note,
	.src {
		margin: 3px 0 0;
		overflow-wrap: anywhere;
	}
	.src {
		font-size: 0.74rem;
	}
	.diff {
		margin-top: 8px;
	}
	pre {
		margin: 3px 0 0;
		padding: 6px 8px;
		border-radius: 4px;
		font: 0.72rem/1.45 var(--font-mono);
		white-space: pre-wrap;
		overflow-wrap: anywhere;
		max-height: 220px;
		overflow: auto;
	}
	.was {
		background: color-mix(in srgb, var(--bad) 9%, transparent);
	}
	.now {
		background: color-mix(in srgb, var(--ok) 10%, transparent);
	}
	.whole {
		background: color-mix(in srgb, var(--ink) 5%, transparent);
	}
</style>
