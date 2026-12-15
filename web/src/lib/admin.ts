// Small helpers shared by the admin pages.

/** The current URL's query with some keys changed; '' or null removes a key. Changing anything but page goes back to page 1. */
export function withQuery(url: { pathname: string; search: string }, changes: Record<string, string | number | null | undefined>): string {
	const q = new URLSearchParams(url.search);
	for (const [k, v] of Object.entries(changes)) {
		if (v == null || v === '') q.delete(k);
		else q.set(k, String(v));
	}
	if (!('page' in changes)) q.delete('page');
	if (q.get('page') === '1') q.delete('page');
	const s = q.toString();
	return url.pathname + (s ? `?${s}` : '');
}

/** "3 min", "5 h", "2 d", "4 mo" since a time. */
export function ago(t: string | Date): string {
	const m = Math.max(0, Math.round((Date.now() - new Date(t).getTime()) / 60000));
	if (m < 1) return 'now';
	if (m < 60) return `${m} min`;
	if (m < 1440) return `${Math.round(m / 60)} h`;
	if (m < 60 * 24 * 60) return `${Math.round(m / 1440)} d`;
	return `${Math.round(m / (1440 * 30))} mo`;
}

/** A short local date and time. */
export const when = (t: string) => new Date(t).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });

/** A short local date. */
export const day = (t: string) => new Date(t).toLocaleDateString(undefined, { dateStyle: 'medium' });

/** A slice of a list for a page. */
export const pageOf = <T>(rows: T[], page: number, per: number) => rows.slice((page - 1) * per, page * per);

export const KIND_LABEL = { person: 'Person', service: 'AI judge', guest: 'Guest' } as const;

export const STATE_LABEL = {
	voted: 'Voted',
	open: 'Open',
	put_back: 'Put back',
	skipped: 'Skipped',
	abandoned: 'Abandoned'
} as const;

export const STATE_TIP = {
	voted: 'The judge voted: the only battles that count',
	open: 'Dealt and unanswered; its judge gets it again until they vote, for an hour',
	put_back: 'New battle or changed preferences: counts for nothing; the pair may come again',
	skipped: 'Skip pressed: counts for nothing, and this pair never comes back to that judge',
	abandoned: 'Unanswered for over an hour: counts for nothing; the pair may come again'
} as const;
