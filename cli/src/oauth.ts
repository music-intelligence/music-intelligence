// OAuth for MCP servers that sign in instead of taking an API key (ACE Music).
//
// mib registers itself with the server (dynamic client registration) or, where the
// server supports it (ElevenLabs), names itself by a published client metadata
// document (server.client_metadata_url), then opens the sign-in page in the browser and receives the code on a local callback. Tokens
// are stored per server outside the repository, in ~/.config/mib/oauth/, readable
// only by you, and are refreshed automatically. They are never written to records.
import { randomBytes } from 'node:crypto';
import { chmodSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { homedir } from 'node:os';
import { join } from 'node:path';
import type { OAuthClientProvider } from '@modelcontextprotocol/sdk/client/auth.js';
import type { OAuthClientInformationMixed, OAuthClientMetadata, OAuthTokens } from '@modelcontextprotocol/sdk/shared/auth.js';

const PORT = Number(process.env.MIB_OAUTH_PORT ?? 33418);
const REDIRECT = `http://127.0.0.1:${PORT}/callback`;

interface Stored {
	client?: OAuthClientInformationMixed;
	tokens?: OAuthTokens;
	verifier?: string;
}

/** The state sent with the sign-in request, checked when the browser comes back. */
let expectedState: string | undefined;

const dir = () => join(process.env.XDG_CONFIG_HOME ?? join(homedir(), '.config'), 'mib', 'oauth');
const fileFor = (serverUrl: string) => join(dir(), `${new URL(serverUrl).host}${new URL(serverUrl).pathname.replace(/[^\w.-]+/g, '_')}.json`);

export class FileOAuthProvider implements OAuthClientProvider {
	private path: string;
	/** Set when the server sent us to sign in. */
	authorizationUrl?: URL;

	constructor(serverUrl: string, private interactive: boolean, private scope?: string, readonly clientMetadataUrl?: string) {
		this.path = fileFor(serverUrl);
	}

	private read(): Stored {
		return existsSync(this.path) ? JSON.parse(readFileSync(this.path, 'utf8')) : {};
	}

	private write(patch: Partial<Stored>) {
		mkdirSync(dir(), { recursive: true, mode: 0o700 });
		writeFileSync(this.path, JSON.stringify({ ...this.read(), ...patch }, null, 2), { mode: 0o600 });
		chmodSync(this.path, 0o600);
	}

	get redirectUrl() {
		return REDIRECT;
	}

	get clientMetadata(): OAuthClientMetadata {
		return {
			client_name: 'mib (Music Intelligence Benchmark CLI)',
			redirect_uris: [REDIRECT],
			grant_types: ['authorization_code', 'refresh_token'],
			response_types: ['code'],
			token_endpoint_auth_method: 'none',
			...(this.scope ? { scope: this.scope } : {})
		};
	}

	/** A client named by an older metadata address (the site moved) is forgotten, with its tokens, so sign-in uses the current one. */
	clientInformation = () => {
		const { client } = this.read();
		if (client && this.clientMetadataUrl && /^https?:/.test(client.client_id) && client.client_id !== this.clientMetadataUrl) {
			this.invalidateCredentials('client');
			this.invalidateCredentials('tokens');
			return undefined;
		}
		return client;
	};
	saveClientInformation = (client: OAuthClientInformationMixed) => this.write({ client });
	tokens = () => this.read().tokens;
	saveTokens = (tokens: OAuthTokens) => this.write({ tokens });
	saveCodeVerifier = (verifier: string) => this.write({ verifier });
	codeVerifier = () => this.read().verifier ?? '';
	/** Some servers (Suno) refuse a sign-in request without state; it also guards the callback. */
	state = () => (expectedState = randomBytes(16).toString('base64url'));

	redirectToAuthorization(url: URL) {
		this.authorizationUrl = url;
		if (!this.interactive) return;
		console.log(`\nSign in to continue. Opening your browser:\n  ${url}\n`);
		const opener = process.platform === 'darwin' ? 'open' : process.platform === 'win32' ? 'start' : 'xdg-open';
		try {
			Bun.spawn([opener, url.toString()], { stdout: 'ignore', stderr: 'ignore' });
		} catch {
			/* the URL is printed above */
		}
	}

	invalidateCredentials(scope: 'all' | 'client' | 'tokens' | 'verifier') {
		if (scope === 'all') return void rmSync(this.path, { force: true });
		const s = this.read();
		if (scope === 'client') delete s.client;
		if (scope === 'tokens') delete s.tokens;
		if (scope === 'verifier') delete s.verifier;
		writeFileSync(this.path, JSON.stringify(s, null, 2), { mode: 0o600 });
	}
}

/** Wait for the browser to come back to the local callback with ?code=. */
export function waitForCode(timeoutMs = 5 * 60_000): Promise<string> {
	return new Promise((resolve, reject) => {
		const timer = setTimeout(() => {
			server.stop();
			reject(new Error('sign-in timed out'));
		}, timeoutMs);
		const server = Bun.serve({
			port: PORT,
			hostname: '127.0.0.1',
			fetch(req) {
				const u = new URL(req.url);
				if (u.pathname !== '/callback') return new Response('not found', { status: 404 });
				const code = u.searchParams.get('code');
				const error = u.searchParams.get('error');
				if (code && expectedState && u.searchParams.get('state') !== expectedState)
					return new Response('Sign-in answer does not match the request (state). Start again: mib systems login', { status: 400 });
				clearTimeout(timer);
				setTimeout(() => server.stop(), 100);
				if (code) resolve(code);
				else reject(new Error(`sign-in failed: ${error ?? 'no code'} ${u.searchParams.get('error_description') ?? ''}`));
				return new Response(code ? 'Signed in. You can close this tab and return to the terminal.' : `Sign-in failed: ${error}`, {
					headers: { 'content-type': 'text/plain; charset=utf-8' }
				});
			}
		});
	});
}

export function logout(serverUrl: string) {
	const p = fileFor(serverUrl);
	const had = existsSync(p);
	rmSync(p, { force: true });
	return had;
}
