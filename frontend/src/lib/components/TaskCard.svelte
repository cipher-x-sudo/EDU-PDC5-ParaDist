<script lang="ts">
	import type { Task } from '$lib/types';
	export let task: Task;
	$: percent = task.total_chunks ? (task.completed_chunks * 100) / task.total_chunks : 0;
</script>

<a class="task-row" href={'/tasks/' + encodeURIComponent(task.id)}>
	<div class="row-line">
		<span class="mono task-id" title={task.id}>{task.id.slice(0, 8)}</span>
		<span class="badge" data-state={task.found ? 'found' : task.status}>{task.status}</span>
	</div>
	<div class="row-meta">
		<span class="capitalize">{task.mode}</span><span
			>{task.completed_chunks} / {task.total_chunks} chunks</span
		><strong>{percent.toFixed(1)}%</strong>
	</div>
	<progress max="100" value={percent} aria-label="Task progress"></progress>
	{#if task.found}<small class="success-text">Hash found</small>{/if}
</a>
