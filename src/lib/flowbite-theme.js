// Site-wide Flowbite overrides, applied with <ThemeProvider> in +layout.svelte.
// Colours come from the remapped Tailwind palette in app.css; these adjust shape and density.

/** @type {import('flowbite-svelte').ThemeConfig} */
export const theme = {
	table: {
		div: 'rounded-md border border-gray-200 dark:border-gray-700',
		table: 'text-fg dark:text-fg text-[15px]'
	},
	tableHead: 'text-[13px] normal-case bg-gray-100 dark:bg-gray-800 border-b border-gray-200 dark:border-gray-700 text-muted dark:text-muted',
	tableHeadCell: 'px-4 py-2.5 font-semibold',
	tableBodyRow: 'bg-surface dark:bg-surface border-gray-200 dark:border-gray-700',
	tableBodyCell: 'px-4 py-2.5 whitespace-normal font-normal align-top',
	dropdown: 'z-50 border border-gray-200 bg-white shadow-md dark:border-gray-700 dark:bg-gray-800',
	dropdownItem: {
		base: 'text-fg no-underline hover:bg-gray-100 dark:hover:bg-gray-700',
		active: 'text-accent dark:text-accent no-underline bg-gray-100 dark:bg-gray-700'
	}
};
