<script lang="ts">
	import { onMount, onDestroy } from 'svelte';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { getWorkerDetail, removeWorker, showNotification } from '$lib/api';
	import Button from '$lib/components/Button.svelte';
	import Card from '$lib/components/Card.svelte';

	/**
	 * Worker detail interface matching backend response.
	 */
	interface WorkerDetail {
		id: string;
		first_seen: string;
		last_seen: string;
		status: string;
		hash_rate: number;
		current_task?: string;
		assigned_chunks: number;
	}

	let worker: WorkerDetail | null = null;
	let loading = true;
	let error = '';
	let removing = false;
	let pollInterval: ReturnType<typeof setInterval> | null = null;

	/**
	 * Loads worker details from the API.
	 */
	async function loadWorker() {
		if (!$page.params.id) return;

		try {
			error = '';
			const workerId = $page.params.id;
			worker = await getWorkerDetail(workerId);
			loading = false;
		} catch (err: any) {
			error = err.message || 'Failed to load worker details';
			showNotification('error', error);
			loading = false;
		}
	}

	/**
	 * Removes the worker from the system.
	 */
	async function handleRemove() {
		if (!worker) return;

		if (!confirm(`Are you sure you want to remove worker "${worker.id}"?`)) {
			return;
		}

		try {
			removing = true;
			await removeWorker(worker.id);
			showNotification('success', `Worker "${worker.id}" removed successfully`);
			goto('/workers');
		} catch (err: any) {
			showNotification('error', err.message || 'Failed to remove worker');
		} finally {
			removing = false;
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
	 * Formats hash rate for display.
	 */
	function formatHashRate(rate: number): string {
		if (rate >= 1_000_000_000) {
			return `${(rate / 1_000_000_000).toFixed(2)} GH/s`;
		} else if (rate >= 1_000_000) {
			return `${(rate / 1_000_000).toFixed(2)} MH/s`;
		} else if (rate >= 1_000) {
			return `${(rate / 1_000).toFixed(2)} KH/s`;
		}
		return `${rate} H/s`;
	}

	/**
	 * Calculates time since last seen.
	 */
	function timeSince(dateString: string): string {
		try {
			const date = new Date(dateString);
			const now = new Date();
			const diffMs = now.getTime() - date.getTime();
			const diffSecs = Math.floor(diffMs / 1000);
			const diffMins = Math.floor(diffSecs / 60);
			const diffHours = Math.floor(diffMins / 60);
			const diffDays = Math.floor(diffHours / 24);

			if (diffSecs < 60) {
				return `${diffSecs}s ago`;
			} else if (diffMins < 60) {
				return `${diffMins}m ago`;
			} else if (diffHours < 24) {
				return `${diffHours}h ago`;
			} else {
				return `${diffDays}d ago`;
			}
		} catch {
			return 'unknown';
		}
	}

	onMount(() => {
		loadWorker();
		pollInterval = setInterval(() => {
			if (!$page.params.id) return;
			loadWorker();
		}, 3000);
	});

	onDestroy(() => {
		if (pollInterval) clearInterval(pollInterval);
	});
</script>

{#if loading && !worker}<div class="skeleton" aria-label="Loading worker"></div>
{:else if error && !worker}
	<header class="page-head">
		<a class="back-link" href="/workers">← Workers</a>
		<h1>Worker details</h1>
	</header>
	<p class="notice error" role="alert">Worker details unavailable. {error}</p>
{:else if worker}
	<header class="page-head">
		<a class="back-link" href="/workers">← Workers</a>
		<div class="detail-heading">
			<div>
				<h1>Worker details</h1>
				<p class="mono">{worker.id}</p>
			</div>
			<Button text="Remove worker" onClick={handleRemove} disabled={removing} className="danger" />
		</div>
	</header>
	<div class="detail-grid">
		<Card title="Status & performance" icon="workers">
			<dl class="fields">
				<div>
					<dt>Status</dt>
					<dd><span class="badge" data-state={worker.status}>{worker.status}</span></dd>
				</div>
				<div>
					<dt>Hash rate</dt>
					<dd>{formatHashRate(worker.hash_rate)}</dd>
				</div>
				<div>
					<dt>Assigned chunks</dt>
					<dd>{worker.assigned_chunks}</dd>
				</div>
				{#if worker.current_task}<div>
						<dt>Current task</dt>
						<dd>
							<a class="text-link mono" href={'/tasks/' + worker.current_task}
								>{worker.current_task}</a
							>
						</dd>
					</div>{/if}
			</dl>
		</Card>
		<Card title="Timeline" icon="activity"
			><dl class="fields">
				<div>
					<dt>First seen</dt>
					<dd>{formatDate(worker.first_seen)}</dd>
				</div>
				<div>
					<dt>Last seen</dt>
					<dd>{formatDate(worker.last_seen)} <small>({timeSince(worker.last_seen)})</small></dd>
				</div>
			</dl></Card
		>
	</div>
{/if}
