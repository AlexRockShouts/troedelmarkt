// Relative path — SvelteKit's hooks.server.ts proxies /api/* to the backend.
// Keeping it relative means cookies are first-party to the SvelteKit origin
// and work in both dev and production without CORS or SameSite headaches.
const BASE = '/api/v1';

export class APIError extends Error {
	constructor(
		public readonly status: number,
		message: string
	) {
		super(message);
		this.name = 'APIError';
	}
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
	const response = await fetch(`${BASE}${path}`, {
		credentials: 'include',
		headers: {
			'Content-Type': 'application/json',
			...options.headers
		},
		...options
	});

	if (!response.ok) {
		const body = await response.json().catch(() => ({}));
		throw new APIError(response.status, body.error ?? body.message ?? 'Request failed');
	}

	if (response.status === 204) return undefined as T;
	return response.json() as Promise<T>;
}

export const api = {
	get: <T>(path: string, init?: RequestInit) => request<T>(path, { method: 'GET', ...init }),
	post: <T>(path: string, body: unknown, init?: RequestInit) =>
		request<T>(path, { method: 'POST', body: JSON.stringify(body), ...init }),
	put: <T>(path: string, body: unknown, init?: RequestInit) =>
		request<T>(path, { method: 'PUT', body: JSON.stringify(body), ...init }),
	del: <T>(path: string, init?: RequestInit) => request<T>(path, { method: 'DELETE', ...init })
};
