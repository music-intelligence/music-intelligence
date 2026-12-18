import { redirect } from '@sveltejs/kit';

// /services/<id> sends apps and hardware on to their own pages.
export const GET = ({ params }) => redirect(308, `/services/${params.id}`);
