import { defineConfig } from 'vitest/config';
import { sveltekit } from '@sveltejs/kit/vite';

/** @type {import('vitest').UserConfig} */
export default defineConfig({
	plugins: [sveltekit()],
	test: {
		environment: 'jsdom',
		include: ['src/**/*.{test,spec}.{js,ts}'],
		globals: true,
		setupFiles: ['./src/test-setup.ts']
	}
});