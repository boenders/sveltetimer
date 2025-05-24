import { browser } from '$app/environment';
import { getUserManagementService } from '$lib/services/UserManagementService.svelte';
import { getWorkTimeService } from '$lib/services/WorkTimeService.svelte';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => {
	let userid = 'none';
	if (!browser) {
		return {};
	} else {
		const token = document.cookie
			.split('; ')
			.find((row) => row.startsWith('__session='))
			?.split('=')[1];
		const data = token?.split('.')[1];
		const decoded = JSON.parse(atob(data ?? ''));
		userid = decoded.sub == null ? 'none' : decoded.sub;
	}

	const userManagementService = await getUserManagementService(userid, fetch);
	const workTimeService = await getWorkTimeService(userid, fetch);

	return {
		userManagementService: userManagementService,
		workTimeService: workTimeService
	};
};
