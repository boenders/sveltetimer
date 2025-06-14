import { getTheme } from './theme';

export const resolveColor = (color: string) => {
	const theme: 'light' | 'dark' = getTheme();
	if (poppyPalette.has(color)) {
		return poppyPalette.get(color)![theme];
	}
	return color;
};

export const getColorBorder = (color: string) => {
	const r = parseInt(color.slice(1, 3), 16);
	const g = parseInt(color.slice(3, 5), 16);
	const b = parseInt(color.slice(5, 7), 16);

	const l = 0.2126 * (r / 255) + 0.7152 * (g / 255) + 0.0722 * (b / 255);

	if (l > 0.5) {
		return '000000';
	}
	return 'ffffff';
};

export const gentlePaletteHex = [
	'8492a6', // Slate
	'a8a29e', // Stone
	'd4c2a4', // Sand
	'94ac8b', // Sage
	'989d61', // Olive
	'a2d4ab', // Mint
	'688a7a', // Juniper
	'7393b3', // Steel Blue
	'6082b6', // Denim
	'489fb5', // Teal
	'b0c4de', // Powder
	'c8a2c8', // Mauve
	'8d6e87', // Plum
	'd8a7b1', // Rose
	'e2725b', // Terracotta
	'c97b63', // Clay
	'f2b880', // Peach
	'd4a017', // Mustard
	'cda434', // Gold
	'fcae1e' // Marigold
];

/**
 * A palette of 15 vibrant, "poppy" colors with distinct variations
 * for light and dark UI modes.
 *
 * @type {Map<string, {light: string, dark: string}>}
 *
 * The 'light' variant is typically darker and more saturated for high
 * contrast on light backgrounds.
 * The 'dark' variant is lighter and often less saturated for better
 * readability and comfort on dark backgrounds.
 */
export const poppyPalette = new Map([
	[
		'Crimson',
		{
			light: 'be123c', // Darker, for light mode
			dark: 'f43f5e' // Lighter, for dark mode
		}
	],
	[
		'Magenta',
		{
			light: 'd9006c',
			dark: 'f578b9'
		}
	],
	[
		'Fuchsia',
		{
			light: 'c026d3',
			dark: 'e879f9'
		}
	],
	[
		'Grape',
		{
			light: '6b21a8',
			dark: 'a855f7'
		}
	],
	[
		'Violet',
		{
			light: '7e22ce',
			dark: 'c084fc'
		}
	],
	[
		'Indigo',
		{
			light: '4f46e5',
			dark: 'a5b4fc'
		}
	],
	[
		'Sky',
		{
			light: '0284c7',
			dark: '7dd3fc'
		}
	],
	[
		'Cyan',
		{
			light: '0891b2',
			dark: '67e8f9'
		}
	],
	[
		'Teal',
		{
			light: '0d9488',
			dark: '5eead4'
		}
	],
	[
		'Emerald',
		{
			light: '059669',
			dark: '34d399'
		}
	],
	[
		'Lime',
		{
			light: '65a30d',
			dark: 'a3e635'
		}
	],
	[
		'Amber',
		{
			light: 'd97706',
			dark: 'facc15'
		}
	],
	[
		'Orange',
		{
			light: 'f97316',
			dark: 'fb923c'
		}
	],
	[
		'Tangerine',
		{
			light: 'ea580c',
			dark: 'ffb469'
		}
	],
	[
		'Gold',
		{
			light: 'ca8a04',
			dark: 'fde047'
		}
	]
]);
