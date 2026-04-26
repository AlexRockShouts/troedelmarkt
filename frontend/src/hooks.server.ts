import type { Handle } from '@sveltejs/kit';
import { env } from '$env/dynamic/private';

const API_URL = env.API_URL ?? 'http://localhost:8080';

// Headers we never copy through, regardless of direction.
const HOP_BY_HOP = new Set([
	'connection',
	'keep-alive',
	'proxy-authenticate',
	'proxy-authorization',
	'te',
	'trailers',
	'transfer-encoding',
	'upgrade',
	'host',
	'content-length'
]);

function copyHeaders(src: Headers, dst: Headers) {
	src.forEach((value, key) => {
		if (!HOP_BY_HOP.has(key.toLowerCase())) dst.append(key, value);
	});
}

// Proxy /api/* and /uploads/* to the backend so cookies stay first-party
// to the SvelteKit origin. Set-Cookie comes back rewritten under the
// SvelteKit hostname automatically because we forward the response as-is.
async function proxy(event: Parameters<Handle>[0]['event']): Promise<Response> {
	const url = new URL(event.request.url);
	const target = API_URL + url.pathname + url.search;

	const init: RequestInit = {
		method: event.request.method,
		headers: new Headers(),
		redirect: 'manual'
	};
	copyHeaders(event.request.headers, init.headers as Headers);

	if (event.request.method !== 'GET' && event.request.method !== 'HEAD') {
		init.body = await event.request.arrayBuffer();
	}

	// xAI analysis can take 30s+ — allow generous timeout
	init.signal = AbortSignal.timeout(60_000);

	const upstream = await fetch(target, init);

	const headers = new Headers();
	copyHeaders(upstream.headers, headers);

	return new Response(upstream.body, {
		status: upstream.status,
		statusText: upstream.statusText,
		headers
	});
}

export const handle: Handle = async ({ event, resolve }) => {
	const path = new URL(event.request.url).pathname;
	if (path.startsWith('/api/') || path.startsWith('/uploads/')) {
		return proxy(event);
	}

	const token = event.cookies.get('access_token');
	if (token) {
		try {
			const res = await fetch(`${API_URL}/api/v1/me`, {
				headers: { Cookie: `access_token=${token}` },
				signal: AbortSignal.timeout(5000)
			});
			if (res.ok) {
				event.locals.user = await res.json();
			}
		} catch {
			// token invalid or backend unreachable — stay unauthenticated
		}
	}
	return resolve(event);
};
