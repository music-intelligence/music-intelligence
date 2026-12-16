import { api } from '#lib/api.ts';
import type { ApiSystem, WebProcess } from './types.ts';

export async function load({ fetch, parent }) {
	await parent();
	const [sys, web] = await Promise.all([
		api<ApiSystem>('/admin/system', {}, fetch),
		fetch('/admin/system/web.json').then((r) => (r.ok ? (r.json() as Promise<WebProcess>) : null)).catch(() => null)
	]);
	return { sys, web };
}
