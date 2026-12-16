<script lang="ts">
	// The community chat: one channel at a time, live. Messages are grouped by
	// author, with day lines and a "new" line where you stopped reading.
	// Markdown is drawn from a parsed tree (lib/chat), never as HTML.
	import { onMount, tick, untrack } from 'svelte';
	import { invalidate } from '$app/navigation';
	import { page } from '$app/state';
	import Seo from '#lib/components/Seo.svelte';
	import { api } from '#lib/api.ts';
	import LinkCard from '#lib/chat/LinkCard.svelte';
	import MakerLogo from '#lib/components/MakerLogo.svelte';
	import type { SearchItem } from '#lib/search.ts';
	import { site, mentionURL, MENTION_LABEL } from '#lib/chat/site.svelte.ts';
	import { chat, mentions, nameOf, type ChatAuthor, type ChatMessage } from '#lib/chat/client.svelte.ts';
	import Markdown from '#lib/chat/Markdown.svelte';
	import { EMOJI, plain } from '#lib/chat/markdown.ts';
	import ReplyIcon from '~icons/iconoir/reply';
	import EditIcon from '~icons/iconoir/edit-pencil';
	import TrashIcon from '~icons/iconoir/trash';
	import SendIcon from '~icons/iconoir/send-diagonal';
	import PeopleIcon from '~icons/iconoir/group';
	import XIcon from '~icons/iconoir/xmark';
	import DownIcon from '~icons/iconoir/arrow-down';

	let { data } = $props();
	const slug = $derived(data.channel.slug);
	const channel = $derived(chat.channel(slug) ?? data.channel);
	const channels = $derived(chat.channels.length ? chat.channels : data.channels);
	const MAX = 2000;
	const MAX_LINES = 60;
	const GROUP_MS = 7 * 60 * 1000;

	// The first page comes with the page itself; after that the store keeps it current.
	$effect.pre(() => {
		if (!chat.loaded[slug]) {
			chat.messages[slug] = data.first.messages;
			chat.more[slug] = data.first.more;
			chat.loaded[slug] = true;
		}
	});
	const list = $derived(chat.messages[slug] ?? data.first.messages);
	/** The newest message when this channel opened: later ones (from others) arrive with a short rise. */
	const since = $derived.by(() => {
		void slug;
		return untrack(() => list.at(-1)?.id ?? 0);
	});
	const pending = $derived(chat.pending.filter((p) => p.channel === slug));
	const me = $derived(chat.me ?? (page.data.me ? { username: page.data.me.username, kind: page.data.me.kind, avatarUrl: null } : null));

	/** Who may post here, as the server will judge it (a browser without an account becomes a guest). */
	const canPost = $derived.by(() => {
		const k = me?.kind;
		if (k === 'service') return false;
		if (channel.post === 'everyone') return true;
		if (channel.post === 'people') return k === 'person';
		return !!chat.me?.admin;
	});

	let replyTo = $state<ChatMessage | null>(null);
	let editing = $state<ChatMessage | null>(null);

	// Where you stopped reading when you opened the channel: the "new" line goes there.
	let readAtOpen = $state(0);
	let openedFor = '';
	$effect.pre(() => {
		if (openedFor === slug) return;
		openedFor = slug;
		readAtOpen = me ? (chat.channel(slug)?.lastRead ?? data.channel.lastRead) : Infinity;
		replyTo = null;
		editing = null;
	});
	const firstNew = $derived(list.find((m) => m.id > readAtOpen && m.author.username !== me?.username)?.id ?? null);

	// ── the log and its scrolling ────────────────────────────
	let log = $state<HTMLDivElement>();
	// Starts false: nothing counts as seen until the log has been laid out and scrolled.
	let atBottom = $state(false);
	let visible = $state(true);
	let loadingOlder = false;

	function nearBottom() {
		return !log || log.scrollHeight - log.scrollTop - log.clientHeight < 48;
	}
	function toBottom(smooth = false) {
		log?.scrollTo({ top: log.scrollHeight, behavior: smooth ? 'smooth' : 'auto' });
	}
	/**
	 * What you have actually seen: the last message whose top is on screen, in a
	 * visible tab. Only that far is marked read; anything below stays unread.
	 */
	let seenFrame = 0;
	function seen() {
		cancelAnimationFrame(seenFrame);
		seenFrame = requestAnimationFrame(() => {
			if (!log || !visible || !me) return;
			const bottom = log.getBoundingClientRect().bottom - 16;
			let last = 0;
			for (const el of log.querySelectorAll<HTMLElement>('article.msg[data-id]')) {
				if (el.getBoundingClientRect().top >= bottom) break;
				last = Number(el.dataset.id);
			}
			if (last) chat.markRead(slug, last);
		});
	}
	async function onScroll() {
		atBottom = nearBottom();
		seen();
		if (log && log.scrollTop < 240 && chat.more[slug] && !loadingOlder) {
			loadingOlder = true;
			const before = log.scrollHeight;
			try {
				if (await chat.loadOlder(slug)) {
					await tick();
					log.scrollTop += log.scrollHeight - before;
				}
			} finally {
				loadingOlder = false;
			}
		}
	}
	// New messages keep the log at its end, if it was there.
	let stick = true;
	$effect.pre(() => {
		void list.length;
		void pending.length;
		stick = nearBottom();
	});
	$effect(() => {
		void list.length;
		void pending.length;
		if (stick) tick().then(() => (toBottom(), seen()));
	});
	$effect(() => {
		void slug;
		tick().then(() => {
			const line = log?.querySelector('.newline');
			if (line) line.scrollIntoView({ block: 'center' });
			else toBottom();
			atBottom = nearBottom();
			seen();
		});
	});
	// New messages, a tab coming back into view: check again what is on screen.
	$effect(() => {
		void list.length;
		void visible;
		tick().then(seen);
	});

	// After a lost connection, fetch what was missed.
	let wasOpen = false;
	$effect(() => {
		const open = chat.status === 'open';
		if (open && !wasOpen && chat.loaded[slug]) chat.load(slug);
		wasOpen = open;
	});

	onMount(() => {
		site.load(); // for # mentions and chips for links to the site
		chat.connect();
		const vis = () => (visible = document.visibilityState === 'visible');
		vis();
		document.addEventListener('visibilitychange', vis);
		const timer = setInterval(() => (now = Date.now()), 2000);
		return () => {
			document.removeEventListener('visibilitychange', vis);
			clearInterval(timer);
			cancelAnimationFrame(seenFrame);
			if (!page.data.me) chat.disconnect();
		};
	});

	// ── grouping, days and times ─────────────────────────────
	const day = (iso: string) => new Date(iso).toDateString();
	function dayLabel(iso: string) {
		const d = new Date(iso);
		const today = new Date();
		const y = new Date(Date.now() - 86400000);
		if (d.toDateString() === today.toDateString()) return 'Today';
		if (d.toDateString() === y.toDateString()) return 'Yesterday';
		return d.toLocaleDateString('en-GB', { weekday: 'long', day: 'numeric', month: 'long', year: d.getFullYear() === today.getFullYear() ? undefined : 'numeric' });
	}
	const time = (iso: string) => new Date(iso).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' });
	const full = (iso: string) => new Date(iso).toLocaleString('en-GB', { dateStyle: 'full', timeStyle: 'short' });
	function startsGroup(i: number) {
		const m = list[i];
		const p = list[i - 1];
		return !p || p.author.username !== m.author.username || !!m.reply || day(p.createdAt) !== day(m.createdAt) || +new Date(m.createdAt) - +new Date(p.createdAt) > GROUP_MS || m.id === firstNew;
	}

	/** A steady colour per name, for avatars without a picture. */
	function hue(name: string) {
		let h = 0;
		for (const c of name) h = (h * 31 + c.charCodeAt(0)) % 360;
		return h;
	}

	// ── who is here, who is typing ───────────────────────────
	let now = $state(Date.now());
	const typers = $derived((void now, chat.typers(slug).filter((n) => n !== me?.username)));
	let peopleOpen = $state(false);

	/**
	 * Touch screens have no hover: a tap on a message shows its actions (reply,
	 * edit, delete), another tap or a tap elsewhere hides them. Taps on links,
	 * buttons and spoilers do what they do.
	 */
	let tapped = $state<number | null>(null);
	function tapMessage(e: MouseEvent, id: number) {
		if (!matchMedia('(hover: none)').matches) return;
		if ((e.target as HTMLElement).closest('a, button, summary, input, textarea, [role="button"], .spoiler')) return;
		tapped = tapped === id ? null : id;
	}
	const people = $derived(chat.online.filter((a) => a.kind !== 'guest'));
	const guests = $derived(chat.online.filter((a) => a.kind === 'guest'));

	// ── the composer ─────────────────────────────────────────
	let text = $state('');
	let ta = $state<HTMLTextAreaElement>();
	let sending = $state(false);
	let problem = $state('');
	let helpOpen = $state(false);
	let confirmDel = $state<number | null>(null);
	const lines = $derived(text.split('\n').length);
	const over = $derived(text.length > MAX || lines > MAX_LINES);

	function grow() {
		if (!ta) return;
		ta.style.height = 'auto';
		ta.style.height = Math.min(ta.scrollHeight, window.innerHeight * 0.4) + 'px';
	}
	$effect(() => {
		void text;
		tick().then(grow);
	});

	// A refusal from the server: say why, and give the words back if they were taken.
	$effect(() => {
		const n = chat.notice;
		if (!n || n.channel !== slug) return;
		problem = n.text;
		if (n.restore && !text) text = n.restore;
		chat.notice = null;
		const t = setTimeout(() => (problem = ''), 6000);
		return () => clearTimeout(t);
	});

	async function send() {
		const body = text.trim();
		if (!body || over || sending) return;
		problem = '';
		if (editing) {
			if (body !== editing.body) chat.edit(slug, editing.id, body);
			editing = null;
			text = '';
			return;
		}
		if (!chat.me) {
			// A first message without an account starts a guest one, as a first battle does.
			sending = true;
			try {
				await api('/guest', { method: 'POST' });
				chat.connect(true);
				await invalidate('app:me');
				await chat.ready();
			} catch {
				problem = 'Could not start a guest account. Try again in a moment.';
				return;
			} finally {
				sending = false;
			}
		}
		chat.post(slug, body, replyTo?.id);
		text = '';
		replyTo = null;
		tick().then(() => toBottom());
		ta?.focus();
	}

	function startReply(m: ChatMessage) {
		tapped = null;
		editing = null;
		replyTo = m;
		ta?.focus();
	}
	function startEdit(m: ChatMessage) {
		tapped = null;
		replyTo = null;
		editing = m;
		text = m.body;
		tick().then(() => {
			ta?.focus();
			ta?.setSelectionRange(text.length, text.length);
		});
	}
	function cancel() {
		if (editing) text = '';
		editing = null;
		replyTo = null;
	}
	function jumpTo(id: number) {
		const el = log?.querySelector(`[data-id="${id}"]`);
		if (!el) return;
		el.scrollIntoView({ block: 'center', behavior: 'smooth' });
		el.classList.add('flash');
		setTimeout(() => el.classList.remove('flash'), 1600);
	}

	/** Wrap the selection (or the caret) in a markdown mark, as a shortcut does. */
	function wrap(mark: string) {
		if (!ta) return;
		const { selectionStart: a, selectionEnd: b } = ta;
		text = text.slice(0, a) + mark + text.slice(a, b) + mark + text.slice(b);
		tick().then(() => ta?.setSelectionRange(a + mark.length, b + mark.length));
	}

	// Suggestions for @names and :emoji: as you type.
	type Sugg = { label: string; insert: string; hint?: string; author?: ChatAuthor; item?: SearchItem };
	let caret = $state(0);
	let pick = $state(0);
	const suggestions = $derived.by((): Sugg[] => {
		const before = text.slice(0, caret);
		const at = before.match(/(?:^|\s)@([a-z0-9_-]{0,24})$/i);
		if (at) {
			const q = at[1].toLowerCase();
			const seen = new Map<string, ChatAuthor>();
			for (const a of [...chat.online, ...[...list].reverse().map((m) => m.author)]) if (!seen.has(a.username) && a.username !== me?.username) seen.set(a.username, a);
			return [...seen.values()]
				.filter((a) => a.username.startsWith(q) || (a.name ?? '').toLowerCase().startsWith(q))
				.slice(0, 6)
				.map((a) => ({ label: '@' + a.username, insert: '@' + a.username + ' ', author: a, hint: a.name || (a.kind === 'guest' ? 'guest' : undefined) }));
		}
		// $name: a model, provider, app, benchmark… on the site (up to three words).
		const hash = before.match(/(?:^|\s)\$([^\s$][^$\n]{0,40})$/);
		if (hash && hash[1].trim().split(/\s+/).length <= 3) {
			void site.items; // re-run when the index arrives
			return site.find(hash[1]).map((it) => ({ label: it.title, insert: mentionURL(it) + ' ', item: it, hint: it.sub ? undefined : MENTION_LABEL[it.kind] }));
		}
		const em = before.match(/(?:^|\s):([a-z0-9_+-]{2,20})$/i);
		if (em) {
			const q = em[1].toLowerCase();
			return Object.entries(EMOJI)
				.filter(([k]) => k.includes(q))
				.sort(([a], [b]) => Number(!a.startsWith(q)) - Number(!b.startsWith(q)))
				.slice(0, 8)
				.map(([k, v]) => ({ label: `${v}  :${k}:`, insert: v }));
		}
		return [];
	});
	$effect(() => {
		void suggestions.length;
		pick = 0;
	});
	function accept(s: Sugg) {
		const before = text.slice(0, caret);
		const start = s.item ? before.search(/\$[^$\n]*$/) : before.search(/[@:][^\s@:]*$/);
		text = text.slice(0, start) + s.insert + text.slice(caret);
		const pos = start + s.insert.length;
		tick().then(() => {
			ta?.setSelectionRange(pos, pos);
			caret = pos;
		});
	}

	function onKey(e: KeyboardEvent) {
		if (e.isComposing) return;
		if (suggestions.length) {
			if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
				e.preventDefault();
				pick = (pick + (e.key === 'ArrowDown' ? 1 : suggestions.length - 1)) % suggestions.length;
				return;
			}
			if (e.key === 'Tab' || (e.key === 'Enter' && !e.shiftKey)) {
				e.preventDefault();
				accept(suggestions[pick]);
				return;
			}
		}
		const mod = e.metaKey || e.ctrlKey;
		if (mod && !e.altKey) {
			const marks: Record<string, string> = { b: '**', i: '*', u: '__', e: '`' };
			const m = marks[e.key.toLowerCase()];
			if (m && !e.shiftKey) {
				e.preventDefault();
				wrap(m);
				return;
			}
			if (e.shiftKey && e.key.toLowerCase() === 'x') {
				e.preventDefault();
				wrap('~~');
				return;
			}
		}
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			send();
		} else if (e.key === 'Escape') {
			cancel();
		} else if (e.key === 'ArrowUp' && !text && !editing && me) {
			const mine = [...list].reverse().find((m) => m.author.username === me.username);
			if (mine) {
				e.preventDefault();
				startEdit(mine);
			}
		}
	}
	function onInput() {
		caret = ta?.selectionStart ?? text.length;
		if (text && chat.me && canPost && !editing) chat.typed(slug);
	}

	const mayDelete = (m: ChatMessage) => !!me && (m.author.username === me.username || !!chat.me?.admin);
	const isMine = (m: ChatMessage) => !!me && m.author.username === me.username;
	const forMe = (m: ChatMessage) => !!me && !isMine(m) && (mentions(m.body, me.username) || m.reply?.author?.username === me.username);
