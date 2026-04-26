import { writable } from 'svelte/store';

export interface AuthUser {
	id: string;
	email: string;
	firstName: string;
	lastName: string;
	role: 'user' | 'admin';
	preferredLang: 'en' | 'de' | 'fr' | 'it';
	phone?: string;
	salutation?: string;
	avatarUrl?: string;
}

export const user = writable<AuthUser | null>(null);

export function fullName(u: AuthUser): string {
	return `${u.firstName} ${u.lastName}`;
}
