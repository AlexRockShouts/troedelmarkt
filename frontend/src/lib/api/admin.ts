import { api } from './client.js';

export interface DashboardStats {
	total_transactions: number;
	completed_this_month: number;
	total_volume_chf: number;
	platform_fees_chf: number;
	active_negotiations: number;
	open_disputes: number;
	registered_users: number;
}

export interface Transaction {
	id: string;
	item_title: string;
	buyer_email: string;
	seller_email: string;
	final_price: number;
	platform_fee: number;
	status: string;
	created_at: string;
}

export interface AdminUser {
	id: string;
	email: string;
	firstName: string;
	lastName: string;
	role: string;
	is_active: boolean;
	transaction_count: number;
	created_at: string;
}

export interface AuditEntry {
	id: string;
	entity_type: string;
	entity_id: string;
	action: string;
	actor_type: string;
	actor_email: string;
	details: Record<string, unknown>;
	created_at: string;
}

export const adminApi = {
	dashboard: () => api.get<DashboardStats>('/admin/dashboard'),

	transactions: (params?: { status?: string; page?: number }) => {
		const q = new URLSearchParams();
		if (params?.status) q.set('status', params.status);
		if (params?.page) q.set('page', String(params.page));
		return api.get<{ transactions: Transaction[] }>(`/admin/transactions?${q}`);
	},

	resolveTransaction: (id: string, status: string, note: string) =>
		api.put<void>(`/admin/transactions/${id}/resolve`, { status, note }),

	users: (params?: { search?: string; page?: number }) => {
		const q = new URLSearchParams();
		if (params?.search) q.set('search', params.search);
		if (params?.page) q.set('page', String(params.page));
		return api.get<{ users: AdminUser[] }>(`/admin/users?${q}`);
	},

	deactivateUser: (id: string) => api.put<void>(`/admin/users/${id}/deactivate`, {}),

	auditLog: (params?: { entity_type?: string; page?: number }) => {
		const q = new URLSearchParams();
		if (params?.entity_type) q.set('entity_type', params.entity_type);
		if (params?.page) q.set('page', String(params.page));
		return api.get<{ entries: AuditEntry[] }>(`/admin/audit-log?${q}`);
	}
};
