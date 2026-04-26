import { browser } from '$app/environment';
import { init, register, locale, t, waitLocale } from 'svelte-i18n';

export type Locale = 'en' | 'de' | 'fr' | 'it';
export const SUPPORTED_LOCALES: Locale[] = ['en', 'de', 'fr', 'it'];
export const DEFAULT_LOCALE: Locale = 'en';

register('en', () => import('./locales/en.json'));
register('de', () => import('./locales/de.json'));
register('fr', () => import('./locales/fr.json'));
register('it', () => import('./locales/it.json'));

export function setupI18n(initialLocale?: string) {
	const detectedLocale = initialLocale ?? (browser ? navigator.language.split('-')[0] : DEFAULT_LOCALE);
	const resolvedLocale = SUPPORTED_LOCALES.includes(detectedLocale as Locale)
		? (detectedLocale as Locale)
		: DEFAULT_LOCALE;

	init({
		fallbackLocale: 'en',
		initialLocale: resolvedLocale
	});
}

export { locale, t, waitLocale };
