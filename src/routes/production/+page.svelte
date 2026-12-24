<script>
	import Seo from '#lib/Seo.svelte';
	import PageHead from '#lib/PageHead.svelte';
	import StickyBar from '#lib/StickyBar.svelte';
	import SectionLinks from '#lib/SectionLinks.svelte';
	import Topic from '#lib/Topic.svelte';
	import CodeBlock from '#lib/CodeBlock.svelte';
	import Callout from '#lib/Callout.svelte';
	import CtxLifetime from '#lib/diagrams/CtxLifetime.svelte';
	import Shutdown from '#lib/diagrams/Shutdown.svelte';
	import Prefork from '#lib/diagrams/Prefork.svelte';
	import { region } from '#lib/region.js';
	import main from '#samples/prod/main.go?raw';
	import unsafe from '#samples/prod/unsafe.go?raw';
	import dockerfile from '#samples/prod/Dockerfile?raw';

	const links = /** @type {Array<[string, string]>} */ ([
		['borrowed', 'Borrowed Memory'], ['limits', 'Limits'], ['shutdown', 'Shutdown'], ['health', 'Health Checks'],
		['proxy', 'Behind a Proxy'], ['tls', 'TLS'], ['prefork', 'Prefork'], ['docker', 'Docker'], ['checklist', 'Checklist']
	]);
</script>

<Seo title="Production" description="Run Fiber v3 in production: context memory rules, timeouts, graceful shutdown, health checks, proxies, TLS, prefork and Docker." />

<PageHead title="Production">The settings and surprises between “works on my machine” and a quiet pager.</PageHead>
<StickyBar><div class="wrap"><SectionLinks {links} /></div></StickyBar>

<div class="wrap">
	<Topic id="borrowed" title="Borrowed Memory">
		{#snippet text()}
			<p>The most famous Fiber bug. Values from <code>c</code> are only yours until the handler returns.</p>
			<p>Keeping one longer, in a goroutine, a map, or a queue? Copy it with <code>strings.Clone</code>. This goes for strings from <code>Bind</code> too.</p>
			<p><code>Immutable: true</code> copies context values for you, but not bound ones.</p>
		{/snippet}
		<CtxLifetime />
		<CodeBlock code={region(unsafe, 'unsafe')} />
	</Topic>

	<Topic id="limits" title="Set Limits">
		{#snippet text()}
			<p>Without timeouts, a client that sends one byte a minute can hold a connection forever.</p>
			<p>Streaming? <code>WriteTimeout</code> cuts long responses short, so size it with those in mind.</p>
		{/snippet}
		<CodeBlock code={region(main, 'config')} />
	</Topic>

	<Topic id="shutdown" title="Shut Down Cleanly">
		{#snippet text()}
			<p>Pass a context that ends on <code>SIGTERM</code>. Fiber stops taking connections and lets current requests finish.</p>
			<p>Keep <code>ShutdownTimeout</code> below what your platform allows. Kubernetes gives 30 seconds.</p>
		{/snippet}
		<Shutdown />
		<CodeBlock code={region(main, 'shutdown')} title="main.go" />
	</Topic>

	<Topic id="health" title="Health Checks">
		{#snippet text()}
			<p><strong>Live</strong> means “don’t restart me”. <strong>Ready</strong> means “send me traffic”.</p>
			<p>Leave the database out of the live check, or an outage there will restart every healthy pod.</p>
		{/snippet}
		<CodeBlock code={region(main, 'health')} />
	</Topic>

	<Topic id="proxy" title="Behind a Proxy">
		{#snippet text()}
			<p>Behind nginx or a load balancer, <code>c.IP()</code> is the proxy’s address. All your users then share one rate limit.</p>
			<Callout kind="warn" title="List only your own proxies">
				<p>Anyone can send <code>X-Forwarded-For</code>. Trust it from everywhere and clients get to pick their IP.</p>
			</Callout>
		{/snippet}
		<CodeBlock code={region(main, 'proxy')} />
	</Topic>

	<Topic id="tls" title="TLS">
		{#snippet text()}
			<p>Most setups end TLS at the proxy. If Fiber faces the internet itself, give it the files, or set <code>AutoCertManager</code> for Let’s Encrypt.</p>
			<p>Fiber speaks HTTP/1.1. For HTTP/2 or HTTP/3, put a proxy in front.</p>
		{/snippet}
		<CodeBlock code={region(main, 'tls')} />
	</Topic>

	<Topic id="prefork" title="Prefork">
		{#snippet text()}
			<p>One process per core, all on the same port. It can help on big machines with tiny, fast handlers.</p>
			<p>Measure first. Go already uses every core, and prefork splits everything you keep in memory.</p>
		{/snippet}
		<Prefork />
		<CodeBlock code={region(main, 'prefork')} />
	</Topic>

	<Topic id="docker" title="Docker">
		{#snippet text()}
			<p>A static binary on an image with no shell, running as a normal user.</p>
			<p>Listen on <code>:3000</code>, not <code>localhost:3000</code>, or nothing outside the container can reach it.</p>
		{/snippet}
		<CodeBlock code={dockerfile} lang="docker" title="Dockerfile" />
	</Topic>

	<Topic id="checklist" title="Before You Ship">
		{#snippet text()}
			<p>If you only read one section, make it this one.</p>
		{/snippet}
		<div class="topic-text">
			<ul>
				<li>Read, write, and idle timeouts are set.</li>
				<li><code>recover</code> is on, and the logger sits outside it.</li>
				<li>Your own <code>ErrorHandler</code> hides internal messages.</li>
				<li>Nothing from <code>c</code> escapes the handler without a copy.</li>
				<li>CORS lists real origins, not <code>*</code>, if cookies are involved.</li>
				<li>Session cookies are <code>HttpOnly</code> and <code>Secure</code>.</li>
				<li><code>TrustProxyConfig</code> names your proxies, or <code>TrustProxy</code> is off.</li>
				<li>Shared state lives in Redis or a database once you run two instances.</li>
				<li><code>pprof</code>, <code>expvar</code>, and <code>envvar</code> aren’t public.</li>
				<li><code>SIGTERM</code> drains requests instead of dropping them.</li>
			</ul>
		</div>
	</Topic>
</div>
