<script>
	import Seo from '#lib/Seo.svelte';
	import PageHead from '#lib/PageHead.svelte';
	import StickyBar from '#lib/StickyBar.svelte';
	import SectionLinks from '#lib/SectionLinks.svelte';
	import Topic from '#lib/Topic.svelte';
	import CodeBlock from '#lib/CodeBlock.svelte';
	import Callout from '#lib/Callout.svelte';
	import Verb from '#lib/Verb.svelte';
	import RefTable from '#lib/RefTable.svelte';
	import RouteAnatomy from '#lib/diagrams/RouteAnatomy.svelte';
	import MatchMatrix from '#lib/diagrams/MatchMatrix.svelte';
	import GroupTree from '#lib/diagrams/GroupTree.svelte';
	import { region } from '#lib/region.js';
	import src from '#samples/routing/routing.go?raw';

	const code = (/** @type {string} */ name) => region(src, name);
	const links = /** @type {Array<[string, string]>} */ ([
		['anatomy', 'Anatomy'], ['methods', 'Methods'], ['params', 'Parameters'], ['matching', 'What Matches'], ['constraints', 'Constraints'],
		['order', 'Order'], ['groups', 'Groups'], ['mount', 'Sub-Apps'], ['named', 'Named Routes'], ['nethttp', 'net/http'], ['404', '404s']
	]);
	const constraints = /** @type {Array<[string, string]>} */ ([
		[':id<int>', 'Whole numbers, negatives too'],
		[':on<bool>', '<code>true</code>, <code>false</code>, <code>1</code>, <code>0</code>'],
		[':w<float>', '<code>3.14</code>'],
		[':id<guid>', 'A UUID'],
		[':name<alpha>', 'Letters only'],
		[':age<range(18,120)>', 'Also <code>min(18)</code> and <code>max(120)</code>'],
		[':code<len(6)>', 'Also <code>minLen</code>, <code>maxLen</code>, <code>betweenLen(3,8)</code>. Counts bytes.'],
		[':day<datetime(2006-01-02)>', 'A Go time layout. Inside <code>/:day&lt;…&gt;</code> strings, escape the dashes: <code>2006\\\\-01\\\\-02</code>'],
		[':tag<regex(^[a-z-]+$)>', 'Any regular expression. Anchor it, or it matches part of the value.']
	]);
</script>

<Seo title="Routing" description="Fiber v3 routing: methods, parameters, wildcards, constraints, groups, sub-apps, named routes and net/http handlers." />

<PageHead title="Routing">How a URL finds your handler, and why it sometimes finds the wrong one.</PageHead>
<StickyBar><div class="wrap"><SectionLinks {links} /></div></StickyBar>

<div class="wrap">
	<Topic id="anatomy" title="Anatomy of a Route" wide>
		<RouteAnatomy />
	</Topic>

	<Topic id="methods" title="Methods">
		{#snippet text()}
			<p class="flex flex-wrap gap-2"><Verb m="GET" /><Verb m="POST" /><Verb m="PUT" /><Verb m="PATCH" /><Verb m="DELETE" /></p>
			<p>One function per method. Each matches the exact path and nothing under it.</p>
			<p>Right path, wrong method? Fiber answers <code>405</code> with an <code>Allow</code> header for you.</p>
		{/snippet}
		<CodeBlock code={code('methods')} />
	</Topic>

	<Topic id="params" title="Parameters">
		{#snippet text()}
			<p>A parameter covers one path segment. A wildcard covers whatever is left.</p>
			<p>For numbers, skip <code>strconv</code> and use the generic helpers.</p>
		{/snippet}
		<CodeBlock code={code('params')} />
		<CodeBlock code={code('typed')} title="typed values" />
	</Topic>

	<Topic id="matching" title="What Matches What">
		{#snippet text()}
			<p><code>?</code> makes a value optional. <code>*</code> can be empty. <code>+</code> needs at least one character.</p>
			<p>Trailing slashes and letter case are ignored unless you turn on <code>StrictRouting</code> or <code>CaseSensitive</code>.</p>
		{/snippet}
		<MatchMatrix />
	</Topic>

	<Topic id="constraints" title="Constraints">
		{#snippet text()}
			<p>Limits on a parameter, checked while matching. Combine them with <code>;</code>.</p>
			<Callout kind="warn" title="Watch your spelling">
				<p>An unknown name, like <code>&lt;integer&gt;</code>, is ignored without a word. The route then takes anything.</p>
			</Callout>
		{/snippet}
		<CodeBlock code={code('constraints')} />
		<RefTable rows={constraints} heads={['Constraint', 'Accepts']} />
	</Topic>

	<Topic id="order" title="Order Matters">
		{#snippet text()}
			<p>Routes are tried in the order you register them, and the first match wins. Specific paths go first.</p>
		{/snippet}
		<CodeBlock code={code('order')} title="wrong" />
		<CodeBlock code={code('orderfix')} title="right" />
	</Topic>

	<Topic id="groups" title="Groups">
		{#snippet text()}
			<p>A shared prefix, with middleware that applies only inside it. This is how you guard <code>/admin</code> without touching the rest.</p>
		{/snippet}
		<GroupTree />
		<CodeBlock code={code('groups')} />
		<CodeBlock code={code('chain')} title="one path, many methods" />
	</Topic>

	<Topic id="mount" title="Sub-Apps">
		{#snippet text()}
			<p>A whole <code>fiber.App</code> can live under a prefix, with its own error handler and views. Good for keeping big projects apart.</p>
		{/snippet}
		<CodeBlock code={code('mount')} />
	</Topic>

	<Topic id="named" title="Named Routes">
		{#snippet text()}
			<p>Name a route once and build links from the name, so renaming a path doesn’t break them.</p>
		{/snippet}
		<CodeBlock code={code('named')} />
	</Topic>

	<Topic id="nethttp" title="net/http Handlers">
		{#snippet text()}
			<p>Standard library handlers go straight into <code>app.Get</code>. No adapter needed.</p>
			<p>They run slower than native ones and always end the chain, since they can’t call <code>c.Next()</code>. For middleware, use <code>adaptor.HTTPMiddleware</code>.</p>
		{/snippet}
		<CodeBlock code={code('nethttp')} />
	</Topic>

	<Topic id="404" title="Your Own 404">
		{#snippet text()}
			<p>Register it after every route. Or handle <code>fiber.ErrNotFound</code> in your <a href="/data#errors">error handler</a>, which covers the <code>405</code>s too.</p>
		{/snippet}
		<CodeBlock code={code('notfound')} />
	</Topic>
</div>
