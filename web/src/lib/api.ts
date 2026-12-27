// Typed access to the Go API (/api/*). Types mirror api/internal/server.
import { forget, keeps, keptText } from '#lib/pageCache.ts';
import type { SearchItem } from '#lib/search.ts';

export type Area = 'create' | 'manipulate' | 'understand' | 'interact';
export type Weights = 'open' | 'closed' | 'announced' | 'pending';

export interface Family {
	code: string;
	slug: string;
	title: string;
	area: Area;
	status: 'active' | 'preparation' | 'retired';
	phase: string;
	summary: string;
	spec: string;
	tracks: string[];
}

export interface Experiment {
	id: string;
	taskId: string;
	task: string;
	status: 'draft' | 'active' | 'closed';
	systems: string[];
	outputs: number;
	votes: number;
	question: string;
	family: string;
	familySlug: string;
	/** pairwise: rated from votes; reference: answers scored against an answer key (U1). */
	kind: 'pairwise' | 'reference';
}

export interface System {
	id: string;
	name: string;
	provider: string;
	weights: Weights;
	meta: Record<string, unknown>;
	/** The model this system is a variant of, and the label that tells the variant apart. */
	model: string | null;
	modelName: string | null;
	variant: string | null;
	/** The model's release date (YYYY-MM-DD), when known. */
	released?: string | null;
	/** Its logo file in /logos: its own, else its model's, else its vendor's. */
	logo?: string | null;
	/** Its brand colour (#rrggbb), its model's or else its vendor's: the colour of its bars in charts. */
	color?: string | null;
	/** Its model's family ("Suno v6"), when it has one. */
	series?: string | null;
	/** The weights of every model in its family, each once. */
	seriesWeights?: Weights[];
}

export interface Vendor {
	id: string;
	name: string;
	meta: Record<string, any>;
	models: number;
}

export interface Model {
	id: string;
	vendor: string;
	name: string;
	weights: Weights;
	meta: Record<string, any>;
	variants: System[];
}

/** Where a system stands on an experiment's latest leaderboard. */
export interface Placement {
	system: string;
	experiment: string;
	task: string;
	familySlug: string;
	row: LeaderboardRow;
}

/** Where a system stands on a family's latest leaderboard. */
export interface FamilyPlacement {
	system: string;
	code: string;
	slug: string;
	title: string;
	row: LeaderboardRow;
}

/** "YuE2-3B": the model's name alone, for places that show the variant as a tag beside it (WeightsBadge). */
export function systemName(s: System | undefined, fallback = ''): string {
	return s ? (s.modelName ?? s.name) : fallback;
}

/** "YuE2-3B (Q8_0)": a name with its variant label in brackets, for plain text (titles, tooltips, share text). */
export const withVariant = (name: string, variant?: string | null) => (variant ? `${name} (${variant})` : name);

/** "YuE2-3B (Q8_0)": the model's name with the variant label in brackets, for plain text. */
export function systemLabel(s: System | undefined, fallback = ''): string {
	if (!s) return fallback;
	if (!s.modelName) return s.name;
	return s.variant ? `${s.modelName} (${s.variant})` : s.modelName;
}

/** Anchor of a variant on its model page. */
export const variantAnchor = (systemId: string) => 'v-' + systemId.replace(/[^a-z0-9]+/gi, '-');

/** A system's model page. */
export function systemHref(s: System | undefined, systemId: string): string {
	// The page opens at its top: the variant is named on the page, no need to jump to it.
	return s?.model ? `/models/${s.model}` : `/systems/${systemId}`;
}

/** Shown wherever a system is marked `duration: requested`. */
export const FIXED_LENGTH =
	'Cannot choose its own length or ending: it is told the task’s requested length and trimmed to it. The other systems decide when their songs end.';

/** How long a model counts as new after its release, in days. */
export const NEW_DAYS = 30;

/** Whether a release date is an exact day, not only a month (YYYY-MM) or a year (YYYY). */
export const isDay = (d: string | null | undefined): d is string => d?.length === 10;

/** Whether a release date is in the last NEW_DAYS days. Without an exact day, it never is. */
export function isNew(released: string | null | undefined, now = Date.now()): boolean {
	if (!isDay(released)) return false;
	const t = Date.parse(`${released}T00:00:00Z`);
	return t <= now && now - t < NEW_DAYS * 86_400_000;
}

/** The tip on a New tag. */
export function newTip(released: string): string {
	const day = new Date(`${released}T00:00:00Z`).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' });
	return `Released ${day}. A new model has few votes yet, so its rating can still move a lot.`;
}

export const NOT_RATED = 'No votes counted yet: it gets a rating once judges have heard it in battles.';

export interface LeaderboardRow {
	system: string;
	rank: number | null;
	rating: number | null;
	ci_low?: number;
	ci_high?: number;
	rank_low?: number;
	rank_high?: number;
	battles: number;
	wins: number;
	losses: number;
	ties: number;
	both_bad: number;
	win_rate?: number;
}

export interface Leaderboard {
	experiment: Experiment;
	computedAt: string | null;
	method: string;
	votesRated: number;
	rows: LeaderboardRow[];
	systems: Record<string, System>;
}

/** Latest family board: one ranking pooled over all experiments of a benchmark. */
export interface FamilyBoard {
	computedAt: string;
	method: string;
	votesRated: number;
	experiments: string[];
	rows: LeaderboardRow[];
	systems: Record<string, System>;
}

/** How many entries each directory lists (GET /api/counts), for the sidebar. */
export interface DirCounts {
	models: number;
	/** Models with a variant in at least one benchmark experiment. */
	benchmarked: number;
	makers: number;
	services: number;
	apps: number;
	hardware: number;
	/** Only for those who see datasets (datasets.ts). */
	datasets?: number;
	/** Only for those who see papers (papers.ts). */
	papers?: number;
	/** Battles that can be dealt now: song pairs for the same brief, across active benchmarks. */
	battles: number;
	/** When the newest News story went out. */
	newsAt?: string | null;
}

export interface FamilyLeaderboard {
	family: Family;
	board: FamilyBoard | null;
	experiments: { experiment: Experiment; rows: LeaderboardRow[] }[];
	/** The same ranking from AI judges' votes only; never pooled with people's. */
	aiBoard: FamilyBoard | null;
	judges: { username: string; note: string; votes: number }[];
	/** Reference-scored experiments (U1): accuracy against an answer key, not ratings. */
	reference: ReferenceBoard[];
}

/** One condition of a reference-scored experiment for one system (written by `mib score`). */
export interface ReferenceCondition {
	supported: boolean;
	/** Items answered; 0 or missing: not run yet. */
	n?: number;
	estimate?: number;
	lo?: number;
	hi?: number;
	correct?: number;
	of?: number;
	abstained?: number;
	invalid?: number;
	by_type?: Record<string, { n: number; correct: number }>;
	by_split?: Record<string, { n: number; correct: number }>;
	controls?: { n: number; abstained: number };
}

export interface Interval {
	estimate: number;
	lo: number;
	hi: number;
	n: number;
}

export interface ReferenceBoard {
	experiment: string;
	computedAt: string | null;
	rows: {
		system: string;
		results: {
			conditions: Record<string, ReferenceCondition>;
			gap: Interval | null;
			uplift: Interval | null;
			model: string | null;
			model_versions: string[];
			reasoning: string | null;
			chance: number;
			items: { main: number; controls: number; public: number; hidden: number };
		};
	}[];
	systems: Record<string, System>;
}

