import type { Project, Location } from '.';

export type ItemType = 'work' | 'break';

export type WorkItem = {
	id: string;
	day: string;
	startTime: number;
	endTime: number | undefined;
	itemtype: ItemType;
	location: Location;
	project: Project;
};
