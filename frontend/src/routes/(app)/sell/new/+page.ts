import type { PageLoad } from './$types';

export const load: PageLoad = async ({ url }) => {
	const editId = url.searchParams.get('id') ?? null;
	return { editId };
};
