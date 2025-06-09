import type { Handle, RequestEvent } from '@sveltejs/kit';
import { paraglideMiddleware } from '$lib/paraglide/server';

const asyncParaglideMiddleware = (event: RequestEvent) => {
	return new Promise<(html: string) => string>((resolve) => {
		paraglideMiddleware(event.request, ({ request, locale }) => {
			event.request = request;

			resolve((html: string) => html.replace('%paraglide.lang%', locale));
		});
	});
};

const authMiddleware = (event: RequestEvent) => {
	const selectedDay = event.cookies.get('selectedDay');
	const token = event.cookies.get('__session');
	if (!token) {
		return;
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

	return;
};

const themeMiddleware = (event: RequestEvent) => {
	const themeCookie = event.cookies.get('theme');
	let theme = 'light';
	if (themeCookie) {
		theme = JSON.parse(themeCookie).value;
	}
	return (html: string) => html.replace('%theme%', theme);
};

const handleMiddleware: Handle = async ({ event, resolve }) => {
	const paraglideHtmlTransformer = await asyncParaglideMiddleware(event);
	authMiddleware(event);
	const themeHtmlTransformer = themeMiddleware(event);

	return resolve(event, {
		transformPageChunk: ({ html }) => {
			return themeHtmlTransformer(paraglideHtmlTransformer(html));
		}
	});
};

export const handle: Handle = handleMiddleware;
