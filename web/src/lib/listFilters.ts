// What the directory lists share: their filters live in the address, so a view can be
// linked to, and their search boxes find the same way.
import { goto } from '$app/navigation';
import { page } from '$app/state';
import { tick } from 'svelte';
import { fold } from '#lib/search.ts';

/** A filter's value in the address, or null. */
export const asked = (key: string) => page.url.searchParams.get(key);

/** Write filters to the address; null takes one out. */
export async function ask(changes: Record<string, string | null>) {
	const u = new URL(page.url.href);
	for (const [k, v] of Object.entries(changes)) v === null ? u.searchParams.delete(k) : u.searchParams.set(k, v);
	u.search = u.search.replaceAll('%2C', ',').replaceAll('%2F', '/'); // via=web,api and model=maker/model, readable
	if (u.href !== page.url.href) await goto(u, { replace: true, reset: false });
}

/** Write a category to the address, then move down to the list, its search and filters on top:
 *  a tall menu can hide that anything changed. Never moves up. */
export async function pick(changes: Record<string, string | null>) {
	await ask(changes);
	await tick();
	const bar = document.getElementById('filters')?.getBoundingClientRect();
	const header = document.querySelector('header.topbar')?.getBoundingClientRect().height ?? 64;
	const by = bar ? bar.top - header - 8 : 0;
	if (by > 0) glide(by);
}

/** Scroll down by so many pixels in a third of a second (the browser's own smooth scroll takes
 *  longer the further it goes); the reader's own scrolling stops it. */
function glide(by: number) {
	const from = scrollY;
	const to = (y: number) => scrollTo({ top: y, behavior: 'instant' });
	if (matchMedia('(prefers-reduced-motion: reduce)').matches) return to(from + by);
	const start = performance.now();
	let stopped = false;
	const stop = () => (stopped = true);
	addEventListener('wheel', stop, { once: true, passive: true });
	addEventListener('touchstart', stop, { once: true, passive: true });
	const step = () => {
		const t = Math.min(1, (performance.now() - start) / 330);
		if (!stopped) to(from + by * (1 - (1 - t) ** 3));
		if (t < 1 && !stopped) return void requestAnimationFrame(step);
		removeEventListener('wheel', stop);
		removeEventListener('touchstart', stop);
	};
	requestAnimationFrame(step);
}

/** Whether every word typed is in one of the texts, ignoring case, accents and punctuation. */
export function finds(query: string, texts: (string | null | undefined)[]) {
	const words = fold(query).split(' ').filter(Boolean);
	if (!words.length) return true;
	const hay = fold(texts.filter(Boolean).join(' '));
	return words.every((w) => hay.includes(w));
}
