import { redirect } from '@sveltejs/kit';

// Providers was the name of Services from v0.130 to v0.170.
export const GET = ({ url }) => redirect(308, '/services' + url.search);
