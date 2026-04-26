import { api } from './client.js';
import type { AuthUser } from '$lib/stores/auth.js';

export interface RegisterInput {
	email: string;
	password: string;
	first_name: string;
	last_name: string;
	phone?: string;
	preferred_lang?: string;
}

export const authApi = {
	register: (input: RegisterInput) => api.post<AuthUser>('/auth/register', input),
	login: (email: string, password: string) => api.post<AuthUser>('/auth/login', { email, password }),
	logout: () => api.post<void>('/auth/logout', {}),
	me: () => api.get<AuthUser>('/me'),
	updateProfile: (data: {
		first_name?: string;
		last_name?: string;
		phone?: string;
		salutation?: string;
		preferred_lang?: string;
	}) => api.put<AuthUser>('/me', data),
	uploadAvatar: async (file: File): Promise<string> => {
		const formData = new FormData();
		formData.append('avatar', file);
		const res = await fetch('/api/v1/me/avatar', {
			method: 'POST',
			credentials: 'include',
			body: formData
		});
		if (!res.ok) {
			const body = await res.json().catch(() => ({}));
			throw new Error(body.error ?? `upload failed (${res.status})`);
		}
		const data = await res.json();
		return data.avatar_url;
	}
};
