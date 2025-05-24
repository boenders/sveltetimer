import { browser } from '$app/environment';

export const authorizedFetch = async (
	input: RequestInfo | URL,
	init?: RequestInit,
	fetch = window.fetch
): Promise<Response> => {
	// Get the Clerk JWT token from the cookie
	let headers = init?.headers ?? {};
	if (browser) {
		const token = document.cookie
			.split('; ')
			.find((row) => row.startsWith('__session='))
			?.split('=')[1];

		if (!token) {
			throw new Error('No authorization token found');
		}

		// Merge the authorization header with existing headers
		headers = {
			...headers,
			Authorization: `Bearer ${token}`
		};
	}

	// Return fetch with the authorization header
	return fetch(input, {
		...init,
		headers
	});
};
