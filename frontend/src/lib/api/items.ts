import { api } from './client.js';

export interface ItemImage {
	id: string;
	url: string;
	ai_description: string;
	ai_tags: string[];
	ai_analysis?: Record<string, unknown>;
	sort_order: number;
}

export interface Item {
	ID: string;
	SellerID: string;
	SellerEmail: string;
	Title: string;
	Description: string;
	Category: string;
	Subcategory: string;
	Condition: string;
	AskingPrice: number;
	MinAcceptablePrice: number;
	Currency: string;
	RarityScore: number;
	PriceRangeMin: number;
	PriceRangeMax: number;
	AITags: string[];
	AIAnalysis?: Record<string, unknown>;
	Status: string;
	Images: ItemImage[];
	CreatedAt: string;
	UpdatedAt: string;
}

export interface CreateItemPayload {
	title: string;
	description: string;
	category: string;
	subcategory?: string;
	condition: string;
	asking_price: number;
	min_acceptable_price?: number;
}

export interface SellerAgentConfig {
	min_price: number;
	max_negotiation_rounds: number;
	auto_negotiate: boolean;
	strategy: string;
}

export interface SearchParams {
	q?: string;
	category?: string;
	condition?: string;
	min_price?: number;
	max_price?: number;
	lang?: string;
	limit?: number;
	offset?: number;
}

export interface ItemSuggestions {
	title: string;
	description: string;
	category: string;
	subcategory: string;
	condition: string;
	labels: string[];
	rarity_score: number;
	asking_price: number;
	min_acceptable_price: number;
	follow_up_questions?: string[];
}

const API_BASE = '/api/v1';

export const itemsApi = {
	listMine: () => api.get<{ items: Item[] }>('/items'),

	get: (id: string, lang?: string) => {
		const qs = lang ? `?lang=${lang}` : '';
		return api.get<Item>(`/items/${id}${qs}`);
	},

	create: (payload: CreateItemPayload) => api.post<Item>('/items', payload),

	publish: (id: string) => api.post<void>(`/items/${id}/publish`, {}),

	cancel: (id: string) => api.post<void>(`/items/${id}/cancel`, {}),

	getAgentConfig: (id: string) => api.get<SellerAgentConfig>(`/items/${id}/agent`),

	updateAgentConfig: (id: string, cfg: SellerAgentConfig) =>
		api.put<void>(`/items/${id}/agent`, cfg),

	search: (params: SearchParams = {}) => {
		const qs = new URLSearchParams();
		Object.entries(params).forEach(([k, v]) => {
			if (v !== undefined && v !== '' && v !== 0) qs.set(k, String(v));
		});
		return api.get<{ items: Item[] }>(`/search?${qs.toString()}`);
	},

 uploadImage: async (id: string, file: File): Promise<ItemImage> => {
			const formData = new FormData();
			formData.append('image', file);
			const res = await fetch(`${API_BASE}/items/${id}/images`, {
				method: 'POST',
				credentials: 'include',
				body: formData
			});
			if (!res.ok) {
				const body = await res.json().catch(() => ({}));
				throw new Error(body.error ?? `upload failed (${res.status})`);
			}
			return res.json();
		},

	analyze: (id: string) => api.post<ItemSuggestions>(`/items/${id}/analyze`, {}),

	refine: (id: string, message: string) => api.post<ItemSuggestions>(`/items/${id}/refine`, { message }),

	update: (id: string, payload: CreateItemPayload) => api.put(`/items/${id}`, payload)
};
