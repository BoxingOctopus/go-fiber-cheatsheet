<script>
	// A Flowbite Alert in the site's colours. tip: worth knowing. warn: will bite you.
	import { Alert } from 'flowbite-svelte';
	import { Lightbulb, TriangleAlert } from '@lucide/svelte';

	/** @type {{ kind?: 'tip' | 'warn', title?: string, children: import('svelte').Snippet }} */
	let { kind = 'tip', title, children } = $props();

	const styles = {
		tip: 'bg-primary-50 dark:bg-gray-800 text-fg dark:text-fg',
		warn: 'bg-warn-bg dark:bg-warn-bg text-fg dark:text-fg'
	};
	const Icon = $derived(kind === 'warn' ? TriangleAlert : Lightbulb);
	const colour = $derived(kind === 'warn' ? 'text-warn' : 'text-accent');
</script>

<!-- role="note": static asides, not live alerts (Flowbite's default role). -->
<Alert color="gray" role="note" class="items-start rounded-md text-[15px] {styles[kind]}">
	{#snippet icon()}
		<Icon size={18} class="mt-0.5 shrink-0 {colour}" aria-hidden="true" />
	{/snippet}
	<div class="grid min-w-0 gap-1">
		{#if title}<strong class={colour}>{title}</strong>{/if}
		{@render children()}
	</div>
</Alert>
