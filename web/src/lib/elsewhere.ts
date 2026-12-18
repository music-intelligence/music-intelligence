// Benchmarks run by others: what each measures, who runs it and how it is scored.
// Shown on /benchmarks/elsewhere as they report themselves, never merged into
// Music Intelligence's own ratings. Every fact here was read at the source on the
// day in `checked`; what a source does not state is left out, not guessed.

/** Which of our benchmarks a group sits beside (its slug), if any. */
export type ElsewhereGroup = 'songs' | 'understanding' | 'separation' | 'sound';

export const ELSEWHERE_GROUPS: Record<ElsewhereGroup, { title: string; lede: string; ours?: { slug: string; label: string } }> = {
	songs: {
		title: 'Songs: quality and taste',
		lede: 'How good a generated song is, scored by people or by a model trained on their ratings.',
		ours: { slug: 'music-generation', label: 'Music generation' }
	},
	understanding: {
		title: 'Understanding music',
		lede: 'How well models describe, classify and reason about music they hear.',
		ours: { slug: 'understanding', label: 'Music understanding' }
	},
	separation: {
		title: 'Stem separation',
		lede: 'Reference recordings with their stems, for measuring how cleanly a model takes a mix apart.',
		ours: { slug: 'separation', label: 'Stem separation' }
	},
	sound: {
		title: 'Sound generation',
		lede: 'Text-to-audio for sounds in general, beyond music.',
		ours: { slug: 'sound', label: 'Sound generation' }
	}
};

/** How results are reached: by people, by a model that scores, by quiz answers, or by a reference metric. */
export type ScoredBy = 'people' | 'model' | 'quiz' | 'metric';
export const SCORED_BY: Record<ScoredBy, string> = {
	people: 'People’s ratings',
	model: 'Automatic scores',
	quiz: 'Multiple choice',
	metric: 'Reference metrics'
};

/** One row of a published result: a system and its score, as the source gives them. */
export interface ResultRow {
	name: string;
	score: number;
	/** Our catalogue model it is, only when the names match one model exactly. */
	model?: string;
	/** The benchmark's makers' own system. */
	own?: boolean;
	/** Not a contender: a human, random, oracle or baseline reference. */
	ref?: string;
}
/** A published ranking: one metric, one test, with its date and source. */
export interface ResultBoard {
	label: string;
	metric: string;
	/** What the numbers run over, e.g. "1–5" or "%". */
	unit: string;
	lowerIsBetter?: boolean;
	/** When the results are from: YYYY-MM-DD, or an edition name. */
	date: string;
	source: string;
	note?: string;
	rows: ResultRow[];
}

export interface Elsewhere {
	id: string;
	name: string;
	group: ElsewhereGroup;
	by: string;
	/** As precise as the source gives it: YYYY-MM-DD or YYYY. */
	published: string;
	what: string;
	scoredBy: ScoredBy[];
	how: string;
	size: string;
	licence?: string;
	/** Does it rank models, and does its maker rank its own? */
	ranking: 'none' | 'ranks' | 'ranks-own';
	/** Things a reader should weigh, in plain words. */
	flags: string[];
	links: { label: string; url: string }[];
	results?: ResultBoard[];
	checked: string;
}

