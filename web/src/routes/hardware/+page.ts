import { api, isDevice, type Service } from '#lib/api.ts';

export async function load({ fetch }) {
	const services = await api<Service[]>('/services', {}, fetch);
	return { devices: services.filter(isDevice), source: { json: '/services' } };
}
