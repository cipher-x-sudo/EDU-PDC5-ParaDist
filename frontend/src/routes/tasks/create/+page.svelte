<script lang="ts">
	import { onMount } from 'svelte';
	import { createTask, getWordlists, showNotification } from '$lib/api';
	import Card from '$lib/components/Card.svelte';

	/**
	 * Wordlist information interface.
	 */
	interface WordlistInfo {
		name: string;
		path: string;
		size: number;
	}

	let hash = '';
	let hashType = 'md5';
	let mode: 'brute' | 'wordlist' = 'brute';
	let charset = 'abcdefghijklmnopqrstuvwxyz0123456789';
	let minLength = 1;
	let maxLength = 6;
	let wordlist = '';
	let availableWordlists: WordlistInfo[] = [];
	let loadingWordlists = false;

	let msg = '';
	let error = '';
	let submitting = false;

	/**
	 * Loads available wordlists from the server.
	 */
	async function loadWordlists() {
		try {
			loadingWordlists = true;
			availableWordlists = await getWordlists();
			if (availableWordlists.length > 0 && mode === 'wordlist' && !wordlist) {
				wordlist = availableWordlists[0].path;
			}
		} catch (err: any) {
			console.warn('Failed to load wordlists:', err);
		} finally {
			loadingWordlists = false;
		}
	}

	/**
	 * Handles form submission.
	 */
	async function submit(event?: Event) {
		if (event) {
			event.preventDefault();
		}

		if (!hash || !hashType) {
			error = 'Please fill in all required fields';
			showNotification('error', error);
			return;
		}

		submitting = true;
		error = '';
		msg = '';

		try {
			const task: any = {
				hash: hash.trim().toLowerCase(),
				hash_type: hashType,
				mode
			};

			if (mode === 'brute') {
				if (!charset) {
					error = 'Charset is required for brute force mode';
					showNotification('error', error);
					submitting = false;
					return;
				}
				task.charset = charset;
				task.min_length = minLength;
				task.max_length = maxLength;
			} else {
				if (!wordlist) {
					error = 'Wordlist is required for wordlist mode';
					showNotification('error', error);
					submitting = false;
					return;
				}
				task.wordlist = wordlist;
			}

			const res = await createTask(task);
			msg = `Task "${res.task_id}" created successfully with status "${res.status}"`;
			showNotification('success', msg);
			hash = '';
			wordlist = '';
			await loadWordlists();
		} catch (err: any) {
			error = err.message || 'Failed to create task';
			showNotification('error', error);
		} finally {
			submitting = false;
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

	// Reload wordlists when mode changes to wordlist
	$: if (mode === 'wordlist') {
		loadWordlists();
	}

	onMount(() => {
		loadWordlists();
	});
</script>

<div class="form-page">
	<header class="page-head">
		<a class="back-link" href="/tasks">← Tasks</a>
		<h1>Create task</h1>
	</header>
	<Card title="Task configuration" icon="tasks">
		<form class="form-stack" on:submit|preventDefault={submit}>
			<div>
				<label for="task-hash">Hash</label>
				<input
					id="task-hash"
					type="text"
					placeholder="Enter a hash"
					class="mono"
					bind:value={hash}
					required
				/>
			</div>
			<div class="field-grid">
				<div>
					<label for="hash-type">Hash type</label><select
						id="hash-type"
						bind:value={hashType}
						required
					>
						<option value="md5">MD5</option><option value="sha1">SHA1</option><option value="sha256"
							>SHA256</option
						><option value="ntlm">NTLM</option>
					</select>
				</div>
				<div>
					<label for="task-mode">Mode</label><select id="task-mode" bind:value={mode} required>
						<option value="brute">Brute force</option><option value="wordlist">Wordlist</option>
					</select>
				</div>
			</div>
			{#if mode === 'brute'}
				<div class="field-group form-stack">
					<div>
						<label for="task-charset">Character set</label><input
							id="task-charset"
							class="mono"
							type="text"
							bind:value={charset}
							required
						/>
					</div>
					<div class="field-grid">
						<div>
							<label for="min-length">Minimum length</label><input
								id="min-length"
								type="number"
								min="1"
								bind:value={minLength}
								required
							/>
						</div>
						<div>
							<label for="max-length">Maximum length</label><input
								id="max-length"
								type="number"
								min={minLength}
								bind:value={maxLength}
								required
							/>
						</div>
					</div>
				</div>
			{:else}
				<div class="field-group">
					{#if loadingWordlists}<div class="skeleton" aria-label="Loading wordlists"></div>
					{:else if availableWordlists.length}
						<label for="task-wordlist">Wordlist</label><select
							id="task-wordlist"
							bind:value={wordlist}
							required
						>
							<option value="">Select a wordlist</option>{#each availableWordlists as wl}<option
									value={wl.path}>{wl.name} ({formatSize(wl.size)})</option
								>{/each}
						</select>
					{:else}<p class="muted">No wordlists available.</p>{/if}
					<a class="text-link mt-3" href="/wordlists" target="_blank" rel="noreferrer"
						>Manage wordlists ↗</a
					>
				</div>
			{/if}
			<div class="form-end">
				<button class="button primary" type="submit" disabled={submitting}
					>{submitting ? 'Creating…' : 'Create task'}</button
				>
			</div>
			{#if error}<p class="notice error" role="alert">{error}</p>{/if}
			{#if msg}<p class="notice success" role="status">{msg}</p>{/if}
		</form>
	</Card>
</div>
