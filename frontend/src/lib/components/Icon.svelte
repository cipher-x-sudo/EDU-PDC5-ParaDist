<script lang="ts">
	export let name: string;
	export let size = 20;
	const paths: Record<string, string> = {
		layers: 'M12 2.5 22 8l-10 5.5L2 8l10-5.5ZM2 12l10 5.5L22 12M2 16l10 5.5L22 16',
		dashboard: 'M3 3.5h7v7H3zM14 3.5h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
		tasks:
			'M8 3h11a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1H8a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1ZM4 7v13a1 1 0 0 0 1 1h11M10.5 7h6M10.5 10.5h6M10.5 14h3',
		workers:
			'M4 3.5h16a1 1 0 0 1 1 1v5a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1v-5a1 1 0 0 1 1-1ZM4 14h16a1 1 0 0 1 1 1v5a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1v-5a1 1 0 0 1 1-1ZM7 7h.5M7 17.5h.5M16 7h2M16 17.5h2',
		book: 'M3 4c3-1 6-.6 9 1.5 3-2.1 6-2.5 9-1.5v15c-3-1-6-.6-9 1.5-3-2.1-6-2.5-9-1.5V4ZM12 5.5v15',
		activity: 'M2 12h5l3-8 4 16 3-8h5',
		progress: 'M4 20V5M4 20h17M8 16v-4M13 16V7M18 16v-7',
		plus: 'M12 5v14M5 12h14',
		arrow: 'M4 12h15m-5-5 5 5-5 5',
		upload: 'M12 16V3m-5 5 5-5 5 5M4 16v4a1 1 0 0 0 1 1h14a1 1 0 0 0 1-1v-4',
		network: 'M9 2h6v5H9zM2 17h6v5H2zM16 17h6v5h-6zM12 7v5m-7 5v-5h14v5',
		file: 'M6 3h8l4 4v14H6V3Zm8 0v5h4M9 12h6M9 16h4'
	};
</script>

<svg
	width={size}
	height={size}
	viewBox="0 0 24 24"
	fill="none"
	stroke="currentColor"
	stroke-width="1.65"
	stroke-linecap="round"
	stroke-linejoin="round"
	aria-hidden="true"><path d={paths[name]} /></svg
>