export interface Me {
	username: string;
	/** The name they chose to go by, shown above the @username (absent: show the username). */
	name?: string;
	/** Only on /me: left off the who's-online lists. */
	invisible?: boolean;
	/** On the Music Intelligence team (an editor): marked on the profile and in the chat. */
	team?: boolean;
	bio: string;
	avatarUrl: string | null;
	createdAt: string;
	votes: number;
	/** Seconds spent listening in the battles they voted on, both songs together. */
	listenedS: number;
	/** person, service (an AI judge that votes through an agent with an API key), or guest
	 * (trying battles without an account: votes kept in this browser, never rated). */
	kind: 'person' | 'service' | 'guest';
	/** What a service account stands for ("GPT-6.2 sol in Codex CLI"). */
	note?: string;
	/** Present and true only for editors allowed to open /admin. */
	admin?: boolean;
	/** Experience from judging; never changes a vote's weight. */
	xp: XpInfo;
	/** Web and social links shown on the profile. */
	links: string[];
	/** Favourite models on the public profile: every system, only totals by kind of weights, or nothing. */
	tasteVisibility: TasteVisibility;
	achievements: EarnedAchievement[];
	/** The judge-profile answers in words, only when the judge chose to show them. */
	about?: { question: string; answers: string[] }[];
	/** Only on /me: a registered judge who hasn't answered or dismissed the judge questionnaire yet. */
	onboarding?: boolean;
	/** Only on /me: agreed to the current community rules (needed before the first battle). */
	rulesAccepted?: boolean;
	/** The newest rules version agreed to (0 for none). */
	rulesAgreed?: number;
	/** Only on /me, for a registered judge: votes made while trying it out as a guest, which don't count unless they choose to count them. */
	trialVotes?: number;
}

/** The community rules (GET /rules). */
export interface Rules {
	version: number;
	rules: { title: string; text: string }[];
	note: string;
	/** What of a judge's votes is published, agreed together with the rules. */
	data: { title: string; text: string };
	/** What changed since the previous version. */
	changes: string;
}

export type TasteVisibility = 'full' | 'aggregate' | 'hidden';

export interface Achievement {
	code: string;
	title: string;
	description: string;
	xp: number;
	group: 'profile' | 'battles';
}

export interface EarnedAchievement extends Achievement {
	earnedAt: string;
}

export type CatalogKind = 'model' | 'library';
export type CatalogStatus = 'available' | 'preview' | 'announced' | 'research' | 'discontinued';

/** How a licence answers one use: allowed, with conditions, ask the maker, not allowed, or unclear. */
export type TermAnswer = 'yes' | 'conditions' | 'ask' | 'no' | 'unclear';
/** A model's licence terms, resolved from the licence registry and its own exceptions on each save. */
export interface ModelTerms {
	licence: { id: string; name: string; kind: 'permissive' | 'non-commercial' | 'custom'; url: string; summary: string; conditions: string[] };
	uses: { id: string; group: 'outputs' | 'model'; label: string; definition: string; answer: TermAnswer; note?: string; ref?: string; source?: string; exception?: boolean }[];
	note?: string;
	source?: string;
	as_of?: string | null;
}

/** A set of open weights people can download (a model's downloads): one repository or folder, with its precisions. */
export interface ModelDownload {
	id: string;
	format: 'safetensors' | 'gguf' | 'mlx' | 'checkpoint' | 'onnx' | 'other';
	by: 'maker' | 'community';
	publisher?: string;
	url: string;
	runs_with?: string[];
	precisions: { id: string; size_gb?: number; on_load?: boolean; for?: string; note?: string }[];
	memory?: string;
	licence?: string;
	gated?: boolean;
	note?: string;
	source?: string;
	as_of?: string;
}

/** One entry of the catalog (GET /catalog): a model, app, plugin or library. */
export interface CatalogEntry {
	id: string;
	name: string;
	vendor: string;
	vendorName: string;
	weights: Weights;
	kind: CatalogKind;
	status: CatalogStatus;
	/** What it does: benchmark family codes (C1, M1…). */
	capabilities: string[];
	meta: {
		description?: string;
		url?: string;
		released?: string;
		expected?: string;
		series?: string;
		licence?: string;
		features?: Record<string, FeatureClaim>;
		specs?: Record<string, SpecClaim>;
		access?: Access[];
		rights?: Rights;
		pricing?: Pricing;
		/** Open weights to download: maker's sets, the ones Music Intelligence runs, and the most used community conversions. */
		downloads?: ModelDownload[];
		/** What its weights' licence allows, use by use. */
		terms?: ModelTerms;
		more_downloads?: { label: string; url: string }[];
		/** What it was trained on, as far as anyone has checked. */
		training?: import('./datasets.ts').Training;
		/** When its declaration was first and last committed (ISO 8601), set by mib sync from git. */
		added?: string;
		updated?: string;
	};
	/** Families where Music Intelligence has benchmarked one of its variants. */
	benchmarked: string[];
	/** By family code: its best-rated variant on that family's latest leaderboard. */
	ratings: Record<string, { rating: number; rank: number | null; system: string }>;
	/** Its logo file in /logos: the model's own, else its vendor's. */
	logo?: string | null;
}

/** The judge questionnaire (GET/PUT /me/profile): stable ids, answers private to the judge. */
export interface JudgeQuestion {
	id: string;
	title: string;
	multi: boolean;
	options: { id: string; label: string; native?: string }[];
	achievement: string;
	/** Too many options for chips (languages): picked by searching. */
	search?: boolean;
}

export type JudgeAnswers = Record<string, string | string[]>;

export interface JudgeProfile {
	questionnaire: string;
	questions: JudgeQuestion[];
	answers: JudgeAnswers;
	onboarded: boolean;
	/** Whether the answers show on the judge's public profile. */
	public: boolean;
	/** After a save: achievements it earned. */
	earned?: Achievement[];
}

/** XP total and level; `from` is where the level starts, `next` where the next begins (null at the top). */
export interface XpInfo {
	total: number;
	level: number;
	title: string;
	from: number;
	next: number | null;
}

/** One row of the Judges board: XP and battles in the period, level from all-time XP. */
export interface JudgeRow {
	rank: number;
	username: string;
	/** The name they chose to go by, if any. */
	name?: string;
	avatarUrl: string | null;
	note?: string;
	xp: number;
	battles: number;
	level: XpInfo;
}

export interface JudgesBoard {
	period: 'week' | 'month' | 'all';
	people: JudgeRow[];
	ai: JudgeRow[];
	levels: { level: number; title: string; xp: number }[];
	/** Everyone who judged in the period (people), not only those listed. */
	totals: { judges: number; battles: number };
}

/** What a service reports it actually used for one take (it may rewrite the request). */
export interface Used {
	title: string | null;
	style: string | null;
	lyrics: string | null;
	style_changed: boolean | null;
	/** true/false when lyrics were supplied; 'written' when the service wrote its own. */
	lyrics_changed: boolean | 'written' | null;
}

export interface AdminSide {
	output: string;
	system: string;
	name: string;
	take: number;
	durationS: number;
	audioUrl: string;
	model: string;
	used: Used | null;
}

export interface AdminBattle {
	id: string;
	experiment: string;
	brief: string;
	briefTitle: string;
	prompt: string;
	lyrics: string | null;
	user: string;
	userKind: 'person' | 'service' | 'guest';
	createdAt: string;
	votedAt: string | null;
	unlistenable: 'a' | 'b' | 'both' | null;
	/** Why the judge chose as they did, in their own words. */
	comment: string | null;
	/** open: dealt and still returned to its judge; skipped: Skip pressed, that pair never comes back; put_back: New battle or changed preferences, the pair may come back; abandoned: unanswered for over an hour, may come back. */
	status: 'voted' | 'skipped' | 'put_back' | 'open' | 'abandoned';
	choice: 'a' | 'b' | 'tie' | 'both_bad' | null;
	adherence: 'a' | 'b' | 'tie' | null;
	reasons: string[];
	listenA: number | null;
	listenB: number | null;
	/** What the web player played of each track, from the vote; null for older votes and AI judges. */
	listening: Listening | null;
	/** The battle preferences it was dealt under: {} the default, null unknown (dealt before v0.124). */
	deal: BattleDeal | null;
	/** A's expected win chance from settled ratings, when there were any. */
	expectedA: number | null;
	/** Whether the "Close match" label was shown before the vote. */
	closeLabel: boolean | null;
	/** The setup check the vote was made with. */
	setupCheck: { device: string; stereo: boolean | null; headphones: boolean | null; compressionKbps: 32 | 64 | null; compression: boolean | null; bass: boolean | null } | null;
	a: AdminSide;
	b: AdminSide;
}

/** What a judge narrowed when the battle was dealt; keys are absent when left at the default. */
export interface BattleDeal {
	weights?: 'open';
	tasks?: string[];
	systems?: string[];
	versus?: string[];
	experiment?: string;
}

