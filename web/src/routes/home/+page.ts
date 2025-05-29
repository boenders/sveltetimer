import { browser } from '$app/environment';
import { getCookie, getCookieAsNumber } from '$lib/utils';
import { getUserManagementService } from '$lib/services/UserManagementService.svelte';
import { getWorkTimeService } from '$lib/services/WorkTimeService.svelte';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params }) => {
	let userid = 'none';
	let selectedDay = null;
	if (!browser) {
		const typedParams = params as { userId: string; selectedDay: string };
		userid = typedParams.userId;
		console.log(typedParams.selectedDay);
		selectedDay = parseInt(typedParams.selectedDay);
	} else {
		selectedDay = getCookieAsNumber('selectedDay');
		const token = getCookie('__session');
		if (token) {
			const data = token.split('.')[1];
			const decoded = JSON.parse(atob(data ?? ''));
			userid = decoded.sub == null ? 'none' : decoded.sub;
		}
	}

	const userManagementService = await getUserManagementService(userid, fetch);
	const workTimeService = await getWorkTimeService(userid, fetch, selectedDay);

	return {
		userManagementService: userManagementService,
		workTimeService: workTimeService
	};
};
