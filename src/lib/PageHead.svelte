<script>
	// Title for the guide pages. Sits in the navy band under the nav.
	/** @type {{ title: string, children: import('svelte').Snippet }} */
	let { title, children } = $props();
</script>

<header class="band">
	<div class="speed" aria-hidden="true">
		<i style="left:62%;top:34%;width:46%;--o:.5"></i>
		<i style="left:55%;top:50%;width:52%;--o:.32"></i>
		<i style="left:68%;top:66%;width:40%;--o:.4"></i>
	</div>
	<div class="wrap grid gap-3 pt-10 pb-12">
		<h1>{title}</h1>
		<p class="lede">{@render children()}</p>
	</div>
</header>