export const ELSEWHERE: Elsewhere[] = [
	{
		id: 'wildsongbench',
		name: 'WildSongBench',
		group: 'songs',
		by: 'Multimodal Art Projection (m-a-p), the team behind YuE2',
		published: '2026-09-12',
		what: 'Full songs from a style description and lyrics, in Chinese and English, compared across 17 setups of commercial and open models.',
		scoredBy: ['model'],
		how: 'Automatic evaluators only: a SongBench average of seven quality dimensions, SongEval, production quality, text–audio alignment, prompt control and phoneme error rate.',
		size: '192 prompts (94 Chinese, 98 English)',
		ranking: 'ranks-own',
		flags: [
			'Its makers rank their own model, YuE2, which also appears with best-of-8 sampling',
			'Automatic scores, not listeners: the authors say the gaps are descriptive, not statistically significant'
		],
		links: [
			{
				label: 'Dataset and card',
				url: 'https://huggingface.co/datasets/m-a-p/WildSongBench'
			},
			{
				label: 'Results',
				url: 'https://huggingface.co/datasets/m-a-p/WildSongBench/blob/main/benchmark/results.md'
			}
		],
		results: [
			{
				label: 'Full songs',
				metric: 'SongBench average',
				unit: 'score',
				date: '2026-09-12',
				source: 'https://huggingface.co/datasets/m-a-p/WildSongBench/blob/main/benchmark/results.md',
				note: 'An automatic scorer’s average of seven quality dimensions over 192 prompts. Systems used different numbers of tries per prompt.',
				rows: [
					{
						name: 'YuE2 (best of 8)',
						score: 6.9632,
						model: 'm-a-p/yue2',
						own: true
					},
					{ name: 'Mureka 9', score: 6.9377, model: 'mureka/v9' },
					{ name: 'Suno v5', score: 6.8721, model: 'suno/v5' },
					{ name: 'YuE2', score: 6.7316, model: 'm-a-p/yue2', own: true },
					{ name: 'Suno v5.5', score: 6.715, model: 'suno/v5.5' },
					{ name: 'Suno v4.5', score: 6.6995, model: 'suno/v4.5' },
					{ name: 'Suno v6', score: 6.5562, model: 'suno/v6' },
					{ name: 'Suno v6 Wild', score: 6.4195, model: 'suno/v6-wild' },
					{ name: 'LeVo 2', score: 6.3247 },
					{
						name: 'MiniMax Music 2.6',
						score: 6.3222,
						model: 'minimax/music-2.6'
					},
					{ name: 'MiniMax Music 3', score: 6.283, model: 'minimax/music3' },
					{
						name: 'HeartMuLa',
						score: 6.2483,
						model: 'heartmula/heartmula-oss-3b'
					},
					{ name: 'Muse', score: 6.0349, model: 'muse-authors/muse' },
					{ name: 'ACE-Step 1.5', score: 6.0118 },
					{
						name: 'DiffRhythm 2',
						score: 5.2428,
						model: 'aslp-lab/diffrhythm-2'
					},
					{ name: 'YuE 1', score: 4.9165, model: 'm-a-p/yue', own: true },
					{ name: 'SongBloom', score: 4.235, model: 'tencent/songbloom' }
				]
			}
		],
		checked: '2026-12-18'
	},
	{
		id: 'groovascore',
		name: 'GroovaScore',
		group: 'songs',
		by: 'Groova team, Ant Group',
		published: '2026-12-07',
		what: 'The aesthetics of music, about half human-made and half AI-generated, with and without vocals, rated on lyrics, melody, arrangement, singing, mixing and overall quality.',
		scoredBy: ['people'],
		how: 'Three raters per track on a 1–5 scale with written reasons; wide disagreements get a score-blind revision round, then an expert decides. Used to test automatic music evaluators.',
		size: '10,532 tracks, 570 hours',
		ranking: 'none',
		flags: ['Data and code not released yet: the paper says they will be'],
		links: [{ label: 'Paper', url: 'https://arxiv.org/abs/2612.11348' }],
		results: [
			{
				label: 'Songs with vocals',
				metric: 'Expert rating',
				unit: '1\u20135',
				date: '2026-12-10',
				source: 'https://arxiv.org/html/2612.11348v2',
				note: 'Average expert score over 32 songs per system, from the paper’s out-of-domain test set.',
				rows: [
					{ name: 'Suno V5.5', score: 4.3688, model: 'suno/v5.5' },
					{ name: 'Suno V6', score: 3.9281, model: 'suno/v6' },
					{ name: 'Mureka V9.5', score: 3.8906, model: 'mureka/v9.5' },
					{ name: 'Lyria 3.5', score: 3.7125, model: 'google/lyria-3.5' },
					{ name: 'Lyria 3 Pro', score: 3.6906, model: 'google/lyria-3-pro' },
					{ name: 'MiniMax V2.6', score: 3.55, model: 'minimax/music-2.6' },
					{
						name: 'StepAudio 3 Music',
						score: 3.5312,
						model: 'stepfun/stepaudio-3-music'
					},
					{ name: 'MiniMax-Music 3', score: 3.4781, model: 'minimax/music3' },
					{
						name: 'HappyShrimp 1.0',
						score: 3.45,
						model: 'alibaba/happyshrimp-1.0'
					},
					{ name: 'YuE2', score: 3.3531, model: 'm-a-p/yue2' },
					{ name: 'ACE-Step 1.5', score: 2.9469 },
					{ name: 'LeVo', score: 2.5781, model: 'tencent/songgeneration' },
					{
						name: 'DiffRhythm 2',
						score: 2.5156,
						model: 'aslp-lab/diffrhythm-2'
					}
				]
			},
			{
				label: 'Instrumentals',
				metric: 'Expert rating',
				unit: '1\u20135',
				date: '2026-12-10',
				source: 'https://arxiv.org/html/2612.11348v2',
				note: 'Average expert score over 48 tracks per system.',
				rows: [
					{ name: 'Mureka V9.5', score: 4.1693, model: 'mureka/v9.5' },
					{ name: 'Suno V6', score: 3.9219, model: 'suno/v6' },
					{ name: 'Lyria 3 Pro', score: 3.9011, model: 'google/lyria-3-pro' },
					{ name: 'Stable Audio 3', score: 3.0209 },
					{ name: 'MiniMax V2.5', score: 2.9245, model: 'minimax/music-2.5' },
					{ name: 'ACE-Step 1.5', score: 2.4167 }
				]
			}
		],
		checked: '2026-12-18'
	},
	{
		id: 'songeval',
		name: 'SongEval',
		group: 'songs',
		by: 'ASLP lab, Northwestern Polytechnical University, with others',
		published: '2025-05-16',
		what: 'The aesthetics of full-length generated songs: coherence, memorability, natural vocal phrasing, clarity of structure and overall musicality.',
		scoredBy: ['people'],
		how: 'Four musically trained raters per song on a 1–5 scale, 16 in all. Also ships a model trained on those ratings, which others use as an automatic scorer.',
		size: '2,399 songs, 140 hours',
		ranking: 'none',
		flags: ['Its trained scorer is used inside other benchmarks, WildSongBench among them'],
		links: [
			{ label: 'Paper', url: 'https://arxiv.org/abs/2505.10793' },
			{ label: 'Code', url: 'https://github.com/ASLP-lab/SongEval' },
			{
				label: 'Dataset',
				url: 'https://huggingface.co/datasets/ASLP-lab/SongEval'
			}
		],
		checked: '2026-12-18'
	},
	{
		id: 'muchomusic',
		name: 'MuChoMusic',
		group: 'understanding',
		by: 'Universitat Pompeu Fabra, Queen Mary University of London and Universal Music Group',
		published: '2024-07-26',
		what: 'Music understanding in audio-language models: melody, rhythm, mood, genre, and cultural and functional context.',
		scoredBy: ['quiz'],
		how: 'One right answer and three distractors per question; questions drafted by a model from captions, then checked by people.',
		size: '1,187 questions on 644 tracks',
		licence: 'CC BY-SA 4.0',
		ranking: 'none',
		flags: [],
		links: [
			{ label: 'Project', url: 'https://mulab-mir.github.io/muchomusic/' },
			{ label: 'Paper', url: 'https://arxiv.org/abs/2408.01337' },
			{ label: 'Data', url: 'https://doi.org/10.5281/zenodo.12709974' }
		],
		results: [
			{
				label: 'Music questions',
				metric: 'Accuracy',
				unit: '%',
				date: '2024-08-02',
				source: 'https://arxiv.org/html/2408.01337',
				note: 'Share of 1,187 questions answered right, averaged over three runs with shuffled options.',
				rows: [
					{ name: 'Qwen-Audio', score: 51.4 },
					{ name: 'M2UGen', score: 42.9 },
					{ name: 'SALMONN', score: 41.8 },
					{ name: 'MuLLaMa', score: 32.4 },
					{ name: 'MusiLingo', score: 21.1 },
					{ name: 'Random guessing', score: 25.0, ref: 'random' }
				]
			}
		],
		checked: '2026-12-18'
	},
	{
		id: 'mmau',
		name: 'MMAU',
		group: 'understanding',
		by: 'University of Maryland and Adobe',
		published: '2024',
		what: 'Audio understanding and reasoning across speech, everyday sounds and music, in 27 tasks.',
		scoredBy: ['quiz'],
		how: 'Accuracy on questions with set answer options, written by people.',
		size: '10,000 clips with questions',
		ranking: 'ranks',
		flags: ['Music is one of three domains, not the whole test'],
		links: [
			{
				label: 'Project and leaderboard',
				url: 'https://sakshi113.github.io/mmau_homepage/'
			},
			{ label: 'Paper', url: 'https://arxiv.org/abs/2410.19168' }
		],
		results: [
			{
				label: 'Music questions',
				metric: 'Accuracy on music',
				unit: '%',
				date: 'Leaderboard v05.15.25',
				source: 'https://sakshi113.github.io/mmau_homepage/',
				note: 'The music questions of the test set, from the leaderboard the MMAU team verifies. Its overall ranking, across speech, sound and music, differs.',
				rows: [
					{ name: 'AGIBOT WITA-Omni 1.0', score: 77.23 },
					{ name: 'Audio Flamingo 3', score: 74.47 },
					{ name: 'Audio-Thinker', score: 73.8 },
					{ name: 'Audio Flamingo 2', score: 70.2 },
					{ name: 'MiMo-Audio', score: 69.73 },
					{ name: 'Gemini 2.5 Flash', score: 69.4 },
					{ name: 'Step-Audio-2', score: 68.23 },
					{ name: 'Qwen2.5-Omni', score: 67.33 },
					{ name: 'Step-Audio-2-mini', score: 66.85 },
					{ name: 'Nova 2 Omni', score: 66.37 },
					{ name: 'Kimi-Audio', score: 65.93 },
					{ name: 'Gemini 2.5 Pro', score: 64.77 },
					{ name: 'Phi-4-multimodal', score: 61.97 },
					{ name: 'Audio Reasoner', score: 61.53 },
					{ name: 'Gemini 2.0 Flash', score: 59.3 },
					{ name: 'DeSTA2.5-Audio', score: 57.1 },
					{ name: 'Gemini 2.5 Flash Lite', score: 54.87 },
					{ name: 'GPT-4o Audio', score: 49.93 },
					{ name: 'GPT-4o mini Audio', score: 35.97 }
				]
			}
		],
		checked: '2026-12-18'
	},
	{
		id: 'mmau-pro',
		name: 'MMAU-Pro',
		group: 'understanding',
		by: 'University of Maryland',
		published: '2025',
		what: 'A harder successor to MMAU: long recordings up to 10 minutes, several clips at once, spatial audio and open-ended answers, across speech, sound and music.',
		scoredBy: ['quiz'],
		how: 'Average accuracy across its tasks, beside human and random baselines.',
		size: '5,305 questions, 1,618 on music',
		ranking: 'ranks',
		flags: ['Music is one of three domains, not the whole test'],
		links: [
			{
				label: 'Project and leaderboard',
				url: 'https://sonalkum.github.io/mmau-pro/'
			},
			{ label: 'Paper', url: 'https://arxiv.org/abs/2508.13992' },
			{
				label: 'Dataset',
				url: 'https://huggingface.co/datasets/gamma-lab-umd/MMAU-Pro'
			}
		],
		results: [
			{
				label: 'Music questions',
				metric: 'Accuracy on music',
				unit: '%',
				date: '2025-08-19',
				source: 'https://arxiv.org/html/2508.13992',
				note: 'The 1,618 music questions, from the paper’s main table: the top 15 models of 22.',
				rows: [
					{ name: 'Gemini 2.5 Flash', score: 64.9 },
					{ name: 'GPT-4o Audio', score: 63.1 },
					{ name: 'Audio Flamingo 3', score: 61.7 },
					{ name: 'Qwen2.5-Omni 7B', score: 61.5 },
					{ name: 'Qwen2.5-Omni 3B', score: 60.3 },
					{ name: 'GPT-4o mini Audio', score: 59.7 },
					{ name: 'Kimi-Audio', score: 57.6 },
					{ name: 'Gemini 2.0 Flash', score: 56.9 },
					{ name: 'Ming-Lite-Omni 1.5', score: 56.2 },
					{ name: 'Audio Flamingo 2', score: 55.7 },
					{ name: 'Audio-Reasoner', score: 50.1 },
					{ name: 'DeSTA2.5-Audio', score: 48.2 },
					{ name: 'Phi-4-multimodal', score: 47.8 },
					{ name: 'SALMONN 13B', score: 47.2 },
					{ name: 'Gemma 3n E4B', score: 46.4 },
					{ name: 'Human', score: 70.5, ref: 'human' },
					{ name: 'Random choice', score: 26.1, ref: 'random' }
				]
			}
		],
		checked: '2026-12-18'
	},
	{
		id: 'marble',
		name: 'MARBLE',
		group: 'understanding',
		by: 'Ruibin Yuan, Yinghao Ma and others',
		published: '2023',
		what: 'How useful a model’s learned representation of music audio is: tagging, genre, key, emotion and singing technique, on established datasets.',
		scoredBy: ['metric'],
		how: 'A small probe trained on top of each model’s features, scored on each dataset’s own measure.',
		size: 'Six datasets, including MagnaTagATune, GTZAN and GiantSteps',
		ranking: 'none',
		flags: ['Tests what a model has learned about audio, not what it can make or answer'],
		links: [{ label: 'Paper', url: 'https://arxiv.org/abs/2306.10548' }],
		checked: '2026-12-18'
	},
	{
		id: 'musdb18-hq',
		name: 'MUSDB18-HQ',
		group: 'separation',
		by: 'SigSep: Gracenote, Inria, Fraunhofer IDMT and Spotify researchers',
		published: '2019-08-01',
		what: 'The standard test set for separating a mix into vocals, drums, bass and the rest, in uncompressed WAV.',
		scoredBy: ['metric'],
		how: 'Each separated stem against the original, with the BSS Eval tools (signal-to-distortion ratio).',
		size: '150 songs, about 10 hours',
		licence: 'Non-commercial, educational use',
		ranking: 'none',
		flags: ['Four stems only, and widely trained on: results on its test songs can flatter'],
		links: [
			{ label: 'Dataset', url: 'https://sigsep.github.io/datasets/musdb.html' },
			{ label: 'Download', url: 'https://doi.org/10.5281/zenodo.3338373' }
		],
		checked: '2026-12-18'
	},
	{
		id: 'moisesdb',
		name: 'MoisesDB',
		group: 'separation',
		by: 'Moises (Music.AI)',
		published: '2023-07-29',
		what: 'Separation beyond four stems: individual instruments in a two-level hierarchy, across twelve genres.',
		scoredBy: ['metric'],
		how: 'Separated tracks against the originals; the makers publish baselines for 4, 5 and 6 stems.',
		size: '240 tracks from 45 artists',
		licence: 'CC BY-NC-SA 4.0',
		ranking: 'none',
		flags: ['Made by a company that sells stem separation'],
		links: [
			{ label: 'Code', url: 'https://github.com/moises-ai/moises-db' },
			{ label: 'Paper', url: 'https://arxiv.org/abs/2307.15913' }
		],
		results: [
			{
				label: 'Four stems',
				metric: 'Mean SDR, all stems',
				unit: 'dB',
				date: '2023-07-29',
				source: 'https://arxiv.org/html/2307.15913',
				note: 'Signal-to-distortion ratio on 235 tracks; oracles are upper bounds computed from the true stems.',
				rows: [
					{ name: 'HT-Demucs', score: 9.91, model: 'meta/demucs' },
					{ name: 'Spleeter', score: 6.29 },
					{
						name: 'Oracle: multichannel Wiener filter',
						score: 9.08,
						ref: 'oracle'
					},
					{ name: 'Oracle: ideal ratio mask', score: 8.97, ref: 'oracle' },
					{ name: 'Oracle: ideal binary mask', score: 7.14, ref: 'oracle' }
				]
			}
		],
		checked: '2026-12-18'
	},
	{
		id: 'sdx-2023',
		name: 'Sound Demixing Challenge 2023',
		group: 'separation',
		by: 'Sony, with Moises, AudioShake, Meta and others, on AIcrowd',
		published: '2023-08-14',
		what: 'An open contest in separating songs into vocals, drums, bass and the rest, on hidden test songs; one leaderboard for models trained on any data.',
		scoredBy: ['metric', 'people'],
		how: 'Global signal-to-distortion ratio over all test songs, with a separate listening test of the top entries.',
		size: 'Hidden test set (MDXDB21)',
		ranking: 'ranks',
		flags: ['A 2023 contest: today’s separators are not in it'],
		links: [
			{ label: 'Paper', url: 'https://arxiv.org/abs/2308.06979' },
			{
				label: 'Challenge',
				url: 'https://www.aicrowd.com/challenges/sound-demixing-challenge-2023'
			}
		],
		results: [
			{
				label: 'Any training data',
				metric: 'Mean SDR, all stems',
				unit: 'dB',
				date: '2023-05-08',
				source: 'https://arxiv.org/html/2308.06979v4',
				note: 'The top five teams of the final Standard leaderboard, and the organisers’ baselines.',
				rows: [
					{ name: 'SAMI-ByteDance', score: 9.97 },
					{ name: 'ZFTurbo', score: 9.26 },
					{ name: 'kimberley_jensen', score: 9.18 },
					{ name: 'kuielab', score: 8.97 },
					{ name: 'alina_porechina', score: 8.63 },
					{ name: 'UMX-L', score: 6.52, ref: 'baseline' },
					{ name: 'X-UMX-M', score: 6.3, ref: 'baseline' },
					{ name: 'BSRNN', score: 6.14, ref: 'baseline' }
				]
			}
		],
		checked: '2026-12-18'
	},
	{
		id: 'tta-bench',
		name: 'TTA-Bench',
		group: 'sound',
		by: 'Nankai University and AISHELL',
		published: '2025-09-02',
		what: 'Text-to-audio models on accuracy, efficiency, generalisation, robustness, fairness, bias and toxicity, across 50 kinds of scene.',
		scoredBy: ['people', 'model'],
		how: 'Ratings from experts and general listeners for quality, enjoyment and fit to the text, beside automatic measures such as CLAP score and speed.',
		size: '2,999 prompts, 118,000 ratings',
		ranking: 'ranks',
		flags: ['General sound, not music'],
		links: [
			{ label: 'Paper', url: 'https://arxiv.org/abs/2509.02398' },
			{ label: 'Project', url: 'https://nku-hlt.github.io/tta-bench/' },
			{
				label: 'Dataset',
				url: 'https://huggingface.co/datasets/Hui519/TTA-Bench'
			},
			{ label: 'Tools', url: 'https://github.com/lcc-404/TTA-Bench-tools' }
		],
		results: [
			{
				label: 'Sound quality',
				metric: 'Expert rating of production quality',
				unit: '1\u201310',
				date: '2025-09-02',
				source: 'https://arxiv.org/html/2509.02398',
				note: 'Experts’ average on the accuracy prompts. The crowd’s ratings, also published, order them differently.',
				rows: [
					{ name: 'AudioLDM 2', score: 6.84, model: 'surrey/audioldm-2' },
					{ name: 'Auffusion', score: 6.76 },
					{ name: 'Make-An-Audio 2', score: 6.63 },
					{ name: 'Tango 2', score: 6.63, model: 'declare-lab/tango-2' },
					{ name: 'Tango', score: 6.49 },
					{ name: 'Make-An-Audio', score: 5.77 },
					{
						name: 'Stable Audio Open',
						score: 4.91,
						model: 'stability/stable-audio-open-1.0'
					},
					{ name: 'AudioGen', score: 4.35, model: 'meta/audiogen' },
					{ name: 'MAGNeT', score: 4.3 },
					{ name: 'AudioLDM', score: 3.44 }
				]
			},
			{
				label: 'Fit to the text',
				metric: 'Expert rating of text alignment',
				unit: '1\u201310',
				date: '2025-09-02',
				source: 'https://arxiv.org/html/2509.02398',
				rows: [
					{ name: 'Auffusion', score: 7.59 },
					{ name: 'Tango 2', score: 7.59, model: 'declare-lab/tango-2' },
					{ name: 'AudioLDM 2', score: 7.51, model: 'surrey/audioldm-2' },
					{ name: 'Make-An-Audio 2', score: 7.4 },
					{ name: 'Make-An-Audio', score: 6.83 },
					{ name: 'Tango', score: 6.81 },
					{
						name: 'Stable Audio Open',
						score: 5.99,
						model: 'stability/stable-audio-open-1.0'
					},
					{ name: 'MAGNeT', score: 5.7 },
					{ name: 'AudioGen', score: 5.4, model: 'meta/audiogen' },
					{ name: 'AudioLDM', score: 4.51 }
				]
			}
		],
		checked: '2026-12-18'
	}
];

