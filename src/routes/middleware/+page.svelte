<script>
	import { Table, TableHead, TableHeadCell, TableBody, TableBodyRow, TableBodyCell } from 'flowbite-svelte';
	import Seo from '#lib/Seo.svelte';
	import PageHead from '#lib/PageHead.svelte';
	import StickyBar from '#lib/StickyBar.svelte';
	import FilterInput from '#lib/FilterInput.svelte';
	import SectionLinks from '#lib/SectionLinks.svelte';
	import Topic from '#lib/Topic.svelte';
	import CodeBlock from '#lib/CodeBlock.svelte';
	import Callout from '#lib/Callout.svelte';
	import Onion from '#lib/diagrams/Onion.svelte';
	import { region } from '#lib/region.js';
	import { catalog } from '#lib/catalog.js';
	import src from '#samples/middleware/middleware.go?raw';

	const code = (/** @type {string} */ name) => region(src, name);
	const links = /** @type {Array<[string, string]>} */ ([
		['order', 'How It Runs'], ['custom', 'Write One'], ['stack', 'A Good Stack'], ['locals', 'Pass Values'], ['cors', 'CORS'],
		['limiter', 'Rate Limits'], ['cache', 'Cache'], ['timeout', 'Timeouts'], ['skip', 'Skip'], ['static', 'Static Files'], ['catalog', 'All of Them']
	]);

	let query = $state('');
	let term = $derived(query.trim().toLowerCase());
	let shown = $derived(term ? catalog.filter((m) => m.join(' ').toLowerCase().includes(term)) : catalog);
</script>

<Seo title="Middleware" description="How Fiber v3 middleware runs, how to write your own, a sensible stack, and every built-in middleware with what it's for." />

<PageHead title="Middleware">Code that wraps your handlers. It runs on the way in, and again on the way out.</PageHead>
<StickyBar><div class="wrap"><SectionLinks {links} /></div></StickyBar>

<div class="wrap">
	<Topic id="order" title="How It Runs">
		{#snippet text()}
			<p>Middleware runs in the order you add it. <code>c.Next()</code> hands over to the next layer, and returns once everything inside has finished.</p>
			<p>Step through it. Try the bad token and the panic too.</p>
		{/snippet}
		<Onion />
	</Topic>

	<Topic id="custom" title="Write One">
		{#snippet text()}
			<p>A middleware is a normal handler that calls <code>c.Next()</code>. Take your settings as arguments and return the handler.</p>
			<Callout kind="warn" title="Return the error">
				<p>If you swallow what <code>c.Next()</code> returns, the error handler never hears about it and the client gets a cheerful <code>200</code>.</p>
			</Callout>
		{/snippet}
		<CodeBlock code={code('custom')} title="timing.go" />
	</Topic>

	<Topic id="stack" title="A Good Stack">
		{#snippet text()}
			<p>A starting point for an API. The order is on purpose:</p>
			<ul>
				<li>Request ID first, so logs can use it.</li>
				<li>Logger outside recover, so panics get logged.</li>
				<li>CORS before the limiter, so a browser can read the <code>429</code>.</li>
			</ul>
		{/snippet}
		<CodeBlock code={code('stack')} />
	</Topic>

	<Topic id="locals" title="Pass Values Along">
		{#snippet text()}
			<p><code>Locals</code> lives as long as the request. The generic version saves you a type assertion, and gives the zero value if the key is missing.</p>
			<p>Built-in middleware has its own getters: <code>requestid.FromContext(c)</code>, <code>session.FromContext(c)</code>, <code>csrf.TokenFromContext(c)</code>.</p>
		{/snippet}
		<CodeBlock code={code('locals')} />
	</Topic>

	<Topic id="cors" title="CORS">
		{#snippet text()}
			<p>Name your origins. The default is <code>*</code>, which is fine for a public API without cookies.</p>
			<p>CORS tells browsers what they may read. It doesn’t protect anything from <code>curl</code>.</p>
		{/snippet}
		<CodeBlock code={code('cors')} />
	</Topic>

	<Topic id="limiter" title="Rate Limits">
		{#snippet text()}
			<p>Put a strict one on logins and a loose one on everything. <code>SlidingWindow</code> smooths out the burst you can get at a window’s edge.</p>
			<p>Counts sit in memory by default. With more than one instance, <a href="/recipes#redis">share them</a>.</p>
		{/snippet}
		<CodeBlock code={code('limiter')} />
	</Topic>

	<Topic id="cache" title="Cache">
		{#snippet text()}
			<p>Keeps whole responses. Five minutes and 1 MB in total unless you say otherwise.</p>
		{/snippet}
		<CodeBlock code={code('cache')} />
	</Topic>

	<Topic id="timeout" title="Timeouts">
		{#snippet text()}
			<p>Wrap the slow handler itself, not the app. At the deadline the client gets a <code>503</code>.</p>
			<Callout kind="warn" title="Your handler keeps going">
				<p>Go can’t kill a goroutine. Pass <code>c.Context()</code> to your database calls so they stop too.</p>
			</Callout>
		{/snippet}
		<CodeBlock code={code('timeout')} />
	</Topic>

	<Topic id="skip" title="Skip It Sometimes">
		{#snippet text()}
			<p><code>skip.New</code> wraps any middleware. Many also take a <code>Next</code> function that does the same job.</p>
		{/snippet}
		<CodeBlock code={code('skip')} />
	</Topic>

	<Topic id="static" title="Static Files">
		{#snippet text()}
			<p><code>app.Static</code> is gone in v3; this replaces it. To ship files inside the binary, set <code>FS</code> to an <code>embed.FS</code>.</p>
		{/snippet}
		<CodeBlock code={code('static')} />
	</Topic>

	<Topic id="catalog" title="Every Built-In" wide>
		{#snippet text()}
			<p>All under <code>github.com/gofiber/fiber/v3/middleware/</code>.</p>
			<div class="max-w-xl"><FilterInput bind:value={query} placeholder="Filter, e.g. header, auth, debug" label="Filter middleware" count={term ? `${shown.length} of ${catalog.length}` : `${catalog.length} packages`} /></div>
		{/snippet}
		<div class="ref">
			<Table>
				<TableHead><TableHeadCell>Package</TableHeadCell><TableHeadCell>For</TableHeadCell><TableHeadCell>Reach for it when</TableHeadCell></TableHead>
				<TableBody>
					{#each shown as [name, group, what] (name)}
						<TableBodyRow>
							<TableBodyCell class="w-[22%]"><code>{name}</code></TableBodyCell>
							<TableBodyCell class="w-[14%]">{group}</TableBodyCell>
							<TableBodyCell>{what}</TableBodyCell>
						</TableBodyRow>
					{/each}
				</TableBody>
			</Table>
		</div>
		{#if !shown.length}<p class="text-muted">No middleware matches “{query}”.</p>{/if}
	</Topic>
</div>
