import { api } from './client.js';

export interface NegotiationMessage {
	id: string;
	sender_type: 'buyer_agent' | 'seller_agent' | 'buyer_human' | 'seller_human' | 'system';
	message: string;
	proposed_price?: number;
	created_at: string;
}

export interface Negotiation {
	id: string;
	item_id: string;
	item_title: string;
	buyer_id: string;
	buyer_email: string;
	seller_id: string;
	seller_email: string;
	status: string;
	current_price: number;
	max_rounds: number;
	round: number;
	final_price?: number;
	messages?: NegotiationMessage[];
	created_at: string;
	updated_at: string;
}

export interface BuyerPreference {
	id?: string;
	buyer_id?: string;
	categories: string[];
	keywords: string[];
	max_price?: number;
	auto_negotiate: boolean;
	max_negotiation_rounds: number;
	is_active: boolean;
	strategy?: string;
	created_at?: string;
}

export interface BuyIntentSuggestion {
	categories: string[];
	keywords: string[];
	max_price: number;
	strategy: string;
	max_negotiation_rounds: number;
	suggestion_text: string;
}

export interface RespondPayload {
	action: 'accept' | 'reject' | 'counter';
	price?: number;
	message: string;
}

export const negotiationsApi = {
	listMine: () => api.get<{ negotiations: Negotiation[] }>('/negotiations'),
	get: (id: string) => api.get<Negotiation>(`/negotiations/${id}`),
	respond: (id: string, body: RespondPayload) =>
		api.post<void>(`/negotiations/${id}/respond`, body),

	listPreferences: () => api.get<{ preferences: BuyerPreference[] }>('/preferences'),
	createPreference: (p: BuyerPreference) => api.post<{ id: string }>('/preferences', p),
	updatePreference: (id: string, p: BuyerPreference) => api.put<void>(`/preferences/${id}`, p),
	deletePreference: (id: string) => api.del<void>(`/preferences/${id}`),

	refineIntent: (message: string) => api.post<BuyIntentSuggestion>('/preferences/refine', { message })
};
