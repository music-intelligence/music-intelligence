import { api, type Rules } from '#lib/api.ts';

export async function load({ fetch }) {
	return { rules: await api<Rules>('/rules', {}, fetch), source: { json: '/rules', file: 'api/internal/server/rules.go' } };
}
