<script lang="ts">
	import '../app.css';
	import { onMount, type Component } from 'svelte';
	import { page, navigating, updated } from '$app/state';
	import { afterNavigate, beforeNavigate, goto, invalidateAll } from '$app/navigation';
	import { hardwareListed, api, type DirCounts } from '#lib/api.ts';
	import { isAuthPage, safeNext } from '#lib/passkeys.ts';
	import { PUBLIC_SPEC_URL } from '$app/env/public';
	import Logo from '#lib/components/Logo.svelte';
	import { playLogo } from '#lib/playLogo.ts';
	import { dev } from '$app/env';
	import Avatar from '#lib/components/Avatar.svelte';
	import XpMeter from '#lib/components/XpMeter.svelte';
	import JudgeOnboarding from '#lib/components/JudgeOnboarding.svelte';
	import CommandPalette from '#lib/components/CommandPalette.svelte';
	import { DISCORD_URL, GITHUB_URL } from '#lib/components/Seo.svelte';
	import { hasAffiliates, installAffiliateLinks } from '#lib/affiliates.ts';
	import { warmUp } from '#lib/warmUp.ts';
	import SourceLinks from '#lib/components/SourceLinks.svelte';
	import HomeIcon from '~icons/iconoir/home-simple';
	import AboutIcon from '~icons/iconoir/info-circle';
	import BattleIcon from '~icons/iconoir/headset';
	import BenchIcon from '~icons/iconoir/stats-up-square';
	import ModelsIcon from '~icons/iconoir/database';
	import ServicesIcon from '~icons/iconoir/globe';
	import AppsIcon from '~icons/iconoir/view-grid';
	import { DATASETS_PUBLIC, datasetsListed } from '#lib/datasets.ts';
	import { PAPERS_PUBLIC, papersListed } from '#lib/papers.ts';
	import DatasetsIcon from '~icons/iconoir/database';
	import PapersIcon from '~icons/iconoir/page';
	import HardwareIcon from '~icons/iconoir/electronics-chip';
	import JudgesIcon from '~icons/iconoir/trophy';
	import XpIcon from '~icons/iconoir/medal';
	import SettingsIcon from '~icons/iconoir/settings';
	import SignOutIcon from '~icons/iconoir/log-out';
	import ProfileIcon from '~icons/iconoir/user';
	import RegisterIcon from '~icons/iconoir/user-plus';
	import RemoveIcon from '~icons/iconoir/trash';
	import PlayIcon from '~icons/iconoir/play-solid';
	import ChatIcon from '~icons/iconoir/chat-lines';
	import IdeasIcon from '~icons/iconoir/light-bulb';
	import { chat } from '#lib/chat/client.svelte.ts';
	import VotesIcon from '~icons/iconoir/clock-rotate-right';
	import AdminIcon from '~icons/iconoir/dashboard-speed';
	import AdminBattlesIcon from '~icons/iconoir/flash';
	import BriefsIcon from '~icons/iconoir/page';
	import TakesIcon from '~icons/iconoir/music-double-note';
	import PlannerIcon from '~icons/iconoir/kanban-board';
	import UsersIcon from '~icons/iconoir/group';
	import SystemIcon from '~icons/iconoir/cpu';
	import NewsIcon from '~icons/iconoir/journal';
	import NewsDeskIcon from '~icons/iconoir/edit-pencil';
	import CatalogDeskIcon from '~icons/iconoir/database';
	import SidebarIcon from '~icons/iconoir/sidebar-collapse';
	import UserIcon from '~icons/iconoir/user-circle';
	import MoonIcon from '~icons/iconoir/half-moon';
	import SunIcon from '~icons/iconoir/sun-light';
	import ChevronsIcon from '~icons/iconoir/nav-arrow-down';
	import ChevronIcon from '~icons/iconoir/nav-arrow-right';

	let { data, children } = $props();

	type Item = { href: string; label: string; icon: Component; count?: 'models' | 'services' | 'apps' | 'hardware' | 'datasets' | 'papers'; unread?: boolean; fresh?: boolean; adminOnly?: boolean };
	type Group = { title?: string; href?: string; admin?: boolean; items: Item[] };

	const guest = $derived(data.me?.kind === 'guest');
	/** A guest shows as signed in once it has voted; before that it is just a visitor trying a battle. */
	const signedIn = $derived(!!data.me && (!guest || data.me.votes > 0));
	/** Pages that fill the window under the top bar, with no footer (the chat). */
	const fullPage = $derived(page.url.pathname === '/chat' || page.url.pathname.startsWith('/chat/'));

	// The chat's live line, for the unread count beside Chat: open for anyone with an account
	// (guests too), opened again when who is signed in changes. The Chat page opens it for anyone.
	let chatFor: string | null | undefined = undefined;
	$effect(() => {
		const who = data.me && data.me.kind !== 'service' ? data.me.username : null;
		if (who === chatFor) return;
		const first = chatFor === undefined;
		chatFor = who;
		if (who) chat.connect(!first);
		else if (!fullPage) chat.disconnect();
		else chat.connect(true);
	});
	// The tab's title says how many are unread, as chat apps do.
	function unreadTitle() {
		const n = chat.unread;
		const base = document.title.replace(/^\(\d+\+?\) /, '');
		const want = n ? `(${n > 99 ? '99+' : n}) ${base}` : base;
		if (document.title !== want) document.title = want;
	}
	$effect(unreadTitle);
	afterNavigate(() => setTimeout(unreadTitle, 0));

	// A rough count: "40", "1,200+", "12k+".
	function about(n: number) {
		if (n < 100) return String(n);
		if (n < 10000) return (Math.floor(n / 100) * 100).toLocaleString('en') + '+';
		return Math.floor(n / 1000).toLocaleString('en') + 'k+';
	}

	// News: a dot beside it while a story is newer than the last front page this device saw (news/+page.svelte).
	let newsSeen = $state<number | null>(null);
	$effect(() => {
		void page.url.pathname;
		newsSeen = Number(localStorage.getItem('news-seen')) || 0;
	});
	const newsFresh = $derived(
		newsSeen !== null && !!data.counts?.newsAt && +new Date(data.counts.newsAt) > newsSeen && !page.url.pathname.startsWith('/news')
	);

	const groups = $derived<Group[]>([
		{
			items: [
				{ href: '/', label: 'Overview', icon: HomeIcon },
				{ href: '/news', label: 'News', icon: NewsIcon, fresh: true }
			]
		},
		{
			title: 'Directory',
			href: '/directory',
			items: [
				{ href: '/models', label: 'Models', icon: ModelsIcon, count: 'models' },
				{ href: '/services', label: 'Services', icon: ServicesIcon, count: 'services' },
				{ href: '/apps', label: 'Apps', icon: AppsIcon, count: 'apps' },
				...(hardwareListed(data.counts?.hardware) ? [{ href: '/hardware', label: 'Hardware', icon: HardwareIcon, count: 'hardware' as const }] : []),
				...(datasetsListed(data.counts?.datasets) ? [{ href: '/datasets', label: 'Datasets', icon: DatasetsIcon, count: 'datasets' as const, adminOnly: !DATASETS_PUBLIC }] : []),
				...(papersListed(data.counts?.papers) ? [{ href: '/papers', label: 'Papers', icon: PapersIcon, count: 'papers' as const, adminOnly: !PAPERS_PUBLIC }] : [])
			]
		},
		{
			title: 'Community',
			items: [
				{ href: '/about', label: 'Our mission', icon: AboutIcon },
				{ href: '/judges', label: 'Judges', icon: JudgesIcon },
				{ href: '/ideas', label: 'Ideas', icon: IdeasIcon },
				{ href: '/chat', label: 'Chat', icon: ChatIcon, unread: true }
			]
		},
		// Editors only: every admin page, in place of the admin pages' own menu.
		...(data.me?.admin
			? [
					{
						title: 'Admin',
						admin: true,
						items: [
							{ href: '/admin', label: 'Overview', icon: AdminIcon },
							{ href: '/admin/battles', label: 'Battles', icon: AdminBattlesIcon },
							{ href: '/admin/briefs', label: 'Briefs', icon: BriefsIcon },
							{ href: '/admin/takes', label: 'Takes', icon: TakesIcon },
							{ href: '/admin/planner', label: 'Planner', icon: PlannerIcon },
							{ href: '/admin/users', label: 'Users', icon: UsersIcon },
							{ href: '/admin/catalog', label: 'Catalog', icon: CatalogDeskIcon },
							{ href: '/admin/news', label: 'News', icon: NewsDeskIcon },
							{ href: '/admin/system', label: 'System', icon: SystemIcon }
						]
					}
				]
			: [])
	]);

	/** Benchmarks kept out of the sidebar for now, though they have results: still on /benchmarks. */
	const SIDEBAR_HIDDEN = new Set(['understanding']);
	/** The benchmarks with results to show, in the sidebar by name and area colour: live ones first, then pilots. */
	const benches = $derived(
		data.families
			.filter((f) => (f.status === 'active' || data.piloting.includes(f.slug)) && !SIDEBAR_HIDDEN.has(f.slug))
			.map((f) => ({ ...f, pilot: f.status !== 'active' }))
			.sort((a, b) => Number(a.pilot) - Number(b.pilot) || a.code.localeCompare(b.code, 'en', { numeric: true }))
	);
	// The sidebar's pages are ready before they are clicked (warmUp.ts); on a phone it is closed, so its links are not on screen.
	onMount(() => warmUp([...groups.filter((g) => !g.admin).flatMap((g) => g.items.map((i) => i.href)), '/benchmarks', '/directory']));
	const benchCount = $derived(data.families.filter((f) => f.status !== 'retired').length);

	const current = (path: string) => (path === '/' ? page.url.pathname === '/' : page.url.pathname === path || page.url.pathname.startsWith(path + '/'));
	// /battles (your votes) is not /battle.
	// /admin (its overview) is only /admin itself.
	// Setup checks live under Users.
	const on = (href: string) =>
		href === '/admin'
			? page.url.pathname === '/admin'
			: (current(href) || (href === '/admin/users' && current('/admin/setup-checks'))) && !(href === '/battle' && page.url.pathname.startsWith('/battles'));

	/** The top bar's trail: the section this page belongs to, then the page's own heading when it is deeper in. */
	const section = $derived(
		[...groups.flatMap((g) => g.items), { href: '/benchmarks', label: 'Benchmarks', icon: BenchIcon }].find((i) => i.href !== '/' && on(i.href))
	);
	let heading = $state('');
	afterNavigate(() => {
		heading = document.querySelector('main h1')?.textContent?.trim() ?? '';
		drawer = false;
		// Keep the current page's link in view when the list of links scrolls.
		document.querySelector('nav[aria-label="Primary"] a.on')?.scrollIntoView({ block: 'nearest' });
	});
	const deeper = $derived(!!section && page.url.pathname !== section.href && !!heading);

	/**
	 * Your own pages hang under your @username (Settings, XP, My votes); a
	 * profile hangs under Judges, or stands alone when it is yours.
	 */
	const ACCOUNT: Record<string, string> = { '/settings': 'Settings', '/xp': 'XP & achievements', '/battles': 'My votes' };
	const personal = $derived.by((): { parent?: { href: string; label: string }; label: string } | null => {
		const path = page.url.pathname;
		const me = data.me && signedIn ? data.me.username : null;
		if (me && ACCOUNT[path]) return { parent: { href: `/u/${me}`, label: '@' + me }, label: ACCOUNT[path] };
		const u = path.match(/^\/u\/([^/]+)\/?$/);
		if (u) {
			const name = decodeURIComponent(u[1]);
			return name.toLowerCase() === me?.toLowerCase() ? { label: '@' + me } : { parent: { href: '/judges', label: 'Judges' }, label: '@' + name };
		}
		return null;
	});

	// Where Sign in and Join return to: this page, or, on those pages, where they return to.
	const authNext = $derived(isAuthPage(page.url.pathname) ? safeNext(page.url.searchParams.get('next')) : page.url.pathname);

	/** Wide screens: the sidebar can be put away (remembered). Narrow ones: it is a drawer. */
	let collapsed = $state(false);
	let drawer = $state(false);
	$effect(() => {
		collapsed = localStorage.getItem('mib-sidebar') === 'closed';
	});
	function toggleSidebar() {
		if (matchMedia('(max-width: 900px)').matches) {
			drawer = !drawer;
			return;
		}
		collapsed = !collapsed;
		localStorage.setItem('mib-sidebar', collapsed ? 'closed' : 'open');
	}

	let menuOpen = $state(false);
	let menuEl = $state<HTMLElement>();
	/** A click or tap anywhere outside the open account menu closes it, as does Escape (which also closes the drawer). */
	function closeMenuOutside(e: PointerEvent) {
		if (menuOpen && menuEl && !menuEl.contains(e.target as Node)) menuOpen = false;
	}
	function onEscape(e: KeyboardEvent) {
		if (e.key !== 'Escape') return;
		if (menuOpen) {
			menuOpen = false;
			menuEl?.querySelector<HTMLButtonElement>('.me')?.focus();
		} else drawer = false;
	}

	/** Whether the page is dark now (a chosen theme, else the system's). */
	let dark = $state(false);
	const isDark = () => {
		const root = document.documentElement;
		return root.dataset.theme ? root.dataset.theme === 'dark' : matchMedia('(prefers-color-scheme: dark)').matches;
	};
	// Affiliate links (lib/config/affiliates.json) are swapped in when a link is opened.
	$effect(() => installAffiliateLinks());
	$effect(() => {
		dark = isDark();
	});
	const calm = () => !document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches;
	function toggleTheme() {
		const flip = () => {
			const root = document.documentElement;
			root.dataset.theme = isDark() ? 'light' : 'dark';
			localStorage.setItem('mib-theme', root.dataset.theme);
			dark = root.dataset.theme === 'dark';
		};
		// Light and dark crossfade rather than flash.
		if (calm()) flip();
		else document.startViewTransition(flip);
	}

	/**
	 * Moving to another page: the old page goes at once and the new one eases in
	 * (no cross-fade, so the old page never shows through). Only the main column
	 * moves; a change of only the query (a period, a view switch) just swaps.
	 */
	let mainEl = $state<HTMLElement>();

	/**
	 * A new version of the site went live while this page was open (SvelteKit
	 * checks every two minutes and when the tab comes back). The version badge
	 * in the top bar lights up and offers to update; until then the next link
	 * opened loads the new version in full, so no page runs on old code.
	 */
	let nextVersion = $state('');
	$effect(() => {
		if (!updated.current || nextVersion) return;
		fetch('/_app/version.json', { cache: 'no-store' })
			.then((r) => r.json())
			.then((v: { version?: string }) => (nextVersion = v.version?.split('+')[0] ?? ''))
			.catch(() => {});
	});
	beforeNavigate(({ willUnload, to }) => {
		if (updated.current && !willUnload && to?.url) location.href = to.url.href;
	});
	const reload = () => location.reload();
	afterNavigate((nav) => {
		if (nav.type === 'enter' || !mainEl || nav.from?.url.pathname === nav.to?.url.pathname) return;
		if (matchMedia('(prefers-reduced-motion: reduce)').matches) return;
		mainEl.animate(
			[
				{ opacity: 0, translate: '0 5px' },
				{ opacity: 1, translate: '0 0' }
			],
			{ duration: 240, easing: 'cubic-bezier(0.22, 1, 0.36, 1)' }
		);
	});

	async function signOut() {
		await api('/auth/logout', { method: 'POST' });
		await invalidateAll();
		goto('/');
	}

	/** The judge questionnaire, offered once to registered judges. Right after
	 * signing up it opens anywhere; later it waits until no battle is open, so it
	 * never interrupts listening. Not on sign-in, sign-up or app-approval pages. */
	let onboardingClosed = $state(false);
	let mounted = $state(false);
	$effect(() => {
		mounted = true;
	});
	// Once open it stays until closed: finishing marks it done (me.onboarding turns false) before its finish screen shows.
	let onboardingOpen = $state(false);
	$effect(() => {
		if (wantOnboarding) onboardingOpen = true;
	});
	const wantOnboarding = $derived.by(() => {
		if (!mounted || !data.me?.onboarding || onboardingClosed) return false;
		const path = page.url.pathname;
		if (['/signin', '/signup', '/oauth'].some((p) => path.startsWith(p))) return false;
		const justJoined = typeof sessionStorage !== 'undefined' && sessionStorage.getItem('mib:joined') === '1';
		return justJoined || !path.startsWith('/battle');
	});
	function closeOnboarding() {
		onboardingClosed = true;
		onboardingOpen = false;
		sessionStorage.removeItem('mib:joined');
	}

	/** Remove a guest account and everything it did, after asking. */
	async function removeGuest() {
		const n = data.me?.votes ?? 0;
		if (!confirm(`Remove this guest account and its ${n} vote${n === 1 ? '' : 's'}? This can't be undone.`)) return;
		await api('/me', { method: 'DELETE' });
		await invalidateAll();
		goto('/');
	}
