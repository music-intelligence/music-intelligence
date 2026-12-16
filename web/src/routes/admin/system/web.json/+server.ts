// The web app's own process (SvelteKit on Node), for the admin System page. Only
// for editors: the session is checked with the API, as every admin page is.
import { error, json } from '@sveltejs/kit';
import { API_URL } from '$app/env/private';

declare const process: {
	pid: number;
	version: string;
	platform: string;
	arch: string;
	uptime(): number;
	memoryUsage(): { rss: number; heapTotal: number; heapUsed: number; external: number; arrayBuffers: number };
	cpuUsage(prev?: { user: number; system: number }): { user: number; system: number };
};

// CPU over the time between two calls, so the page can show a percentage.
let last = { at: Date.now(), cpu: process.cpuUsage() };

export async function GET({ request }) {
	const me = await fetch(new URL('/api/me', API_URL), { headers: { cookie: request.headers.get('cookie') ?? '' } });
	if (!me.ok) error(me.status === 401 ? 401 : 403, 'Only editors can open this page.');
	if (!(await me.json()).admin) error(403, 'Only editors can open this page.');

	const now = Date.now();
	const cpu = process.cpuUsage();
	const used = cpu.user - last.cpu.user + (cpu.system - last.cpu.system); // µs
	const pct = now > last.at ? (used / 1000 / (now - last.at)) * 100 : 0;
	last = { at: now, cpu };
	const mem = process.memoryUsage();
	return json(
		{ pid: process.pid, node: process.version, os: `${process.platform}/${process.arch}`, uptime: process.uptime(), cpu: pct, cpuUser: cpu.user / 1e6, cpuSystem: cpu.system / 1e6, ...mem },
		{ headers: { 'Cache-Control': 'no-store' } }
	);
}
