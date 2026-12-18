/** The Legato mark's last note beats out the name, then flies home. */
export function playLogo(event: PointerEvent | FocusEvent) {
	const link = event.currentTarget as HTMLAnchorElement;
	if (event.type === 'focus' && !link.matches(':focus-visible')) return;
	if (matchMedia('(prefers-reduced-motion: reduce)').matches) return;

	const logo = link.querySelector('svg')!;
	if (logo.getAnimations({ subtree: true }).length) return;
	const note = logo.querySelector('circle')!;
	const wave = logo.querySelector('path')!;

	// Measure once in the logo's SVG units so the hops follow the actual type.
	const box = logo.getBoundingClientRect();
	const unit = logo.viewBox.baseVal.width / box.width;
	const beats = [...link.querySelectorAll<HTMLElement>('.beat')].filter((el) => el.offsetWidth);
	const origin = note.cx.baseVal.value;
	const stops = beats.map((el) => {
		const rect = el.getBoundingClientRect();
		return (rect.left + rect.width / 2 - box.left) * unit - origin;
	});
	// With the name hidden, play the two crests of the mark instead.
	if (!stops.length) stops.push(61 - origin, 27 - origin);

	const beat = 190;
	const lastBeat = stops.length * beat;
	const duration = lastBeat + (beats.length ? 340 : 230);
	const flight: Keyframe[] = [];
	let x = 0;
	let y = 0;
	for (const [i, target] of [...stops, 0].entries()) {
		const returning = i === stops.length;
		const endY = returning ? 0 : beats.length ? -5 : -21;
		const height = returning && beats.length ? 68 : 40;
		// Sample a parabola per hop. The return takes a longer, higher arc.
		for (let step = i === 0 ? 0 : 1; step <= 12; step++) {
			const t = step / 12;
			const dx = x + (target - x) * t;
			const dy = y + (endY - y) * t - height * 4 * t * (1 - t);
			const time = i * beat + t * (returning ? duration - lastBeat : beat);
			const scale = 1 + 0.45 * Math.min(1, time / 90, (duration - time) / 90);
			flight.push({ offset: time / duration, transform: `translate(${dx}px, ${dy}px) scale(${scale})` });
		}
		x = target;
		y = endY;
	}
	note.animate(flight, duration);
	// A short, tapered trail catches up with the note as it settles.
	for (const n of [1, 2]) {
		const echo = note.cloneNode() as SVGCircleElement;
		echo.setAttribute('r', String(note.r.baseVal.value - n * 2));
		echo.setAttribute('opacity', String(0.6 - n * 0.2));
		note.before(echo);
		const tail = echo.animate(flight, { duration, delay: n * 22 });
		tail.onfinish = tail.oncancel = () => echo.remove();
	}

	const spring = [
		{ transform: 'scale(1)', stroke: 'currentColor' },
		{ transform: 'scale(1.12, .68)', stroke: 'var(--signal)', offset: 0.22 },
		{ transform: 'scale(.94, 1.18)', offset: 0.54 },
		{ transform: 'scale(1)', stroke: 'currentColor' }
	];
	wave.animate(spring, { duration: 300, easing: 'ease-out' });
	wave.animate(spring, { delay: duration - 50, duration: 320, easing: 'ease-out' });
	beats.forEach((el, i) => {
		el.animate(
			[
				{ transform: 'translateY(0)', color: 'var(--ink)' },
				{ transform: 'translateY(3px)', color: 'var(--signal)', offset: 0.22 },
				{ transform: 'translateY(-2px)', color: 'var(--signal)', offset: 0.55 },
				{ transform: 'translateY(0)', color: 'var(--ink)' }
			],
			{ delay: (i + 1) * beat - 16, duration: 410, easing: 'ease-out' }
		);
	});
}
