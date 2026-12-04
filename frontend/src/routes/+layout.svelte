<script lang="ts">
	import { page } from '$app/stores';
	import './layout.css';
	import Icon from '$lib/components/Icon.svelte';
	import Notification from '$lib/components/Notification.svelte';

	const links = [
		{ href: '/', label: 'Dashboard', icon: 'dashboard' },
		{ href: '/tasks', label: 'Tasks', icon: 'tasks' },
		{ href: '/workers', label: 'Workers', icon: 'workers' },
		{ href: '/wordlists', label: 'Wordlists', icon: 'book' }
	];
	$: path = $page.url.pathname;
	$: active = links.find((link) => path === link.href || path.startsWith(link.href + '/'));
	$: title = path === '/tasks/create' ? 'Create task' : (active?.label ?? 'Workspace');
</script>

<svelte:head>
	<title>{title} · ParaDist</title>
	<meta name="theme-color" content="#0c0c10" />
	<link rel="icon" href="/paradist.svg" type="image/svg+xml" />
</svelte:head>

<a class="skip" href="#content">Skip to content</a>
<header class="topbar">
	<div class="wrap topbar-inner">
		<a class="brand" href="/" aria-label="ParaDist dashboard"
			><span class="brand-mark"><Icon name="layers" size={24} /></span>ParaDist</a
		>
		<nav aria-label="Main navigation">
			{#each links as link}
				<a
					href={link.href}
					class:current={active === link && path !== '/tasks/create'}
					aria-current={active === link && path !== '/tasks/create' ? 'page' : undefined}
					><Icon name={link.icon} size={16} />{link.label}</a
				>
			{/each}
		</nav>
		<a
			class="button primary new-task"
			href="/tasks/create"
			aria-current={path === '/tasks/create' ? 'page' : undefined}
			><Icon name="plus" size={16} />Create task</a
		>
	</div>
</header>
<main id="content" class="wrap workspace"><slot /></main>
<Notification />
