// The production web server: the SvelteKit app (adapter-node's handler), plus
// the chat's WebSocket passed on to the Go API (see ws-proxy.js), which the
// app's own /api forwarding cannot carry. Same settings as build/index.js:
// HOST and PORT, and API_URL / API_ORIGIN like the app.
import http from 'node:http';
import { handler } from './build/handler.js';
import { proxyUpgrade } from './ws-proxy.js';

const host = process.env.HOST ?? '0.0.0.0';
const port = Number(process.env.PORT ?? 3000);
const apiUrl = process.env.API_URL || 'http://127.0.0.1:8787';
const apiOrigin = process.env.API_ORIGIN || undefined;

const server = http.createServer(handler);
server.on('upgrade', (req, socket, head) => {
	if (!proxyUpgrade(req, socket, head, { apiUrl, apiOrigin })) socket.destroy();
});
server.listen(port, host, () => console.log(`Listening on http://${host}:${port}`));

// Chat sockets passed on to the API: closed on shutdown, so a restart takes a moment,
// not as long as the longest open tab (the chat reconnects by itself).
const sockets = new Set();
server.on('upgrade', (_req, socket) => {
	sockets.add(socket);
	socket.on('close', () => sockets.delete(socket));
});

// Stop at once: no new connections, idle keep-alive ones closed now, requests in
// flight get up to 3 s to finish. Caddy holds new requests until the new server is up.
let stopping = false;
const stop = () => {
	if (stopping) return;
	stopping = true;
	server.close(() => process.exit(0));
	server.closeIdleConnections();
	for (const s of sockets) s.destroy();
	setTimeout(() => {
		server.closeAllConnections();
		process.exit(0);
	}, 3000).unref();
};
process.on('SIGTERM', stop);
process.on('SIGINT', stop);
