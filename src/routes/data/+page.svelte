<script>
	import Seo from '#lib/Seo.svelte';
	import PageHead from '#lib/PageHead.svelte';
	import StickyBar from '#lib/StickyBar.svelte';
	import SectionLinks from '#lib/SectionLinks.svelte';
	import Topic from '#lib/Topic.svelte';
	import CodeBlock from '#lib/CodeBlock.svelte';
	import Callout from '#lib/Callout.svelte';
	import BindSources from '#lib/diagrams/BindSources.svelte';
	import ErrorFlow from '#lib/diagrams/ErrorFlow.svelte';
	import { region } from '#lib/region.js';
	import dataSrc from '#samples/data/data.go?raw';
	import errsSrc from '#samples/errs/errs.go?raw';
	import respondSrc from '#samples/respond/respond.go?raw';

	const links = /** @type {Array<[string, string]>} */ ([
		['body', 'Body'], ['query', 'Query'], ['all', 'Everything at Once'], ['validate', 'Validation'], ['upload', 'Uploads'],
		['respond', 'Responses'], ['cookies', 'Cookies'], ['redirects', 'Redirects'], ['stream', 'Streaming'], ['errors', 'Errors'], ['panics', 'Panics']
	]);
	const curl = `curl localhost:3000/signup --json '{"name":"A","email":"nope","age":12}'
# 422 {"invalid":{"Age":"gte","Email":"email","Name":"min"}}`;
</script>

<Seo title="Data & Errors" description="Bind and validate request data in Fiber v3, send every kind of response, and handle errors in one place." />

<PageHead title="Data & Errors">Getting data in, sending answers out, and what to do when either goes wrong.</PageHead>
<StickyBar><div class="wrap"><SectionLinks {links} /></div></StickyBar>

<div class="wrap">
	<Topic id="body" title="Bind the Body">
		{#snippet text()}
			<p>Tag a struct, pass a pointer. Fiber picks the decoder from <code>Content-Type</code>.</p>
			<p>By default a body that won’t parse is a plain error, so the client sees a <code>500</code>. <code>WithAutoHandling</code> makes it the <code>400</code> it should be.</p>
		{/snippet}
		<CodeBlock code={region(dataSrc, 'body')} />
		<CodeBlock code={region(dataSrc, 'auto')} title="with a proper 400" />
	</Topic>

	<Topic id="query" title="Bind the Query">
		{#snippet text()}
			<p>Repeat a key to fill a slice. Set defaults right in the tag.</p>
			<p><code>?tags=go,web</code> stays one string unless you turn on <code>EnableSplittingOnParsers</code>.</p>
		{/snippet}
		<CodeBlock code={region(dataSrc, 'query')} />
	</Topic>

	<Topic id="all" title="Everything at Once">
		{#snippet text()}
			<p><code>All</code> fills one struct from every source, in a fixed order.</p>
			<Callout kind="warn" title="Fields leak across sources">
				<p>A field without a tag for a source still matches by its Go name. Block the sources you don’t want with <code class="whitespace-nowrap">"-"</code>, and never bind roles or user IDs this way.</p>
			</Callout>
		{/snippet}
		<BindSources />
		<CodeBlock code={region(dataSrc, 'all')} />
	</Topic>

	<Topic id="validate" title="Validation">
		{#snippet text()}
			<p>Fiber doesn’t ship a validator, just the socket for one. Plug it in once and every bind into a struct runs it.</p>
			<p>This uses <a href="https://github.com/go-playground/validator" target="_blank" rel="noopener">go-playground/validator</a>, the usual pick.</p>
		{/snippet}
		<CodeBlock code={region(dataSrc, 'validator')} title="plug it in" />
		<CodeBlock code={region(dataSrc, 'validate')} title="use it" />
		<CodeBlock code={curl} lang="shell" title="try it" />
	</Topic>

	<Topic id="upload" title="Uploads">
		{#snippet text()}
			<p>Files bind like any other form field. The size cap is <code>BodyLimit</code>, 4 MiB unless you raise it.</p>
			<p>The file name comes from the client. Treat it as a label, not a path.</p>
		{/snippet}
		<CodeBlock code={region(dataSrc, 'upload')} />
	</Topic>

	<Topic id="respond" title="Responses">
		{#snippet text()}
			<p>Set status and headers first, then return the call that writes the body.</p>
		{/snippet}
		<CodeBlock code={region(respondSrc, 'basics')} />
		<CodeBlock code={region(respondSrc, 'files')} title="files" />
		<CodeBlock code={region(respondSrc, 'format')} title="let the client choose" />
	</Topic>

	<Topic id="cookies" title="Cookies">
		{#snippet text()}
			<p><code>c.Cookies</code> reads, <code>c.Cookie</code> writes. Yes, one letter apart.</p>
		{/snippet}
		<CodeBlock code={region(respondSrc, 'cookies')} />
	</Topic>

	<Topic id="redirects" title="Redirects">
		{#snippet text()}
			<p>The default is <code>303 See Other</code>, right for “form saved, go look”. Use <code>301</code> or <code>308</code> when an address moved for good.</p>
			<p>Flash messages travel in a short-lived cookie.</p>
		{/snippet}
		<CodeBlock code={region(respondSrc, 'redirect')} />
	</Topic>

	<Topic id="stream" title="Streaming">
		{#snippet text()}
			<p>For exports too big to hold in memory. Flush as you go; a flush error means the client left.</p>
			<p>For live updates, use <a href="/recipes#sse">server-sent events</a>.</p>
		{/snippet}
		<CodeBlock code={region(respondSrc, 'stream')} />
	</Topic>

	<Topic id="errors" title="Errors">
		{#snippet text()}
			<p>Return errors. Don’t write error responses all over your handlers.</p>
			<p>One <code>ErrorHandler</code> then decides what the client sees, including for 404s, 405s, and bodies that are too big.</p>
		{/snippet}
		<ErrorFlow />
		<CodeBlock code={region(errsSrc, 'return')} title="in a handler" />
		<CodeBlock code={region(errsSrc, 'handler')} title="one place for all of them" />
	</Topic>

	<Topic id="panics" title="Panics">
		{#snippet text()}
			<p>Fiber doesn’t catch panics on its own. Without this, one nil map ends the whole process.</p>
			<p>It can’t help with goroutines you start yourself.</p>
		{/snippet}
		<CodeBlock code={region(errsSrc, 'recover')} />
	</Topic>
</div>
