import type { PageLoad } from './$types';

export const load: PageLoad = async ({ params }) => {
	const loggedIn = (params as { userId: string }).userId != null;

	return { loggedIn };
};
