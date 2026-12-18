import type { Experiment, Model } from '#lib/api.ts';

export interface ListeningChoice {
	task: string;
	label: string;
	href: string;
}

export function isListeningTest(e: Experiment) {
	return e.status === 'active' && e.kind === 'pairwise' && e.outputs >= 2 && e.systems.length >= 2;
}

/** Only combine variants in the same live experiment. The server still decides which
 * pairs share a brief and are available to this particular listener. */
export function listeningChoices(experiments: Experiment[], models: Model[] = []): ListeningChoice[] {
	const choices = new Map<string, ListeningChoice>();
	for (const e of experiments) {
		if (!isListeningTest(e)) continue;
		function add(systems: string[], versus: string[] = [], pair?: string) {
			const q = new URLSearchParams({ task: e.taskId, temporary: '1' });
			if (systems.length) q.set('systems', systems.join(','));
			if (versus.length) q.set('versus', versus.join(','));
			const href = '/battle?' + q.toString();
			choices.set(href, { href, task: e.taskId, label: pair ? `${pair} · ${e.task}` : e.task });
		}
		if (!models.length) {
			add([]);
			continue;
		}
		const active = models.map((m) => m.variants.map((v) => v.id).filter((id) => e.systems.includes(id)));
		for (const [i, sides] of active.entries()) {
			if (!sides.length) continue;
			if (models.length === 1) add(sides);
			for (let j = i + 1; j < models.length; j++) {
				if (active[j].length) add(sides, active[j], models.length > 2 ? `${models[i].name} vs ${models[j].name}` : undefined);
			}
		}
	}
	const list = [...choices.values()].sort((a, b) => a.label.localeCompare(b.label));
	// More than one task: "All" first, the default, for battles from any of them.
	const tasks = [...new Set(list.map((c) => c.task))];
	if (tasks.length > 1 && !models.length) {
		const href = '/battle?' + new URLSearchParams({ task: tasks.join(','), temporary: '1' }).toString();
		list.unshift({ href, task: tasks.join(','), label: 'All' });
	}
	return list;
}