/** A stretch of a track, in seconds. */
export type Span = [from: number, to: number];
/** A stretch as it was played: from, to (seconds) and when it started (Unix ms). */
export type PlayedSpan = [from: number, to: number, at: number];
/** What a person played of each track in a battle: the merged stretches heard, and every stretch in play order. */
export type Listening = Partial<Record<'a' | 'b' | 'mix', { heard?: Span[]; trail?: PlayedSpan[] }>>;

export type BattleState = 'voted' | 'open' | 'put_back' | 'skipped' | 'abandoned';

/** A page of the battle log (GET /admin/battles). */
export interface AdminBattleLog {
	battles: AdminBattle[];
	page: number;
	per: number;
	/** Battles matching every filter. */
	total: number;
	/** Battles in each state under the other filters, and all of them. */
	states: Record<BattleState | 'all', number>;
	/** Choices for the filters: experiments and systems that have battles. */
	experiments: string[];
	systems: { id: string; name: string }[];
}

/** Admin → Overview (GET /admin/overview). */
export interface AdminOverview {
	totals: {
		votes: number;
		votes24h: number;
		votes7d: number;
		votesPrev7d: number;
		judges7d: number;
		judgesPrev7d: number;
		openNow: number;
		people: number;
		newPeople7d: number;
		guests7d: number;
		aiJudges: number;
		takes: number;
		/** Takes in no voted battle yet. */
		unheard: number;
		/** Takes with technical check flags. */
		flagged: number;
		/** Takes a judge marked unlistenable. */
		unlistenable: number;
		setupChecks7d: number;
		comments7d: number;
	};
	/** The last 30 days (UTC): votes by kind of judge, and battles dealt. */
	days: { day: string; person: number; service: number; guest: number; dealt: number }[];
	/** Most votes in the last 30 days. */
	judges: { user: string; kind: 'person' | 'service' | 'guest'; votes: number; lastAt: string | null }[];
	experiments: { experiment: string; task: string; votes: number; votes7d: number; voters: number; takes: number }[];
	comments: { battle: string; user: string; kind: 'person' | 'service' | 'guest'; brief: string; comment: string; at: string }[];
}

/** Admin → Setup checks (GET /admin/setup-checks). */
export interface AdminSetupChecks {
	checks: {
		id: string;
		user: string;
		kind: 'person' | 'service' | 'guest';
		createdAt: string;
		validUntil: string;
		device: 'wired' | 'wireless' | 'builtin' | 'speakers' | 'other';
		stereo: boolean | null;
		headphones: boolean | null;
		compression: boolean | null;
		compressionKbps: 32 | 64 | null;
		bass: boolean | null;
		votes: number;
		lastVoteAt: string | null;
		userAgent: string | null;
	}[];
	page: number;
	per: number;
	total: number;
	/** Each part: checks that ran it, and passed. compression32 passes at 32 kbps or better, compression64 only at 64. */
	rates: { part: 'stereo' | 'headphones' | 'compression32' | 'compression64' | 'bass'; ran: number; passed: number }[];
	devices: Record<string, number>;
}

/** A provider people can sign in with (only those the server has keys for). */
export interface SocialProvider {
	id: 'github' | 'google' | 'spotify';
	name: string;
}

/** A GitHub, Google or Spotify account linked to the signed-in judge. */
export interface Identity {
	provider: SocialProvider['id'];
	name: string;
	account: string;
	createdAt: string;
	lastUsedAt: string | null;
}

/** A new judge back from a provider, choosing a username. */
export interface PendingSignup {
	provider: SocialProvider['id'];
	providerName: string;
	account: string;
	suggested: string;
	next: string;
}

export interface Passkey {
	id: string;
	name: string;
	createdAt: string;
	lastUsedAt: string | null;
}

export interface Battle {
	id: string;
	experiment: string;
	/** Task title (e.g. Lyrics-to-song) and its benchmark's slug, for the leaderboard link. */
	task: string;
	familySlug: string;
	brief: {
		title?: string;
		prompt?: string;
		lyrics?: string;
		language?: string;
		vocals?: string;
		genres?: string[];
		/** Tasks on finished audio (separation): the song both sides were made from, to play beside them. */
		mix?: { url: string; durationS: number; peaks?: number[] };
		/** Score-to-music: the score both sides render, as ABC, and Music Intelligence's plain rendering of it (the experiment's reference). */
		score?: { abc: string; reference?: { url: string; durationS: number; peaks?: number[] } };
	};
	a: { url: string; durationS: number; peaks?: number[] };
	b: { url: string; durationS: number; peaks?: number[] };
	/** The two systems are rated almost the same: told to the listener before the vote (on half of such battles). */
	closeMatch?: boolean;
	protocol: {
		question: string;
		choices: string[];
		reasons: string[];
		/** How to judge, in plain words: shown above the battle. */
		guide?: JudgeGuide;
		/** Second required question, rated on its own (adherence to the request). */
		secondary?: { id: string; question: string; choices: string[] };
		rules: { require_listen_seconds: number; unlistenable_listen_seconds?: number };
	};
}

/** A protocol's "How to judge": what the sides are, what good sounds like, each reason in a sentence. */
export interface JudgeGuide {
	summary: string;
	good?: string[];
	reasons?: Record<string, string>;
	tip?: string;
}

export interface Reveal {
	/** name is the model's; variant the label that tells this system apart ("Q8_0"). */
	a: { id: string; name: string; weights: Weights; logo?: string | null; variant?: string | null };
	b: { id: string; name: string; weights: Weights; logo?: string | null; variant?: string | null };
	/** Achievements the vote earned (only in the vote's response). */
	achievements?: Achievement[];
}

/** An idea for what Music Intelligence should build next (GET /api/ideas). */
export type IdeaArea = 'battles' | 'benchmarks' | 'catalog' | 'site' | 'data' | 'community';
export type IdeaStatus = 'open' | 'planned' | 'building' | 'done' | 'declined';
export type Idea = {
	id: number;
	title: string;
	body: string;
	area: IdeaArea;
	status: IdeaStatus;
	/** The Music Intelligence team's note on it, if any. */
	note?: string;
	createdAt: string;
	updatedAt: string;
	votes: number;
	/** Whether you have voted for it. */
	voted: boolean;
	/** Whether you posted it. */
	mine: boolean;
	author: { username: string; name?: string; avatarUrl: string | null; kind: string; admin?: boolean };
};
export const IDEA_AREAS: Record<IdeaArea, string> = {
	battles: 'Battles',
	benchmarks: 'Benchmarks',
	catalog: 'Models & services',
	site: 'Site',
	data: 'Data & API',
	community: 'Community'
};
export const IDEA_STATUS: Record<IdeaStatus, string> = {
	open: 'Open',
	planned: 'Planned',
	building: 'In progress',
	done: 'Done',
	declined: 'Not planned'
};

export class ApiError extends Error {
	constructor(
		public status: number,
		public code: string,
		message: string
	) {
		super(message);
	}
}

type Fetch = typeof fetch;