</script>

<Seo title="#{channel.title} · Chat" description="The Music Intelligence community chat: talk about music AI, the benchmark and what you heard today." path="/chat/{slug}" />

{#snippet avatar(a: ChatAuthor, size: number)}
	{#if a.avatarUrl}<img class="av" src={a.avatarUrl} alt="" width={size} height={size} style:width="{size}px" style:height="{size}px" />{:else}<span
			class="av letter"
			style:width="{size}px"
			style:height="{size}px"
			style:--h={hue(a.username)}
			aria-hidden="true">{a.kind === 'guest' ? 'G' : a.username[0]?.toUpperCase()}</span
		>{/if}
{/snippet}

{#snippet who(a: ChatAuthor)}
	{#if a.kind === 'discord'}<span class="name">{a.username}</span><span class="tag mono discord" title="Written on Discord, in #{channel.discord ?? 'the linked channel'}">Discord</span>
	{:else}<a class="name" class:guest={a.kind === 'guest'} href="/u/{encodeURIComponent(a.username)}" title={a.name ? '@' + a.username : undefined}>{nameOf(a)}</a>
		{#if a.admin}<span class="tag mono team" title="On the Music Intelligence team">Team</span>{:else if a.kind === 'guest'}<span class="tag mono">Guest</span>{/if}
	{/if}
{/snippet}

<svelte:window onkeydown={(e) => e.key === 'Escape' && peopleOpen && (peopleOpen = false)} />

<div class="chat" class:with-rooms={channels.length > 1} class:people-open={peopleOpen}>
	{#if channels.length > 1}
		<nav class="rooms" aria-label="Channels">
			<p class="rooms-t mono">Channels</p>
			{#each channels as c (c.slug)}
				<a href="/chat/{c.slug}" class:on={c.slug === slug} class:unread={c.unread > 0} aria-current={c.slug === slug ? 'page' : undefined}>
					<span class="hash" aria-hidden="true">#</span><span class="rn">{c.title}</span>
					{#if c.mentions}<span class="rb ping mono">@{c.mentions}</span>{:else if c.unread}<span class="rb mono">{c.unread > 99 ? '99+' : c.unread}</span>{/if}
				</a>
			{/each}
		</nav>
	{/if}

	<section class="room" aria-label="#{channel.title}">
		<header class="room-head">
			<h1><span class="hash" aria-hidden="true">#</span>{channel.title}</h1>
			{#if channel.topic}<p class="topic">{channel.topic}</p>{/if}
			{#if channel.discord}<span class="bridge mono" title="Messages here and in #{channel.discord} on the Music Intelligence Discord appear in both places">Linked with Discord #{channel.discord}</span>{/if}
			<span class="conn mono" class:off={chat.status !== 'open'}>
				{#if chat.status === 'open'}<i class="dot" aria-hidden="true"></i>{chat.online.length} online{:else}Connecting…{/if}
			</span>
			<button class="icon-btn" class:on={peopleOpen} onclick={() => (peopleOpen = !peopleOpen)} aria-pressed={peopleOpen} title="Who is here"><PeopleIcon aria-hidden="true" /></button>
		</header>

		<div class="log" bind:this={log} onscroll={onScroll} role="log" aria-live="polite" aria-relevant="additions">
			{#if chat.more[slug]}
				<p class="older mono">Loading older messages…</p>
			{:else}
				<div class="intro">
					<span class="big-hash" aria-hidden="true">#</span>
					<h2>Welcome to #{channel.title}</h2>
					<p>{channel.topic} Be kind and stay on music: the <a href="/rules">community rules</a> apply here too.</p>
				</div>
			{/if}

			{#each list as m, i (m.id)}
				{#if i === 0 || day(list[i - 1].createdAt) !== day(m.createdAt)}
					<div class="dayline" role="separator"><span class="mono">{dayLabel(m.createdAt)}</span></div>
				{/if}
				{#if m.id === firstNew}
					<div class="newline" role="separator"><span class="mono">New</span></div>
				{/if}
				{@const head = startsGroup(i)}
				<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
				<article class="msg" class:head class:mine={isMine(m)} class:forme={forMe(m)} class:tapped={tapped === m.id} class:fresh={m.id > since && !isMine(m)} data-id={m.id} onclick={(e) => tapMessage(e, m.id)}>
					{#if m.reply}
						<button class="reply-ref" type="button" onclick={() => jumpTo(m.reply!.id)} disabled={m.reply.deleted}>
							<span class="curve" aria-hidden="true"></span>
							{#if m.reply.deleted || !m.reply.author}<em>Original message was removed</em>
							{:else}{@render avatar(m.reply.author, 16)}<b>{m.reply.author.name ? m.reply.author.name : '@' + m.reply.author.username}</b><span class="rt">{plain(m.reply.body)}</span>{/if}
						</button>
					{/if}
					<div class="row">
						<div class="gutter">
							{#if head}{@render avatar(m.author, 38)}{:else}<time class="side-time mono" datetime={m.createdAt} title={full(m.createdAt)}>{time(m.createdAt)}</time>{/if}
						</div>
						<div class="content">
							{#if head}
								<p class="meta">{@render who(m.author)}<time class="mono" datetime={m.createdAt} title={full(m.createdAt)}>{dayLabel(m.createdAt) === 'Today' ? time(m.createdAt) : `${dayLabel(m.createdAt)}, ${time(m.createdAt)}`}</time></p>
							{/if}
							<div class="body">
								<Markdown source={m.body} me={me?.username} />{#if m.editedAt}<span class="edited mono" title="Edited {full(m.editedAt)}">(edited)</span>{/if}
							</div>
							{#each m.previews ?? [] as p (p.url)}<LinkCard {p} />{/each}
						</div>
					</div>
					{#if chat.me && canPost}
						<div class="actions">
							<button type="button" onclick={() => startReply(m)} title="Reply" aria-label="Reply"><ReplyIcon aria-hidden="true" /></button>
							{#if isMine(m)}<button type="button" onclick={() => startEdit(m)} title="Edit" aria-label="Edit"><EditIcon aria-hidden="true" /></button>{/if}
							{#if mayDelete(m)}
								{#if confirmDel === m.id}
									<button type="button" class="danger sure" onclick={() => (chat.remove(slug, m.id), (confirmDel = null))}>Delete?</button>
								{:else}
									<button type="button" class="danger" onclick={() => (confirmDel = m.id)} onblur={() => setTimeout(() => (confirmDel = confirmDel === m.id ? null : confirmDel), 200)} title="Delete" aria-label="Delete"
										><TrashIcon aria-hidden="true" /></button
									>
								{/if}
							{/if}
						</div>
					{/if}
				</article>
			{/each}

			{#each pending as p (p.nonce)}
				<article class="msg pending fresh" class:failed={!!p.error}>
					<div class="row">
						<div class="gutter"></div>
						<div class="content">
							<div class="body"><Markdown source={p.body} me={me?.username} /></div>
							{#if p.error}
								<p class="fail">{p.error} <button type="button" onclick={() => chat.retry(p.nonce)}>Send again</button> · <button type="button" onclick={() => chat.discard(p.nonce)}>Discard</button></p>
							{/if}
						</div>
					</div>
				</article>
			{/each}
		</div>

		{#if !atBottom}
			<button class="jump mono" type="button" onclick={() => toBottom(true)}>
				{#if channel.unread}{channel.unread} new message{channel.unread === 1 ? '' : 's'} ·{/if} Jump to present <DownIcon aria-hidden="true" />
			</button>
		{/if}

		<div class="compose">
			<p class="typing mono" aria-live="polite">
				{#if typers.length === 1}<b>{typers[0]}</b> is typing…{:else if typers.length === 2}<b>{typers[0]}</b> and <b>{typers[1]}</b> are typing…{:else if typers.length > 2}Several people are typing…{/if}
			</p>

			{#if canPost}
				{#if replyTo || editing}
					<div class="context">
						{#if editing}<span>Editing your message</span>{:else if replyTo}<span>Replying to <b>{replyTo.author.name || '@' + replyTo.author.username}</b></span>{/if}
						<span class="esc mono">Esc to cancel</span>
						<button type="button" class="x" onclick={cancel} aria-label="Cancel"><XIcon aria-hidden="true" /></button>
					</div>
				{/if}
				<div class="field" class:joined={replyTo || editing} class:over>
					{#if suggestions.length}
						<ul class="suggest" role="listbox" aria-label="Suggestions">
							{#each suggestions as s, i (s.label)}
								<li role="option" aria-selected={i === pick}>
									<button type="button" class:on={i === pick} onmousedown={(e) => (e.preventDefault(), accept(s))}
										>{#if s.author}{@render avatar(s.author, 20)}{:else if s.item}{#if (s.item.kind === 'benchmark' || s.item.kind === 'task') && s.item.code}<span class="scode mono tone-{s.item.area}">{s.item.code}</span>{:else}<MakerLogo logo={s.item.logo} name={s.item.title} size={20} />{/if}{/if}<span class="sl">{s.label}</span>{#if s.item?.sub}<span class="ssub">{s.item.sub}</span>{/if}{#if s.hint}<span class="sh mono">{s.hint}</span>{/if}</button
									>
								</li>
							{/each}
						</ul>
					{/if}
					<textarea
						bind:this={ta}
						bind:value={text}
						rows="1"
						maxlength={MAX + 200}
						placeholder={me ? `Message #${channel.title}` : `Message #${channel.title} as a guest`}
						aria-label="Message #{channel.title}"
						onkeydown={onKey}
						oninput={onInput}
						onclick={onInput}
						onkeyup={(e) => !['ArrowUp', 'ArrowDown', 'Enter', 'Tab'].includes(e.key) && onInput()}
					></textarea>
					<button class="send" type="button" onclick={send} disabled={!text.trim() || over || sending} aria-label={editing ? 'Save' : 'Send'}>
						{#if editing}<span class="mono">Save</span>{:else}<SendIcon aria-hidden="true" />{/if}
					</button>
				</div>
				<div class="under">
					{#if problem}<span class="problem" role="alert">{problem}</span>
					{:else if over}<span class="problem">{lines > MAX_LINES ? `${lines} lines: keep it under ${MAX_LINES}.` : `${text.length} characters: keep it under ${MAX}.`}</span>
					{:else}
						<button type="button" class="help-t" onclick={() => (helpOpen = !helpOpen)} aria-expanded={helpOpen}>Formatting</button>
						<span class="keys">Enter to send · Shift+Enter for a new line{#if me} · ↑ to edit your last{/if}</span>
					{/if}
					{#if text.length > MAX - 300}<span class="count mono" class:bad={over}>{MAX - text.length}</span>{/if}
					{#if me?.kind === 'guest'}<span class="as">Posting as <b>{me.username}</b>{#if channel.discord}, seen here only{/if} · <a href="/signup">Join</a> to keep a name{#if channel.discord} and reach Discord too{/if}</span>{/if}
				</div>
				{#if helpOpen}
					<dl class="help">
						<div><dt><code>**bold**</code></dt><dd><b>bold</b></dd></div>
						<div><dt><code>*italic*</code></dt><dd><i>italic</i></dd></div>
						<div><dt><code>__underline__</code></dt><dd><u>underline</u></dd></div>
						<div><dt><code>~~strike~~</code></dt><dd><s>strike</s></dd></div>
						<div><dt><code>`code`</code></dt><dd><code>code</code></dd></div>
						<div><dt><code>```code block```</code></dt><dd>on its own lines</dd></div>
						<div><dt><code>||spoiler||</code></dt><dd>hidden until clicked</dd></div>
						<div><dt><code>&gt; quote</code></dt><dd>a quoted line</dd></div>
						<div><dt><code># heading</code></dt><dd>also ## and ###</dd></div>
						<div><dt><code>- item</code> / <code>1. item</code></dt><dd>lists</dd></div>
						<div><dt><code>[text](https://…)</code></dt><dd>a link</dd></div>
						<div><dt><code>@name</code> · <code>:fire:</code></dt><dd>mention · emoji</dd></div>
						<div><dt><code>$suno</code></dt><dd>a model, provider, app or benchmark</dd></div>
					</dl>
				{/if}
			{:else}
				<p class="readonly">
					{#if me?.kind === 'service'}AI judges read the chat but do not post.
					{:else if channel.post === 'people'}Only registered judges post in #{channel.title}. <a href="/signup">Join</a> to take part.
					{:else}Only the Music Intelligence team posts in #{channel.title}.{/if}
				</p>
			{/if}
		</div>
	</section>

	{#if peopleOpen}<button class="people-scrim" aria-label="Close who is here" tabindex="-1" onclick={() => (peopleOpen = false)}></button>{/if}
	<aside class="people" aria-label="Who is here">
		{#if chat.invisible && me}
			<p class="people-t mono">You</p>
			<ul><li class="invis">{@render avatar(me as ChatAuthor, 26)}<span class="name">{nameOf(me)}</span><a class="tag mono" href="/settings#privacy" title="Nobody sees you online. Change it in Settings.">Invisible</a></li></ul>
		{/if}
		{#if people.length}
			<p class="people-t mono">Online · {people.length}</p>
			<ul>{#each people as a (a.username)}<li>{@render avatar(a, 26)}{@render who(a)}</li>{/each}</ul>
		{/if}
		{#if guests.length}
			<p class="people-t mono">Guests · {guests.length}</p>
			<ul>{#each guests as a (a.username)}<li>{@render avatar(a, 26)}{@render who(a)}</li>{/each}</ul>
		{/if}
		{#if chat.readers}<p class="readers">and {chat.readers} reading without an account</p>{/if}
		{#if !chat.online.length && !chat.readers}<p class="readers">Nobody else is here right now.</p>{/if}
	</aside>
</div>

<style>
	/* The window under the top bar: channels (when there are several), the room, who is here. */
	.chat {
		display: grid;
		grid-template-columns: minmax(0, 1fr) 240px;
		height: calc(100dvh - 60px);
		min-height: 420px;
	}
	.chat.with-rooms {
		grid-template-columns: 220px minmax(0, 1fr) 240px;
	}

	.rooms {
		border-right: 1px solid var(--line);
		padding: 18px 10px;
		overflow-y: auto;
	}
	.rooms-t,
	.people-t {
		margin: 0 10px 8px;
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.rooms a {
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 6px 10px;
		border-radius: 8px;
		color: var(--muted);
		text-decoration: none;
	}
	.rooms a:hover {
		background: var(--surface-2);
		color: var(--ink);
	}
	.rooms a.on {
		background: var(--surface-2);
		color: var(--ink);
	}
	.rooms a.unread {
		color: var(--ink);
		font-weight: 600;
	}
	.rn {
		flex: 1;
	}
	.rb {
		padding: 0 6px;
		border-radius: 999px;
		background: var(--signal);
		color: #fff;
		font-size: 0.66rem;
	}
	.rb.ping {
		background: var(--bad);
	}

	.room {
		position: relative;
		display: flex;
		flex-direction: column;
		min-width: 0;
		min-height: 0;
	}
	.room-head {
		display: flex;
		align-items: baseline;
		gap: 14px;
		padding: 14px 20px 12px 24px;
		border-bottom: 1px solid var(--line);
	}
	.room-head h1 {
		margin: 0;
		font-size: 1.15rem;
		letter-spacing: -0.01em;
		white-space: nowrap;
	}
	.hash {
		color: var(--muted);
		font-weight: 400;
		margin-right: 4px;
	}
	.topic {
		margin: 0;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--muted);
		font-size: 0.88rem;
		flex: 1;
	}
	.conn {
		margin-left: auto;
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font-size: 0.7rem;
		color: var(--muted);
		white-space: nowrap;
	}
	.conn .dot {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--ok, #2f9e44);
	}
	.conn.off {
		color: var(--bad);
	}
	.icon-btn {
		display: grid;
		place-items: center;
		align-self: center;
		width: 32px;
		height: 32px;
		border: 0;
		border-radius: 8px;
		background: none;
		color: var(--muted);
		cursor: pointer;
	}
	.icon-btn:hover,
	.icon-btn.on {
		background: var(--surface-2);
		color: var(--ink);
	}
	.icon-btn :global(svg) {
		width: 18px;
		height: 18px;
	}

	/* Scrollbars: thin and nearly invisible until the pointer is over them. */
	.log,
	.rooms,
	.people {
		scrollbar-width: thin;
		scrollbar-color: transparent transparent;
	}
	.log:hover,
	.rooms:hover,
	.people:hover {
		scrollbar-color: color-mix(in srgb, var(--ink) 18%, transparent) transparent;
	}
	.log::-webkit-scrollbar,
	.rooms::-webkit-scrollbar,
	.people::-webkit-scrollbar {
		width: 8px;
		height: 8px;
	}
	.log::-webkit-scrollbar-track,
	.rooms::-webkit-scrollbar-track,
	.people::-webkit-scrollbar-track {
		background: transparent;
	}
	.log::-webkit-scrollbar-thumb,
	.rooms::-webkit-scrollbar-thumb,
	.people::-webkit-scrollbar-thumb {
		border-radius: 8px;
		background: transparent;
	}
	.log:hover::-webkit-scrollbar-thumb,
	.rooms:hover::-webkit-scrollbar-thumb,
	.people:hover::-webkit-scrollbar-thumb {
		background: color-mix(in srgb, var(--ink) 18%, transparent);
	}
	.log {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
		padding: 8px 0 14px;
	}
	.older {
		margin: 12px 24px;
		font-size: 0.7rem;
		color: var(--muted);
	}
	.intro {
		padding: 40px 24px 18px;
	}
	.big-hash {
		display: grid;
		place-items: center;
		width: 64px;
		height: 64px;
		border-radius: 50%;
		background: var(--surface-2);
		font-size: 2.2rem;
		color: var(--ink-2);
	}
	.intro h2 {
		margin: 14px 0 6px;
		font-size: clamp(1.6rem, 3vw, 2.2rem);
		letter-spacing: -0.03em;
	}
	.intro p {
		margin: 0;
		max-width: 62ch;
		color: var(--ink-2);
	}

	.dayline,
	.newline {
		display: flex;
		align-items: center;
		gap: 10px;
		margin: 18px 24px 6px;
		font-size: 0.66rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.dayline::before,
	.dayline::after,
	.newline::after {
		content: '';
		flex: 1;
		height: 1px;
		background: var(--line);
	}
	.dayline::before {
		max-width: 0;
	}
	.newline {
		color: var(--bad);
		margin-block: 8px 4px;
		flex-direction: row-reverse;
	}
	.newline::after {
		background: var(--bad);
	}

	.msg {
		position: relative;
		padding: 1px 24px 1px 0;
	}
	.msg.head {
		margin-top: 12px;
	}
	.msg:hover {
		background: color-mix(in srgb, var(--surface-2) 60%, transparent);
	}
	.msg.forme {
		background: color-mix(in srgb, var(--signal) 8%, transparent);
		box-shadow: inset 2px 0 0 var(--signal);
	}
	.msg:global(.flash) {
		background: color-mix(in srgb, var(--signal) 18%, transparent);
		transition: background 0.4s;
	}
	.row {
		display: grid;
		grid-template-columns: 72px minmax(0, 1fr);
	}
	.gutter {
		display: flex;
		justify-content: center;
		padding-top: 2px;
	}
	.side-time {
		visibility: hidden;
		font-size: 0.62rem;
		color: var(--muted);
		padding-top: 4px;
	}
	.msg:hover .side-time {
		visibility: visible;
	}
	.av {
		flex-shrink: 0;
		border-radius: 50%;
		object-fit: cover;
		background: var(--surface-2);
	}
	.av.letter {
		display: inline-grid;
		place-items: center;
		background: hsl(var(--h) 45% 42%);
		color: #fff;
		font-weight: 600;
		font-size: 0.8em;
	}
	.meta {
		display: flex;
		align-items: baseline;
		flex-wrap: wrap;
		gap: 2px 8px;
		margin: 0 0 1px;
	}
	.name {
		font-weight: 600;
		color: var(--ink);
		text-decoration: none;
	}
	.name:hover {
		text-decoration: underline;
	}
	.name.guest {
		color: var(--ink-2);
		font-weight: 500;
	}
	.tag {
		font-size: 0.58rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.tag.team {
		color: var(--signal-ink);
	}
	.tag.discord {
		color: #7f8cff;
	}
	.bridge {
		font-size: 0.66rem;
		letter-spacing: 0.04em;
		color: #7f8cff;
		white-space: nowrap;
	}
	@media (max-width: 900px) {
		.bridge {
			display: none;
		}
	}
	.meta time {
		font-size: 0.66rem;
		color: var(--muted);
	}
	.body {
		color: var(--ink);
		font-size: 0.95rem;
	}
	.edited {
		margin-left: 6px;
		font-size: 0.62rem;
		color: var(--muted);
	}

	.reply-ref {
		display: flex;
		align-items: center;
		gap: 6px;
		max-width: 100%;
		margin: 6px 0 2px 36px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--muted);
		font: inherit;
		font-size: 0.8rem;
		cursor: pointer;
		text-align: left;
	}
	.reply-ref:disabled {
		cursor: default;
	}
	.reply-ref .curve {
		width: 26px;
		height: 10px;
		margin-top: 8px;
		border-left: 2px solid var(--line-strong);
		border-top: 2px solid var(--line-strong);
		border-top-left-radius: 6px;
		flex-shrink: 0;
	}
	.reply-ref b {
		color: var(--ink-2);
		font-weight: 600;
	}
	.reply-ref .rt {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.reply-ref:hover:not(:disabled) .rt {
		color: var(--ink);
	}

	.actions {
		position: absolute;
		top: -14px;
		right: 20px;
		display: none;
		gap: 2px;
		padding: 2px;
		border: 1px solid var(--line);
		border-radius: 8px;
		background: var(--bg);
		box-shadow: 0 4px 14px rgb(0 0 0 / 0.08);
		z-index: 2;
	}
	.msg:hover .actions,
	.msg.tapped .actions,
	.actions:focus-within {
		display: flex;
	}
	/* Touch: bigger targets, and a tapped message is marked. */
	@media (hover: none) {
		.msg:hover .actions {
			display: none;
		}
		.msg.tapped .actions {
			display: flex;
		}
		.msg.tapped {
			background: var(--surface-2);
		}
		.actions {
			top: -20px;
			right: 12px;
			gap: 4px;
		}
		.msg .actions button {
			min-width: 38px;
			height: 38px;
		}
		.msg .actions :global(svg) {
			width: 19px;
			height: 19px;
		}
	}
	.actions button {
		display: grid;
		place-items: center;
		min-width: 28px;
		height: 28px;
		border: 0;
		border-radius: 6px;
		background: none;
		color: var(--ink-2);
		cursor: pointer;
		font: inherit;
		font-size: 0.78rem;
	}
	.actions button:hover {
		background: var(--surface-2);
		color: var(--ink);
	}
	.actions .danger:hover,
	.actions .sure {
		color: var(--bad);
	}
	.actions .sure {
		padding: 0 8px;
		font-weight: 600;
	}
	.actions :global(svg) {
		width: 16px;
		height: 16px;
	}

	/* New messages rise in; yours, sent, stay put (the pending copy already rose). */
	.msg.fresh {
		animation: rise-in var(--dur-3) var(--ease-out);
	}
	.msg .actions {
		animation: pop-in var(--dur-1) var(--ease-out);
	}
	.pending .body {
		opacity: 0.5;
	}
	.failed .body {
		opacity: 1;
		color: var(--bad);
	}
	.fail {
		margin: 2px 0 0;
		font-size: 0.8rem;
		color: var(--bad);
	}
	.fail button {
		border: 0;
		background: none;
		padding: 0;
		color: var(--ink);
		text-decoration: underline;
		font: inherit;
		cursor: pointer;
	}

	.jump {
		position: absolute;
		left: 50%;
		bottom: 128px;
		transform: translateX(-50%);
		display: inline-flex;
		align-items: center;
		gap: 6px;
		padding: 6px 14px;
		border: 0;
		border-radius: 999px;
		background: var(--signal);
		color: #fff;
		font-size: 0.72rem;
		cursor: pointer;
		box-shadow: 0 6px 18px rgb(0 0 0 / 0.18);
		z-index: 3;
	}
	.jump :global(svg) {
		width: 14px;
		height: 14px;
	}

	.compose {
		padding: 0 20px 16px 24px;
	}
	.typing {
		height: 20px;
		margin: 0;
		padding: 2px 0;
		font-size: 0.68rem;
		color: var(--muted);
	}
	.typing b {
		color: var(--ink-2);
	}
	.context {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 7px 12px;
		border: 1px solid var(--line-strong);
		border-bottom: 0;
		border-radius: 10px 10px 0 0;
		background: var(--surface);
		font-size: 0.82rem;
		color: var(--ink-2);
	}
	.esc {
		margin-left: auto;
		font-size: 0.62rem;
		color: var(--muted);
	}
	.x {
		display: grid;
		place-items: center;
		width: 22px;
		height: 22px;
		border: 0;
		border-radius: 50%;
		background: none;
		color: var(--muted);
		cursor: pointer;
	}
	.x:hover {
		background: var(--surface-2);
		color: var(--ink);
	}
	.field {
		position: relative;
		display: flex;
		align-items: flex-end;
		gap: 6px;
		border: 1px solid var(--line-strong);
		border-radius: 10px;
		background: var(--surface);
	}
	.field.joined {
		border-top-left-radius: 0;
		border-top-right-radius: 0;
	}
	.field:focus-within {
		border-color: var(--signal);
		box-shadow: 0 0 0 3px color-mix(in srgb, var(--signal) 16%, transparent);
	}
	.field.over {
		border-color: var(--bad);
	}
	.field textarea {
		flex: 1;
		min-height: 44px;
		max-height: 40vh;
		padding: 11px 14px;
		border: 0;
		border-radius: 10px;
		background: none;
		resize: none;
		line-height: 1.45;
		box-shadow: none;
	}
	.field textarea:focus {
		box-shadow: none;
	}
	.send {
		display: grid;
		place-items: center;
		min-width: 36px;
		height: 36px;
		margin: 4px;
		padding: 0 8px;
		border: 0;
		border-radius: 8px;
		background: var(--signal);
		color: #fff;
		cursor: pointer;
		font-size: 0.72rem;
	}
	.send:disabled {
		background: var(--surface-2);
		color: var(--muted);
		cursor: default;
	}
	.send :global(svg) {
		width: 18px;
		height: 18px;
	}
	.suggest {
		animation: rise-in var(--dur-2) var(--ease-out);
		position: absolute;
		left: 0;
		right: 0;
		bottom: calc(100% + 6px);
		margin: 0;
		padding: 4px;
		list-style: none;
		border: 1px solid var(--line);
		border-radius: 10px;
		background: var(--bg);
		box-shadow: 0 8px 24px rgb(0 0 0 / 0.12);
		z-index: 5;
	}
	.suggest button {
		display: flex;
		align-items: center;
		gap: 8px;
		width: 100%;
		padding: 6px 10px;
		border: 0;
		border-radius: 6px;
		background: none;
		color: var(--ink);
		font: inherit;
		font-size: 0.88rem;
		text-align: left;
		cursor: pointer;
	}
	.suggest button.on {
		background: var(--surface-2);
	}
	.sl {
		flex: none;
		max-width: 60%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.ssub {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-size: 0.78rem;
		color: var(--muted);
	}
	.scode {
		display: inline-grid;
		place-items: center;
		width: 20px;
		height: 20px;
		flex: none;
		font-size: 0.6rem;
		font-weight: 600;
		color: var(--c, var(--signal-ink));
	}
	.sh {
		flex: none;
		margin-left: auto;
		font-size: 0.62rem;
		color: var(--muted);
	}
	.under {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 4px 14px;
		min-height: 22px;
		padding: 6px 2px 0;
		font-size: 0.74rem;
		color: var(--muted);
	}
	.help-t {
		border: 0;
		background: none;
		padding: 0;
		color: var(--ink-2);
		font: inherit;
		text-decoration: underline;
		text-decoration-color: var(--line-strong);
		cursor: pointer;
	}
	.problem {
		color: var(--bad);
	}
	.count {
		margin-left: auto;
	}
	.count.bad {
		color: var(--bad);
	}
	.as {
		margin-left: auto;
	}
	.as a {
		color: var(--signal-ink);
	}
	.help {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
		gap: 0 24px;
		margin: 10px 0 0;
		font-size: 0.8rem;
	}
	.help div {
		display: flex;
		justify-content: space-between;
		gap: 10px;
		padding: 6px 0;
		border-top: 1px solid var(--line);
	}
	.help dt,
	.help dd {
		margin: 0;
	}
	.help dd {
		color: var(--muted);
	}
	.help code {
		font-family: var(--font-mono);
		font-size: 0.74rem;
	}
	.readonly {
		margin: 0;
		padding: 14px 0 4px;
		border-top: 1px solid var(--line);
		color: var(--muted);
		font-size: 0.9rem;
	}
	.readonly a {
		color: var(--signal-ink);
	}

	.people {
		border-left: 1px solid var(--line);
		padding: 18px 10px;
		overflow-y: auto;
	}
	.people ul {
		margin: 0 0 18px;
		padding: 0;
		list-style: none;
	}
	.people li {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 5px 10px;
		border-radius: 8px;
		font-size: 0.9rem;
	}
	.people li.invis {
		opacity: 0.6;
	}
	.people li.invis .tag {
		text-decoration: none;
	}
	.people li:hover {
		background: var(--surface-2);
	}
	.people .tag {
		margin-left: auto;
	}
	.people-scrim {
		display: none;
	}
	.readers {
		margin: 0 10px;
		font-size: 0.78rem;
		color: var(--muted);
	}

	/* Narrower: who is here opens over the room; channels move above it. */
	@media (max-width: 1200px) {
		.chat,
		.chat.with-rooms {
			grid-template-columns: minmax(0, 1fr);
		}
		.rooms {
			display: flex;
			gap: 4px;
			padding: 8px 12px;
			border-right: 0;
			border-bottom: 1px solid var(--line);
			overflow-x: auto;
		}
		.rooms-t {
			display: none;
		}
		.chat.with-rooms {
			grid-template-rows: auto minmax(0, 1fr);
		}
		.people {
			display: none;
			position: fixed;
			right: 0;
			top: 60px;
			bottom: 0;
			width: min(280px, 85vw);
			background: var(--bg);
			box-shadow: -8px 0 24px rgb(0 0 0 / 0.12);
			z-index: 10;
		}
		.people-open .people {
			display: block;
		}
		.people-scrim {
			display: block;
			position: fixed;
			inset: 60px 0 0;
			border: 0;
			background: rgb(0 0 0 / 0.3);
			z-index: 9;
		}
	}
	@media (min-width: 1201px) {
		.room-head .icon-btn {
			display: none;
		}
	}
	@media (max-width: 700px) {
		.row {
			grid-template-columns: 52px minmax(0, 1fr);
		}
		.room-head {
			padding-left: 14px;
		}
		.topic {
			display: none;
		}
		.compose {
			padding: 0 10px 10px;
		}
		.intro,
		.dayline,
		.newline {
			margin-inline: 14px;
		}
		.keys {
			display: none;
		}
	}
</style>
