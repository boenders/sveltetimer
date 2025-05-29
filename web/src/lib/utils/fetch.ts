import { browser } from '$app/environment';
import { getCookie } from './cookies';

export const authorizedFetch = async (
	input: RequestInfo | URL,
	init?: RequestInit,
	fetch = window.fetch
): Promise<Response> => {
	// Get the Clerk JWT token from the cookie
	let headers = init?.headers ?? {};
	if (browser) {
		const token = getCookie('__session');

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