/** Call the API. Pass SvelteKit's `fetch` inside load functions. */
// ── News (/news): articles and short news (news.go) ───────────
export type NewsKind = 'article' | 'brief';
export type NewsSection = 'models' | 'research' | 'apps' | 'industry' | 'rights' | 'culture';
export interface NewsItem {
	id: number;
	kind: NewsKind;
	slug: string;
	title: string;
	/** An article's standfirst; a brief's whole text. */
	dek: string;
	/** Markdown; only on a single piece. */
	body?: string;
	/** What it covers in the catalogue: pages of this site (/models/google/lyria-4, /vendors/lalal). */
	related: string[];
	/** Comments in its discussion. */
	comments: number;
	words: number;
	section: NewsSection;
	sourceName?: string;
	sourceUrl?: string;
	imageUrl?: string;
	imageCaption?: string;
	featured: boolean;
	status: 'draft' | 'published';
	publishedAt: string | null;
	updatedAt: string;
	author: { username: string; name?: string; avatarUrl: string | null; kind: string; admin?: boolean } | null;
	/** The judge whose posted link it came from, credited under it. */
	lead?: { link: number; username: string; name?: string };
	/** Editors only: why this draft needs a person. */
	reviewNote?: string;
}
/** A link a judge posted for News (/news/links), with votes, as on Hacker News. */
export interface NewsLink {
	id: number;
	url: string;
	title: string;
	site: string;
	note?: string;
	/** open: in the queue; drafted: a story is being written; covered: it became one; passed: not news. */
	status: 'open' | 'drafted' | 'covered' | 'passed';
	votes: number;
	voted: boolean;
	mine: boolean;
	comments: number;
	createdAt: string;
	author: { username: string; name?: string; avatarUrl: string | null; kind: string; admin?: boolean };
	/** The published story it became. */
	story?: { slug: string; title: string };
	/** Editors only: the model's view, and the draft story. */
	aiNote?: string;
	newsId?: number;
}
export const NEWS_SECTIONS: Record<NewsSection, string> = {
	models: 'Models',
	research: 'Research',
	apps: 'Apps',
	industry: 'Industry',
	rights: 'Rights & law',
	culture: 'Culture'
};
/** Each section's colour: the benchmark areas' tones, and the signal blue for apps. */
export const NEWS_TONE: Record<NewsSection, string> = {
	models: 'var(--create)',
	research: 'var(--understand)',
	apps: 'var(--signal)',
	industry: 'var(--manipulate)',
	rights: 'var(--interact)',
	culture: 'var(--ink-2)'
};
/** Minutes to read, at 230 words a minute; at least one. */
export const readingMinutes = (words: number) => Math.max(1, Math.round(words / 230));

/**
 * Ask the API. A page's `load` passes its own `fetch`: in the browser its public answers are then
 * kept between pages (pageCache.ts). Without one the answer always comes from the API.
 */
export async function api<T>(path: string, init: RequestInit & { json?: unknown } = {}, f?: Fetch): Promise<T> {
	const { json, ...rest } = init;
	const read = !rest.method || rest.method === 'GET';
	const ask = async () => {
		const headers = new Headers(rest.headers);
		if (json !== undefined) headers.set('Content-Type', 'application/json');
		const res = await (f ?? fetch)(`/api${path}`, { ...rest, headers, body: json !== undefined ? JSON.stringify(json) : rest.body });
		if (!res.ok) {
			let code = 'error';
			let message = `Request failed (${res.status})`;
			try {
				const body = await res.json();
				code = body.code ?? code;
				message = body.error ?? message;
			} catch {
				/* not JSON */
			}
			throw new ApiError(res.status, code, message);
		}
		return res.status === 204 || res.headers.get('content-length') === '0' ? '' : res.text();
	};
	const text = f && read && keeps(path) ? await keptText(path, ask) : await ask();
	// A change shows on the next page. Votes do not count: they reach the rankings later, and a judge casts many.
	if (!read && !/^\/(battles|me\/trial-votes)/.test(path)) forget();
	return (text ? JSON.parse(text) : undefined) as T;
}

/** The site's search index (/search.json), for a page's `load`; empty if it cannot be read. */
export async function searchIndex(f: Fetch): Promise<SearchItem[]> {
	const ask = async () => {
		const res = await f('/search.json');
		if (!res.ok) throw new ApiError(res.status, 'error', `Request failed (${res.status})`);
		return res.text();
	};
	try {
		return JSON.parse(keeps('/search.json') ? await keptText('/search.json', ask) : await ask());
	} catch {
		return [];
	}
}

export const AREA_LABEL: Record<Area, string> = {
	create: 'Create',
	manipulate: 'Manipulate',
	understand: 'Understand',
	interact: 'Interact'
};

export const WEIGHTS_LABEL: Record<Weights, string> = {
	open: 'Open weights',
	closed: 'Closed',
	announced: 'Announced',
	pending: 'Pending'
};

/** A family's weights as one badge: the shared kind, or "mixed" when its models differ. */
export type FamilyWeights = Weights | 'mixed';
export function familyWeights(ws: Weights[]): FamilyWeights {
	const kinds = [...new Set(ws.filter((w) => w !== 'pending'))];
	return kinds.length === 1 ? kinds[0] : kinds.length ? 'mixed' : 'pending';
}
/** What a mixed family contains, in words, for the badge's tooltip. */
export function mixedText(ws: Weights[]): string {
	const words: Partial<Record<Weights, string>> = { open: 'some have open weights', closed: 'some are closed', announced: 'some are announced but not out yet' };
	const parts = (['open', 'closed', 'announced'] as Weights[]).filter((w) => ws.includes(w)).map((w) => words[w]!);
	const last = parts.pop();
	return `In this family, ${parts.length ? `${parts.join(', ')} and ${last}` : last}.`;
}

// ── Brief explorer ──────────────────────────────────────────────────────────

export interface BriefRelease {
	version: string;
	frozen: string | null;
	count: number;
}

export interface BriefPool {
	id: string;
	title: string;
	description: string;
	source: { url?: string; data?: string; license?: string };
	count: number;
	releases: BriefRelease[];
}

/** An experiment with the brief set it generates for. */
export interface BriefTask {
	id: string;
	title: string;
	family: string;
	familyName: string;
	familySlug: string;
	pool: string;
	release: string;
	/** Brief fields the systems receive (task.inputs.supplied). */
	supplied: string[];
}

export interface BriefExperiment {
	id: string;
	task: string;
	taskId: string;
	status: Experiment['status'];
	systems: string[];
	outputsPerBrief: number;
	pool: string;
	release: string;
	/** false: the release does not exist yet, so every brief in the pool is planned. */
	released: boolean;
	expected: number;
	takesBySystem: Record<string, number>;
}

export interface Coverage {
	expected: number;
	imported: number;
	failed: number;
	/** Systems with at least one imported take, and systems the experiment plans. */
	systems: number;
	planned: number;
}

export interface BriefSummary {
	id: string;
	pool: string;
	title: string;
	prompt: string;
	language: string;
	genres: string[];
	vocals: string;
	lyrics: boolean;
	releases: string[];
	coverage: Record<string, Coverage>;
}

export interface BriefTake {
	system: string;
	take: number;
	/** generated: made on this machine (mib's manifest), not imported yet. */
	status: 'imported' | 'generated' | 'failed';
	duration?: number;
	note?: string;
	audioUrl?: string;
	modelVersion?: string;
	/** Votes on this take, and how many marked it unlistenable. */
	votes?: number;
	unlistenable?: number;
}

/** One take in full, for editors (GET /admin/take). */
export interface AdminTake {
	experiment: { id: string; task: string; status: string };
	brief: { id: string; title: string; prompt: string; meta: Record<string, any> };
	system?: System;
	systemId: string;
	take: number;
	status: 'imported' | 'generated' | 'failed' | 'missing';
	failure?: string;
	output?: {
		audioUrl: string;
		durationS: number;
		lufs: number | null;
		sourceSha256: string;
		audioKey: string;
		importedAt: string;
		meta: Record<string, any>;
		votes: number;
		unlistenable: number;
	};
	/** mib's generation record from disk, for a take not imported yet. */
	record?: Record<string, any>;
	/** Votes on this take that came with a comment, newest first. */
	comments?: TakeComment[];
}

export interface TakeComment {
	user: string;
	userKind: 'person' | 'service' | 'guest';
	/** What the vote meant for this take. */
	outcome: 'won' | 'lost' | 'tie' | 'both_bad' | 'unlistenable';
	comment: string;
	votedAt: string;
}

export interface AdminKey {
	id: string;
	/** The key's first characters, to tell keys apart; the key itself is shown once. */
	prefix: string;
	createdAt: string;
	lastUsedAt: string | null;
	revokedAt: string | null;
}

export interface AdminUser {
	id: string;
	username: string;
	kind: 'person' | 'service' | 'guest';
	note: string;
	admin: boolean;
	createdAt: string;
	votes: number;
	lastVoteAt: string | null;
	passkeys: number;
	keys: AdminKey[];
}

export const CHOICE_LABEL: Record<string, string> = { a: 'A is better', b: 'B is better', tie: 'About the same', both_bad: 'Both are bad' };

