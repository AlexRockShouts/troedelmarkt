declare global {
	namespace App {
		interface Locals {
			user?: {
				id: string;
				email: string;
				firstName: string;
				lastName: string;
				role: 'user' | 'admin';
				preferredLang: 'en' | 'de' | 'fr' | 'it';
			};
		}
		interface PageData {}
		interface Error {
			message: string;
		}
		interface Platform {}
	}
}

export {};
