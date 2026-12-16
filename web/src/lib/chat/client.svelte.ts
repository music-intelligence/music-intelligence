// The chat's one live connection, shared by the whole app: the sidebar reads
// its unread counts, the Chat page its messages. The layout opens it for a
// signed-in browser (guests too) on every page; the Chat page opens it for
// anyone. It reconnects by itself, waiting longer after each failure.
import { api } from '#lib/api.ts';

export type ChatAuthor = { username: string; name?: string; avatarUrl: string | null; kind: string; admin?: boolean };
/** What to call someone: the name they chose, or their username. */
export const nameOf = (a: { username: string; name?: string }) => a.name || a.username;
export type ChatReply = { id: number; author: ChatAuthor | null; body: string; deleted?: boolean };
export type ChatMessage = {
	id: number;
	channel: string;
	author: ChatAuthor;
	body: string;
	createdAt: string;
	editedAt?: string;
	reply?: ChatReply;
	/** Previews of the links in it (fetched by the server; may arrive after the message). */
	previews?: LinkPreview[];
};
export type LinkPreview = {
	url: string;
	site: string;
	title?: string;
	description?: string;
	/** Served by Music Intelligence, never by the linked site. */
	image?: string;
	imageW?: number;
	imageH?: number;
	large?: boolean;
	favicon?: string;
	color?: string;
};
export type ChatChannel = {
	slug: string;
	title: string;
	topic: string;
	post: 'everyone' | 'people' | 'admins';
	lastRead: number;
	unread: number;
	mentions: number;
	/** The Discord channel it is bridged with, if any. */
	discord?: string;
};
/** A message sent and not yet confirmed, or refused (error). */
export type Pending = { nonce: string; channel: string; body: string; replyTo?: number; error?: string };

type Event =
	| { type: 'hello'; me: ChatAuthor | null; channels: ChatChannel[]; invisible?: boolean }
	| { type: 'presence'; online: ChatAuthor[]; readers: number }
	| { type: 'message'; message: ChatMessage; nonce?: string }
	| { type: 'edit'; channel: string; id: number; body: string; editedAt: string; previews?: LinkPreview[] }
	| { type: 'previews'; channel: string; id: number; previews: LinkPreview[] }
	| { type: 'delete'; channel: string; id: number }
	| { type: 'read'; channel: string; id: number }
	| { type: 'typing'; channel: string; username: string }
	| { type: 'error'; code: string; error: string; nonce?: string; channel?: string };

const TYPING_FOR = 6000;

export function mentions(body: string, username: string): boolean {
	const name = username.toLowerCase().replace(/[^a-z0-9_-]/g, '');
	return new RegExp(`(^|[^a-z0-9_-])@${name}([^a-z0-9_-]|$)`, 'i').test(body);
}

class Chat {
	status = $state<'idle' | 'connecting' | 'open' | 'closed'>('idle');
	me = $state<ChatAuthor | null>(null);
	channels = $state<ChatChannel[]>([]);
	online = $state<ChatAuthor[]>([]);
	/** You chose to appear invisible: left off everyone's online list, yours included. */
	invisible = $state(false);
	readers = $state(0);
	/** Whether a count of who is online has arrived yet (it stays, greyed, while the line reconnects). */
	present = $state(false);
	messages = $state<Record<string, ChatMessage[]>>({});
	more = $state<Record<string, boolean>>({});
	loaded = $state<Record<string, boolean>>({});
	pending = $state<Pending[]>([]);
	/** channel → username → until (ms). */
	typing = $state<Record<string, Record<string, number>>>({});
	/** A notice for the channel being read (too fast, not allowed…), cleared after a while. */
	notice = $state<{ channel: string; text: string; restore?: string } | null>(null);

	unread = $derived(this.channels.reduce((n, c) => n + c.unread, 0));
	mentionCount = $derived(this.channels.reduce((n, c) => n + c.mentions, 0));

	#ws: WebSocket | null = null;
	#wanted = false;
	#retry = 0;
	#timer: ReturnType<typeof setTimeout> | null = null;
	#hello: (() => void)[] = [];

