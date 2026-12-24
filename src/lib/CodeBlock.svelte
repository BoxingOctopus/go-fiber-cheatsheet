<script>
	// A navy code panel with a file name and a Flowbite copy button.
	import { Button } from 'flowbite-svelte';
	import { Copy, Check } from '@lucide/svelte';
	import { copyText } from './copy.js';
	import { highlight } from './highlight.js';

	/** @type {{ code: string, lang?: string, title?: string }} */
	let { code, lang = 'go', title = '' } = $props();
	let pre = $state();
	let copied = $state(false);

	async function copy() {
		if (await copyText(code.trim(), pre)) {
			copied = true;
			setTimeout(() => (copied = false), 1200);
		}
	}
</script>

<div class="code min-w-0 overflow-hidden rounded-md border border-[#1c3558] bg-[#0b1b33]">
	<div class="flex min-h-10 items-center justify-between gap-3 border-b border-[#1c3558] py-1 pr-1.5 pl-4 font-mono text-[12.5px] text-[#a3bad1]">
		<span class="min-w-0 truncate">{title || lang}</span>
		<Button
			size="xs"
			class="shrink-0 gap-1.5 border-0 bg-transparent px-2.5 py-1.5 font-sans font-medium text-[#a3bad1] hover:bg-[#1a355a] hover:text-white focus-within:ring-0 dark:bg-transparent dark:hover:bg-[#1a355a]"
			onclick={copy}
			aria-label={copied ? 'Copied' : `Copy ${title || lang}`}
		>
			{#if copied}<Check size={14} aria-hidden="true" /> Copied{:else}<Copy size={14} aria-hidden="true" /> Copy{/if}
		</Button>
	</div>
	<!-- Focusable so keyboard users can scroll long lines. -->
	<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
	<pre bind:this={pre} tabindex="0" class="m-0 overflow-x-auto px-4 py-3.5 text-[13.5px] leading-[1.6] [tab-size:2] sm:[tab-size:4]"><code>{@html highlight(code.trim(), lang)}</code></pre>
</div>
