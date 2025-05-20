import type { Project, WorkItem, Location } from '$lib/types';
import { authorizedFetch } from '$lib/utils/fetch';

const baseUrl = import.meta.env.VITE_API_URL;

export class WorkTimeService {
	private currentProject!: Project;
	private currentLocation!: Location;
	private serviceInitialized = false;

	private activeDay = new Date();
	workitems = $state<WorkItem[]>([]);

	constructor(private userId: string) {}

	init(location: Location, project: Project) {
		this.currentLocation = location;
		this.currentProject = project;
		this.serviceInitialized = true;
	}

	async startWork() {
		// Skip if last item is not finished.
		if (
			(this.workitems.length > 0 &&
				this.workitems[this.workitems.length - 1].endTime === undefined) ||
			!this.serviceInitialized
		) {
			return;
		}
		const now = Date.now();

		// Finish last item if it exists.
		// The last item should be a work item.
		if (this.workitems.length !== 0) {
			const lastWorkItem = this.workitems[this.workitems.length - 1];
			const breakItem = this.createWorkitem({
				startTime: lastWorkItem.endTime!,
				endTime: now,
				itemtype: 'break'
			});
			const createdBreakItem = await this.saveWorkitem(breakItem);
			this.workitems.push(createdBreakItem);
		}

		// Create new work item.
		const newWorkItem = this.createWorkitem({
			startTime: now,
			itemtype: 'work'
		});
		const createdWorkItem = await this.saveWorkitem(newWorkItem);
		this.workitems.push(createdWorkItem);
	}

	async stopWork() {
		// Skip if last item is finished.
		if (
			(this.workitems.length > 0 &&
				this.workitems[this.workitems.length - 1].endTime !== undefined) ||
			!this.serviceInitialized
		) {
			return;
		}

		// Finish last item.
		const lastWorkItem = this.workitems[this.workitems.length - 1];
		lastWorkItem.endTime = new Date().getTime();
		const updatedWorkItem = await this.saveWorkitem(lastWorkItem);
		this.workitems[this.workitems.length - 1] = updatedWorkItem;
	}

	/**
	 * Change the location that the user is working at.
	 *
	 * The current workitem will be updated to the new work location if
	 * it is still in progress, nothing happens otherwise.
	 *
	 * @param location - The new location to work at.
	 */
	async changeLocation(location: Location) {
		this.currentLocation = location;
		if (this.workitems.length === 0) return;

		const lastWorkItem = this.workitems[this.workitems.length - 1];
		if (lastWorkItem.endTime !== undefined) return;

		lastWorkItem.location = location;
		const updatedWorkItem = await this.saveWorkitem(lastWorkItem);
		this.workitems[this.workitems.length - 1] = updatedWorkItem;
	}

	/**
	 * Change the project that the user is working on.
	 *
	 * The current workitem will be finished and a new one will be created.
	 *
	 * @param project - The new project to work on.
	 */
	async changeProject(project: Project) {
		this.currentProject = project;

		const now = Date.now();
		if (this.workitems.length !== 0) {
			const lastWorkItem = this.workitems[this.workitems.length - 1];
			lastWorkItem.endTime = now;
			const updatedWorkItem = await this.saveWorkitem(lastWorkItem);
			this.workitems[this.workitems.length - 1] = updatedWorkItem;
		}

		// Create new work item.
		const newWorkItem = this.createWorkitem({
			startTime: now,
			itemtype: 'work',
			project
		});
		const createdWorkItem = await this.saveWorkitem(newWorkItem);
		this.workitems.push(createdWorkItem);
	}

	addWorkItem() {}

	async refresh() {
		const response = await authorizedFetch(`${baseUrl}/users/${this.userId}/workitems/`);
		const workitems = await response.json();
		this.workitems = workitems;
	}

	private async saveWorkitem(workitem: WorkItem): Promise<WorkItem> {
		const isNew = workitem.id === '';
		const method = isNew ? 'POST' : 'PATCH';
		const url = isNew
			? `${baseUrl}/users/${this.userId}/workitems/`
			: `${baseUrl}/users/${this.userId}/workitems/${workitem.id}`;

		const response = await authorizedFetch(url, {
			method,
			headers: {
				'Content-Type': 'application/json'
			},
			body: JSON.stringify(workitem)
		});
		return response.json();
	}

	private createWorkitem(params: {
		startTime: number;
		endTime?: number;
		itemtype?: 'work' | 'break';
		project?: Project;
		location?: Location;
	}): WorkItem {
		return {
			id: '',
			day: this.getDayString(),
			startTime: params.startTime,
			endTime: params.endTime,
			itemtype: params.itemtype ?? 'work',
			location: params.location ?? this.currentLocation,
			project: params.project ?? this.currentProject
		};
	}

	private getDayString() {
		return this.activeDay.toISOString().split('T')[0];
	}
}
