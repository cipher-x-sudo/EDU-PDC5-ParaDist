<script lang="ts">
	import type { Worker } from '$lib/types';
	export let workers: Worker[];
	function rate(value: number) {
		for (const [divisor, unit] of [
			[1e9, 'GH/s'],
			[1e6, 'MH/s'],
			[1e3, 'KH/s']
		] as const)
			if (value >= divisor) return (value / divisor).toFixed(2) + ' ' + unit;
		return value + ' H/s';
	}
	function age(seconds: number) {
		if (seconds < 60) return seconds + 's ago';
		if (seconds < 3600) return Math.floor(seconds / 60) + 'm ago';
		if (seconds < 86400) return Math.floor(seconds / 3600) + 'h ago';
		return Math.floor(seconds / 86400) + 'd ago';
	}
</script>

<div class="table-scroll">
	<table>
		<thead><tr><th>Worker ID</th><th>Hash rate</th><th>Last seen</th><th>Status</th></tr></thead>
		<tbody
			>{#each workers as worker (worker.id)}
				{@const seconds = Math.max(
					0,
					Math.floor((Date.now() - Date.parse(worker.last_seen)) / 1000)
				)}
				<tr
					><td
						><a class="table-link mono" href={'/workers/' + encodeURIComponent(worker.id)}
							>{worker.id}</a
						></td
					>
					<td>{rate(worker.hash_rate)}</td><td>{age(seconds)}</td>
					<td
						><span class="badge" data-state={seconds < 30 ? 'active' : 'inactive'}
							>{seconds < 30 ? 'Active' : 'Inactive'}</span
						></td
					></tr
				>
			{/each}</tbody
		>
	</table>
</div>
