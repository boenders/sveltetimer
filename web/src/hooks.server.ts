import type { Handle } from '@sveltejs/kit';
import { paraglideMiddleware } from '$lib/paraglide/server';
import { getLocale } from '$lib/paraglide/runtime';

const handleParaglide: Handle = ({ event, resolve }) =>
	paraglideMiddleware(event.request, ({ request, locale }) => {
		event.request = request;

		console.log(getLocale());

		return resolve(event, {
			transformPageChunk: ({ html }) => html.replace('%paraglide.lang%', locale)
		});
	});

const handleAuth: Handle = ({ event, resolve }) => {
	const selectedDay = event.cookies.get('selectedDay');
	const token = event.cookies.get('__session');
	if (!token) {
		return handleParaglide({ event, resolve });
	}

	const data = token.split('.')[1];
	const decoded = JSON.parse(atob(data ?? ''));
	const userId = decoded.sub == null ? 'none' : decoded.sub;

	event.params.userId = userId;
	event.params.selectedDay = selectedDay;

	// Serverside fetch with auth token.
	// Unsure whether this is the best way to do this.
	event.fetch = (input, init) => {
		const response = fetch(input, {
			...init,
			headers: {
				...init?.headers,
				Authorization: `Bearer ${token}`,
				Origin: event.url.origin
			}
		});
		return response;
	};

	return handleParaglide({ event, resolve });
};

export const handle: Handle = handleAuth;
