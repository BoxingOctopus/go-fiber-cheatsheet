<script>
	// A navy code panel with a file name and a copy button.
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

<div class="card panel">
	<div class="card-head">
		<span class="file">{title || lang}</span>
		<button type="button" class="copy" onclick={copy} aria-label={copied ? 'Copied' : `Copy ${title || lang}`}>
			{#if copied}<Check size={15} aria-hidden="true" /> Copied{:else}<Copy size={15} aria-hidden="true" /> Copy{/if}
		</button>
	</div>
	<!-- Focusable so keyboard users can scroll long lines. -->
	<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
	<pre bind:this={pre} tabindex="0" class="code [tab-size:2] sm:[tab-size:4]"><code>{@html highlight(code.trim(), lang)}</code></pre>
</div>
