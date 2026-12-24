<script>
	import Seo from '#lib/Seo.svelte';
	import PageHead from '#lib/PageHead.svelte';
	import StickyBar from '#lib/StickyBar.svelte';
	import SectionLinks from '#lib/SectionLinks.svelte';
	import Topic from '#lib/Topic.svelte';
	import CodeBlock from '#lib/CodeBlock.svelte';
	import Callout from '#lib/Callout.svelte';
	import Sequence from '#lib/diagrams/Sequence.svelte';
	import { region } from '#lib/region.js';
	import crud from '#samples/crud/main.go?raw';
	import crudTest from '#samples/crud/main_test.go?raw';
	import auth from '#samples/auth/auth.go?raw';
	import redis from '#samples/auth/redis.go?raw';
	import realtime from '#samples/realtime/realtime.go?raw';
	import views from '#samples/views/views.go?raw';
	import layoutHtml from '#samples/views/views/layouts/main.html?raw';
	import indexHtml from '#samples/views/views/index.html?raw';
	import client from '#samples/client/client.go?raw';

	const links = /** @type {Array<[string, string]>} */ ([
		['crud', 'REST API'], ['testing', 'Testing'], ['jwt', 'JWT'], ['session', 'Sessions'], ['keys', 'API Keys'], ['csrf', 'CSRF'],
		['redis', 'Redis'], ['ws', 'WebSocket'], ['sse', 'Server-Sent Events'], ['views', 'Templates'], ['client', 'HTTP Client']
	]);
	const sseJs = `const events = new EventSource('/events');

events.addEventListener('tick', (e) => {
  console.log(JSON.parse(e.data).at);
});`;
</script>

<Seo title="Recipes" description="Working Fiber v3 recipes: a REST API with tests, JWT, sessions, API keys, Redis, WebSocket, server-sent events, templates and the HTTP client." />

<PageHead title="Recipes">Whole pieces you can lift: an API, logins, live updates, pages, and the tests.</PageHead>
<StickyBar><div class="wrap"><SectionLinks {links} /></div></StickyBar>

