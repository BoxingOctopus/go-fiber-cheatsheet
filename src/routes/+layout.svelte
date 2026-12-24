<script>
	import '@fontsource-variable/exo-2/wght.css';
	import '@fontsource-variable/exo-2/wght-italic.css';
	import '@fontsource-variable/figtree/wght.css';
	import '@fontsource-variable/jetbrains-mono/wght.css';
	import '../app.css';
	import { page } from '$app/state';
	import { ThemeProvider, Navbar, NavBrand, Button, Dropdown, DropdownItem, Footer } from 'flowbite-svelte';
	import { Menu, X } from '@lucide/svelte';
	import ThemeToggle from '#lib/ThemeToggle.svelte';
	import { theme } from '#lib/flowbite-theme.js';
	import { nav, fiberVersion } from '#lib/site.js';

	let { children } = $props();
	let menuOpen = $state(false);

	let here = $derived(page.url.pathname.replace(/\/$/, '') || '/');
</script>

<ThemeProvider {theme}>
	<a href="#main" class="sr-only z-50 bg-white p-3 text-black focus:not-sr-only focus:absolute">Skip to content</a>
	<div class="band">
		<div class="wrap">
			<Navbar fluid class="bg-transparent px-0 py-3 sm:px-0 dark:bg-transparent" aria-label="Site">
				<NavBrand href="/" class="no-underline" aria-label="Go Fiber Cheat Sheet, home">
					<!-- The logo file has wide margins, so crop to the artwork. -->
					<img src="/fiber-logo-dark.svg" alt="Fiber" width="800" height="300" class="-my-3 -ml-1 h-[60px] w-auto" />
				</NavBrand>
				<div class="flex items-center gap-1">
					<div class="hidden items-center lg:flex">
						{#each nav as link (link.path)}
							<a
								href={link.path}
								aria-current={here === link.path ? 'page' : undefined}
								class="border-b-3 px-3 py-2 text-[15px] font-medium no-underline {here === link.path ? 'border-primary-500 text-white' : 'border-transparent text-[#a3bad1] hover:text-white'}">{link.label}</a>
						{/each}
					</div>
					<ThemeToggle />
					<div class="lg:hidden">
						<Button size="xs" class="border-0 bg-transparent p-2 text-white hover:bg-[#1a355a] dark:bg-transparent dark:hover:bg-[#1a355a]" aria-label="Menu" aria-haspopup="menu" aria-expanded={menuOpen}>
							{#if menuOpen}<X size={22} aria-hidden="true" />{:else}<Menu size={22} aria-hidden="true" />{/if}
						</Button>
						<Dropdown bind:isOpen={menuOpen} simple placement="bottom-end" activeUrl={here} class="z-50 w-56">
							{#each nav as link (link.path)}
								<DropdownItem href={link.path} onclick={() => (menuOpen = false)}>{link.label}</DropdownItem>
							{/each}
						</Dropdown>
					</div>
				</div>
			</Navbar>
		</div>
	</div>

	<main id="main">{@render children()}</main>

	<div class="wrap">
		<Footer class="mt-10 rounded-none border-t border-gray-200 bg-transparent px-0 py-7 text-sm text-muted shadow-none md:block md:px-0 md:py-7 dark:border-gray-700 dark:bg-transparent">
			<p class="max-w-none">
				Written for Fiber {fiberVersion}. For the full story, read the <a href="https://docs.gofiber.io" target="_blank" rel="noopener">official docs</a>.
			</p>
			<p class="mt-2 max-w-none">
				<a href="https://boxingoctop.us" target="_blank" rel="noopener">A Boxing Octopus Creative Project</a>, licensed under
				<a href="https://creativecommons.org/licenses/by-nc-sa/4.0/" target="_blank" rel="license noopener">CC BY-NC-SA 4.0</a>.
			</p>
			<p class="mt-2 max-w-none">
				The Fiber name and logo belong to the <a href="https://github.com/gofiber" target="_blank" rel="noopener">Fiber project</a>. They aren’t covered by the site’s licenses. This is an unofficial fan reference.
			</p>
			<div class="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2">
				<a href="https://creativecommons.org/licenses/by-nc-sa/4.0/" target="_blank" rel="license noopener">
					<img src="/cc-by-nc-sa.svg" width="120" height="42" alt="Creative Commons BY-NC-SA 4.0 license" />
				</a>
				<a href="/license-mit.txt" target="_blank" rel="license">Code samples: MIT</a>
			</div>
		</Footer>
	</div>
</ThemeProvider>
