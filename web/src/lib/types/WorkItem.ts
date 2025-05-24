export type ItemType = 'work' | 'break';

export type WorkItem = {
	id: string;
	day: string;
	startTime: number;
	endTime: number | undefined;
	itemtype: ItemType;
	locationId: string;
	projectId: string;
};
