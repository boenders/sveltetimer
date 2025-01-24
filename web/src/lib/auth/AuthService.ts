import { Clerk } from '@clerk/clerk-js';

console.log('Initiated AuthService');

const publishableKey = import.meta.env.VITE_CLERK_PUBLISHABLE_KEY;
const newClerkInstance = new Clerk(publishableKey);
await newClerkInstance.load({});
export const clerk: Clerk = newClerkInstance;
