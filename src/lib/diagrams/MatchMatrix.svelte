<script>
	// Which pattern matches which URL. The data is checked against Fiber's own matcher
	// by TestMatchMatrix in samples/.
	import { Table, TableHead, TableHeadCell, TableBody, TableBodyRow, TableBodyCell } from 'flowbite-svelte';
	import { Check, X } from '@lucide/svelte';
	import data from '#lib/matches.json';
</script>

<Table>
	<TableHead>
		<TableHeadCell>Pattern</TableHeadCell>
		{#each data.urls as url (url)}<TableHeadCell class="font-mono text-[12.5px]">{url}</TableHeadCell>{/each}
	</TableHead>
	<TableBody>
		{#each data.rows as row (row.pattern)}
			<TableBodyRow>
				<TableBodyCell class="whitespace-nowrap"><code>{row.pattern}</code></TableBodyCell>
				{#each row.match as hit, i (i)}
					<TableBodyCell>
						{#if hit}<Check size={20} strokeWidth={3} color="var(--good)" aria-label="matches" />{:else}<X size={20} color="var(--muted)" aria-label="no match" />{/if}
					</TableBodyCell>
				{/each}
			</TableBodyRow>
		{/each}
	</TableBody>
</Table>
