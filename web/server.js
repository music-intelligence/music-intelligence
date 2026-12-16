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

const stop = () => server.close(() => process.exit(0));
process.on('SIGTERM', stop);
process.on('SIGINT', stop);