/** A battle's public page: its id as 32 hex digits. */
export const battleHref = (id: string) => `/battle/${id.replaceAll('-', '')}`;
/** A battle's editor page. */
export const adminBattleHref = (id: string) => `/admin/battles/${id.replaceAll('-', '')}`;

/** One battle as anyone may see it (GET /battles/{id}). Once voted on, the
 * systems that made the songs are named (reveal) for everyone. */
export interface PublicBattle {
	id: string;
	experiment: string;
	experimentStatus: string;
	task: string;
	familySlug: string;
	user: string;
	userKind: 'person' | 'service' | 'guest';
	mine: boolean;
	status: 'voted' | 'open' | 'skipped' | 'put_back' | 'abandoned';
	createdAt: string;
	votedAt: string | null;
	choice: 'a' | 'b' | 'tie' | 'both_bad' | null;
	adherence: 'a' | 'b' | 'tie' | null;
	reasons: string[];
	unlistenable: 'a' | 'b' | 'both' | null;
	/** An AI judge's written reasoning, once it voted. People's comments are for editors only. */
	comment?: string;
	/** The request and both songs; present for voted battles, and for the judge's own. */
	battle: Battle | null;
	reveal: Reveal | null;
}

/** Open data (/data): aggregates of counted votes, people's and AI judges' apart, never guests'. CC BY 4.0. */
export interface DataOutcomes {
	votes: number;
	won?: number;
	lost?: number;
	/** Slices: votes where one song was chosen. */
	decisive?: number;
	ties: number;
	bothBad: number;
	/** Systems: its song marked unlistenable; slices: votes with any song marked. */
	unlistenable: number;
	followsWon: number;
	followsOf: number;
	/** Mean seconds listened to one song. */
	listenS: number;
}
/** The open data as files: the daily database dump and the torrent of every take. */
export interface DataExports {
	dump: { at: string; sqlite: { bytes: number }; csv: { bytes: number } } | null;
	torrent: { version: string; at: string; takes: number; bytes: number; infoHash: string; magnet: string } | null;
}
export interface DataReport {
	updated: string;
	licence: string;
	sliceMin: number;
	sliceJudges: number;
	totals: { votes: number; aiVotes: number; judges: number; aiJudges: number; takes: number; briefs: number; systems: number; experiments: number };
	weeks: { week: string; votes: number; aiVotes: number }[];
	experiments: {
		id: string;
		task: string;
		family: string;
		status: string;
		briefs: string;
		planned: number;
		takes: number;
		votes: number;
		aiVotes: number;
		/** model: its catalog model (vendor/name), whose page the system is a variant on. */
		systems: { id: string; name: string; model?: string; takes: number; people: DataOutcomes; ai: DataOutcomes }[];
		slices: { kind: 'language' | 'prompt_style'; value: string; shown: boolean; data?: DataOutcomes }[];
	}[];
}

/** Admin → Planner: one experiment's brief × system × take grid and what is left to generate. */
export type PlanStatus = 'imported' | 'generated' | 'failed' | 'todo';
export interface PlanTake {
	take: number;
	status: PlanStatus;
	note?: string;
}
export interface PlanSystem {
	id: string;
	name: string;
	/** Takes per brief. */
	takes: number;
	verified: boolean;
	imported: number;
	generated: number;
	failed: number;
	todo: number;
}
export interface PlanExperiment {
	id: string;
	task: string;
	taskId: string;
	status: string;
	pool: string;
	release: string;
	released: boolean;
	outputsPerBrief: number;
	systems: PlanSystem[];
	briefs: { id: string; title: string }[];
	/** brief → system → takes */
	grid: Record<string, Record<string, PlanTake[]>>;
	/** Systems outside the experiment; route: 'task' (generator set up for this task), 'default' (a generator, not for this task) or 'none'. */
	candidates: { id: string; name: string; route: 'task' | 'default' | 'none'; verified: boolean }[];
}

/** A row of Admin → Takes: one imported take and how it fared in voted battles (guests' votes included). */
export interface AdminTakeRow {
	experiment: string;
	task: string;
	brief: string;
	briefTitle: string;
	system: string;
	systemName: string;
	take: number;
	durationS: number;
	importedAt: string;
	votes: number;
	guestVotes: number;
	wins: number;
	losses: number;
	ties: number;
	bothBad: number;
	unlistenable: number;
	adherenceWins: number;
	adherenceVotes: number;
	/** Seconds judges spent listening to it, over its voted battles. */
	listenedS: number;
	/** Voted battles that recorded a listening time, for the average. */
	listens: number;
	/** Technical check flags; null when the take was not checked. */
	flags: string[] | null;
}

/** Path of a take's editor page; the system id's slash becomes "__". */
export const takeHref = (brief: string, experiment: string, system: string, take: number) =>
	`/admin/briefs/${brief}/${experiment}/${system.replace('/', '__')}/${take}`;

export interface BriefDetail {
	brief: { id: string; pool: string; title: string; prompt: string; sha256: string; meta: Record<string, any> };
	pool: BriefPool | null;
	releases: string[];
	experiments: (BriefExperiment & { takes: BriefTake[]; listenable: boolean })[];
	systems: Record<string, System>;
}

export type CoverageState = 'complete' | 'partial' | 'failed' | 'none';

/** complete: every take imported or recorded as failed; failed: complete, with failures. */
export function coverageState(c: Coverage): CoverageState {
	if (c.imported + c.failed >= c.expected) return c.failed ? 'failed' : 'complete';
	return c.imported + c.failed > 0 ? 'partial' : 'none';
}

export const COVERAGE_LABEL: Record<CoverageState, string> = {
	complete: 'Generated',
	failed: 'Done, with failures',
	partial: 'Partly generated',
	none: 'Not generated'
};

export const LANGUAGE_LABEL: Record<string, string> = {
	en: 'English', fr: 'French', es: 'Spanish', de: 'German', cs: 'Czech', ja: 'Japanese',
	zh: 'Mandarin', pt: 'Portuguese', ru: 'Russian', ko: 'Korean', it: 'Italian', la: 'Latin'
};

export const genreLabel = (id: string) => (id.charAt(0).toUpperCase() + id.slice(1)).replaceAll('-', ' ');

/** How one system fared in one judge's own votes. */
export interface Preference {
	system: string;
	name: string;
	weights: Weights;
	logo?: string | null;
	variant?: string | null;
	battles: number;
	wins: number;
	ties: number;
	losses: number;
	bothBad: number;
	/** (wins + ties/2) / battles: the share of its battles it won. */
	score: number;
}

/** One judge's own ranking in one benchmark: their taste, not a rating. */
export interface TasteBoard {
	family: string;
	slug: string;
	title: string;
	votes: number;
	systems: Preference[];
}

/** One of your votes (GET /me/battles), with both systems named. */
export interface HistoryItem {
	id: string;
	votedAt: string;
	experiment: string;
	task: string;
	brief: string;
	briefTitle: string;
	choice: 'a' | 'b' | 'tie' | 'both_bad';
	adherence: string | null;
	unlistenable: string | null;
	/** What made the difference: the vote's reason tags. */
	reasons: string[];
	/** An AI judge's written reasoning, in its public list only. */
	comment?: string;
	a: Reveal['a'];
	b: Reveal['b'];
}

/** An app (ChatGPT, …) connected through OAuth to vote via MCP, as me or as an AI judge I connected. */
export interface Connection {
	id: string;
	app: string;
	account: string;
	kind: 'person' | 'service';
	createdAt: string;
	lastUsedAt: string | null;
}

/** An account the consent page offers: yourself, or (for editors) an AI judge. */
export interface OAuthAccount {
	id: string;
	username: string;
	kind: 'person' | 'service';
	note?: string;
}

// ── Capabilities and model profiles ───────────────────────────

export type Support = 'yes' | 'partial' | 'no' | 'planned';
export type Evidence = 'maker' | 'mib' | 'community';
export type Access = 'web' | 'desktop' | 'mobile' | 'plugin' | 'api' | 'mcp' | 'weights' | 'source';

