import type { Project } from './Project';
import type { Location } from './Location';

export interface User {
	id: string;
	worktime: number;
	breaktime: number;
	workdays: number;
	anonymousUser: boolean;

	currentProject: Project;
	currentLocation: Location;

	projects: Project[];
	locations: Location[];
}
