import type { User } from '$lib/types/User';
import { authorizedFetch } from '$lib/utils/fetch';

const baseUrl = import.meta.env.VITE_API_URL;

export class UserManagementService {
	private _user?: User;

	constructor(private userId: string) {}

	async getUser(): Promise<User> {
		if (!this._user) {
			await this.refreshUser();
		}
		return this._user as User;
	}

	private async refreshUser() {
		const response = await authorizedFetch(`${baseUrl}/users/${this.userId}`);
		const user = await response.json();
		this._user = user as User;
	}

	static async createUser(userId: string): Promise<Response> {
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
}
