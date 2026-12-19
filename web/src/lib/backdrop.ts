/** Gives an image's tile the picture's own backdrop colour, so a whole picture (object-fit:
 *  contain) fills a tile of another shape without bars. Only for a plain backdrop: the four
 *  corners are opaque and alike. Anything else keeps the tile's colour. For `{@attach backdrop}`. */
export function backdrop(img: HTMLImageElement) {
	const tile = img.parentElement;
	if (!tile) return;
	const match = () => {
		tile.style.removeProperty('background-color');
		const n = 32;
		const ctx = Object.assign(document.createElement('canvas'), { width: n, height: n }).getContext('2d', { willReadFrequently: true });
		if (!ctx || !img.naturalWidth) return;
		try {
			ctx.drawImage(img, 0, 0, n, n);
			const corners = [[0, 0], [n - 1, 0], [0, n - 1], [n - 1, n - 1]].map(([x, y]) => [...ctx.getImageData(x, y, 1, 1).data]);
			if (corners.some((c) => c[3] < 250)) return;
			const spread = Math.max(...[0, 1, 2].map((i) => Math.max(...corners.map((c) => c[i])) - Math.min(...corners.map((c) => c[i]))));
			if (spread > 24) return;
			tile.style.backgroundColor = `rgb(${[0, 1, 2].map((i) => Math.round(corners.reduce((a, c) => a + c[i], 0) / 4)).join(' ')})`;
		} catch {
			// An image from elsewhere can't be read: keep the tile's colour.
		}
	};
	if (img.complete) match();
	img.addEventListener('load', match);
	return () => img.removeEventListener('load', match);
}
