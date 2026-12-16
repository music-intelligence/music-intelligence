import { error } from '@sveltejs/kit';
import { api } from '#lib/api.ts';
import type { ChatChannel, ChatMessage } from '#lib/chat/client.svelte.ts';

export async function load({ params, fetch, depends }) {
	depends('app:me');
	const channels = await api<ChatChannel[]>('/chat/channels', {}, fetch);
	const channel = channels.find((c) => c.slug === params.channel);
	if (!channel) error(404, 'No such channel.');
	const first = await api<{ messages: ChatMessage[]; more: boolean }>(`/chat/channels/${channel.slug}/messages`, {}, fetch);
	return { channel, channels, first };
}