/** A board's contenders in its own order (best first), each with its rank; references keep their place, unranked. */
export function ranked(board: ResultBoard) {
	const dir = board.lowerIsBetter ? 1 : -1;
	const sorted = [...board.rows].sort((a, b) => dir * (a.score - b.score));
	let n = 0;
	return sorted.map((row) => ({ row, rank: row.ref ? null : ++n }));
}

/** Every published result that includes this catalogue model, with where it placed. */
export function resultsFor(model: string) {
	const out: { entry: Elsewhere; board: ResultBoard; row: ResultRow; rank: number; of: number }[] = [];
	for (const entry of ELSEWHERE)
		for (const board of entry.results ?? []) {
			const list = ranked(board);
			const of = list.filter((r) => r.rank != null).length;
			// A model listed twice (say, plain and best-of-8) shows at its plain entry, else its best.
			const mine = list.filter((r) => r.row.model === model);
			const pick = mine.find((r) => !/best of/i.test(r.row.name)) ?? mine[0];
			if (pick?.rank != null) out.push({ entry, board, row: pick.row, rank: pick.rank, of });
		}
	return out;
}

export const fmtDate = (d: string) =>
	/^\d{4}-\d{2}-\d{2}$/.test(d) ? new Date(d + 'T00:00:00Z').toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' }) : d;
