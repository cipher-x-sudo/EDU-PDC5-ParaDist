<script lang="ts">
	import type { Task } from '$lib/types';
	export let tasks: Task[] = [];
	export let available = true;
	$: total = tasks.reduce((sum, t) => sum + t.total_chunks, 0);
	$: done = tasks.reduce((sum, t) => sum + t.completed_chunks, 0);
	$: percent = total ? Math.min(100, (done * 100) / total) : 0;
</script>

<div class="chart-summary">
	<div class="donut" style={'--progress: ' + percent + '%'} aria-hidden="true">
		<strong>{available ? Math.round(percent) + '%' : '—'}</strong>
	</div>
	<div class="chart-key">
		<div>
			<i class="swatch done"></i>Completed chunks<strong
				>{available ? done.toLocaleString() : '—'}</strong
			>
		</div>
		<div>
			<i class="swatch"></i>Remaining chunks<strong
				>{available ? Math.max(0, total - done).toLocaleString() : '—'}</strong
			>
		</div>
	</div>
</div>
{#if available && tasks.length}
	<div class="chart-rows">
		{#each tasks as task (task.id)}
			{@const value = task.total_chunks ? (100 * task.completed_chunks) / task.total_chunks : 0}
			<div
				class="chart-row"
				title={task.id + ' · ' + task.completed_chunks + ' / ' + task.total_chunks + ' chunks'}
			>
				<span class="mono">{task.id.slice(0, 8)}</span>
				<progress max="100" {value} aria-label={'Progress for ' + task.id}></progress>
				<strong>{value.toFixed(1)}%</strong>
			</div>
		{/each}
	</div>
{/if}
