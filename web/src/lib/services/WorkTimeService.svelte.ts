import { browser } from '$app/environment';
import type { Project, WorkItem, Location } from '$lib/types';
import { authorizedFetch, setCookieWithHours } from '$lib/utils';
import { getUserManagementService } from './UserManagementService.svelte';
import { v4 as uuid } from 'uuid';

const baseUrl = import.meta.env.VITE_API_URL;

export interface WorkTimeService {
	getWorkItems: () => WorkItem[];
	getActiveDay: () => number;
	startWork: () => Promise<void>;
	stopWork: () => Promise<void>;
	changeLocation: (location: Location) => Promise<void>;
	changeProject: (project: Project) => Promise<void>;
	changeDate: (date: number) => Promise<void>;
	addWorkItem: () => void;
	refresh: () => Promise<void>;
	updateWorkItem: (workitem: WorkItem) => Promise<void>;
	deleteWorkItem: (workitemId: string) => Promise<void>;
}

let workTimeService: WorkTimeService | undefined = undefined;
export async function getWorkTimeService(
	userId: string,
	fetch = window.fetch,
	selectedDay: number
): Promise<WorkTimeService> {
	// Return cached service if it exists.
	if (workTimeService && browser) {
		return workTimeService;
	}

	const initialDay = selectedDay ? new Date(selectedDay) : new Date();
	/////////////////////////////
	// Private internal state. //
	/////////////////////////////
	const userService = await getUserManagementService(userId, fetch);
	const activeDay = $state(initialDay);
	const workitems = $state<WorkItem[]>([]);

	//////////////////////
	// Service methods. //
	//////////////////////
	const getWorkItems = () => {
		return workitems;
	};
	const getActiveDay = () => {
		return activeDay.getTime();
	};

	const startWork = async () => {
		// Skip if last item is not finished.
		if (workitems.length > 0 && workitems[workitems.length - 1].endTime === undefined) {
			return;
		}
		const now = Date.now();
		if (workitems.length !== 0) {
			const newBreakItem = createWorkitem({
				startTime: workitems[workitems.length - 1].endTime!,
				endTime: now,
				itemtype: 'break'
			});
			workitems.push(newBreakItem);
		}

		// Create new work item.
		const newWorkItem = createWorkitem({
			startTime: now,
			itemtype: 'work'
		});
		const createdWorkItem = await saveWorkitem(newWorkItem);
		workitems.push(createdWorkItem);
	};

	const stopWork = async () => {
		// Skip if last item is finished.
		if (workitems.length > 0 && workitems[workitems.length - 1].endTime !== undefined) {
			return;
		}

		// Finish last item.
		const lastWorkItem = workitems[workitems.length - 1];
		lastWorkItem.endTime = new Date().getTime();
		const updatedWorkItem = await saveWorkitem(lastWorkItem);
		workitems[workitems.length - 1] = updatedWorkItem;
	};

	/**
	 * Change the location that the user is working at.
	 *
	 * The current workitem will be updated to the new work location if
	 * it is still in progress, nothing happens otherwise.
	 *
	 * @param location - The new location to work at.
	 */
	const changeLocation = async (location: Location) => {
		await userService.changeLocation(location.id);

		if (workitems.length === 0) return;

		const lastWorkItem = workitems[workitems.length - 1];
		if (lastWorkItem.endTime !== undefined) return;

		lastWorkItem.locationId = location.id;
		const updatedWorkItem = await saveWorkitem(lastWorkItem);
		workitems[workitems.length - 1] = updatedWorkItem;
	};

	/**
	 * Change the project that the user is working on.
	 *
	 * The current workitem will be finished and a new one will be created.
	 *
	 * @param project - The new project to work on.
	 */
	const changeProject = async (project: Project) => {
		await userService.changeProject(project.id);

		const now = Date.now();
		if (workitems.length !== 0) {
			const lastWorkItem = workitems[workitems.length - 1];
			lastWorkItem.endTime = now;
			const updatedWorkItem = await saveWorkitem(lastWorkItem);
			workitems[workitems.length - 1] = updatedWorkItem;
		}

		// Create new work item.
		const newWorkItem = createWorkitem({
			startTime: now,
			itemtype: 'work',
			project
		});
		const createdWorkItem = await saveWorkitem(newWorkItem);
		workitems.push(createdWorkItem);
	};

	const changeDate = async (date: number) => {
		activeDay.setTime(date);
		setCookieWithHours('selectedDay', date, 6);
		await refresh();
	};

	const addWorkItem = () => {};

	const refresh = async () => {
		const response = await authorizedFetch(
			`${baseUrl}/users/${userId}/workitems/day/${getDayString()}`,
			{},
			fetch
		);
		const fetchedWorkitems: WorkItem[] = await response.json();
		// Clear the workitems array instead of overriding it with the new array to
		// avoid breaking outside references.
		while (workitems.length > 0) workitems.pop();
		workitems.push(...fetchedWorkitems.sort((a, b) => a.startTime - b.startTime));
	};

	const updateWorkItem = async (workitem: WorkItem) => {
		const updatedWorkitem = await saveWorkitem(workitem);
		const index = workitems.findIndex((item) => item.id === workitem.id);
		if (index > 0) {
			workitems[index - 1].endTime = updatedWorkitem.startTime;
		}
		if (index < workitems.length - 1 && updatedWorkitem.endTime !== undefined) {
			workitems[index + 1].startTime = updatedWorkitem.endTime;
		}
		workitems[index] = updatedWorkitem;
	};

	const deleteWorkItem = async (workitemId: string) => {
		console.log('Deleting workitem', workitemId);
		await authorizedFetch(
			`${baseUrl}/users/${userId}/workitems/${workitemId}`,
			{ method: 'DELETE' },
			fetch
		);
		const toDelete: number[] = [];
		const index = workitems.findIndex((item) => item.id === workitemId);
		toDelete.push(index);

		const complete = () => {
			toDelete.sort();
			const deletedItems = workitems.splice(toDelete[0], toDelete.length);
			console.log('Removing items from array', toDelete, deletedItems);
		};

		if (index == 0) {
			if (index < workitems.length - 1 && workitems[index + 1].itemtype === 'break') {
				toDelete.push(index + 1);
			}
			console.log('Deleting workitem', workitemId, 'index 0');
			complete();
			return;
		}

		if (workitems[index - 1].itemtype === 'break') {
			if (index === workitems.length - 1) {
				toDelete.push(index - 1);
				console.log('Deleting workitem', workitemId, 'index -1');
				complete();
				return;
			}

			if (workitems[index + 1].itemtype === 'break') {
				workitems[index - 1].endTime = workitems[index + 1].endTime;
				toDelete.push(index + 1);
				console.log('Deleting workitem', workitemId, 'index +1');
			} else {
				workitems[index - 1].endTime = workitems[index + 1].startTime;
				console.log('Deleting workitem', workitemId, 'index +1');
			}
			complete();
			return;
		}

		if (index !== workitems.length - 1) {
			workitems[index + 1].startTime = workitems[index - 1].endTime!;
			console.log('Deleting workitem', workitemId, 'index +1');
		}
		complete();
	};

	////////////////////////////
	// Private helper methods //
	////////////////////////////
	const saveWorkitem = async (workitem: WorkItem): Promise<WorkItem> => {
		const isNew = !workitems.some((item) => item.id === workitem.id);
		const method = isNew ? 'POST' : 'PUT';
		const url = isNew
			? `${baseUrl}/users/${userId}/workitems/`
			: `${baseUrl}/users/${userId}/workitems/${workitem.id}`;

		const response = await authorizedFetch(
			url,
			{
				method,
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify(workitem)
			},
			fetch
		);
		return response.json();
	};

	const createWorkitem = (params: {
		startTime: number;
		endTime?: number;
		itemtype?: 'work' | 'break';
		project?: Project;
		location?: Location;
	}): WorkItem => {
		return {
			id: uuid(),
			day: getDayString(),
			startTime: params.startTime,
			endTime: params.endTime,
			itemtype: params.itemtype ?? 'work',
			locationId: params.location?.id ?? userService.getUser().currentLocation.id,
			projectId: params.project?.id ?? userService.getUser().currentProject.id
		};
	};

	const getDayString = () => {
		return activeDay.toISOString().split('T')[0];
	};

	workTimeService = {
		getWorkItems,
		getActiveDay,
		startWork,
		stopWork,
		changeLocation,
		changeProject,
		changeDate,
		addWorkItem,
		refresh,
		updateWorkItem,
		deleteWorkItem
	};

	await workTimeService.refresh();
	return workTimeService;
}
