/// <reference types="unplugin-icons/types/svelte" />
declare global {
	/** The site version (the specification's), set at build time from spec/src/lib/nav.ts. */
	const __MIB_VERSION__: string;
	const __MIB_VERSION_DATE__: string;
	/** The specification's pages (id, title, description), read at build time for the site search. */
	const __MIB_SPEC_DOCS__: { id: string; title: string; description: string }[];
	namespace App {
		interface Error {
			message: string;
			code?: string;
		}
		/** A page's data source, for its JSON and Edit on GitHub buttons (see lib/source.ts). */
		interface PageData {
			source?: import('#lib/source.ts').PageSource;
		}
		/** Shallow-routing state: the setup check part open (back returns to the overview). */
		interface PageState {
			setupPart?: 'stereo' | 'headphones' | 'compression' | 'bass';
		}
	}
}
export {};
