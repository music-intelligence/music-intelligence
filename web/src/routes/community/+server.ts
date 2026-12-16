import { redirect } from '@sveltejs/kit';

// The Community page became Judges; old links keep working.
export function GET({ url }) {
	redirect(308, '/judges' + url.search);
}
