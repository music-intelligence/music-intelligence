import { PUBLIC_SPEC_URL } from '$app/env/public';
import { changelog, changelogByDay } from '#lib/server/changelog.ts';

export const load = () => ({ versions: changelog(PUBLIC_SPEC_URL), days: changelogByDay(PUBLIC_SPEC_URL) });
