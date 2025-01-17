import type { Config } from 'tailwindcss';

export default {
	content: ['./src/**/*.{html,js,svelte,ts}'],

	theme: {
		colors: {
			indigo: {
				light: '#5856D6',
				dark: '#5E5CE6'
			},
			teal: {
				light: '#30B0C7',
				dark: '#40C8E0'
			},
			black: '#000000',
			white: '#FFFFFF',
			gray: {
				default: '#8E8E93',
				light: {
					100: '#F2F2F7',
					200: '#E5E5EA',
					300: '#D1D1D6',
					400: '#C7C7CC',
					500: '#AEAEB2'
				},
				dark: {
					100: '#1C1C1E',
					200: '#2C2C2E',
					300: '#3A3A3C',
					400: '#48484A',
					500: '#636366'
				}
			}
		},
		extend: {}
	},

	plugins: []
} satisfies Config;
