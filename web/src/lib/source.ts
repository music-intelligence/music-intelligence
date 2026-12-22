// Where a page's data comes from, for its "JSON", "History" and "Edit on GitHub" buttons:
// the public API path the page is built from, and the file (or folder) in the
// repository that declares it. A page's loader returns it as `source`; the
// layout shows the buttons.
export const REPO = 'https://github.com/music-intelligence/music-intelligence';

export interface PageSource {
	/** The API path, without /api (e.g. /models/suno/v5). */
	json?: string;
	/** The file that declares this item, from the repository root (e.g. benchmark/systems/suno/v5.yaml). */
	file?: string;
	/** For a list: the folder its items' files are in. */
	folder?: string;
	/** A catalog entry (in the database since v0.154): its public history, in place of a file. */
	entry?: { kind: 'vendor' | 'model' | 'service' | 'dataset' | 'paper'; id: string };
}

/** The public, versioned API (also at api.musicintelligence.xyz/1/…). */
export const jsonUrl = (path: string) => `/api/1${path}`;
export const editUrl = (file: string) => `${REPO}/edit/main/${file}`;
export const fileUrl = (file: string) => `${REPO}/blob/main/${file}`;
export const folderUrl = (folder: string) => `${REPO}/tree/main/${folder}`;
