import { Clerk } from '@clerk/clerk-js/headless';

const publishableKey = import.meta.env.VITE_CLERK_PUBLISHABLE_KEY;

const clerk = new Clerk(publishableKey);
const initializeClerk = async () => {
	window.Clerk = clerk;
	const start = Date.now();
	await clerk.load({});
	console.log('Time till first load finished: ', Date.now() - start);
	await clerk.load({});
	console.log('Time till second load finished: ', Date.now() - start);
	console.log(window.Clerk);
};
await initializeClerk();
