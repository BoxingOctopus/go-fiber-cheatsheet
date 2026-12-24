<script>
	// A reference table from sections.js. Clicking a snippet copies it.
	import { Table, TableHead, TableHeadCell, TableBody, TableBodyRow, TableBodyCell } from 'flowbite-svelte';
	import { copyText } from './copy.js';

	/** @type {{ rows: Array<[string, string]>, heads?: [string, string] }} */
	let { rows, heads = ['Write this', 'What it does'] } = $props();
	let copied = $state('');

	/** @param {string} code @param {Event & { currentTarget: HTMLElement }} e */
	async function copy(code, e) {
		const el = e.currentTarget.querySelector('code') ?? undefined;
		if (await copyText(code, el)) {
			copied = code;
			setTimeout(() => copied === code && (copied = ''), 1200);
		}
	}
</script>

<div class="ref">
	<Table hoverable>
		<TableHead>{#each heads as h (h)}<TableHeadCell>{h}</TableHeadCell>{/each}</TableHead>
		<TableBody>
			{#each rows as [code, desc] (code)}
				<TableBodyRow class={copied === code ? 'copied' : ''}>
					<TableBodyCell class="snip w-[46%]">
						<button type="button" title="Copy" onclick={(e) => copy(code, e)}><code>{code}</code></button>
					</TableBodyCell>
					<TableBodyCell>{@html desc}</TableBodyCell>
				</TableBodyRow>
			{/each}
		</TableBody>
	</Table>
</div>
