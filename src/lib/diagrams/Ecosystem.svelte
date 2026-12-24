<script>
	const parts = [
		{ name: 'Core', path: 'gofiber/fiber/v3', what: 'App, router, context, binding, 30+ middleware, and an HTTP client.', core: true },
		{ name: 'Contrib', path: 'gofiber/contrib/v3/…', what: 'Middleware with outside dependencies: jwt, websocket, otel, casbin, zap, sentry, swaggerui.' },
		{ name: 'Storage', path: 'gofiber/storage/…', what: 'Drivers for sessions, limits, and caches: redis, postgres, sqlite3, mongodb, s3, memory.' },
		{ name: 'Template', path: 'gofiber/template/…', what: 'View engines: html, django, handlebars, mustache, pug, jet.' },
		{ name: 'CLI', path: 'gofiber/cli', what: 'New projects, live reload, and version migrations.' }
	];
</script>

<div class="grid gap-1.5">
	{#each parts as p (p.name)}
		<div class="grid gap-x-6 gap-y-0.5 rounded-sm px-5 py-3 md:grid-cols-[120px_230px_1fr] md:items-baseline {p.core ? 'bg-[#0b1b33] text-white dark:bg-[#006a8a]' : 'bg-[var(--chip)]'}">
			<strong class="font-display text-[19px] italic">{p.name}</strong>
			<span class="font-mono text-[13.5px]">{p.path}</span>
			<span>{p.what}</span>
		</div>
	{/each}
</div>
