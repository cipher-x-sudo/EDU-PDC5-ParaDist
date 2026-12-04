<script lang="ts">
	import Icon from './Icon.svelte';
	export let onUpload: (file: File) => Promise<void>;
	let uploading = false;
	let message = '';
	let error = '';
	let dragOver = false;

	async function select(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		dragOver = false;
		if (!file || uploading) return;
		uploading = true;
		error = '';
		message = '';
		try {
			await onUpload(file);
			message = 'Uploaded ' + file.name;
		} catch (reason) {
			error = reason instanceof Error ? reason.message : 'Upload failed';
		} finally {
			input.value = '';
			uploading = false;
		}
	}
</script>

<label class="dropzone" class:dragOver>
	<Icon name="upload" size={23} />
	<strong>{uploading ? 'Uploading…' : 'Choose a file or drop it here'}</strong>
	<small>.txt, .lst, .wordlist</small>
	<input
		type="file"
		accept=".txt,.lst,.wordlist"
		aria-label="Upload wordlist"
		disabled={uploading}
		on:change={select}
		on:dragover={() => (dragOver = true)}
		on:dragleave={() => (dragOver = false)}
		on:drop={() => (dragOver = false)}
	/>
</label>
{#if message}<p class="success-text mt-3" role="status">{message}</p>{/if}
{#if error}<p class="notice error mt-3" role="alert">{error}</p>{/if}
