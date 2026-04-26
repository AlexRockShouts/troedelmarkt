import { api } from './client.js';

export interface Transaction {
	id: string;
	negotiation_id: string;
	item_id: string;
	item_title: string;
	buyer_id: string;
	buyer_email: string;
	seller_id: string;
	seller_email: string;
	final_price: number;
	platform_fee_rate: number;
	platform_fee: number;
	shipping_cost: number;
	total_buyer_amount: number;
	seller_payout: number;
	currency: string;
	stripe_payment_intent_id?: string;
	status: string;
	tracking_number?: string;
	tracking_url?: string;
	sendcloud_label_url?: string;
	notes?: string;
	created_at: string;
	updated_at: string;
}

export interface PayResponse {
	client_secret: string;
	payment_intent: string;
	amount: number;
	currency: string;
}

export interface ShipPayload {
	name: string;
	address: string;
	city: string;
	postal_code: string;
	country: string;
	email: string;
	weight: string;
	shipment_id: number;
}

export interface ShipResponse {
	tracking_number: string;
	tracking_url: string;
	label_url: string;
}

export interface ShippingMethod {
	id: string;
	carrier: string;
	name: string;
	description?: string;
	price_chf: number;
	delivery_days?: number;
}

export interface ShippingMethodsParams {
	from?: string;
	to?: string;
	from_zip?: string;
	to_zip?: string;
	weight?: number;
}

export const transactionsApi = {
	listMine: () => api.get<{ transactions: Transaction[] }>('/transactions'),
	get: (id: string) => api.get<Transaction>(`/transactions/${id}`),
	pay: (id: string) => api.post<PayResponse>(`/transactions/${id}/pay`, {}),
	ship: (id: string, body: ShipPayload) => api.post<ShipResponse>(`/transactions/${id}/ship`, body),
	shippingMethods: (params: ShippingMethodsParams = {}) => {
		const qs = new URLSearchParams();
		Object.entries(params).forEach(([k, v]) => {
			if (v !== undefined && v !== '' && v !== 0) qs.set(k, String(v));
		});
		return api.get<{ methods: ShippingMethod[]; carrier: string }>(
			`/shipping/methods?${qs.toString()}`
		);
	}
};
