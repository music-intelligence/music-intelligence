import adapter from '@sveltejs/adapter-node';
import { sveltekit } from '@sveltejs/kit/vite';
import { FileSystemIconLoader } from 'unplugin-icons/loaders';
import Icons from 'unplugin-icons/vite';
// @ts-expect-error -- Node's type definitions aren't installed; this file runs in Node.
import { readdirSync, readFileSync } from 'node:fs';
import { defineConfig, type Plugin } from 'vite';
// Plain JS, shared with server.js.
import { proxyUpgrade } from './ws-proxy.js';

// The site's version is the specification's: one number, kept in spec/src/lib/nav.ts.
function specVersion() {
	try {
		const nav = readFileSync(new URL('../spec/src/lib/nav.ts', import.meta.url), 'utf8');
		return {
			version: nav.match(/VERSION = '([^']+)'/)?.[1] ?? 'dev',
			date: nav.match(/VERSION_DATE = '([^']+)'/)?.[1] ?? ''
		};
	} catch {
		return { version: 'dev', date: '' };
	}
}
const spec = specVersion();
const BUILT = Date.now().toString(36);
// Where the server build goes: build/ here; on the server, deploy.sh builds each release in its own
// folder (web/releases/…) and points build/ at it only once it is complete.
// @ts-expect-error -- Node's type definitions aren't installed; this file runs in Node.
const WEB_BUILD_OUT: string = process.env.WEB_BUILD_OUT || 'build';

// The specification's pages, for the site search: each page's id, title and
// description from its frontmatter.
function specDocs() {
	try {
		const dir = new URL('../spec/src/content/docs/', import.meta.url);
		return (readdirSync(dir) as string[])
			.filter((f) => /\.mdx?$/.test(f))
			.map((f) => {
				const head = readFileSync(new URL(f, dir), 'utf8').match(/^---\n([\s\S]*?)\n---/)?.[1] ?? '';
				const field = (k: string) => head.match(new RegExp(`^${k}:\\s*(.+)$`, 'm'))?.[1]?.trim().replace(/^(['"])(.*)\1$/, '$2') ?? '';
				return { id: f.replace(/\.mdx?$/, ''), title: field('title'), description: field('description') };
			})
			.filter((d) => d.title);
	} catch {
		return [];
	}
}

// The chat's WebSocket goes straight to the Go API (see ws-proxy.js); Vite's own HMR socket is left alone.
function chatSocket(): Plugin {
	return {
		name: 'mib-chat-socket',
		configureServer(server) {
			// @ts-expect-error -- Node's type definitions aren't installed; this file runs in Node.
			const env = process.env;
			server.httpServer?.on('upgrade', (req: any, socket: any, head: any) => {
				proxyUpgrade(req, socket, head, { apiUrl: env.API_URL || 'http://127.0.0.1:8787', apiOrigin: env.API_ORIGIN || undefined });
			});
		}
	};
}

export default defineConfig({
	define: {
		__MIB_VERSION__: JSON.stringify(spec.version),
		__MIB_VERSION_DATE__: JSON.stringify(spec.date),
		__MIB_SPEC_DOCS__: JSON.stringify(specDocs())
	},
	// Icons are compiled into components at build time: `import X from '~icons/iconoir/<name>'`.
	// `~icons/mib/<name>` are our own, drawn in Iconoir's style, in src/lib/icons/.
	plugins: [
		// A build's name is its Music Intelligence version and when it was built, so every deploy counts as new:
		// open pages notice it (every two minutes, and when the tab comes back) and offer to update.
		sveltekit({ adapter: adapter({ out: WEB_BUILD_OUT }), version: { name: `${spec.version}+${BUILT}`, pollInterval: 120_000 } }),
		chatSocket(),
		Icons({ compiler: 'svelte', scale: 1, customCollections: { mib: FileSystemIconLoader('./src/lib/icons') } })
	]
});
