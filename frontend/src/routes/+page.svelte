<script lang="ts">
	import { onMount } from 'svelte';
	import { poll } from '$lib/poll';
	import { getTasks, getWorkers } from '$lib/api';
	import type { Task, Worker } from '$lib/types';
	import Card from '$lib/components/Card.svelte';
	import TaskCard from '$lib/components/TaskCard.svelte';
	import TaskChart from '$lib/components/TaskChart.svelte';
	import WorkerTable from '$lib/components/WorkerTable.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import EmptyState from '$lib/components/EmptyState.svelte';
	import ClusterArt from '$lib/components/ClusterArt.svelte';

	type Feed = 'loading' | 'live' | 'offline';
	let tasks: Task[] = [];
	let workers: Worker[] = [];
	let taskFeed: Feed = 'loading',
		workerFeed: Feed = 'loading';
	$: connecting = taskFeed === 'loading' || workerFeed === 'loading';
	$: connected = taskFeed === 'live' && workerFeed === 'live';
	$: stateLabel = connecting
		? 'Connecting'
		: connected
			? 'Master connected'
			: taskFeed === workerFeed
				? 'Master unavailable'
				: 'Partial connection';
	$: metrics = [
		{
			label: 'Total tasks',
			value: taskFeed === 'live' ? tasks.length : null,
			icon: 'tasks',
			tone: 'lilac'
		},
		{
			label: 'Registered workers',
			value: workerFeed === 'live' ? workers.length : null,
			icon: 'workers',
			tone: 'mint'
		},
		{
			label: 'Running tasks',
			value: taskFeed === 'live' ? tasks.filter((t) => t.status === 'running').length : null,
			icon: 'activity',
			tone: 'amber'
		}
	];

	onMount(() => {
		const stopTasks = poll(
			getTasks,
			3000,
			(value) => {
				tasks = value ?? [];
				taskFeed = 'live';
			},
			() => (taskFeed = 'offline')
		);
		const stopWorkers = poll(
			getWorkers,
			5000,
			(value) => {
				workers = value ?? [];
				workerFeed = 'live';
			},
			() => (workerFeed = 'offline')
		);
		return () => {
			stopTasks();
			stopWorkers();
		};
	});
</script>

<section class="hero">
	<div class="hero-lines" aria-hidden="true"></div>
	<ClusterArt />
	<div class="hero-copy">
		<div class="hero-label"><span class="eyeline"></span>Distributed hash cracker</div>
		<h1>Cluster overview</h1>
		<p>Monitor task progress and worker activity across your cluster.</p>
		<span class="connection" class:online={connected} class:waiting={connecting} role="status"
			><i></i>{stateLabel}</span
		>
	</div>
</section>

<div class="metric-grid">
	{#each metrics as metric}
		<div class="metric {metric.tone}">
			<div>
				<p>{metric.label}</p>
				<strong>{metric.value === null ? '—' : metric.value.toLocaleString()}</strong>
			</div>
			<span class="metric-icon"><Icon name={metric.icon} size={25} /></span>
		</div>
	{/each}
</div>

<div class="overview-grid">
	<Card title="Recent tasks" icon="tasks" className="dashboard-panel">
		<a slot="action" class="panel-link" href="/tasks">View all <Icon name="arrow" size={14} /></a>
		{#if taskFeed === 'loading'}<div class="skeleton"></div>
		{:else if taskFeed === 'offline'}<EmptyState
				icon="tasks"
				title="Task feed unavailable"
				detail="Waiting for the master to reconnect."
			/>
		{:else if !tasks.length}<EmptyState
				icon="tasks"
				title="No tasks yet"
				detail="New tasks will appear here."
				><a class="text-link" href="/tasks/create">Create a task <Icon name="arrow" size={14} /></a
				></EmptyState
			>
		{:else}<div class="task-list">
				{#each tasks.slice(0, 5) as task (task.id)}<TaskCard {task} />{/each}
			</div>{/if}
	</Card>
	<Card title="Task progress" icon="progress" className="dashboard-panel">
		{#if taskFeed === 'loading'}<div class="skeleton"></div>
		{:else}<TaskChart {tasks} available={taskFeed === 'live'} />{/if}
	</Card>
</div>

<Card title="Worker activity" icon="workers" className="worker-panel">
	<a slot="action" class="panel-link" href="/workers">View all <Icon name="arrow" size={14} /></a>
	{#if workerFeed === 'loading'}<div class="skeleton"></div>
	{:else if workerFeed === 'offline'}<div class="inline-empty">
			<Icon name="network" size={21} />
			<p>Worker activity is unavailable while the master is disconnected.</p>
		</div>
	{:else if !workers.length}<div class="inline-empty">
			<Icon name="workers" size={21} />
			<p>No workers registered. Connected workers will appear here.</p>
		</div>
	{:else}<WorkerTable {workers} />{/if}
</Card>