/** A declared feature: a bare status, or one with its note, source and evidence. */
export type FeatureClaim = Support | { status: Support; note?: string; source?: string; evidence?: Evidence; via?: string[] };
export type SpecValue = string | number | string[];
export type SpecClaim = SpecValue | { value: SpecValue; note?: string; source?: string; evidence?: Evidence };

export interface Rights {
	commercial?: 'yes' | 'paid-plans' | 'no' | 'unknown';
	ownership?: string;
	note?: string;
	source?: string;
	as_of?: string;
}
export interface Pricing {
	free?: boolean;
	summary?: string;
	source?: string;
	as_of: string;
}

export interface CapabilityGroup {
	id: string;
	label: string;
}
export interface Capability {
	id: string;
	kind: 'feature' | 'spec';
	group: string;
	label: string;
	definition: string;
	families: string[];
	type?: 'duration' | 'text' | 'number' | 'list';
	unit?: string;
}
export interface CapabilityRegistry {
	groups: CapabilityGroup[];
	features: Capability[];
	specs: Capability[];
}

export interface Verification {
	feature: string;
	system: string;
	experiment: string;
	task: string;
	familySlug: string;
	outputs: number;
}
export interface Observation {
	system: string;
	outputs: number;
	minS: number;
	medianS: number;
	maxS: number;
	lossless: number;
	lossy: string[];
	sampleRates: number[];
	channels: number[];
	lufs: number | null;
	requested: boolean;
	/** Technical checks: takes checked, the thresholds' version, and how many takes each check flagged. */
	checked: number;
	checksVersion?: number;
	flags: Record<string, number>;
}
export interface Opponent {
	id: string;
	name: string;
	model: boolean;
	logo: string | null;
	wins: number;
	losses: number;
	ties: number;
}
export interface Relation {
	type: 'succeeds' | 'succeeded-by' | 'based-on' | 'basis-for' | 'uses' | 'used-by' | 'alternative-to';
	id: string;
	name: string;
	vendorName: string;
	logo: string | null;
	note: string | null;
}
export type InterestStatus = 'using' | 'tried' | 'want';
export interface Community {
	using: number;
	tried: number;
	want: number;
	requests: number;
	mine: { status: InterestStatus | null; request: boolean } | null;
}
export interface ModelProfile {
	verified: Verification[];
	observed: Observation[];
	headToHead: Opponent[];
	relations: Relation[];
	community: Community;
}

/** A feature claim as { status, … }. */
export function featureClaim(c: FeatureClaim | undefined): { status: Support; note?: string; source?: string; evidence?: Evidence } | null {
	if (c == null) return null;
	return typeof c === 'string' ? { status: c } : c;
}
export function specClaim(c: SpecClaim | undefined): { value: SpecValue; note?: string; source?: string; evidence?: Evidence } | null {
	if (c == null) return null;
	return typeof c === 'object' && !Array.isArray(c) ? c : { value: c };
}
/** A spec value in words: 600 s as "10 min", 48000 Hz as "48 kHz". */
export function specText(cap: Capability | undefined, v: SpecValue): string {
	if (Array.isArray(v)) return v.join(', ');
	if (typeof v === 'number' && cap?.type === 'duration') return durationText(v);
	if (typeof v === 'number' && cap?.unit === 'Hz') return v >= 1000 ? `${+(v / 1000).toFixed(1)} kHz` : `${v} Hz`;
	return String(v) + (cap?.unit && typeof v === 'number' ? ` ${cap.unit}` : '');
}
export function durationText(s: number): string {
	s = Math.round(s);
	if (s < 60) return `${s} s`;
	const m = Math.floor(s / 60);
	const r = s % 60;
	return r ? `${m}:${String(r).padStart(2, '0')}` : `${m} min`;
}

export const SUPPORT_LABEL: Record<Support, string> = { yes: 'Yes', partial: 'Partly', no: 'No', planned: 'Planned' };
export const ACCESS_LABEL: Record<Access, string> = {
	web: 'Web app',
	desktop: 'Desktop app',
	mobile: 'Mobile app',
	plugin: 'Plugin',
	api: 'API',
	mcp: 'MCP server',
	weights: 'Open weights',
	source: 'Source code'
};
/** Plain words for a licence answer, with a mark so the answer never rests on colour alone. */
export const TERM_LABEL: Record<TermAnswer, { mark: string; text: string }> = {
	yes: { mark: '✓', text: 'Allowed' },
	conditions: { mark: '✓', text: 'With conditions' },
	ask: { mark: '!', text: 'Needs a separate licence' },
	no: { mark: '✕', text: 'Not allowed' },
	unclear: { mark: '?', text: 'Unclear' }
};
export const LICENCE_KIND: Record<ModelTerms['licence']['kind'], string> = {
	permissive: 'Permissive',
	'non-commercial': 'Non-commercial',
	custom: 'Maker’s own licence'
};

export const STATUS_LABEL: Record<CatalogStatus, string> = {
	available: 'Available',
	preview: 'Preview',
	announced: 'Announced',
	research: 'Research only',
	discontinued: 'Discontinued'
};

/** Music Intelligence's own evidence by feature: the tasks whose outputs used it, plus what the received audio showed. */
export function mibEvidence(p: ModelProfile): Map<string, string[]> {
	const out = new Map<string, string[]>();
	const add = (f: string, why: string) => out.set(f, [...new Set([...(out.get(f) ?? []), why])]);
	for (const v of p.verified) add(v.feature, v.task);
	if (p.observed.some((o) => o.channels.includes(2))) add('stereo', 'the audio Music Intelligence received');
	if (p.observed.some((o) => o.lossless > 0)) add('lossless', 'the audio Music Intelligence received');
	return out;
}

/** A feature as a profile shows it: the declared status (or yes, when Music Intelligence saw it used) and where that comes from; null when unknown. */
export function featureState(
	features: Record<string, FeatureClaim> | undefined,
	mib: Map<string, string[]>,
	id: string
): { status: Support; evidence: Evidence; note?: string; source?: string; mib?: string[] } | null {
	const claim = featureClaim(features?.[id]);
	const ver = mib.get(id);
	if (!claim && !ver) return null;
	const status = claim?.status ?? 'yes';
	return { status, evidence: ver && status !== 'no' ? 'mib' : (claim?.evidence ?? 'maker'), note: claim?.note, source: claim?.source, mib: ver };
}

/** A model family's address part: "Suno v6" → "suno-v6". */
export const seriesSlug = (name: string) =>
	name
		.toLowerCase()
		.replace(/[^a-z0-9]+/g, '-')
		.replace(/^-|-$/g, '');
/** A model family's page. */
export const seriesHref = (name: string) => `/model-families/${seriesSlug(name)}`;

