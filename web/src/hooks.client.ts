import { updateTheme } from '$lib/utils/theme';
import { Clerk } from '@clerk/clerk-js/headless';

const publishableKey = import.meta.env.VITE_CLERK_PUBLISHABLE_KEY;

const clerk = new Clerk(publishableKey);
const initializeClerk = async () => {
	window.Clerk = clerk;
	await clerk.load({});
	console.log(window.Clerk);
};
initializeClerk();

updateTheme();
