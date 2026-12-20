// Datasets: what models are trained and tested on (packages/schemas/dataset.json), and what a
// model's maker says about its training data (model.json, training). Labels are neutral on
// purpose: they say where the music comes from, not what anyone should think of it.

export type DatasetContent = 'recordings' | 'stems' | 'audio-text' | 'audio-notes' | 'notes' | 'sounds' | 'tags' | 'ratings';
export type DatasetUse = 'training' | 'testing' | 'preferences';
export type MusicSource = 'licensed' | 'open' | 'no-permission' | 'pirated' | 'undisclosed';
export type DatasetAccess = 'open' | 'request' | 'private' | 'withdrawn';

export interface Dataset {
	id: string;
	name: string;
	meta: {
		url: string;
		publisher: string;
		vendor?: string;
		description: string;
		released?: string;
		families?: string[];
		used_for: DatasetUse[];
		contents: DatasetContent[];
		size?: { items?: number; unit?: string; hours?: number; note?: string; source?: string };
		made_from?: 'human' | 'synthetic' | 'mixed';
		music_source?: { value: MusicSource; source: string; note?: string };
		access?: DatasetAccess;
		licence?: { name: string; url?: string; note?: string };
		credits?: string[];
		links?: { label: string; url: string; type?: string }[];
		note?: string;
		verified: string;
	};
	/** Its publisher's, when the publisher is one of the catalog's makers. */
	logo: string | null;
	vendorName: string | null;
	/** How many catalog models name it as training data. */
	models: number;
}

/** A model that names a dataset, and who says so (GET /datasets/<id>). */
export interface TrainedModel {
	id: string;
	name: string;
	vendorName: string;
	weights: string;
	logo: string | null;
	basis: TrainingBasis;
	source: string;
	note: string | null;
}

export const CONTENT: Record<DatasetContent, { label: string; tip: string }> = {
	recordings: { label: 'Recordings', tip: 'Whole songs or clips, as audio or as links to it' },
	stems: { label: 'Stems', tip: 'Songs with their separate tracks, such as vocals, drums and bass' },
	'audio-text': { label: 'Audio + text', tip: 'Audio with descriptions of it' },
	'audio-notes': { label: 'Audio + notes', tip: 'Recordings matched to the notes played in them' },
	notes: { label: 'Notes', tip: 'MIDI files or scores, without audio' },
	sounds: { label: 'Single sounds', tip: 'Single notes, drum hits or sound effects' },
	tags: { label: 'Tags', tip: 'Genre, mood, instrument and other labels' },
	ratings: { label: 'Ratings', tip: 'People’s scores or choices' }
};
export const USE: Record<DatasetUse, { label: string; tip: string }> = {
	training: { label: 'Training', tip: 'Used to develop models' },
	testing: { label: 'Testing', tip: 'Used to measure models' },
	preferences: { label: 'Preferences', tip: 'Holds people’s judgments or comparisons' }
};
export const MUSIC_SOURCE: Record<MusicSource, { label: string; tip: string }> = {
	licensed: { label: 'Licensed or made for it', tip: 'The music was made for the dataset, or licensed for it' },
	open: { label: 'Open licences', tip: 'The music was published under open licences such as Creative Commons, or is in the public domain' },
	'no-permission': { label: 'No documented permission', tip: 'Scraped or collected, with no permission from the rights holders on record' },
	pirated: { label: 'Leaked or pirated', tip: 'Leaked, or copied past protection' },
	undisclosed: { label: 'Not disclosed', tip: 'Its publisher does not say where the music comes from' }
};
export const ACCESS: Record<DatasetAccess, { label: string; tip: string }> = {
	open: { label: 'Open download', tip: 'Anyone can download it' },
	request: { label: 'On request', tip: 'After asking, or after accepting its terms' },
	private: { label: 'Private', tip: 'Documented, but not offered to others' },
	withdrawn: { label: 'Withdrawn', tip: 'No longer offered' }
};
export const MADE_FROM = { human: 'People’s music', synthetic: 'Synthetic', mixed: 'People’s music and synthetic' } as const;

export type TrainingBasis = 'maker' | 'reported' | 'alleged';
export type Disclosure = 'disclosed' | 'partly' | 'not-disclosed';
/** What a model was trained on (model meta.training). Missing: nobody has checked. */
export interface Training {
	disclosure: Disclosure;
	datasets?: { dataset: string; basis: TrainingBasis; source: string; note?: string }[];
	other?: { what: string; basis: TrainingBasis; source: string }[];
	note?: string;
	as_of: string;
}
export const DISCLOSURE: Record<Disclosure, { label: string; text: string }> = {
	disclosed: { label: 'Disclosed', text: 'Its maker says what it was trained on.' },
	partly: { label: 'Partly disclosed', text: 'Its maker names some of its training data, or describes it only in general terms.' },
	'not-disclosed': { label: 'Not disclosed', text: 'Its maker does not say what it was trained on.' }
};
export const BASIS: Record<TrainingBasis, { label: string; tip: string }> = {
	maker: { label: 'Stated by the maker', tip: 'The model’s maker says so itself' },
	reported: { label: 'Reported', tip: 'Found by independent research or reporting' },
	alleged: { label: 'Alleged in a lawsuit', tip: 'Claimed in court, neither confirmed by the maker nor decided by a court' }
};

/** While false, only admins see datasets and what models were trained on, marked in the admin
 *  colour; search, the sitemap, llms.txt and link previews leave them out. The API decides who
 *  gets the data: turn it on together with datasetsPublic in api/internal/server/datasets.go. */
export const DATASETS_PUBLIC: boolean = false;
/** Whether this visitor sees datasets: the API counts them (DirCounts) only for those who do. */
export const datasetsListed = (n: number | undefined) => n !== undefined;

/** "150 songs · 10 hours" */
export function datasetSize(d: Dataset): string | null {
	const s = d.meta.size;
	if (!s) return null;
	const parts = [s.items ? `${s.items.toLocaleString('en')} ${s.unit}` : '', s.hours ? `${s.hours.toLocaleString('en')} ${s.hours === 1 ? 'hour' : 'hours'}` : ''].filter(Boolean);
	return parts.join(' · ') || (s.note ?? null);
}
