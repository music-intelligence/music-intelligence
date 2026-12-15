import { redirect } from '@sveltejs/kit';

// Services became two pages in v0.130: online providers and apps you run yourself.
export const GET = () => redirect(308, '/providers');
