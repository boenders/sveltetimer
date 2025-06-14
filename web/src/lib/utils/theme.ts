import { browser } from '$app/environment';
import { getCookie, setCookieWithDays } from './cookies';

export const getTheme = () => {
	const theme = getCookie('theme');
	if (theme) {
		return JSON.parse(theme).value;
	} else if (browser) {
		if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
			return 'dark';
		} else {
			return 'light';
		}
	}
	return 'light';
};

export const setTheme = (theme: string, author: string) => {
	setCookieWithDays('theme', JSON.stringify({ value: theme, author }), 100000);
	if (theme === 'light') {
		(document.body.parentNode as HTMLHtmlElement).classList.remove('dark');
	} else {
		(document.body.parentNode as HTMLHtmlElement).classList.add('dark');
	}
};

export const updateTheme = () => {
	const theme = getCookie('theme');
	if (theme) {
		const parsedTheme = JSON.parse(theme);
		if (parsedTheme.author === 'user' && parsedTheme.value === 'dark') {
			setTheme('dark', 'user');
			return;
		} else if (parsedTheme.author === 'user') {
			setTheme('light', 'user');
			return;
		}
	}

	if (window.matchMedia('(prefers-color-scheme: dark)').matches) {
		setTheme('dark', 'system');
	} else {
		setTheme('light', 'system');
	}
};