</script>

<svelte:document onpointerdown={closeMenuOutside} onkeydown={onEscape} />

{#snippet groupLink(href: string, label: string, hint: string)}
	<a
		{href}
		class="gtitle glink"
		class:on={page.url.pathname === href}
		aria-current={page.url.pathname === href ? 'page' : undefined}
		aria-label={label}
		title="{label} · {hint}"><span class="lbl">{label}</span><span class="gcount">{hint} →</span></a
	>
{/snippet}

<div class="shell" class:collapsed class:drawer>
	<aside class="sidebar" aria-label="Site">
		<a class="brand" href="/" aria-label="Music Intelligence" onpointerenter={playLogo} onfocus={playLogo}>
			<Logo />
			<span class="lbl" aria-hidden="true">
				{#each ['Mu', 'sic', ' In', 'tel', 'li', 'gence'] as beat}<span class="beat">{beat}</span>{/each}
			</span>
			{#if dev}<span class="devtag mono" title="Local development server">dev</span>{/if}
		</a>

		<div class="search"><CommandPalette /></div>

		<nav aria-label="Primary">
			{#each groups as g, gi (gi)}
				{#if gi === 1}
					<!-- Each benchmark by name, in its area's colour: the rankings are one click away. -->
					<div class="group">
						{@render groupLink('/benchmarks', 'Benchmarks', `All ${benchCount}`)}
						{#each benches as f (f.slug)}
							{@const href = `/benchmarks/${f.slug}`}
							<a {href} class="bench tone-{f.area}" class:on={current(href)} aria-current={current(href) ? 'page' : undefined} title={collapsed ? f.title : undefined}>
								<span class="bmark mono" aria-hidden="true">{f.code}</span><span class="lbl">{f.title}</span>
								{#if f.pilot}<span class="pilot mono">Pilot</span>{/if}
							</a>
						{/each}
					</div>
				{/if}
				{#if g.items.length}
					<div class="group" class:admin={g.admin}>
						{#if g.title && g.href}
							{@render groupLink(g.href, g.title, 'Overview')}
						{:else if g.title}
							<p class="gtitle"><span class="lbl">{g.title}</span></p>
						{/if}
						{#if gi === 0}
					<!-- The one thing to do here: judge a blind battle. -->
					<a class="battle-cta" class:on={page.url.pathname.startsWith('/battle') && !page.url.pathname.startsWith('/battles')} href="/battle" title={collapsed ? 'Blind battle: judge two songs' : undefined}>
						<BattleIcon class="bi" aria-hidden="true" />
						<span class="bt"><strong>Blind battle</strong>{#if data.counts?.battles}<span>{about(data.counts.battles)} battles to judge</span>{/if}</span>
						<span class="go" aria-hidden="true"><PlayIcon /></span>
					</a>
						{/if}
						{#each g.items as it (it.href)}
							<a href={it.href} class:on={on(it.href)} class:admin-only={it.adminOnly} aria-current={on(it.href) ? 'page' : undefined} title={it.adminOnly ? `${it.label}: only admins see this` : collapsed ? it.label : undefined}>
								<it.icon aria-hidden="true" /><span class="lbl">{it.label}</span>
								{#if it.count && data.counts}<span class="cnt mono">{data.counts[it.count]}</span>{/if}
								{#if it.unread && chat.unread}<span class="unread mono" class:ping={chat.mentionCount > 0} aria-label="{chat.unread} unread{chat.mentionCount ? `, ${chat.mentionCount} mentioning you` : ''}"
										>{chat.mentionCount ? '@' : ''}{chat.unread > 99 ? '99+' : chat.unread}</span
									>{/if}
								{#if it.fresh && newsFresh}<span class="fresh-dot" title="New stories since you last looked" aria-label="New stories"></span>{/if}
							</a>
						{/each}
					</div>
				{/if}
			{/each}
		</nav>

		<div class="bottom">

			{#if data.me && signedIn}
				<div class="xpwrap"><XpMeter xp={data.me.xp} who={data.me.username} side /></div>
				<div class="menu" bind:this={menuEl}>
					<button class="me" onclick={() => (menuOpen = !menuOpen)} aria-expanded={menuOpen} aria-haspopup="menu" aria-label="Account menu, {guest ? 'guest' : data.me.username}">
						<Avatar username={data.me.username} url={data.me.avatarUrl} size={32} />
						<span class="who">
							<strong>{guest ? 'Guest' : data.me.name || data.me.username}</strong>
							<span>@{data.me.username}</span>
						</span>
						<ChevronsIcon class="chev" aria-hidden="true" />
					</button>
					{#if menuOpen}
						<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions, a11y_interactive_supports_focus -->
						<div class="dropdown" role="menu" onclick={() => (menuOpen = false)}>
							<!-- In the compact sidebar the button shows only the picture: say whose menu it is. -->
							<div class="dhead" aria-hidden="true"><strong>{guest ? 'Guest' : data.me.name || data.me.username}</strong><span>@{data.me.username}</span></div>
							<a role="menuitem" href="/u/{data.me.username}"><ProfileIcon aria-hidden="true" />Profile</a>
							<a role="menuitem" href="/battles"><VotesIcon aria-hidden="true" />My votes<span class="mi-n mono">{data.me.votes.toLocaleString('en')}</span></a>
							<a role="menuitem" href="/xp"><XpIcon aria-hidden="true" />XP &amp; achievements</a>
							{#if guest}
								<a role="menuitem" href="/signup?next=%2Fbattles"><RegisterIcon aria-hidden="true" />Register</a>
								<span class="msep" role="separator"></span>
								<button role="menuitem" class="signout" onclick={removeGuest}><RemoveIcon aria-hidden="true" />Remove this account</button>
							{:else}
								<a role="menuitem" href="/settings"><SettingsIcon aria-hidden="true" />Settings</a>
								<span class="msep" role="separator"></span>
								<button role="menuitem" class="signout" onclick={signOut}><SignOutIcon aria-hidden="true" />Sign out</button>
							{/if}
						</div>
					{/if}
				</div>
			{:else}
				<div class="auth">
					<a class="btn btn-sm btn-primary" href="/signup?next={encodeURIComponent(authNext)}">Join</a>
					<a class="btn btn-sm" href="/signin?next={encodeURIComponent(authNext)}">Sign in</a>
					<a class="rail-in" href="/signin?next={encodeURIComponent(authNext)}" title="Sign in or join" aria-label="Sign in or join"><UserIcon aria-hidden="true" /></a>
				</div>
			{/if}
		</div>
	</aside>

	<button class="scrim" aria-label="Close menu" tabindex="-1" onclick={() => (drawer = false)}></button>

	<div class="content">
		{#if navigating.to}<div class="nav-progress" aria-hidden="true"></div>{/if}
		<header class="topbar">
			<button class="icon-btn" onclick={toggleSidebar} aria-label={collapsed ? 'Expand sidebar' : 'Shrink sidebar to icons'} title={collapsed ? 'Expand sidebar' : 'Shrink sidebar'} aria-expanded={!collapsed}><SidebarIcon aria-hidden="true" />{#if chat.unread}<i class="menu-dot" class:ping={chat.mentionCount > 0} aria-hidden="true"></i>{/if}</button>
			<span class="sep" aria-hidden="true"></span>
			<a class="mbrand" href="/" aria-label="Music Intelligence" onpointerenter={playLogo} onfocus={playLogo}><Logo /></a>
			<p class="trail">
				{#if personal}
					{#if personal.parent}<a href={personal.parent.href}>{personal.parent.label}</a><ChevronIcon class="chev" aria-hidden="true" />{/if}<span>{personal.label}</span>
				{:else if section}
					{#if deeper}<a href={section.href}>{section.label}</a><ChevronIcon class="chev" aria-hidden="true" /><span>{heading}</span>{:else}<span>{section.label}</span>{/if}
				{:else if page.url.pathname === '/'}<span>Overview</span>{:else if heading}<span>{heading}</span>{/if}
			</p>
			<div class="right">
				{#if page.data.source}<span class="src"><SourceLinks source={page.data.source} /></span><span class="sep src" aria-hidden="true"></span>{/if}
				<!-- Held in place from the first paint while the live line connects, so nothing jumps when the count arrives. -->
				{#if (data.me && data.me.kind !== 'service') || chat.status !== 'idle' || chat.present}
					<!-- Registered people only: guests and readers without an account are not counted. -->
					{@const here = chat.online.filter((a) => a.kind === 'person').length}
					{@const live = chat.status === 'open' && chat.present}
					<a
						class="online"
						class:wait={!live}
						href="/chat"
						aria-busy={!live}
						title={live ? `${here} registered ${here === 1 ? 'judge' : 'judges'} on Music Intelligence right now · open the chat` : chat.status === 'closed' ? 'Reconnecting… · open the chat' : 'Connecting… · open the chat'}
						><i aria-hidden="true"></i><b>{chat.present ? here : '–'}</b><span class="olbl">online</span></a
					>
				{/if}
				{#if updated.current}
					<button class="ver new mono" onclick={reload} title="A new version{nextVersion && nextVersion !== __MIB_VERSION__ ? `, ${nextVersion},` : ''} is live: reload to use it">
						<i aria-hidden="true"></i>{nextVersion && nextVersion !== __MIB_VERSION__ ? nextVersion : 'New version'}<span class="vu">Update</span>
					</button>
				{:else}
					<a class="ver mono" href="/changelog" title="What's new{__MIB_VERSION_DATE__ ? ` · released ${__MIB_VERSION_DATE__}` : ''}">{__MIB_VERSION__}</a>
				{/if}
				{#if data.me && signedIn}<span class="xp-top"><XpMeter xp={data.me.xp} who={data.me.username} /></span>{/if}
				<button class="icon-btn" onclick={toggleTheme} aria-label={dark ? 'Switch to light mode' : 'Switch to dark mode'} title={dark ? 'Light mode' : 'Dark mode'}>
					{#if dark}<SunIcon aria-hidden="true" />{:else}<MoonIcon aria-hidden="true" />{/if}
				</button>
			</div>
		</header>

		<main class:full={fullPage} bind:this={mainEl}>
			{@render children()}
		</main>

		{#if !fullPage}<footer class="site-footer">
			<div class="wrap foot">
				<span class="fb">
					Music Intelligence
					<a class="version mono" href="/changelog" title="What changed{__MIB_VERSION_DATE__ ? `, released ${__MIB_VERSION_DATE__}` : ''}"
						>{__MIB_VERSION__}</a
					>
				</span>
				<nav class="links" aria-label="More">
					<a href="/about">Our mission</a>
					<a href={PUBLIC_SPEC_URL + '/introduction'} rel="external">Methodology</a>
					<a href="/rules">Rules</a>
					<a href="/vendors">Vendors</a>
					<a href="/data">Data</a>
					<a href="/history" title="Every change to the models, makers, services and apps">Directory changes</a>
					<a href="/inference">Inference</a>
					<a href="/brand">Brand</a>
					<a href={PUBLIC_SPEC_URL + '/governance'} rel="external">Openness</a>
					<a href={PUBLIC_SPEC_URL + '/governance#licences'} rel="external" title="Data and specification CC BY 4.0, code MIT">Licence</a>
					<a href={GITHUB_URL} rel="external noopener">GitHub</a>
					<a href={DISCORD_URL} rel="external noopener">Discord</a>
				</nav>
				{#if hasAffiliates}
					<p class="aff">
						Some links to services are affiliate or referral links: Music Intelligence may earn a commission. It never changes what Music Intelligence lists, tests or scores.
					</p>
				{/if}
			</div>
		</footer>{/if}
	</div>
</div>

{#if onboardingOpen}
	<JudgeOnboarding onclose={closeOnboarding} />
{/if}

<style>
	.shell {
		--side: 264px;
		display: grid;
		grid-template-columns: var(--side) minmax(0, 1fr);
		min-height: 100vh;
		transition: grid-template-columns var(--dur-3) var(--ease-out);
	}
	/* Shrunk, the sidebar stays as a rail of icons (and benchmark codes), names on hover. */
	.shell.collapsed {
		--side: 64px;
	}

	/* A thin line along the top while a page loads (shown only if it takes a moment). */
	.nav-progress {
		position: fixed;
		z-index: 100;
		top: 0;
		left: 0;
		height: 2px;
		width: 100%;
		background: var(--signal);
		box-shadow: 0 0 8px color-mix(in srgb, var(--signal) 60%, transparent);
		transform-origin: left;
		animation:
			fade-in 0.2s 0.15s both,
			nav-progress 10s 0.15s cubic-bezier(0.1, 0.7, 0.2, 1) both;
		pointer-events: none;
	}
	@keyframes nav-progress {
		from {
			scale: 0 1;
		}
		to {
			scale: 0.92 1;
		}
	}

	/* ── Sidebar ─────────────────────────────── */
	.sidebar {
		position: sticky;
		top: 0;
		height: 100vh;
		display: flex;
		flex-direction: column;
		gap: 18px;
		padding: 22px 16px 16px;
		background: var(--chrome);
		border-right: 1px solid var(--line);
		overflow: hidden;
	}
	.rail-in {
		display: none;
	}
	/* XP lives in the sidebar's account block; the top bar has it only on phones, where the sidebar is a drawer. */
	.xp-top {
		display: none;
	}
	@media (max-width: 900px) {
		.xp-top {
			display: contents;
		}
	}
	.xpwrap {
		padding-top: 10px;
		border-top: 1px solid var(--line);
	}
	.xpwrap + .menu {
		padding-top: 0;
		border-top: 0;
	}
	@media (min-width: 901px) {
		.collapsed .sidebar {
			padding-inline: 10px;
			align-items: stretch;
		}
		.collapsed .lbl,
		.collapsed .gcount,
		.collapsed .pilot,
		.collapsed .search :global(.label),
		.collapsed .search :global(kbd),
		.collapsed .who,
		.collapsed .me :global(.chev),
		.collapsed .auth .btn,
		.collapsed .xpwrap :global(.txt) {
			display: none;
		}
		.collapsed .brand {
			justify-content: center;
			padding: 0;
		}
		.collapsed .search :global(.search-trigger) {
			justify-content: center;
			padding: 0;
		}
		.collapsed .sidebar nav a {
			position: relative;
			justify-content: center;
			padding-inline: 0;
		}
		.collapsed .sidebar nav a.battle-cta {
			justify-content: center;
			padding: 10px 0;
		}
		.collapsed .sidebar nav a.battle-cta .bt,
		.collapsed .sidebar nav a.battle-cta .go {
			display: none;
		}
		/* Group titles become a short rule between the groups. */
		.collapsed .gtitle {
			height: 1px;
			margin: 0 10px 6px;
			padding: 0;
			background: var(--line);
		}
		.collapsed .sidebar nav a.glink {
			margin: 0 10px 6px;
			padding: 0;
			background: var(--line);
		}
		.collapsed .sidebar nav a.glink:hover {
			background: var(--line-strong);
		}
		.collapsed .bmark {
			width: auto;
			font-size: 0.72rem;
		}
		.collapsed .auth {
			grid-template-columns: 1fr;
		}
		.collapsed .rail-in {
			display: grid;
			place-items: center;
			height: 38px;
			border-radius: 9px;
			color: var(--ink-2);
		}
		.collapsed .rail-in:hover {
			background: color-mix(in srgb, var(--ink) 5%, transparent);
			color: var(--ink);
		}
		.rail-in :global(svg) {
			width: 20px;
			height: 20px;
		}
		.collapsed .me {
			justify-content: center;
			padding: 4px 0;
		}
		.collapsed .dropdown {
			right: auto;
			width: 210px;
		}
	}
	.brand {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 0 8px;
		text-decoration: none;
		font-weight: 700;
		font-size: 1.05rem;
		letter-spacing: -0.02em;
		white-space: nowrap;
	}
	/* The local dev server, so it is never mistaken for the live site. */
	.devtag {
		margin-left: auto;
		padding: 1px 6px;
		border-radius: 5px;
		background: #f59e0b;
		color: #101114;
		font-size: 0.66rem;
		font-weight: 700;
		letter-spacing: 0.06em;
		text-transform: uppercase;
	}
	.collapsed .devtag {
		display: none;
	}
	.brand .beat {
		display: inline-block;
		white-space: pre;
	}
	:is(.brand, .mbrand) :global(.logo) {
		overflow: visible;
		pointer-events: none;
	}
	:is(.brand, .mbrand) :global(.logo circle),
	:is(.brand, .mbrand) :global(.logo path) {
		transform-box: fill-box;
		transform-origin: center;
	}
	.search :global(.search-trigger) {
		width: 100%;
	}
	/* Only the links scroll (an editor's list is long); search and the account block stay put. */
	nav[aria-label='Primary'] {
		display: grid;
		align-content: start;
		gap: 18px;
		flex: 1 1 auto;
		min-height: 0;
		margin-inline: -6px;
		padding-inline: 6px;
		overflow-y: auto;
		overflow-x: hidden;
		scrollbar-width: none;
	}
	.group {
		display: grid;
		gap: 2px;
	}
	/* Admin: a tool tray, not a section of the site. Small, two to a row, on its own panel. */
	.group.admin {
		grid-template-columns: 1fr 1fr;
		gap: 1px 4px;
		margin-top: 4px;
		padding: 8px 6px 6px;
		border: 1px dashed var(--line-strong);
		border-radius: 10px;
	}
	.group.admin .gtitle {
		grid-column: 1 / -1;
		padding-inline: 6px;
	}
	.sidebar nav .group.admin a {
		gap: 7px;
		padding: 5px 6px;
		border-radius: 6px;
		font-size: 0.8rem;
		color: var(--muted);
	}
	.sidebar nav .group.admin a :global(svg) {
		width: 14px;
		height: 14px;
	}
	.sidebar nav .group.admin a:hover,
	.sidebar nav .group.admin a.on {
		color: var(--ink);
	}
	/* A page of the site only admins see for now. */
	.sidebar nav .group a.admin-only,
	.sidebar nav .group a.admin-only :global(svg),
	.sidebar nav .group a.admin-only .cnt {
		color: var(--admin);
	}
	.collapsed .group.admin {
		grid-template-columns: 1fr;
		padding: 0;
		border: 0;
		border-radius: 0;
	}
	.gtitle {
		margin: 0 0 4px;
		padding: 0 10px;
		font-family: var(--font-mono);
		font-size: 0.66rem;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--muted);
	}
	/* Linked group headings reveal their overview on hover or keyboard focus. */
	.sidebar nav a.glink {
		display: flex;
		justify-content: space-between;
		margin: 0 0 4px;
		padding: 2px 10px;
		border-radius: 6px;
		font-family: var(--font-mono);
		font-size: 0.66rem;
		font-weight: 400;
		letter-spacing: 0.1em;
		color: var(--muted);
	}
	.gcount {
		opacity: 0;
		transition: opacity 0.12s;
	}
	.sidebar nav a.glink:is(:hover, :focus-visible),
	.sidebar nav a.glink.on {
		background: none;
		color: var(--signal-ink);
	}
	.sidebar nav a.glink:is(:hover, :focus-visible) .gcount,
	.sidebar nav a.glink.on .gcount {
		opacity: 1;
	}
	.sidebar nav a {
		display: flex;
		align-items: center;
		gap: 11px;
		padding: 8px 10px;
		border-radius: 9px;
		color: var(--ink-2);
		font-size: 0.92rem;
		font-weight: 500;
		text-decoration: none;
		white-space: nowrap;
		transition:
			background 0.12s,
			color 0.12s;
	}
	.sidebar nav a :global(svg) {
		width: 18px;
		height: 18px;
		flex-shrink: 0;
		color: var(--muted);
	}
	.sidebar nav a:hover {
		background: color-mix(in srgb, var(--ink) 5%, transparent);
		color: var(--ink);
	}
	.sidebar nav a.on {
		background: var(--signal-soft);
		color: var(--signal-ink);
		font-weight: 600;
	}
	.sidebar nav a.on :global(svg) {
		color: var(--signal);
	}
	/* Blind battle, the site's main action, first in the menu (above Overview): a soft tint of the signal colour, the play button in full. */
	.sidebar nav a.battle-cta {
		margin-bottom: 8px;
		display: flex;
		align-items: center;
		gap: 11px;
		padding: 10px 12px;
		border: 1px solid color-mix(in srgb, var(--signal) 28%, transparent);
		border-radius: 11px;
		background: color-mix(in srgb, var(--signal) 9%, transparent);
		color: var(--ink);
		text-decoration: none;
		transition:
			background 0.12s,
			border-color 0.12s;
	}
	.sidebar nav a.battle-cta:hover {
		background: color-mix(in srgb, var(--signal) 15%, transparent);
		border-color: color-mix(in srgb, var(--signal) 45%, transparent);
	}
	.sidebar nav a.battle-cta.on {
		border-color: var(--signal);
	}
	.sidebar nav a.battle-cta :global(.bi) {
		width: 20px;
		height: 20px;
		flex: none;
		color: var(--signal-ink);
	}
	.bt {
		display: grid;
		min-width: 0;
		line-height: 1.25;
	}
	.bt strong {
		font-size: 0.92rem;
		font-weight: 650;
	}
	.bt span {
		font-size: 0.74rem;
		color: var(--muted);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.go {
		margin-left: auto;
		display: grid;
		place-items: center;
		width: 26px;
		height: 26px;
		flex: none;
		border-radius: 50%;
		background: var(--signal);
		color: #fff;
	}
	.sidebar nav a.battle-cta .go :global(svg) {
		width: 12px;
		height: 12px;
		color: #fff;
	}
	/* A benchmark: its code in the area's colour where the icon would be; when open, tinted in that colour. */
	.bmark {
		width: 18px;
		flex-shrink: 0;
		font-size: 0.66rem;
		font-weight: 700;
		text-align: center;
		color: var(--c);
	}
	.sidebar nav a.bench {
		position: relative;
	}
	.sidebar nav a.bench.on {
		background: color-mix(in srgb, var(--c) 13%, transparent);
		color: var(--ink);
	}
	.sidebar nav a.bench.on::before {
		content: '';
		position: absolute;
		left: 0;
		top: 8px;
		bottom: 8px;
		width: 2px;
		border-radius: 2px;
		background: var(--c);
	}
	/* How many a directory lists: a quiet number at the end of its link. */
	.cnt {
		margin-left: auto;
		min-width: 26px;
		padding: 1px 6px;
		border-radius: 6px;
		background: var(--surface-2);
		color: var(--muted);
		font-size: 0.68rem;
		text-align: center;
		font-variant-numeric: tabular-nums;
	}
	a.on .cnt {
		color: var(--ink-2);
	}
	/* Who is on the site now (from the chat's live line): a quiet dot and a number, linking to the chat. */
	/* The version: a quiet link to what's new, lit up with Update when a newer one is live. */
	.ver {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		height: 30px;
		padding: 0 9px;
		border: 1px solid transparent;
		border-radius: 8px;
		background: none;
		color: var(--muted);
		font: inherit;
		font-family: var(--font-mono);
		font-size: 0.72rem;
		text-decoration: none;
		white-space: nowrap;
		cursor: pointer;
	}
	.ver:hover {
		background: var(--surface-2);
		color: var(--ink);
	}
	.ver.new {
		animation: pop-in var(--dur-3) var(--ease-out);
		border-color: color-mix(in srgb, var(--signal) 40%, transparent);
		background: var(--signal-soft);
		color: var(--signal-ink);
		font-weight: 600;
	}
	.ver.new:hover {
		background: color-mix(in srgb, var(--signal) 20%, transparent);
	}
	.ver.new i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--signal);
		animation: ver-pulse 1.8s ease-out infinite;
	}
	.vu {
		padding-left: 7px;
		border-left: 1px solid color-mix(in srgb, var(--signal) 35%, transparent);
		font-family: var(--font-sans);
		font-size: 0.8rem;
	}
	@keyframes ver-pulse {
		0% {
			box-shadow: 0 0 0 0 color-mix(in srgb, var(--signal) 55%, transparent);
		}
		100% {
			box-shadow: 0 0 0 7px transparent;
		}
	}
	@media (max-width: 600px) {
		.ver:not(.new) {
			display: none;
		}
	}
	.online {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		height: 34px;
		padding: 0 10px;
		border-radius: 9px;
		color: var(--ink-2);
		font-size: 0.86rem;
		font-weight: 500;
		text-decoration: none;
		white-space: nowrap;
	}
	.online:hover {
		background: var(--surface-2);
		color: var(--ink);
	}
	.online i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--ok, #2f9e44);
		box-shadow: 0 0 0 3px color-mix(in srgb, var(--ok, #2f9e44) 22%, transparent);
	}
	.online b {
		min-width: 1ch;
		text-align: center;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
	}
	/* Connecting (or reconnecting): a grey, gently pulsing dot, the last count greyed. */
	.online.wait i {
		background: var(--muted);
		box-shadow: 0 0 0 3px color-mix(in srgb, var(--muted) 18%, transparent);
		animation: online-wait 1.4s ease-in-out infinite;
	}
	.online.wait b {
		color: var(--muted);
	}
	.online i,
	.online b {
		transition:
			background var(--dur-2) ease,
			box-shadow var(--dur-2) ease,
			color var(--dur-2) ease;
	}
	@keyframes online-wait {
		50% {
			opacity: 0.35;
		}
	}
	.olbl {
		color: var(--muted);
	}
	@media (max-width: 600px) {
		.olbl {
			display: none;
		}
	}
	/* On phones the sidebar is folded away: a dot on its button says the chat has unread messages. */
	.menu-dot {
		display: none;
		position: absolute;
		top: 6px;
		right: 6px;
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--signal);
		box-shadow: 0 0 0 2px var(--bg);
	}
	.menu-dot.ping {
		background: var(--bad);
	}
	@media (max-width: 900px) {
		.menu-dot {
			display: block;
		}
	}
	/* Unread in the chat: a filled badge; with an @ when someone mentioned you. */
	.fresh-dot {
		width: 7px;
		height: 7px;
		margin-left: auto;
		border-radius: 50%;
		background: var(--signal);
		box-shadow: 0 0 0 3px var(--signal-soft);
	}
	.collapsed .fresh-dot {
		position: absolute;
		top: 8px;
		right: 8px;
		margin: 0;
	}
	.unread {
		margin-left: auto;
		min-width: 20px;
		padding: 1px 6px;
		border-radius: 999px;
		background: var(--signal);
		color: #fff;
		font-size: 0.68rem;
		font-weight: 600;
		text-align: center;
		font-variant-numeric: tabular-nums;
	}
	.unread.ping {
		background: var(--bad, #e5484d);
	}
	.collapsed .unread {
		position: absolute;
		top: 4px;
		right: 8px;
		min-width: 0;
		padding: 0 4px;
		font-size: 0.6rem;
	}
	.collapsed .cnt {
		display: none;
	}
	.pilot {
		margin-left: auto;
		font-size: 0.6rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.bottom {
		margin-top: auto;
		display: grid;
		gap: 10px;
	}
	.auth {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 6px;
		padding-top: 12px;
		border-top: 1px solid var(--line);
	}
	.menu {
		position: relative;
		padding-top: 10px;
		border-top: 1px solid var(--line);
	}
	.me {
		width: 100%;
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 6px 8px;
		border: 0;
		border-radius: 10px;
		background: none;
		color: var(--ink);
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.me:hover {
		background: color-mix(in srgb, var(--ink) 5%, transparent);
	}
	.who {
		display: grid;
		min-width: 0;
		line-height: 1.25;
	}
	.who strong {
		font-size: 0.9rem;
		font-weight: 600;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.who span {
		font-size: 0.76rem;
		color: var(--muted);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.me :global(.chev) {
		margin-left: auto;
		width: 16px;
		height: 16px;
		color: var(--muted);
	}
	.dropdown {
		animation: pop-in var(--dur-2) var(--ease-out);
		transform-origin: bottom center;
		position: absolute;
		left: 0;
		right: 0;
		bottom: calc(100% + 6px);
		background: var(--surface);
		border: 1px solid var(--line);
		border-radius: 12px;
		box-shadow: var(--shadow);
		padding: 6px;
		display: grid;
		z-index: 5;
	}
	.dhead {
		display: none;
	}
	@media (min-width: 901px) {
		/* Compact sidebar: the menu opens beside the rail, at full width, instead of inside it. */
		.collapsed .sidebar {
			overflow: visible;
			z-index: 30;
		}
		.collapsed .dropdown {
			left: calc(100% + 10px);
			right: auto;
			bottom: 0;
			width: 230px;
			transform-origin: bottom left;
		}
		.collapsed .dhead {
			display: grid;
			gap: 1px;
			padding: 8px 10px 10px;
			margin-bottom: 4px;
			border-bottom: 1px solid var(--line);
			line-height: 1.3;
		}
		.dhead strong {
			font-size: 0.9rem;
			font-weight: 600;
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
		}
		.dhead span {
			font-size: 0.76rem;
			color: var(--muted);
		}
	}
	.dropdown a,
	.signout {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px 10px;
		border-radius: 8px;
		text-decoration: none;
		font-size: 0.9rem;
		color: var(--ink);
	}
	.dropdown :global(svg) {
		width: 17px;
		height: 17px;
		flex: none;
		color: var(--muted);
	}
	.dropdown a:hover :global(svg),
	.signout:hover :global(svg) {
		color: var(--ink);
	}
	.mi-n {
		margin-left: auto;
		font-size: 0.74rem;
		color: var(--muted);
	}
	.msep {
		height: 1px;
		margin: 4px 6px;
		background: var(--line);
	}
	.signout {
		font: inherit;
		font-size: 0.9rem;
		text-align: left;
		background: none;
		border: 0;
		color: var(--ink-2);
		cursor: pointer;
	}
	.signout:hover,
	.dropdown a:hover {
		background: var(--surface-2);
	}

	/*
	 * Short desktop windows (a 13–15" laptop): tighter rows, so the whole menu shows without scrolling,
	 * and the level moves from its own line into the profile row, as just its number (the rest is in its tooltip).
	 */
	@media (min-width: 901px) and (max-height: 1000px) {
		.sidebar {
			gap: 12px;
			padding-block: 16px 10px;
		}
		.search :global(.search-trigger) {
			height: 32px;
		}
		nav[aria-label='Primary'] {
			gap: 10px;
		}
		.group {
			gap: 0;
		}
		.sidebar nav a:not(.glink, .battle-cta) {
			padding-block: 4px;
			border-radius: 7px;
			font-size: 0.86rem;
			line-height: 20px;
		}
		.sidebar nav a:not(.glink, .battle-cta) :global(svg) {
			width: 16px;
			height: 16px;
		}
		.sidebar nav .group.admin a:not(.glink) {
			padding-block: 2px;
			font-size: 0.78rem;
		}
		.sidebar nav .group.admin a:not(.glink) :global(svg) {
			width: 14px;
			height: 14px;
		}
		.group.admin {
			margin-top: 0;
			padding-block: 6px 4px;
		}
		/* The admin tray: three to a row, names only. */
		.shell:not(.collapsed) .group.admin {
			grid-template-columns: repeat(3, auto);
		}
		.shell:not(.collapsed) .sidebar nav .group.admin a :global(svg) {
			display: none;
		}
		.collapsed .sidebar nav .group:not(.admin) a:not(.glink, .battle-cta) {
			min-height: 26px;
			padding-block: 3px;
		}
		.shell:not(.collapsed) .gtitle,
		.shell:not(.collapsed) .sidebar nav a.glink {
			margin-bottom: 2px;
			padding-block: 0;
			line-height: 16px;
		}
		.cnt {
			line-height: 18px;
			padding-block: 0;
		}
		.sidebar nav a.battle-cta {
			margin-bottom: 6px;
			padding-block: 6px;
		}
		.sidebar nav a.bench.on::before {
			top: 5px;
			bottom: 5px;
		}
		.collapsed .fresh-dot {
			top: 4px;
		}
		.collapsed .unread {
			top: 1px;
		}
		.auth {
			padding-top: 10px;
		}
		.bottom {
			position: relative;
			gap: 4px;
		}
		.shell:not(.collapsed) .menu {
			padding-top: 6px;
			border-top: 1px solid var(--line);
		}
		.shell:not(.collapsed) .me {
			padding-block: 4px;
		}
		/* Room for the level between the name and the chevron. */
		.shell:not(.collapsed) .who {
			flex: 1;
			margin-right: 34px;
		}
		.shell:not(.collapsed) .xpwrap {
			position: absolute;
			z-index: 1;
			right: 32px;
			bottom: 3px;
			padding: 0;
			border: 0;
		}
		.shell:not(.collapsed) .xpwrap :global(.xp-side) {
			padding: 4px;
			border-radius: 50%;
		}
		.shell:not(.collapsed) .xpwrap :global(.txt) {
			display: none;
		}
		.shell:not(.collapsed) .xpwrap :global(.lv) {
			width: 28px;
			height: 28px;
			font-size: 0.74rem;
		}
	}
	/* Shorter still (a 13" laptop with a bookmarks bar): a little off every row. */
	@media (min-width: 901px) and (max-height: 820px) {
		nav[aria-label='Primary'] {
			gap: 8px;
		}
		.shell:not(.collapsed) .sidebar nav .group:not(.admin) a:not(.glink, .battle-cta) {
			padding-block: 3px;
		}
		.sidebar nav a.battle-cta .bt span {
			display: none;
		}
	}

	/* ── Top bar ─────────────────────────────── */
	.content {
		min-width: 0;
		display: flex;
		flex-direction: column;
		background: var(--bg);
	}
	.topbar {
		position: sticky;
		top: 0;
		z-index: 20;
		display: flex;
		align-items: center;
		gap: 12px;
		height: 60px;
		padding: 0 24px 0 18px;
		background: color-mix(in srgb, var(--bg) 90%, transparent);
		backdrop-filter: blur(10px);
		border-bottom: 1px solid var(--line);
	}
	.sep {
		width: 1px;
		height: 18px;
		background: var(--line);
	}
	.mbrand {
		display: none;
		text-decoration: none;
	}
	.trail {
		display: flex;
		align-items: center;
		gap: 8px;
		min-width: 0;
		margin: 0;
		font-size: 0.92rem;
		font-weight: 500;
		white-space: nowrap;
	}
	.trail a {
		color: var(--muted);
		text-decoration: none;
	}
	.trail a:hover {
		color: var(--ink);
	}
	.trail span {
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.trail :global(.chev) {
		width: 14px;
		height: 14px;
		color: var(--muted);
		flex-shrink: 0;
	}
	.right {
		margin-left: auto;
		display: flex;
		align-items: center;
		gap: 8px;
		flex-shrink: 0;
	}
	.icon-btn {
		position: relative;
		display: grid;
		place-items: center;
		width: 34px;
		height: 34px;
		border-radius: 9px;
		border: 0;
		background: transparent;
		color: var(--ink-2);
		cursor: pointer;
	}
	.icon-btn :global(svg) {
		width: 19px;
		height: 19px;
	}
	.icon-btn:hover {
		background: var(--surface-2);
		color: var(--ink);
	}

	main {
		flex: 1;
		padding-bottom: 80px;
	}
	main.full {
		padding-bottom: 0;
	}

	/* ── Footer ─────────────────────────────── */
	.site-footer {
		border-top: 1px solid var(--line);
		padding: 20px 0 28px;
		color: var(--muted);
		font-size: 0.82rem;
	}
	.foot {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 10px 20px;
		flex-wrap: wrap;
	}
	.fb {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.links {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 16px;
	}
	.links a {
		color: inherit;
		text-decoration: none;
	}
	.links a:hover {
		color: var(--ink);
	}
	.version {
		font-size: 0.7rem;
		padding: 1px 7px;
		border: 1px solid var(--line);
		border-radius: 999px;
		color: var(--muted);
		text-decoration: none;
	}
	.version:hover {
		color: var(--ink);
		border-color: var(--line-strong);
	}
	.aff {
		flex-basis: 100%;
		margin: 0;
		font-size: 0.75rem;
	}
	.scrim {
		display: none;
	}

	@media (max-width: 1100px) {
		.src {
			display: none;
		}
	}

	/* Narrow screens: the sidebar slides in over the page. */
	@media (max-width: 900px) {
		.shell,
		.shell.collapsed {
			grid-template-columns: minmax(0, 1fr);
		}
		.sidebar,
		.collapsed .sidebar {
			position: fixed;
			z-index: 40;
			left: 0;
			top: 0;
			width: min(300px, 86vw);
			visibility: hidden;
			transform: translateX(-100%);
			transition: transform 0.22s ease, visibility 0.22s;
			padding: 22px 16px 16px;
			border-right: 1px solid var(--line);
		}
		.drawer .sidebar {
			visibility: visible;
			transform: none;
			box-shadow: var(--shadow);
		}
		.scrim {
			position: fixed;
			inset: 0;
			z-index: 30;
			border: 0;
			background: rgb(0 0 0 / 0.35);
			opacity: 0;
			pointer-events: none;
			transition: opacity 0.2s;
		}
		.drawer .scrim {
			display: block;
			opacity: 1;
			pointer-events: auto;
		}
		.topbar {
			padding: 0 14px 0 10px;
			gap: 8px;
		}
		.sep {
			display: none;
		}
		.mbrand {
			display: inline-flex;
		}
	}
	@media (max-width: 520px) {
		.trail {
			display: none;
		}
	}
</style>
