// Papers: research on music and audio AI (packages/schemas/paper.json). The summary is ours;
// the finding is what the authors report, and the pages say so.

export type PaperTopic = 'generation' | 'separation' | 'transcription' | 'understanding' | 'evaluation' | 'detection' | 'rights' | 'tools';

export interface Paper {
	id: string;
	/** Its full title. */
	name: string;
	meta: {
		/** What people call it, and what it is about in one plain line. */
		short: string;
		headline: string;
		url: string;
		authors: string[];
		labs?: string[];
		published: string;
		venue?: string;
		topics: PaperTopic[];
		summary: string;
		finding?: string;
		models?: string[];
		datasets?: string[];
		vendors?: string[];
		links?: { label: string; url: string; type?: 'repo' | 'weights' | 'demo' | 'dataset' | 'other' }[];
		note?: string;
		verified: string;
	};
	/** Of the first maker it names. */
	logo: string | null;
}

/** A catalogue entry a paper is about (GET /papers/<id>). */
export interface PaperSubject {
	kind: 'model' | 'dataset' | 'vendor';
	id: string;
	name: string;
	by: string | null;
	logo: string | null;
}

export const TOPIC: Record<PaperTopic, { label: string; tip: string }> = {
	generation: { label: 'Generation', tip: 'Making or editing music and sound' },
	separation: { label: 'Separation', tip: 'Splitting a mix into its parts' },
	transcription: { label: 'Transcription', tip: 'From audio to notes or scores' },
	understanding: { label: 'Understanding', tip: 'Describing, tagging and searching music' },
	evaluation: { label: 'Evaluation', tip: 'Judging music and models: benchmarks and reward models' },
	detection: { label: 'Detection', tip: 'Telling AI music from people’s, and whom it imitates' },
	rights: { label: 'Rights', tip: 'Copyright, consent, memorization and imitation' },
	tools: { label: 'Tools', tip: 'Effects, codecs and production' }
};

/** While false, only admins see papers, marked in the admin colour; search, the sitemap,
 *  llms.txt and link previews leave them out. The API decides who gets the data: turn it on
 *  together with papersPublic in api/internal/server/papers.go. */
export const PAPERS_PUBLIC: boolean = false;
/** Whether this visitor sees papers: the API counts them (DirCounts) only for those who do. */
export const papersListed = (n: number | undefined) => n !== undefined;

/** Its authors, short: "Or Tal and Yossi Adi", "Yusong Wu, Chris Donahue and 4 more". */
export function byline(p: Paper): string {
	const a = p.meta.authors;
	return a.length <= 2 ? a.join(' and ') : a.length === 3 ? `${a[0]}, ${a[1]} and ${a[2]}` : `${a[0]}, ${a[1]} and ${a.length - 2} more`;
}

/** Code or weights to download, as far as the entry says. */
export const hasCode = (p: Paper) => !!p.meta.links?.some((l) => l.type === 'repo' || l.type === 'weights');
