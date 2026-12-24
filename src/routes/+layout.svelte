<script>
	import '@fontsource-variable/exo-2/wght.css';
	import '@fontsource-variable/exo-2/wght-italic.css';
	import '@fontsource-variable/figtree/wght.css';
	import '@fontsource-variable/jetbrains-mono/wght.css';
	import '../app.css';
	import { ThemeProvider } from 'flowbite-svelte';
	import SiteHeader from '#lib/SiteHeader.svelte';
	import { theme } from '#lib/flowbite-theme.js';
	import { nav, fiberVersion } from '#lib/site.js';

	let { children } = $props();

	const links = nav.slice(1).map(({ path, label }) => ({ href: path, label }));
</script>

<ThemeProvider {theme}>
	<div class="site">
		<a class="skip-link" href="#main">Skip to content</a>

		<SiteHeader {links}>
			<!-- The logo file has wide margins, so .brand img crops to the artwork. -->
			{#snippet mark()}<img src="/fiber-logo-dark.svg" alt="Fiber Cheat Sheet, home" width="800" height="300" />{/snippet}
		</SiteHeader>

		<main id="main">{@render children()}</main>

		<footer class="site-footer">
			<div class="wrap">
				<div>
					<a href="https://creativecommons.org/licenses/by-nc-sa/4.0/" target="_blank" rel="license noopener">
						<img src="/cc-by-nc-sa.svg" alt="CC BY-NC-SA 4.0" width="100" height="35" />
					</a>
					<p>
						<a href="https://boxingoctop.us" target="_blank" rel="noopener">A Boxing Octopus Creative Project</a>.
						Licensed under <a href="https://creativecommons.org/licenses/by-nc-sa/4.0/" target="_blank" rel="license noopener">CC BY-NC-SA 4.0</a>, except for the Fiber name and logo.
						Code samples: <a href="/LICENSE-MIT.txt" target="_blank" rel="noopener">MIT</a>.
					</p>
				</div>
				<p class="trademark">
					An unofficial fan reference, written for Fiber {fiberVersion}. The Fiber name and logo belong to the
					<a href="https://github.com/gofiber" target="_blank" rel="noopener">Fiber project</a>. For the full story, read the <a href="https://docs.gofiber.io" target="_blank" rel="noopener">official docs</a>.
				</p>
			</div>
		</footer>
	</div>
</ThemeProvider>
