<script>
	// One topic on a guide page: heading and explanation beside its code or diagram.
	// `wide` stacks them, for diagrams and tables that need the full width.
	/** @type {{ id: string, title: string, wide?: boolean, text?: import('svelte').Snippet, children: import('svelte').Snippet }} */
	let { id, title, wide = false, text, children } = $props();
</script>

<section {id} class="topic {wide ? 'wide' : ''}">
	<div class="topic-text">
		<h2>{title}</h2>
		{@render text?.()}
	</div>
	<div class="topic-main">{@render children()}</div>
</section>
