<script lang="ts">
	// The admin pages' frame. Their menu is the Admin group in the site's sidebar;
	// shared admin styles (toolbars, chips, compact tables) live here, scoped to
	// .admin, so every admin page looks the same.
	let { children } = $props();
</script>

<div class="admin">
	{@render children()}
</div>

<style>
	.admin {
		width: min(1480px, 100% - 40px);
		margin-inline: auto;
		padding: 26px 0 80px;
	}

	/* Shared admin styles */
	/* Admin pages lose their boxes too: a card is a hairline above open space. */
	.admin :global(.card) {
		padding: 14px 0;
		border: 0;
		border-top: 1px solid var(--line);
		border-radius: 0;
		background: none;
		box-shadow: none;
	}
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
	/* Filters as words with counts, the chosen one underlined, as on the directory pages. */
	.admin :global(.a-chips) {
		display: flex;
		flex-wrap: wrap;
		gap: 6px 20px;
	}
	.admin :global(.a-chip) {
		display: inline-flex;
		align-items: baseline;
		gap: 6px;
		padding: 4px 0;
		border: 0;
		border-bottom: 2px solid transparent;
		border-radius: 0;
		background: none;
		color: var(--muted);
		font-size: 0.9rem;
		text-decoration: none;
		cursor: pointer;
		font-family: inherit;
	}
	.admin :global(.a-chip:hover) {
		color: var(--ink);
	}
	.admin :global(.a-chip.on) {
		color: var(--ink);
		border-bottom-color: var(--signal);
	}
	.admin :global(.a-chip .n) {
		font-family: var(--font-mono);
		font-size: 0.7rem;
		color: var(--muted);
		font-variant-numeric: tabular-nums;
	}
	.admin :global(.a-panel) {
		background: none;
		border-top: 1px solid var(--line);
		border-radius: 0;
		min-width: 0;
	}
	.admin :global(.a-panel > header) {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 2px 12px;
		padding: 16px 0 10px;
	}
	.admin :global(.a-panel > header h2) {
		font-family: var(--font-sans);
		font-size: 1.15rem;
		font-weight: 650;
		letter-spacing: -0.01em;
		margin: 0;
		white-space: nowrap;
	}
	.admin :global(.a-panel > header a),
	.admin :global(.a-panel > header .meta) {
		font-size: 0.82rem;
		color: var(--muted);
	}
	.admin :global(.a-panel .body) {
		padding: 0 0 16px;
	}
	.admin :global(table.a-table) {
		font-size: 0.88rem;
	}
	.admin :global(table.a-table th) {
		padding: 9px 12px;
		position: sticky;
		top: 0;
		background: var(--bg);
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
	.admin :global(.kind) {
		margin-left: 6px;
		padding: 0 5px;
		font-size: 0.6rem;
	}
</style>
