import { browser } from '$app/environment';

/**
 * Cookie options for setting cookies
 */
export interface CookieOptions {
	/** Expiration date of the cookie */
	expires?: Date;
	/** Maximum age of the cookie in seconds */
	maxAge?: number;
	/** Domain where the cookie is valid */
	domain?: string;
	/** Path where the cookie is valid */
	path?: string;
	/** Whether the cookie should only be sent over HTTPS */
	secure?: boolean;
	/** Whether the cookie should be inaccessible to JavaScript */
	httpOnly?: boolean;
	/** SameSite attribute for the cookie */
	sameSite?: 'strict' | 'lax' | 'none';
}

/**
 * Gets a cookie value by name
 * @param name - The name of the cookie
 * @returns The cookie value as a string, or null if not found
 */
export function getCookie(name: string): string | null {
	if (!browser) {
		return null;
	}

	const value = `; ${document.cookie}`;
	const parts = value.split(`; ${name}=`);

	if (parts.length === 2) {
		const cookieValue = parts.pop()?.split(';').shift();
		return cookieValue ? decodeURIComponent(cookieValue) : null;
	}

	return null;
}

/**
 * Gets a cookie value and attempts to parse it as a number
 * @param name - The name of the cookie
 * @returns The cookie value as a number, or null if not found or not a valid number
 */
export function getCookieAsNumber(name: string): number | null {
	const value = getCookie(name);
	if (value === null) {
		return null;
	}

	const numValue = Number(value);
	return isNaN(numValue) ? null : numValue;
}

/**
 * Gets a cookie value and attempts to parse it as JSON
 * @param name - The name of the cookie
 * @returns The parsed JSON object, or null if not found or invalid JSON
 */
export function getCookieAsJSON<T = unknown>(name: string): T | null {
	const value = getCookie(name);
	if (value === null) {
		return null;
	}

	try {
		return JSON.parse(value);
	} catch {
		return null;
	}
}

/**
 * Sets a cookie with the given name, value, and options
 * @param name - The name of the cookie
 * @param value - The value to set (string or number)
 * @param options - Optional cookie settings
 */
export function setCookie(name: string, value: string | number, options: CookieOptions = {}): void {
	if (!browser) {
		return;
	}

	const { expires, maxAge, domain, path = '/', secure, httpOnly, sameSite = 'lax' } = options;

	let cookieString = `${name}=${encodeURIComponent(value.toString())}`;

	if (expires) {
		cookieString += `; expires=${expires.toUTCString()}`;
	}

	if (maxAge !== undefined) {
		cookieString += `; max-age=${maxAge}`;
	}

	if (domain) {
		cookieString += `; domain=${domain}`;
	}

	cookieString += `; path=${path}`;

	if (secure) {
		cookieString += '; secure';
	}

	if (httpOnly) {
		cookieString += '; httponly';
	}

	cookieString += `; samesite=${sameSite}`;

	document.cookie = cookieString;
}

/**
 * Sets a cookie with a JSON value
 * @param name - The name of the cookie
 * @param value - The object to JSON stringify and store
 * @param options - Optional cookie settings
 */
export function setCookieJSON(name: string, value: unknown, options: CookieOptions = {}): void {
	setCookie(name, JSON.stringify(value), options);
}

/**
 * Deletes a cookie by setting its expiration to the past
 * @param name - The name of the cookie to delete
 * @param options - Optional path and domain to match the cookie being deleted
 */
export function deleteCookie(
	name: string,
	options: Pick<CookieOptions, 'path' | 'domain'> = {}
): void {
	setCookie(name, '', {
		...options,
		expires: new Date(0)
	});
}

/**
 * Checks if a cookie exists
 * @param name - The name of the cookie
 * @returns True if the cookie exists, false otherwise
 */
export function hasCookie(name: string): boolean {
	return getCookie(name) !== null;
}

/**
 * Gets all cookies as an object
 * @returns An object with cookie names as keys and values as strings
 */
export function getAllCookies(): Record<string, string> {
	if (!browser) {
		return {};
	}

	const cookies: Record<string, string> = {};

	document.cookie.split(';').forEach((cookie) => {
		const [name, ...rest] = cookie.trim().split('=');
		if (name && rest.length > 0) {
			cookies[name] = decodeURIComponent(rest.join('='));
		}
	});

	return cookies;
}

/**
 * Utility function to set a cookie with an expiration time in days
 * @param name - The name of the cookie
 * @param value - The value to set
 * @param days - Number of days until expiration
 * @param options - Additional cookie options
 */
export function setCookieWithDays(
	name: string,
	value: string | number,
	days: number,
	options: Omit<CookieOptions, 'expires'> = {}
): void {
	const expires = new Date();
	expires.setTime(expires.getTime() + days * 24 * 60 * 60 * 1000);

	setCookie(name, value, {
		...options,
		expires
	});
}

/**
 * Utility function to set a cookie with an expiration time in hours
 * @param name - The name of the cookie
 * @param value - The value to set
 * @param hours - Number of hours until expiration
 * @param options - Additional cookie options
 */
export function setCookieWithHours(
	name: string,
	value: string | number,
	hours: number,
	options: Omit<CookieOptions, 'expires'> = {}
): void {
	const expires = new Date();
	expires.setTime(expires.getTime() + hours * 60 * 60 * 1000);

	setCookie(name, value, {
		...options,
		expires
	});
}
