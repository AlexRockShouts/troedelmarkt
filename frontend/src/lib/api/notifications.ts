import { api } from './client.js';

export interface Notification {
	id: string;
	user_id: string;
	type: string;
	title: string;
	message: string;
	data: Record<string, unknown>;
	is_read: boolean;
	created_at: string;
}

export const notificationsApi = {
	list: (unread = false, limit = 50) =>
		api.get<{ notifications: Notification[]; unread_count: number }>(
			`/notifications?unread=${unread}&limit=${limit}`
		),
	markRead: (id: string) => api.put<void>(`/notifications/${id}/read`, {}),
	markAllRead: () => api.put<void>('/notifications/read-all', {})
};
