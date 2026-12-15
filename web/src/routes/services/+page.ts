import { api, type Service } from '#lib/api.ts';

export async function load({ fetch }) {
	return { services: await api<Service[]>('/services', {}, fetch) };
}