/** Where people can use music AI models (GET /services): a maker's own service, a platform, an aggregator, an app or a local runtime. */
export type ServiceKind = 'official' | 'platform' | 'aggregator' | 'app' | 'local' | 'hybrid' | 'installed' | 'device';
export type ServiceAccess = 'web' | 'desktop' | 'mobile' | 'plugin' | 'api' | 'mcp' | 'cli' | 'local';
export interface OfferMeta {
	/** What the service calls it: its model id or endpoint. */
	name?: string;
	url?: string;
	access?: ServiceAccess[];
	/** documented (default): its docs name this model and version; advertised: claimed, not matched exactly; removed: no longer offered. */
	status?: 'documented' | 'advertised' | 'removed';
	official?: boolean;
	/** As the service states it: the amount for one unit. */
	price?: OfferPrice;
	note?: string;
	source: string;
}
export interface ServiceOffer {
	service: string;
	model: string;
	modelName: string;
	vendor: string;
	vendorName: string;
	weights: string;
	series: string | null;
	capabilities: string[];
	logo: string | null;
	meta: OfferMeta;
	/** Music Intelligence's systems that generate this model through this service. */
	testedBy: string[];
}
export interface Service {
	id: string;
	name: string;
	logo: string | null;
	meta: {
		url: string;
		vendor?: string;
		kinds: ServiceKind[];
		/** For local and hybrid software: studio, engine, workflow or utility. */
		app_type?: AppType;
		/** Services whose engine it runs models through. */
		built_on?: string[];
		/** For plugins: the formats the maker states. */
		plugin_formats?: PluginFormat[];
		/** For hardware: what it is and what its trained models do. */
		device?: Device;
		/** For hardware: its apps in the catalog (both ways, with names, in Service.related). */
		related?: string[];
		description: string;
		access?: ServiceAccess[];
		pricing?: { model?: string; free?: boolean; summary?: string; source: string; as_of: string };
		links?: { label: string; url: string; type?: string }[];
		authors?: { name: string; url?: string; role?: string }[];
		licence?: string;
		platforms?: ('windows' | 'macos' | 'linux')[];
		backends?: ('cuda' | 'rocm' | 'metal' | 'mlx' | 'vulkan' | 'sycl' | 'webgpu' | 'cpu')[];
		requirements?: string;
		install?: string;
		release?: { version: string; date?: string; url: string; prerelease?: boolean };
		/** Files in /screenshots/<id>/; the featured one shows on the Apps page. */
		screenshots?: { file: string; caption: string; source: string; featured?: boolean }[];
		/** On YouTube; each cover is a file beside the screenshots. */
		videos?: ServiceVideo[];
		note?: string;
		verified: string;
	};
	offers: ServiceOffer[];
	/** The same product in another form (GET /services/{id} only): a device's apps, an app's devices. */
	related?: { id: string; name: string; kinds: ServiceKind[]; logo: string | null }[];
}
export type PluginFormat = 'vst2' | 'vst3' | 'au' | 'aax' | 'clap' | 'lv2' | 'ara';
export const PLUGIN_FORMAT: Record<PluginFormat, string> = { vst2: 'VST2', vst3: 'VST3', au: 'AU', aax: 'AAX', clap: 'CLAP', lv2: 'LV2', ara: 'ARA' };
export type DeviceType = 'instrument' | 'sampler' | 'effects' | 'dj' | 'controller' | 'other';
export type DeviceStatus = 'shipping' | 'pre-order' | 'prototype' | 'diy' | 'discontinued';
export type DeviceRuns = 'device' | 'companion' | 'cloud';
/** A piece of music hardware with trained models in it (packages/schemas/service.json, device). */
export interface Device {
	type: DeviceType;
	status: DeviceStatus;
	/** What its trained models do. */
	ai: string;
	/** Where that is documented. */
	source: string;
	runs?: DeviceRuns[];
	runs_note?: string;
	engine?: string;
	own_models?: boolean;
	own_models_note?: string;
	models?: string[];
	released?: string;
	processor?: string;
	connections?: string;
	price?: { amount: number; currency: 'USD' | 'EUR' | 'GBP'; note?: string; source: string; as_of: string };
	/** Other facts, each with its source. */
	specs?: { label: string; value: string; source: string; says?: string }[];
	/** Where each fact above comes from, by field. */
	evidence?: Partial<Record<DeviceFact, { source: string; says?: string }>>;
}
export type DeviceFact = 'status' | 'runs' | 'engine' | 'own_models' | 'models' | 'released' | 'processor' | 'connections';

/** A YouTube video of a service, app or device. */
export interface ServiceVideo {
	url: string;
	title: string;
	by?: string;
	date?: string;
	seconds?: number;
	vertical?: boolean;
	poster: string;
}
export const DEVICE_TYPE: Record<DeviceType, { label: string; plural: string; lede: string; /** For the site search. */ words: string }> = {
	instrument: { label: 'Synth or instrument', plural: 'Synths & instruments', lede: 'Keyboards, synthesizers and other instruments whose sound comes from a trained model.', words: 'synth synthesizer instrument keyboard' },
	sampler: { label: 'Sampler or groovebox', plural: 'Samplers & grooveboxes', lede: 'Gear that generates samples, or takes recordings apart, as you build a beat.', words: 'sampler groovebox drum machine beats' },
	effects: { label: 'Effects or amp', plural: 'Effects & amps', lede: 'Pedals and processors that capture real amps, reshape a sound or build effects from words.', words: 'guitar bass pedal effects fx amp modeller' },
	dj: { label: 'DJ gear', plural: 'DJ gear', lede: 'Decks and controllers that separate tracks into stems themselves.', words: 'dj controller deck mixer stems' },
	controller: { label: 'Controller', plural: 'Controllers', lede: 'Gear that learns to turn your movement or playing into control of other sounds.', words: 'controller midi gestures' },
	other: { label: 'Other', plural: 'Other', lede: 'Music gear that fits none of these.', words: '' }
};
export const DEVICE_STATUS: Record<DeviceStatus, { label: string; tip: string }> = {
	shipping: { label: 'On sale', tip: 'You can buy it now' },
	'pre-order': { label: 'Pre-order', tip: 'Announced or crowdfunded, not delivered yet' },
	prototype: { label: 'Prototype', tip: 'Shown, but not for sale' },
	diy: { label: 'DIY', tip: 'Plans and code to build it yourself' },
	discontinued: { label: 'Discontinued', tip: 'No longer made' }
};
export const DEVICE_RUNS: Record<DeviceRuns, { label: string; tip: string }> = {
	device: { label: 'On the device', tip: 'Its trained models run on the hardware itself' },
	companion: { label: 'On a phone or computer', tip: 'Its trained models run on a phone or computer connected to it' },
	cloud: { label: 'In the cloud', tip: 'Its trained models run on a server' }
};
/** Where a device's AI runs, in words. */
export const deviceRuns = (d: Device) => d.runs?.map((r, i) => (i ? DEVICE_RUNS[r].label.toLowerCase() : DEVICE_RUNS[r].label)).join(' and ') ?? 'Not stated';
/** A device's price, as its source states it: "$299", "€1,499". */
export const devicePrice = (p: NonNullable<Device['price']>) =>
	new Intl.NumberFormat('en', { style: 'currency', currency: p.currency, currencyDisplay: 'narrowSymbol', minimumFractionDigits: Number.isInteger(p.amount) ? 0 : 2 }).format(p.amount);
