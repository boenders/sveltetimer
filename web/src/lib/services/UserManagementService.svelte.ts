import { browser } from '$app/environment';
import type { Project } from '$lib/types';
import type { User } from '$lib/types/User';
import { authorizedFetch } from '$lib/utils';

const baseUrl = import.meta.env.VITE_API_URL;

export interface UserManagementService {
	getUser: () => User;
	changeLocation: (locationId: string) => Promise<void>;
	changeProject: (projectId: string) => Promise<void>;
  createProject: (project: Project) => Promise<void>;
  updateProject: (project: Project) => Promise<void>;
  deleteProject: (projectId: string) => Promise<void>;
}

export async function createUser(userId: string): Promise<Response> {
	return fetch(`${baseUrl}/users`, {
		method: 'POST',
		headers: {
			'Content-Type': 'application/json'
		},
		body: JSON.stringify({
			id: userId
		})
	});
}

let userManagementService: UserManagementService | undefined = undefined;
export async function getUserManagementService(
	userId: string,
	fetch = window.fetch
): Promise<UserManagementService> {
	// Return cached service if it exists.
	if (userManagementService && browser) {
		return userManagementService;
	}
	/////////////////////////////
	// Private internal state. //
	/////////////////////////////
	let user = $state<User>();

	//////////////////////
	// Service methods. //
	//////////////////////
	const getUser = () => {
		return user as User;
	};

	const changeProject = async (projectId: string): Promise<void> => {
		const user = getUser();

		const project = user.projects.find((p) => p.id === projectId);

		if (!project) return;

		const response = await authorizedFetch(
			`${baseUrl}/users/${userId}`,
			{
				method: 'PATCH',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					currentProject: project
				})
			},
			fetch
		);

		// Update local state
		if (response.ok) {
			user.currentProject = project;
		}
	};

	const changeLocation = async (locationId: string): Promise<void> => {
		const user = getUser();

		const location = user.locations.find((l) => l.id === locationId);

		if (!location) return;

		const response = await authorizedFetch(
			`${baseUrl}/users/${userId}`,
			{
				method: 'PATCH',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					currentLocation: location
				})
			},
			fetch
		);

		// Update local state
		if (response.ok) {
			user.currentLocation = location;
		}
	};

  const createProject = async (project: Project): Promise<void> => {
    const user = getUser();

    const response = await authorizedFetch(
      `${baseUrl}/users/${userId}/projects/`,
      {
        method: 'POST',
        body: JSON.stringify(project),
        headers: {
          'Content-Type': 'application/json'
        }
      }
    );

    if (response.ok) {
      user.projects.push(project);
    }
  }

  const updateProject = async (project: Project): Promise<void> => {
    const user = getUser();

    const response = await authorizedFetch(
      `${baseUrl}/users/${userId}/projects/${project.id}`,
      {
        method: 'PATCH',
        body: JSON.stringify(project),
        headers: {
          'Content-Type': 'application/json',
        }
      }
    );

    if (response.ok) {
      const projectIndex = user.projects.findIndex((value) => value.id === project.id);
      user.projects[projectIndex] = project;
    }
  }

  const deleteProject = async (projectId: string): Promise<void> => {
    const user = getUser();

    const response = await authorizedFetch(
      `${baseUrl}/users/${userId}/projects/${projectId}`,
      { method: 'DELETE' },
    )

    if (response.ok) {
      const projectIndex = user.projects.findIndex((project) => project.id === projectId);
      user.projects.splice(projectIndex, 1);
    }
  }

	// Initialize the user.
	const response = await authorizedFetch(`${baseUrl}/users/${userId}`, {}, fetch);
	user = await response.json();

	userManagementService = {
		getUser: getUser,
		changeLocation: changeLocation,
		changeProject: changeProject,
    createProject: createProject,
    updateProject: updateProject,
    deleteProject: deleteProject,
	};
	return userManagementService;
}
