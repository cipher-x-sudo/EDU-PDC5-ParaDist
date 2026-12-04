<script lang="ts">
	import { onMount } from 'svelte';
	let canvas: HTMLCanvasElement;

	onMount(() => {
		const ctx = canvas.getContext('2d');
		if (!ctx) return;
		const g = ctx;
		const scale = Math.min(window.devicePixelRatio || 1, 2);
		canvas.width = 600 * scale;
		canvas.height = 248 * scale;
		g.scale(scale, scale);
		type Point = [number, number];
		const project = (x: number, y: number, z = 0): Point => [340 + x - y, 173 + (x + y) * 0.43 - z];

		function line(points: Point[], color: string, width = 1) {
			g.beginPath();
			points.forEach(([x, y], i) => (i ? g.lineTo(x, y) : g.moveTo(x, y)));
			g.strokeStyle = color;
			g.lineWidth = width;
			g.stroke();
		}
		function face(points: Point[], top: string, bottom: string, edge: string) {
			const ys = points.map((p) => p[1]);
			const fill = g.createLinearGradient(0, Math.min(...ys), 0, Math.max(...ys));
			fill.addColorStop(0, top);
			fill.addColorStop(1, bottom);
			g.beginPath();
			points.forEach(([x, y], i) => (i ? g.lineTo(x, y) : g.moveTo(x, y)));
			g.closePath();
			g.fillStyle = fill;
			g.fill();
			g.strokeStyle = edge;
			g.lineWidth = 0.9;
			g.stroke();
		}
		function outline(x: number, y: number, r: number, z: number): Point[] {
			const c = r * 0.18;
			return [
				[-r, -r + c],
				[-r + c, -r],
				[r - c, -r],
				[r, -r + c],
				[r, r - c],
				[r - c, r],
				[-r + c, r],
				[-r, r - c]
			].map(([dx, dy]) => project(x + dx, y + dy, z));
		}
		function plate(x: number, y: number, r: number, z: number, h: number, lit: boolean) {
			const top = outline(x, y, r, z),
				base = outline(x, y, r, z - h);
			for (let i = 3; i < 7; i++) {
				const j = (i + 1) % 8;
				face(
					[top[i], top[j], base[j], base[i]],
					lit ? '#9d84f4' : '#494059',
					lit ? '#6452a6' : '#211d31',
					lit ? '#b29aeb' : '#544b63'
				);
			}
			face(
				top,
				lit ? '#7568aa' : '#343040',
				lit ? '#40365d' : '#191720',
				lit ? '#cbbbe9' : '#776b8b'
			);
			const inset = outline(x, y, r - 4, z + 0.2);
			line([...inset, inset[0]], lit ? '#aa97d0' : '#4c435e', 0.7);
		}

		// A fixed board illustration. The information panels below carry the live values.
		for (let i = -270; i <= 270; i += 18) {
			line([project(i, -290), project(i, 290)], 'rgba(157,139,189,.10)', 0.65);
			line([project(-290, i), project(290, i)], 'rgba(157,139,189,.10)', 0.65);
		}
		for (const side of [-1, 1]) {
			for (let i = -3; i <= 3; i++) {
				const end = 131 + Math.abs(i) * 10;
				const pts = [
					[side * 48, i * 5],
					[side * (67 + Math.abs(i) * 3), i * 5],
					[side * (80 + Math.abs(i) * 3), i * 5 + 13],
					[side * end, i * 5 + 13]
				];
				for (const swap of [false, true]) {
					const track = pts.map(([a, b]) => (swap ? project(b, a, 1) : project(a, b, 1)));
					line(track, i === 0 ? '#ac8ee6' : '#65527e', i === 0 ? 1.4 : 0.8);
					const [x, y] = track[3];
					g.fillStyle = i === 0 ? '#dac3ff' : '#8e77a8';
					g.beginPath();
					g.arc(x, y, i === 0 ? 2.2 : 1.4, 0, 2 * Math.PI);
					g.fill();
				}
			}
		}
		plate(-106, -59, 14, 4, 4, false);
		plate(-106, -59, 10, 8, 4, true);
		plate(71, -112, 18, 5, 5, false);
		plate(71, -112, 13, 10, 4, false);
		const halo = g.createRadialGradient(340, 165, 8, 340, 165, 103);
		halo.addColorStop(0, 'rgba(151,110,239,.52)');
		halo.addColorStop(1, 'rgba(151,110,239,0)');
		g.fillStyle = halo;
		g.fillRect(230, 60, 220, 215);
		plate(0, 0, 65, 9, 8, false);
		plate(0, 0, 56, 19, 6, false);
		plate(0, 0, 51, 34, 7, true);
		plate(0, 0, 51, 47, 8, false);
		plate(0, 0, 51, 59, 6, true);
		plate(0, 0, 51, 70, 10, false);
		plate(0, 0, 44, 75, 4, false);
		// Fine contact pads and the layered ParaDist emblem on the top plate.
		for (let i = -30; i <= 30; i += 5) {
			for (const side of [-1, 1]) {
				line([project(i, side * 38, 75.4), project(i, side * 40, 75.4)], '#71677d', 1.3);
				line([project(side * 38, i, 75.4), project(side * 40, i, 75.4)], '#71677d', 1.3);
			}
		}
		const [x, y] = project(0, 0, 76);
		for (let row = 2; row >= 0; row--) {
			const cy = y + row * 4 - 4;
			const shape: Point[] = [
				[x - 19, cy],
				[x, cy - 9],
				[x + 19, cy],
				[x, cy + 9]
			];
			if (!row) face(shape, '#e3d4ff', '#ad95da', '#e5d8ff');
			else line([shape[0], shape[3], shape[2]], '#bba4e2', 2.4);
		}
		plate(-56, 119, 14, 5, 5, false);
		plate(-56, 119, 9, 9, 4, false);
	});
</script>

<canvas bind:this={canvas} aria-hidden="true" class="cluster-art"></canvas>
