/** Poll a visible page and cancel both the timer and any pending UI update on unmount. */
export function poll<T>(
	read: () => Promise<T>,
	interval: number,
	update: (value: T) => void,
	unavailable: () => void
) {
	let timer: ReturnType<typeof setTimeout>;
	let stopped = false;
	let busy = false;
	let delay = interval;

	async function refresh() {
		clearTimeout(timer);
		if (stopped || busy || document.hidden) return;
		busy = true;
		try {
			const value = await read();
			if (!stopped) update(value);
			delay = interval;
		} catch {
			if (!stopped) unavailable();
			delay = Math.min(delay * 2, 30000);
		} finally {
			busy = false;
			if (!stopped && !document.hidden) timer = setTimeout(refresh, delay);
		}
	}

	document.addEventListener('visibilitychange', refresh);
	void refresh();
	return () => {
		stopped = true;
		clearTimeout(timer);
		document.removeEventListener('visibilitychange', refresh);
	};
}
