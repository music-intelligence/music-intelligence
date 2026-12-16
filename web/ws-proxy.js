// @ts-nocheck -- runs in Node, whose type definitions aren't installed here.
// Passes the chat's WebSocket (/api/chat/socket) on to the Go API.
//
// The rest of /api is forwarded by src/hooks.server.ts, but SvelteKit's
// handle hook cannot carry a WebSocket, so the upgrade is taken here, from the
// Node server itself: by a Vite plugin in development (vite.config.ts) and by
// server.js in production. Like the hook, a request from this app's own pages
// is sent on as from API_ORIGIN when that is set (`mib web` against production).
import http from 'node:http';
import https from 'node:https';

export const SOCKET_PATH = '/api/chat/socket';
const HOP = ['connection', 'upgrade', 'host', 'keep-alive', 'transfer-encoding', 'proxy-connection'];

/**
 * @param {import('node:http').IncomingMessage} req
 * @param {import('node:stream').Duplex} socket
 * @param {Buffer} head
 * @param {{ apiUrl: string, apiOrigin?: string }} opts
 * @returns {boolean} whether the request was ours
 */
export function proxyUpgrade(req, socket, head, { apiUrl, apiOrigin }) {
	const path = (req.url ?? '').split('?')[0];
	if (path !== SOCKET_PATH) return false;
	const target = new URL(req.url ?? '', apiUrl);
	/** @type {Record<string, string | string[]>} */
	const headers = {};
	for (const [k, v] of Object.entries(req.headers)) if (v !== undefined && !HOP.includes(k)) headers[k] = v;
	headers.connection = 'Upgrade';
	headers.upgrade = 'websocket';
	// The API counts posts per client address: say who connected, as the front proxy does.
	if (!headers['x-forwarded-for'] && req.socket.remoteAddress) headers['x-forwarded-for'] = req.socket.remoteAddress;
	const own = req.headers.host ? [`http://${req.headers.host}`, `https://${req.headers.host}`] : [];
	if (apiOrigin && typeof headers.origin === 'string' && own.includes(headers.origin)) headers.origin = apiOrigin;

	const out = (target.protocol === 'https:' ? https : http).request(target, { method: 'GET', headers });
	out.on('upgrade', (res, up, upHead) => {
		const lines = [`HTTP/1.1 ${res.statusCode} ${res.statusMessage}`];
		for (let i = 0; i < res.rawHeaders.length; i += 2) lines.push(`${res.rawHeaders[i]}: ${res.rawHeaders[i + 1]}`);
		socket.write(lines.join('\r\n') + '\r\n\r\n');
		if (upHead.length) socket.write(upHead);
		if (head.length) up.write(head);
		up.pipe(socket).pipe(up);
		const end = () => {
			up.destroy();
			socket.destroy();
		};
		up.on('error', end);
		socket.on('error', end);
		up.on('close', end);
		socket.on('close', end);
	});
	// Refused (wrong origin, too many connections): pass the answer on and hang up.
	out.on('response', (res) => {
		socket.end(`HTTP/1.1 ${res.statusCode} ${res.statusMessage}\r\nConnection: close\r\nContent-Length: 0\r\n\r\n`);
		res.resume();
	});
	out.on('error', () => socket.end('HTTP/1.1 502 Bad Gateway\r\nConnection: close\r\nContent-Length: 0\r\n\r\n'));
	out.end();
	return true;
}
