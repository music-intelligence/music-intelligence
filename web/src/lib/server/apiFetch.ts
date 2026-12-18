/**
 * fetch to the API, waiting through its restarts: while a deploy restarts it (about a
 * second) its port refuses connections, so a refused request is tried again every
 * 100 ms for up to 10 s. A refused connection never reached the API, so any method is
 * safe to repeat; anything else (an answer, a timeout, a dropped request) is not retried.
 */
export async function apiFetch(input: URL | string, init?: RequestInit): Promise<Response> {
	const until = Date.now() + 10_000;
	for (;;) {
		try {
			return await fetch(input, init);
		} catch (e) {
			const code = (e as { cause?: { code?: string } }).cause?.code;
			if (code !== 'ECONNREFUSED' || Date.now() > until) throw e;
			await new Promise((r) => setTimeout(r, 100));
		}
	}
}
