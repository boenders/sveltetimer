import type { WorkItem } from '.';

export type Project = {
	id: string;
	name: string;
	color: string;
	icon: string;
	daysWorked: number;
	timeWorked: number;
	workitems: WorkItem[];
};