<div class="wrap">
	<Topic id="crud" title="A Small REST API">
		{#snippet text()}
			<p>The full file. It runs as is, with a map standing in for a database.</p>
			<ul>
				<li><code>NewApp()</code> is separate from <code>main()</code>, so tests can use it.</li>
				<li><code>&lt;int&gt;</code> on the routes means the ID is always a number.</li>
				<li>The mutex matters. Handlers run at the same time.</li>
			</ul>
		{/snippet}
		<CodeBlock code={crud} title="main.go" />
	</Topic>

	<Topic id="testing" title="Test It">
		{#snippet text()}
			<p><code>app.Test</code> sends a request through the whole app without opening a port. It gives up after one second unless you pass a <code>fiber.TestConfig</code>.</p>
		{/snippet}
		<CodeBlock code={crudTest} title="main_test.go" />
	</Topic>

	<Topic id="jwt" title="JWT">
		{#snippet text()}
			<p>Hand out a signed token at login, then guard a group with the middleware from <code>gofiber/contrib</code>.</p>
			<p>Always set <code>JWTAlg</code>. It pins the algorithm so the token doesn’t get to choose.</p>
			<p>A missing token is a <code>400</code>, a bad one is a <code>401</code>.</p>
		{/snippet}
		<Sequence
			actors={['Client', 'jwt middleware', 'Handler']}
			label="The client logs in and gets a token, then sends it as a Bearer header. The middleware checks it and passes the claims to the handler."
			steps={[
				{ from: 0, to: 2, text: 'POST /login', mono: true },
				{ from: 2, to: 0, text: 'signed token' },
				{ from: 0, to: 1, text: 'Bearer <token>', mono: true },
				{ from: 1, to: 2, text: 'valid: claims in c' },
				{ from: 2, to: 0, text: '200', mono: true }
			]}
		/>
		<CodeBlock code={region(auth, 'jwt')} />
	</Topic>

	<Topic id="session" title="Sessions">
		{#snippet text()}
			<p>For websites, a session cookie is simpler than a JWT, and you can log people out for real.</p>
			<Callout kind="warn" title="Set both cookie flags">
				<p><code>CookieHTTPOnly</code> and <code>CookieSecure</code> are off unless you turn them on.</p>
			</Callout>
		{/snippet}
		<CodeBlock code={region(auth, 'session')} />
	</Topic>

	<Topic id="keys" title="API Keys">
		{#snippet text()}
			<p>Hash both sides and compare in constant time, so response timing gives nothing away.</p>
		{/snippet}
		<CodeBlock code={region(auth, 'keyauth')} />
	</Topic>

	<Topic id="csrf" title="CSRF">
		{#snippet text()}
			<p>Using cookies for login? You need this. The token-free version reads headers that browsers set and pages can’t fake.</p>
			<p>The classic version with tokens is <code>csrf.New</code>.</p>
		{/snippet}
		<CodeBlock code={region(auth, 'csrf')} />
	</Topic>

	<Topic id="redis" title="Share State with Redis">
		{#snippet text()}
			<p>Sessions, limits, cache, and idempotency all take a <code>Storage</code>. One line moves them out of memory.</p>
		{/snippet}
		<CodeBlock code={region(redis, 'redis')} />
	</Topic>

	<Topic id="ws" title="WebSocket">
		{#snippet text()}
			<p>Two-way traffic: chat, games, editors. From <code>gofiber/contrib</code>.</p>
			<p>Browsers don’t apply CORS to WebSockets, so list your <code>Origins</code>.</p>
		{/snippet}
		<Sequence
			actors={['Browser', 'Fiber']}
			label="The browser asks to upgrade, Fiber answers 101, then both sides send messages at any time."
			steps={[
				{ from: 0, to: 1, text: 'GET /ws/lobby  Upgrade: websocket', mono: true },
				{ from: 1, to: 0, text: '101 Switching Protocols', mono: true },
				{ from: 0, to: 1, text: 'message' },
				{ from: 1, to: 0, text: 'message' },
				{ from: 1, to: 0, text: 'another, whenever it likes' }
			]}
		/>
		<CodeBlock code={region(realtime, 'ws')} />
	</Topic>

	<Topic id="sse" title="Server-Sent Events">
		{#snippet text()}
			<p>One-way updates over plain HTTP. The browser reconnects by itself. If you only push, start here.</p>
		{/snippet}
		<Sequence
			actors={['Browser', 'Fiber']}
			label="The browser makes one GET request and Fiber keeps the response open, sending events down it."
			steps={[
				{ from: 0, to: 1, text: 'GET /events', mono: true },
				{ from: 1, to: 0, text: 'event: tick', mono: true },
				{ from: 1, to: 0, text: 'event: tick', mono: true },
				{ from: 1, to: 0, text: 'and so on, over one response' }
			]}
		/>
		<CodeBlock code={region(realtime, 'sse')} />
		<CodeBlock code={sseJs} lang="js" title="in the browser" />
	</Topic>

	<Topic id="views" title="Templates">
		{#snippet text()}
			<p>Go’s own <code>html/template</code>, with layouts, baked into the binary. Values are escaped for you.</p>
			<p>For Django, Handlebars, or Pug syntax, swap the engine and keep <code>c.Render</code>.</p>
		{/snippet}
		<CodeBlock code={region(views, 'views')} title="main.go" />
		<CodeBlock code={layoutHtml} lang="html" title="views/layouts/main.html" />
		<CodeBlock code={indexHtml} lang="html" title="views/index.html" />
	</Topic>

	<Topic id="client" title="HTTP Client">
		{#snippet text()}
			<p>Fiber has one built in. Make a client once, share it, and close every response.</p>
		{/snippet}
		<CodeBlock code={region(client, 'client')} title="GET and decode" />
		<CodeBlock code={region(client, 'post')} title="quick POST" />
	</Topic>
</div>
