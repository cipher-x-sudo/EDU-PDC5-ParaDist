<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/stores';

	import { getTaskDetail, updateTaskStatus, showNotification } from '$lib/api';
	import Button from '$lib/components/Button.svelte';
	import Card from '$lib/components/Card.svelte';

	/**
	 * Task detail interface matching backend response.
	 */
	interface TaskDetail {
		id: string;
		hash: string;
		hash_type: string;
		mode: string;
		status: string;
		charset?: string;
		min_length?: number;
		max_length?: number;
		wordlist?: string;
		total_chunks: number;
		completed_chunks: number;
		found: boolean;
		plaintext?: string;
		created_at: string;
		started_at?: string;
		finished_at?: string;
	}

	let task: TaskDetail | null = null;
	let loading = true;
	let error = '';
	let updating = false;
	let pollInterval: ReturnType<typeof setInterval> | null = null;

	/**
	 * Loads task details from the API.
	 */
	async function loadTask() {
		if (!$page.params.id) return;

		try {
			error = '';
			const taskId = $page.params.id;
			const loadedTask = await getTaskDetail(taskId);
			task = loadedTask;
			loading = false;
		} catch (err: any) {
			error = err.message || 'Failed to load task details';
			showNotification('error', error);
			loading = false;
		}
	}

	/**
	 * Updates the task status (pause/stop).
	 */
	async function updateStatus(newStatus: string) {
		if (!task) return;

		try {
			updating = true;
			await updateTaskStatus(task.id, newStatus);
			task.status = newStatus;
			showNotification('success', `Task ${newStatus} successfully`);

			if (newStatus === 'cancelled') {
				await loadTask();
			}
		} catch (err: any) {
			showNotification('error', err.message || 'Failed to update task status');
		} finally {
			updating = false;
		}
	}

	/**
	 * Formats a date string for display.
	 */
	function formatDate(dateString: string): string {
		try {
			return new Date(dateString).toLocaleString();
		} catch {
			return dateString;
		}
	}

	/**
	 * Calculates elapsed time for task cracking.
	 */
	function getElapsedTime(): string {
		if (!task) return 'N/A';

		const startTime = task.started_at ? new Date(task.started_at).getTime() : null;
		const endTime = task.finished_at ? new Date(task.finished_at).getTime() : null;
		const now = Date.now();

		if (!startTime) return 'Not started';

		const end = endTime || now;
		const elapsedMs = end - startTime;
		const elapsedSecs = Math.floor(elapsedMs / 1000);
		const elapsedMins = Math.floor(elapsedSecs / 60);
		const elapsedHours = Math.floor(elapsedMins / 60);
		const elapsedDays = Math.floor(elapsedHours / 24);

		if (elapsedDays > 0) {
			return `${elapsedDays}d ${elapsedHours % 24}h ${elapsedMins % 60}m`;
		} else if (elapsedHours > 0) {
			return `${elapsedHours}h ${elapsedMins % 60}m ${elapsedSecs % 60}s`;
		} else if (elapsedMins > 0) {
			return `${elapsedMins}m ${elapsedSecs % 60}s`;
		} else {
			return `${elapsedSecs}s`;
		}
	}

	/**
	 * Calculates progress percentage.
	 */
	$: progress = task
		? task.total_chunks > 0
			? (task.completed_chunks / task.total_chunks) * 100
			: 0
		: 0;

	onMount(() => {
		loadTask();
		pollInterval = setInterval(() => {
			if (!$page.params.id) return;
			loadTask();
		}, 3000);
	});

	onDestroy(() => {
		if (pollInterval) clearInterval(pollInterval);
	});
</script>

{#if loading && !task}<div class="skeleton" aria-label="Loading task"></div>
{:else if error && !task}
	<header class="page-head">
		<a class="back-link" href="/tasks">← Tasks</a>
		<h1>Task details</h1>
	</header>
	<p class="notice error" role="alert">Task details unavailable. {error}</p>
{:else if task}
	<header class="page-head">
		<a class="back-link" href="/tasks">← Tasks</a>
		<div class="detail-heading">
			<div>
				<h1>Task details</h1>
				<p class="mono">{task.id}</p>
			</div>
			<div class="actions">
				{#if task.status === 'running'}<Button
						text="Pause"
						onClick={() => updateStatus('pending')}
						disabled={updating}
						className="secondary"
					/>
				{:else if task.status === 'pending'}<Button
						text="Resume"
						onClick={() => updateStatus('running')}
						disabled={updating}
					/>{/if}
				{#if ['pending', 'running'].includes(task.status)}<Button
						text="Stop"
						onClick={() => updateStatus('cancelled')}
						disabled={updating}
						className="danger"
					/>{/if}
			</div>
		</div>
	</header>
	<div class="detail-grid">
		<Card title="Status & progress" icon="activity">
			<dl class="fields">
				<div>
					<dt>Status</dt>
					<dd>
						<span class="badge" data-state={task.found ? 'found' : task.status}>{task.status}</span>
					</dd>
				</div>
				{#if task.started_at}<div>
						<dt>Elapsed time</dt>
						<dd>{getElapsedTime()}</dd>
					</div>{/if}
			</dl>
			<div class="detail-progress">
				<div class="row-line"><span>Progress</span><strong>{progress.toFixed(1)}%</strong></div>
				<progress value={progress} max="100" aria-label="Task progress"></progress>
				<small>{task.completed_chunks} of {task.total_chunks} chunks completed</small>
			</div>
			{#if task.found}<div class="notice success mt-4">
					<strong>Hash found</strong>
					<p class="mono">{task.plaintext || 'Plaintext unavailable'}</p>
				</div>{/if}
		</Card>
		<Card title="Task configuration" icon="tasks">
			<dl class="fields">
				<div>
					<dt>Hash</dt>
					<dd class="mono">{task.hash}</dd>
				</div>
				<div>
					<dt>Hash type</dt>
					<dd class="uppercase">{task.hash_type}</dd>
				</div>
				<div>
					<dt>Mode</dt>
					<dd class="capitalize">{task.mode}</dd>
				</div>
				<div>
					<dt>Created</dt>
					<dd>{formatDate(task.created_at)}</dd>
				</div>
				{#if task.mode === 'brute'}<div>
						<dt>Character set</dt>
						<dd class="mono">{task.charset}</dd>
					</div>
					<div>
						<dt>Length range</dt>
						<dd>{task.min_length} – {task.max_length}</dd>
					</div>
				{:else if task.mode === 'wordlist'}<div>
						<dt>Wordlist</dt>
						<dd class="mono">{task.wordlist}</dd>
					</div>{/if}
			</dl>
		</Card>
	</div>
{/if}
