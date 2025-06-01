export function formatDuration(duration: number): string {
	const hours = Math.floor(duration / 3600000);
	const minutes = Math.floor((duration / 60000) % 60);
	const seconds = Math.floor((duration / 1000) % 60);
	return `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`;
}

export function formatTime(timestamp: number): string {
	const date = new Date(timestamp);
	return date.toLocaleTimeString('en-US', {
		hour: '2-digit',
		minute: '2-digit',
		hour12: false
	});
}
