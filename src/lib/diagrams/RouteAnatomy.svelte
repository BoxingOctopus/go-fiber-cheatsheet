<script>
	const parts = [
		['app', 'app or group', ''],
		['.Get(', 'method', 'fn'],
		['"/users', 'fixed path', 'str'],
		['/:id', 'parameter', 'num'],
		['<int>"', 'constraint', 'type'],
		[', auth', 'middleware', 'com2'],
		[', getUser)', 'handler', 'fn']
	];
</script>

<figure class="fig">
	<div class="fig-scroll">
		<div class="inline-flex gap-2.5 pb-1 whitespace-nowrap" role="img" aria-label="Anatomy of a route: app.Get, the path /users, the parameter :id, the constraint int, then middleware and the handler">
			{#each parts as [code, label, tone] (label)}
				<span class="inline-grid shrink-0 justify-items-start gap-1.5">
					<b class="part {tone}">{code}</b>
					<span class="px-1 text-[14.5px] text-muted">{label}</span>
				</span>
			{/each}
		</div>
	</div>
	<figcaption>Handlers run left to right. The constraint is part of the match, so a bad ID is a 404 before any of your code runs.</figcaption>
</figure>

<style>
	.part { font: 600 clamp(18px, 2.5vw, 31px) / 1.5 var(--font-mono); font-variant-ligatures: none; padding: 2px 4px; border-bottom: 4px solid var(--rule); min-width: 100%; }
	.fn { border-color: var(--fiber); }
	.str { border-color: #3f9d5f; }
	.num { border-color: #d99a1c; }
	.type { border-color: #8d79e0; }
	.com2 { border-color: #d9634a; }
</style>