/** A date known to the day, the month or the year ("2024", "July 2024", "11 July 2024"). */
export const partialDate = (d: string) =>
	d.length === 4 ? d : new Date(`${d.length === 7 ? `${d}-01` : d}T00:00:00Z`).toLocaleDateString('en-GB', { day: d.length === 7 ? undefined : 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' });
/** Hardware joins the menus, the sitemap and search once it lists this many devices. */
export const HARDWARE_MIN = 10;
export const hardwareListed = (n: number | undefined) => (n ?? 0) >= HARDWARE_MIN;
export interface OfferPrice {
	amount: number;
	currency: 'USD' | 'credits';
	per: 'song' | 'generation' | 'run' | 'minute' | 'second' | '30-seconds';
	approx?: boolean;
	note?: string;
}
const PER_SHORT: Record<OfferPrice['per'], string> = { song: 'song', generation: 'gen', run: 'run', minute: 'min', second: 's', '30-seconds': '30 s' };
const PER_LONG: Record<OfferPrice['per'], string> = { song: 'song', generation: 'generation', run: 'run', minute: 'minute of output', second: 'second of output', '30-seconds': '30 s of output' };
const amount = (p: OfferPrice) => (p.currency === 'USD' ? `$${p.amount}` : `${p.amount} credits`);
/** A price in a few characters, for grids: "$0.08 / gen", "≈$0.04 / run", "105 credits / song". */
export const priceShort = (p: OfferPrice) => `${p.approx ? '≈' : ''}${amount(p)} / ${PER_SHORT[p.per]}`;
/** A price in words: "$0.08 per generation", "about $0.04 per run". */
export const priceText = (p: OfferPrice) => `${p.approx ? 'about ' : ''}${amount(p)} per ${PER_LONG[p.per]}`;
/** One service offering a model, on the model's page. */
export interface ModelService {
	id: string;
	name: string;
	kinds: ServiceKind[];
	logo: string | null;
	offer: OfferMeta;
	access: ServiceAccess[];
	testedBy: string[];
	/** Free software: no price to record. */
	free: boolean;
}
/** How sure Music Intelligence is that a service runs a model, strongest first. */
export type OfferLevel = 'tested' | 'documented' | 'advertised' | 'removed';
export const offerLevel = (meta: OfferMeta, testedBy: string[] = []): OfferLevel =>
	meta.status === 'removed' ? 'removed' : testedBy.length ? 'tested' : (meta.status ?? 'documented');
export const OFFER_LEVEL: Record<OfferLevel, { label: string; tip: string }> = {
	tested: { label: 'Tested', tip: 'Music Intelligence generates this model through this service for its benchmarks' },
	documented: { label: 'Documented', tip: 'The service’s docs or model list name this exact model and version' },
	advertised: { label: 'Advertised', tip: 'The service claims it, but gives no version Music Intelligence can match, or how it reaches the model is unclear' },
	removed: { label: 'Removed', tip: 'No longer offered' }
};
export const SERVICE_KIND: Record<ServiceKind, { label: string; /** As a category on Services. */ plural?: string; tip: string }> = {
	official: { label: 'Maker’s own', plural: 'Makers’ own', tip: 'The model maker’s own apps, API or MCP' },
	platform: { label: 'Platform', plural: 'Platforms', tip: 'Hosts and runs models from many makers through one API' },
	aggregator: { label: 'Aggregator', plural: 'Aggregators', tip: 'One app or API in front of several makers’ models' },
	app: { label: 'Creative app', plural: 'Creative apps', tip: 'A creative app built on other makers’ models' },
	local: { label: 'Local', tip: 'Software to run models on your own machine' },
	hybrid: { label: 'Hybrid', tip: 'Software you install whose AI runs in the maker’s cloud' },
	installed: { label: 'Installed app', tip: 'Software you install; its maker doesn’t say whether its AI runs on your machine or in the cloud' },
	device: { label: 'Hardware', tip: 'A physical instrument, pedal or other music hardware with trained models in it' }
};
/** Software you install (local, hybrid with its AI in the cloud, or installed with that unstated): listed under Apps, hardware under Hardware, every other service under Services. */
export const isLocalService = (s: { meta?: { kinds: ServiceKind[] }; kinds?: ServiceKind[] }) => (s.meta?.kinds ?? s.kinds ?? []).some((k) => k === 'local' || k === 'hybrid' || k === 'installed');
export const isDevice = (s: { meta?: { kinds: ServiceKind[] }; kinds?: ServiceKind[] }) => (s.meta?.kinds ?? s.kinds ?? []).includes('device');
export const isOnlineService = (s: { meta?: { kinds: ServiceKind[] }; kinds?: ServiceKind[] }) => !isLocalService(s) && !isDevice(s);
/** A service's page: /hardware/<id> for a device, /apps/<id> for local software, /services/<id> for the rest. */
export const serviceHref = (s: { id: string; meta?: { kinds: ServiceKind[] }; kinds?: ServiceKind[] }) => `${isDevice(s) ? '/hardware' : isLocalService(s) ? '/apps' : '/services'}/${s.id}`;
/** How you use a program on your own machine (local: it runs there, which goes without saying on Apps). */
export const LOCAL_ACCESS: Partial<Record<ServiceAccess, string>> = { desktop: 'Desktop app', plugin: 'DAW plugin', web: 'Web UI', cli: 'Command line', api: 'HTTP API', mobile: 'Mobile' };
export type AppType = 'studio' | 'voice' | 'instrument' | 'effects' | 'engine' | 'workflow' | 'utility';
export const APP_TYPE: Record<AppType, { label: string; plural: string; lede: string }> = {
	studio: { label: 'Studio', plural: 'Studios', lede: 'Apps for making music, with their own interface: write, generate, compare and edit.' },
	voice: { label: 'Singing & voice', plural: 'Singing & voice', lede: 'Singing synthesis from a score and lyrics, and voice conversion that makes a recording sing in another voice.' },
	instrument: { label: 'Instrument or plugin', plural: 'Instruments & plugins', lede: 'Models you play live, and plugins that generate, sample or transcribe inside your DAW.' },
	effects: { label: 'Effect or amp', plural: 'Effects & amps', lede: 'Neural amps and captures, tone transfer and other trained audio effects, mostly as DAW plugins.' },
	engine: { label: 'Engine', plural: 'Engines', lede: 'Backends that load the weights and run the models, from a command line, an API or inside other apps.' },
	workflow: { label: 'Workflow tool', plural: 'Workflow tools', lede: 'Node editors for building your own pipelines out of models and steps.' },
	utility: { label: 'Utility', plural: 'Utilities', lede: 'Tools for one job: separating stems, mastering, or giving an AI agent a sound studio.' }
};
export const PLATFORM_LABEL = { windows: 'Windows', macos: 'macOS', linux: 'Linux' } as const;
export const BACKEND_LABEL = { cuda: 'NVIDIA CUDA', rocm: 'AMD ROCm', metal: 'Apple Metal', mlx: 'Apple MLX', vulkan: 'Vulkan', sycl: 'Intel SYCL', webgpu: 'WebGPU', cpu: 'CPU' } as const;
/** A screenshot's address on the site. */
export const screenshotSrc = (service: string, file: string) => `/screenshots/${service}/${file}`;
/** Widths a small WebP copy of a screenshot comes in: a table row, a tile, a picture on its own. */
export const PREVIEW_WIDTHS = [200, 800, 1280] as const;
/** Its small copy, for galleries and lists; the original is for when it is opened. */
export const previewSrc = (service: string, file: string, width: (typeof PREVIEW_WIDTHS)[number] = 800) => `/previews/${service}/${file}?w=${width}`;
export const SERVICE_ACCESS: Record<ServiceAccess, string> = {
	web: 'Web',
	desktop: 'Desktop',
	mobile: 'Mobile',
	plugin: 'Plugin',
	api: 'API',
	mcp: 'MCP',
	cli: 'CLI',
	local: 'Local'
};

// ── The catalog's editing side (Admin › Catalog, v0.154) ─────────────────────
export type CatalogEntryKind = 'vendor' | 'model' | 'service' | 'dataset' | 'paper' | 'registry';
export const CATALOG_KINDS: Record<CatalogEntryKind, string> = { model: 'Model', vendor: 'Vendor', service: 'Service', dataset: 'Dataset', paper: 'Paper', registry: 'Registry' };
export interface CatalogItem {
	kind: CatalogEntryKind;
	id: string;
	name: string;
	updatedAt: string;
}
export interface CatalogRevision {
	id: number;
	kind: CatalogEntryKind;
	itemId: string;
	name: string;
	action: 'create' | 'update' | 'delete' | 'import';
	by: string | null;
	byName: string | null;
	byKind: string | null;
	source: string;
	note: string;
	changed: string[];
	at: string;
	before?: Record<string, unknown> | null;
	after?: Record<string, unknown> | null;
}
/** One change on the "Latest directory changes" page (GET /catalog/history with no id). */
export interface CatalogChange extends CatalogRevision {
	logo: string | null;
	vendor: string | null;
	kinds?: ServiceKind[] | null;
}
export interface CatalogChanges {
	items: CatalogChange[];
	next: number | null;
	counts: { day: number; week: number; month: number };
}
/** What a changed entry is, as the directory calls it. */
export const changeKind = (c: CatalogChange) =>
	c.kind === 'model' ? 'Model' : c.kind === 'vendor' ? 'Maker' : c.kind === 'dataset' ? 'Dataset' : c.kind === 'paper' ? 'Paper' : !c.kinds ? 'Service' : isDevice({ kinds: c.kinds }) ? 'Hardware' : isLocalService({ kinds: c.kinds }) ? 'App' : 'Service';
/** A changed entry's page; null once it is removed. */
export const changeHref = (c: CatalogChange) =>
	c.action === 'delete' ? null : c.kind === 'service' && c.kinds ? serviceHref({ id: c.itemId, kinds: c.kinds }) : catalogPage(c.kind, c.itemId);
/** Where an entry is shown on the site. */
export function catalogPage(kind: CatalogEntryKind, id: string): string | null {
	if (kind === 'model') return `/models/${id}`;
	if (kind === 'vendor') return `/vendors/${id}`;
	if (kind === 'service') return `/services/${id}`;
	if (kind === 'dataset') return `/datasets/${id}`;
	if (kind === 'paper') return `/papers/${id}`;
	return null;
}