	/** Open the connection (again, after signing in or out, with reset). */
	connect(reset = false) {
		if (typeof window === 'undefined') return;
		this.#wanted = true;
		if (reset) this.#drop();
		if (this.#ws && this.#ws.readyState <= WebSocket.OPEN) return;
		this.status = 'connecting';
		const ws = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/api/chat/socket`);
		this.#ws = ws;
		ws.onmessage = (e) => {
			try {
				this.#on(JSON.parse(e.data) as Event);
			} catch {
				/* not ours */
			}
		};
		ws.onopen = () => {
			this.#retry = 0;
		};
		ws.onclose = () => {
			if (this.#ws !== ws) return;
			this.#ws = null;
			this.status = 'closed';
			if (this.#wanted) {
				const wait = Math.min(30000, 1000 * 2 ** this.#retry++) * (0.75 + Math.random() * 0.5);
				this.#timer = setTimeout(() => this.connect(), wait);
			}
		};
	}

	/** Close for good (signed out with no Chat page open). */
	disconnect() {
		this.#wanted = false;
		this.#drop();
		this.status = 'idle';
		this.channels = [];
		this.me = null;
	}

	#drop() {
		if (this.#timer) clearTimeout(this.#timer);
		this.#timer = null;
		const ws = this.#ws;
		this.#ws = null;
		ws?.close();
	}

	/** Resolves once the server has said hello (with who we are). */
	ready(): Promise<void> {
		if (this.status === 'open') return Promise.resolve();
		return new Promise((res) => this.#hello.push(res));
	}

	channel(slug: string) {
		return this.channels.find((c) => c.slug === slug);
	}

	#send(v: object): boolean {
		if (this.#ws?.readyState !== WebSocket.OPEN) return false;
		this.#ws.send(JSON.stringify(v));
		return true;
	}

	async load(channel: string) {
		const r = await api<{ messages: ChatMessage[]; more: boolean }>(`/chat/channels/${encodeURIComponent(channel)}/messages`);
		const have = this.messages[channel] ?? [];
		const ids = new Set(r.messages.map((m) => m.id));
		// Keep anything that arrived live while this was loading.
		this.messages[channel] = [...r.messages, ...have.filter((m) => !ids.has(m.id) && m.id > (r.messages.at(-1)?.id ?? 0))];
		this.more[channel] = r.more;
		this.loaded[channel] = true;
	}

	async loadOlder(channel: string): Promise<number> {
		const first = this.messages[channel]?.[0];
		if (!first || !this.more[channel]) return 0;
		const r = await api<{ messages: ChatMessage[]; more: boolean }>(`/chat/channels/${encodeURIComponent(channel)}/messages?before=${first.id}`);
		this.messages[channel] = [...r.messages, ...(this.messages[channel] ?? [])];
		this.more[channel] = r.more;
		return r.messages.length;
	}

	post(channel: string, body: string, replyTo?: number) {
		const nonce = crypto.randomUUID();
		this.pending.push({ nonce, channel, body, replyTo });
		if (!this.#send({ type: 'send', channel, body, replyTo, nonce })) this.#fail(nonce, 'Not connected. Trying again…');
		return nonce;
	}

	retry(nonce: string) {
		const p = this.pending.find((x) => x.nonce === nonce);
		if (!p) return;
		this.pending = this.pending.filter((x) => x !== p);
		this.post(p.channel, p.body, p.replyTo);
	}

	discard(nonce: string) {
		this.pending = this.pending.filter((x) => x.nonce !== nonce);
	}

	edit(channel: string, id: number, body: string) {
		this.#send({ type: 'edit', channel, id, body });
	}

	remove(channel: string, id: number) {
		this.#send({ type: 'delete', channel, id });
	}

	#typedAt = 0;
	typed(channel: string) {
		const now = Date.now();
		if (now - this.#typedAt < 3000) return;
		this.#typedAt = now;
		this.#send({ type: 'typing', channel });
	}

	/**
	 * Read up to this message (the last one actually on screen): the count goes
	 * down by the others' messages it passes, and the server keeps the place.
	 */
	markRead(channel: string, upTo: number) {
		const c = this.channel(channel);
		if (!c || upTo <= c.lastRead) return;
		const me = this.me?.username;
		const passed = (this.messages[channel] ?? []).filter((m) => m.id > c.lastRead && m.id <= upTo && m.author.username !== me);
		c.lastRead = upTo;
		const after = (this.messages[channel] ?? []).some((m) => m.id > upTo && m.author.username !== me);
		c.unread = after ? Math.max(0, c.unread - passed.length) : 0;
		c.mentions = after && me ? Math.max(0, c.mentions - passed.filter((m) => mentions(m.body, me)).length) : 0;
		if (this.me) this.#send({ type: 'read', channel, id: upTo });
	}

	typers(channel: string): string[] {
		const now = Date.now();
		return Object.entries(this.typing[channel] ?? {})
			.filter(([, until]) => until > now)
			.map(([name]) => name);
	}

	#fail(nonce: string, error: string) {
		const p = this.pending.find((x) => x.nonce === nonce);
		if (p) p.error = error;
	}

	#on(e: Event) {
		switch (e.type) {
			case 'hello':
				this.me = e.me;
				this.invisible = !!e.invisible;
				this.channels = e.channels;
				this.status = 'open';
				for (const f of this.#hello.splice(0)) f();
				// Send again what failed while the line was down.
				for (const p of this.pending.filter((x) => x.error)) this.retry(p.nonce);
				break;
			case 'presence':
				this.online = e.online;
				this.readers = e.readers;
				this.present = true;
				break;
			case 'message': {
				const m = e.message;
				if (e.nonce) this.pending = this.pending.filter((p) => p.nonce !== e.nonce);
				const list = this.messages[m.channel];
				if (list && !list.some((x) => x.id === m.id)) list.push(m);
				const t = this.typing[m.channel];
				if (t) delete t[m.author.username];
				const c = this.channel(m.channel);
				if (!c) break;
				// Unread until it has been on screen (the Chat page says so through markRead).
				const mine = this.me && m.author.username === this.me.username;
				if (mine) c.lastRead = Math.max(c.lastRead, m.id);
				else if (this.me && m.id > c.lastRead) {
					c.unread = Math.min(c.unread + 1, 100);
					if (mentions(m.body, this.me.username)) c.mentions++;
				}
				break;
			}
			case 'edit': {
				const m = this.messages[e.channel]?.find((x) => x.id === e.id);
				if (m) {
					m.body = e.body;
					m.editedAt = e.editedAt;
					if (e.previews) m.previews = e.previews;
				}
				for (const x of this.messages[e.channel] ?? []) if (x.reply?.id === e.id) x.reply.body = e.body;
				break;
			}
			case 'previews': {
				const m = this.messages[e.channel]?.find((x) => x.id === e.id);
				if (m) m.previews = e.previews;
				break;
			}
			case 'delete': {
				const list = this.messages[e.channel];
				if (list) this.messages[e.channel] = list.filter((x) => x.id !== e.id);
				for (const x of this.messages[e.channel] ?? []) if (x.reply?.id === e.id) x.reply = { id: e.id, author: null, body: '', deleted: true };
				break;
			}
			case 'read': {
				const c = this.channel(e.channel);
				// Read in another tab: the same place here.
				if (c && e.id > c.lastRead) {
					const me = this.me?.username;
					const passed = (this.messages[e.channel] ?? []).filter((m) => m.id > c.lastRead && m.id <= e.id && m.author.username !== me);
					const after = (this.messages[e.channel] ?? []).some((m) => m.id > e.id && m.author.username !== me);
					c.lastRead = e.id;
					c.unread = after ? Math.max(0, c.unread - passed.length) : 0;
					c.mentions = after && me ? Math.max(0, c.mentions - passed.filter((m) => mentions(m.body, me)).length) : 0;
				}
				break;
			}
			case 'typing':
				(this.typing[e.channel] ??= {})[e.username] = Date.now() + TYPING_FOR;
				break;
			case 'error':
				{
					const p = e.nonce ? this.pending.find((x) => x.nonce === e.nonce) : undefined;
					// Refused for good: the words go back into the box. Otherwise it can be sent again.
					const final = e.code === 'bad_body' || e.code === 'no_post' || e.code === 'sign_in';
					if (p && final) this.discard(p.nonce);
					else if (p) this.#fail(p.nonce, e.error);
					if (e.channel) this.notice = { channel: e.channel, text: e.error, restore: p && final ? p.body : undefined };
				}
				break;
		}
	}
}

export const chat = new Chat();
