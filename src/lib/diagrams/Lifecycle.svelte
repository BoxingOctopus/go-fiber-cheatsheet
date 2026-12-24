<script>
	// The hero diagram: one request going out and back. The top lane is the request, the bottom
	// lane the response, and a pulse runs the whole circuit. Phones get the same steps as a list.
	const posts = [
		{ x: 40, name: 'fasthttp', in: ['reads the bytes'], out: ['writes the reply,', 'recycles c'] },
		{ x: 310, name: 'Router', in: ['finds your route,', 'or 404 / 405'], back: 'ErrorHandler', out: ['turns a returned error', 'into a response'] },
		{ x: 580, name: 'Middleware', in: ['everything before', 'c.Next()'], out: ['everything after', 'c.Next()'] },
		{ x: 850, name: 'Handler', in: ['your code: read c,', 'write c'], out: ['return nil', 'or an error'] }
	];
	const W = 200;
	const steps = [
		['fasthttp', 'reads the bytes'],
		['Router', 'finds your route, or 404 / 405'],
		['Middleware', 'runs everything before c.Next()'],
		['Handler', 'your code: read c, write c, return nil or an error'],
		['Middleware', 'runs everything after c.Next()'],
		['ErrorHandler', 'turns a returned error into a response'],
		['fasthttp', 'writes the reply and recycles c']
	];
</script>

<div class="hidden md:block">
	<svg viewBox="-92 38 1178 228" role="img" aria-label="A request passes through fasthttp, the router, middleware and your handler, then the response comes back through middleware, the error handler and fasthttp.">
		<path id="track" class="track" d="M0 112 H1076 V188 H0" />
		<path class="pulse" d="M0 112 H1076 V188 H0" pathLength="100" />
		<text class="lane" x="-92" y="117">request</text>
		<text class="lane" x="-92" y="193">response</text>
		{#each posts as p, i (p.name)}
			<g>
				<path class="post" d="M{p.x + 10} 92 h{W} l-10 40 h-{W} z" />
				<text class="name" x={p.x + W / 2} y="118" text-anchor="middle">{p.name}</text>
				<path class="post {p.back ? 'alt' : ''}" d="M{p.x + 10} 168 h{W} l-10 40 h-{W} z" />
				<text class="name" x={p.x + W / 2} y="194" text-anchor="middle">{p.back ?? p.name}</text>
				{#each p.in as line, n (line)}
					<text class="aside" x={p.x + W / 2} y={80 - (p.in.length - 1 - n) * 21} text-anchor="middle">{line}</text>
				{/each}
				{#each p.out as line, n (line)}
					<text class="aside" x={p.x + W / 2} y={234 + n * 21} text-anchor="middle">{line}</text>
				{/each}
			</g>
		{/each}
	</svg>
</div>

<ol class="grid gap-2 border-l-3 border-primary-500 pl-5 md:hidden">
	{#each steps as [name, what], i (i)}
		<li><strong class="font-display italic">{name}</strong> <span class="text-[#a3bad1]">{what}</span></li>
	{/each}
</ol>

<style>
	svg { display: block; width: 100%; height: auto; }
	.track { fill: none; stroke: #274468; stroke-width: 10; }
	.pulse { fill: none; stroke: #00acd7; stroke-width: 10; stroke-dasharray: 9 91; animation: run 5s linear infinite; }
	.post { fill: #007a9c; }
	.post.alt { fill: #a8442a; }
	.name { font: italic 800 21px var(--font-display); fill: #fff; }
	.aside { font: 500 16px var(--font-sans); fill: #bfd2e4; }
	.lane { font: 600 17px var(--font-sans); fill: #7fdcf5; }
	@keyframes run { from { stroke-dashoffset: 9; } to { stroke-dashoffset: -91; } }
	@media (prefers-reduced-motion: reduce) { .pulse { stroke-dasharray: none; } }
</style>
