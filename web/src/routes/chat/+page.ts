import { redirect } from '@sveltejs/kit';
import { api } from '#lib/api.ts';
import type { ChatChannel } from '#lib/chat/client.svelte.ts';

// /chat opens the first channel.
export async function load({ fetch }) {
	const channels = await api<ChatChannel[]>('/chat/channels', {}, fetch);
	redirect(307, `/chat/${channels[0]?.slug ?? 'public'}`);
}
