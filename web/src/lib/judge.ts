// A judge in words, the same on the profile, in search results and on the preview image.
import type { Me } from '#lib/api.ts';

/** 3 h 25 min, or 42 min under an hour. */
export const listened = (secs: number) => {
	const m = Math.floor(secs / 60);
	return m >= 60 ? `${Math.floor(m / 60)} h ${m % 60} min` : `${m} min`;
};

/** The colour behind a judge's initial when they have no picture. */
export const avatarHue = (username: string) => [...username].reduce((h, c) => (h * 31 + c.charCodeAt(0)) % 360, 7);

export const judgeKind = (u: Me) => (u.kind === 'service' ? 'AI judge' : u.kind === 'guest' ? 'Guest judge' : 'Judge');

export const battlesJudged = (u: Me) => `${u.votes.toLocaleString('en')} blind battle${u.votes === 1 ? '' : 's'} judged`;

/** Search engines only get profiles with something on them: never guests, nor accounts that haven't judged. */
export const indexable = (u: Me) => u.kind !== 'guest' && u.votes > 0;

/** The search snippet: the judge's own words first, then what they have done. */
export function judgeSummary(u: Me): string {
	const done = [`level ${u.xp.level} (${u.xp.title})`, ...(u.votes ? [battlesJudged(u)] : []), ...(u.listenedS >= 60 ? [`${listened(u.listenedS)} of listening`] : [])].join(', ');
	const bio = u.bio.trim();
	if (bio) return `${bio}${/[.!?…]$/.test(bio) ? '' : '.'} ${judgeKind(u)} on the Music Intelligence Benchmark: ${done}.`;
	const what = u.kind === 'service' ? `an AI judge${u.note ? ` (${u.note})` : ''}` : u.kind === 'guest' ? 'a guest judge' : 'a judge';
	return `@${u.username} is ${what} on the Music Intelligence Benchmark: ${done}.`;
}
