<script>
	import About from '#lib/About.svelte';
	import Seo from '#lib/Seo.svelte';
	import StickyBar from '#lib/StickyBar.svelte';
	import FilterInput from '#lib/FilterInput.svelte';
	import SectionLinks from '#lib/SectionLinks.svelte';
	import CodeBlock from '#lib/CodeBlock.svelte';
	import RefTable from '#lib/RefTable.svelte';
	import Lifecycle from '#lib/diagrams/Lifecycle.svelte';
	import Ecosystem from '#lib/diagrams/Ecosystem.svelte';
	import { about } from '#lib/about.js';
	import { sections } from '#lib/sections.js';
	import { fiberVersion } from '#lib/site.js';
	import hello from '#samples/hello/main.go?raw';

	let query = $state('');
	let term = $derived(query.trim().toLowerCase());

	const strip = (/** @type {string} */ s) => s.replace(/<[^>]+>/g, '').replace(/&amp;/g, '&').toLowerCase();
	const total = sections.reduce((n, s) => n + s.rows.length, 0);
	let shown = $derived(
		sections
			.map((s) => ({ ...s, rows: term ? s.rows.filter((r) => strip(r.join(' ')).includes(term)) : s.rows }))
			.filter((s) => s.rows.length)
	);
	let count = $derived(shown.reduce((n, s) => n + s.rows.length, 0));

	const links = /** @type {Array<[string, string]>} */ ([['what-and-why', 'What & Why'], ...sections.map((s) => [s.id, s.title])]);
	const run = `go mod init example.com/hello
go get github.com/gofiber/fiber/v3
go run .

curl localhost:3000/hi/Ada
# {"hello":"Ada"}`;
</script>

<Seo title="Go Fiber Cheat Sheet" description="A quick reference for Go Fiber v3: routing, middleware, binding, errors, recipes and production settings, with code samples that are compiled and tested." />

<header class="band">
	<div class="speed" aria-hidden="true">
		<i style="left:70%;top:9%;width:40%;--o:.4"></i>
		<i style="left:63%;top:15%;width:46%;--o:.26"></i>
		<i style="left:76%;top:21%;width:34%;--o:.34"></i>
	</div>
	<div class="wrap pt-10 pb-12 md:pt-14">
		<h1>Go Fiber Cheat Sheet</h1>
		<p class="lede mt-4">Everything you keep looking up in Fiber {fiberVersion}, on one page. Follow a request through it, then steal the code.</p>
		<div class="mt-10"><Lifecycle /></div>
	</div>
</header>

<div class="wrap">
	<section class="section" id="what-and-why">
		<h2>{about.title}</h2>
		<About />
	</section>

	<section id="hello" class="grid gap-x-11 gap-y-4 py-10 min-[940px]:grid-cols-[8fr_5fr]">
		<h2 class="min-[940px]:col-span-2">Hello, Fiber</h2>
		<CodeBlock code={hello} title="main.go" />
		<div class="grid min-w-0 content-start gap-4">
			<CodeBlock code={run} lang="shell" title="Run it" />
			<p>If you know Express, you already know most of this. The differences that matter: handlers return an <code>error</code>, and anything you read from <code>c</code> is only yours <a href="/production#borrowed">until the handler returns</a>.</p>
			<p>Every sample on this site is compiled against Fiber {fiberVersion}, and most of them are run by tests.</p>
		</div>
	</section>
</div>

<StickyBar>
	<FilterInput bind:value={query} placeholder="Filter, e.g. cookie, json, timeout" label="Filter the tables" count={term ? `${count} of ${total}` : `${total} snippets`} />
	<SectionLinks {links} />
</StickyBar>

<div class="wrap">
	{#each shown as s (s.id)}
		<section class="section" id={s.id}>
			<h2>{s.title}</h2>
			{#if s.intro}<p class="text-muted">{@html s.intro}</p>{/if}
			<RefTable rows={s.rows} />
		</section>
	{:else}
		<p class="py-12 text-muted">Nothing matches “{query}”. Try a shorter word.</p>
	{/each}

	<section class="section" id="ecosystem">
		<h2>What Lives Where</h2>
		<p class="text-muted">All official, all under <a href="https://github.com/gofiber" target="_blank" rel="noopener">github.com/gofiber</a>.</p>
		<Ecosystem />
	</section>
</div>
