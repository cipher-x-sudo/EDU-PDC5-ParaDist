<script lang="ts">
	import { onMount } from 'svelte';
	import Card from '$lib/components/Card.svelte';
	import FileUpload from '$lib/components/FileUpload.svelte';
	import EmptyState from '$lib/components/EmptyState.svelte';
	import { getWordlists, uploadWordlist, showNotification } from '$lib/api';

	/**
	 * Wordlist information interface.
	 */
	interface WordlistInfo {
		name: string;
		path: string;
		size: number;
	}

	let wordlists: WordlistInfo[] = [];
	let loading = true;
	let error = '';

	/**
	 * Loads available wordlists from the server.
	 */
	async function loadWordlists() {
		try {
			loading = true;
			error = '';
			wordlists = await getWordlists();
		} catch {
			// A failed list request can also come from a healthy backend.
			const health = await fetch('/api/health', { cache: 'no-store' })
				.then((response) => (response.ok ? response.json() : null))
				.catch(() => null);
			error = health?.status === 'ok' ? 'Wordlists unavailable' : 'Backend is offline';
		} finally {
			loading = false;
		}
	}

	/**
	 * Handles wordlist file upload.
	 */
	async function handleUpload(file: File): Promise<void> {
		try {
			await uploadWordlist(file);
			showNotification('success', `Wordlist "${file.name}" uploaded successfully`);
			await loadWordlists();
		} catch (err: any) {
			showNotification('error', err.message || 'Failed to upload wordlist');
			throw err;
		}
	}

	/**
	 * Formats file size for display.
	 */
	function formatSize(bytes: number): string {
		if (bytes >= 1_000_000_000) {
			return `${(bytes / 1_000_000_000).toFixed(2)} GB`;
		} else if (bytes >= 1_000_000) {
			return `${(bytes / 1_000_000).toFixed(2)} MB`;
		} else if (bytes >= 1_000) {
			return `${(bytes / 1_000).toFixed(2)} KB`;
		}
		return `${bytes} B`;
	}

	onMount(() => {
		loadWordlists();
	});
</script>

<header class="page-head">
	<h1>Wordlists</h1>
	<p>Manage the files available to wordlist tasks.</p>
</header>
<div class="wordlist-grid">
	<Card title="Available wordlists" icon="book">
		{#if loading}<div class="skeleton"></div>
		{:else if error}<EmptyState title={error} icon="book" />
		{:else if !wordlists.length}<EmptyState
				title="No wordlists yet"
				icon="book"
				detail="Uploaded files will appear here."
			/>
		{:else}<div class="table-scroll">
				<table>
					<thead><tr><th>Name</th><th>Size</th><th>Path</th></tr></thead><tbody>
						{#each wordlists as wl (wl.path)}<tr
								><td>{wl.name}</td><td>{formatSize(wl.size)}</td><td class="mono">{wl.path}</td></tr
							>{/each}
					</tbody>
				</table>
			</div>{/if}
	</Card>
	<Card title="Upload wordlist" icon="upload">
		<FileUpload onUpload={handleUpload} />
		<p class="storage-path">Storage path <code>/app/wordlists</code></p>
	</Card>
</div>
