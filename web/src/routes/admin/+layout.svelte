<script lang="ts">
	// The admin shell: a sidebar of sections on wide screens, a scrolling tab
	// bar on phones. Shared admin styles (toolbars, chips, compact tables) live
	// here, scoped to .admin, so every admin page looks the same.
	import { page } from '$app/state';
	import Overview from '~icons/iconoir/dashboard-speed';
	import Battles from '~icons/iconoir/flash';
	import Setup from '~icons/iconoir/headset';
	import Briefs from '~icons/iconoir/page';
	import Takes from '~icons/iconoir/music-double-note';
	import Planner from '~icons/iconoir/kanban-board';
	import Users from '~icons/iconoir/group';

	let { children } = $props();
	const groups = [
		{ label: null, items: [{ href: '/admin', label: 'Overview', icon: Overview }] },
		{
			label: 'Activity',
			items: [
				{ href: '/admin/battles', label: 'Battles', icon: Battles },
				{ href: '/admin/setup-checks', label: 'Setup checks', icon: Setup }
			]
		},
		{
			label: 'Content',
			items: [
				{ href: '/admin/briefs', label: 'Briefs', icon: Briefs },
				{ href: '/admin/takes', label: 'Takes', icon: Takes },
				{ href: '/admin/planner', label: 'Planner', icon: Planner }
			]
		},
		{ label: 'People', items: [{ href: '/admin/users', label: 'Users', icon: Users }] }
	];
	const on = (href: string) =>
		href === '/admin' ? page.url.pathname === '/admin' : page.url.pathname === href || page.url.pathname.startsWith(href + '/');
</script>

<div class="admin">
	<aside class="side">
		<p class="side-title mono">Admin</p>
		<nav aria-label="Admin">
			{#each groups as g, i (i)}
				<div class="group">
					{#if g.label}<p class="group-label mono">{g.label}</p>{/if}
					{#each g.items as t (t.href)}
						<a href={t.href} class:on={on(t.href)} aria-current={on(t.href) ? 'page' : undefined}>
							<t.icon aria-hidden="true" />
							<span>{t.label}</span>
						</a>
					{/each}
				</div>
			{/each}
		</nav>
	</aside>
	<div class="main">
		{@render children()}
	</div>
</div>

<style>
	.admin {
		width: min(1480px, 100% - 40px);
		margin-inline: auto;
		display: grid;
		grid-template-columns: 196px minmax(0, 1fr);
		gap: 36px;
		padding: 26px 0 80px;
	}
	.side {
		position: sticky;
		top: 82px;
		align-self: start;
		max-height: calc(100vh - 100px);
		overflow-y: auto;
	}
	.side-title {
		margin: 4px 10px 14px;
		color: var(--muted);
		text-transform: uppercase;
		letter-spacing: 0.1em;
		font-size: 0.7rem;
	}
	nav {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.group {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.group-label {
		margin: 0 10px 4px;
		font-size: 0.66rem;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		color: var(--muted);
	}
	nav a {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 7px 10px;
		border-radius: 8px;
		color: var(--ink-2);
		text-decoration: none;
		font-size: 0.92rem;
		white-space: nowrap;
	}
	nav a :global(svg) {
		width: 17px;
		height: 17px;
		flex: none;
		color: var(--muted);
	}
	nav a:hover {
		background: var(--surface-2);
		color: var(--ink);
	}
	nav a.on {
		background: var(--surface-2);
		color: var(--ink);
		font-weight: 600;
		box-shadow: inset 2px 0 0 var(--signal);
	}
	nav a.on :global(svg) {
		color: var(--signal);
	}

	@media (max-width: 900px) {
		.admin {
			grid-template-columns: minmax(0, 1fr);
			gap: 18px;
			padding-top: 12px;
		}
		.side {
			position: static;
			max-height: none;
			overflow: visible;
			margin-inline: -20px;
			border-bottom: 1px solid var(--line);
		}
		.side-title,
		.group-label {
			display: none;
		}
		nav {
			flex-direction: row;
			gap: 2px;
			overflow-x: auto;
			padding: 0 16px 8px;
			scrollbar-width: none;
		}
		.group {
			flex-direction: row;
		}
		nav a {
			padding: 7px 11px;
			font-size: 0.88rem;
		}
		nav a.on {
			box-shadow: inset 0 -2px 0 var(--signal);
		}
	}

	/* Shared admin styles */
	.admin :global(.a-page) {
		display: flex;
		flex-direction: column;
		gap: 20px;
		min-width: 0;
	}
	.admin :global(.a-toolbar) {
		display: flex;
		flex-wrap: wrap;
		gap: 10px 14px;
		align-items: end;
	}
	.admin :global(.a-toolbar .grow) {
		flex: 1 1 220px;
	}
	.admin :global(.a-chips) {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.admin :global(.a-chip) {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		padding: 5px 11px;
		border-radius: 999px;
		border: 1px solid var(--line);
		background: var(--surface);
		color: var(--ink-2);
		font-size: 0.85rem;
		text-decoration: none;
		cursor: pointer;
		font-family: inherit;
	}
	.admin :global(.a-chip:hover) {
		border-color: var(--line-strong);
		color: var(--ink);
	}
	.admin :global(.a-chip.on) {
		background: var(--ink);
		border-color: var(--ink);
		color: var(--bg);
	}
	.admin :global(.a-chip .n) {
		font-family: var(--font-mono);
		font-size: 0.72rem;
		opacity: 0.7;
		font-variant-numeric: tabular-nums;
	}
	.admin :global(.a-panel) {
		background: var(--surface);
		border: 1px solid var(--line);
		border-radius: var(--radius);
		min-width: 0;
	}
	.admin :global(.a-panel > header) {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 2px 12px;
		padding: 14px 18px 10px;
	}
	.admin :global(.a-panel > header h2) {
		font-family: var(--font-sans);
		font-size: 0.95rem;
		font-weight: 600;
		margin: 0;
		white-space: nowrap;
	}
	.admin :global(.a-panel > header a),
	.admin :global(.a-panel > header .meta) {
		font-size: 0.82rem;
		color: var(--muted);
	}
	.admin :global(.a-panel .body) {
		padding: 0 18px 16px;
	}
	.admin :global(table.a-table) {
		font-size: 0.88rem;
	}
	.admin :global(table.a-table th) {
		padding: 9px 12px;
		position: sticky;
		top: 0;
		background: var(--surface);
		z-index: 1;
		white-space: nowrap;
	}
	.admin :global(table.a-table td) {
		padding: 8px 12px;
		vertical-align: middle;
	}
	.admin :global(table.a-table tr.link) {
		cursor: pointer;
	}
	.admin :global(table.a-table tbody tr:hover) {
		background: color-mix(in srgb, var(--ink) 4%, transparent);
	}
	.admin :global(.a-empty) {
		padding: 40px 20px;
		text-align: center;
		color: var(--muted);
	}
	.admin :global(.muted) {
		color: var(--muted);
	}
	.admin :global(.nowrap) {
		white-space: nowrap;
	}
	/* Ark checkboxes are labels; the site's label rule would stack the box over its text. */
	.admin :global(label[data-scope='checkbox'][data-part='root']) {
		display: inline-flex;
	}
	.admin :global(.kind) {
		margin-left: 6px;
		padding: 0 5px;
		font-size: 0.6rem;
	}
</style>
