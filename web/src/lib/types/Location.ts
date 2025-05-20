import type { WorkItem } from './WorkItem';

export type Location = {
	id: string;
	name: string;
	icon: string;
	color: string;
	public: boolean;

	workitems: WorkItem[];
};
