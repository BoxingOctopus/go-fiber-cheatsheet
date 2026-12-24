<script>
	import { Table, TableHead, TableHeadCell, TableBody, TableBodyRow, TableBodyCell } from 'flowbite-svelte';
	import Seo from '#lib/Seo.svelte';
	import PageHead from '#lib/PageHead.svelte';
	import StickyBar from '#lib/StickyBar.svelte';
	import SectionLinks from '#lib/SectionLinks.svelte';
	import Topic from '#lib/Topic.svelte';
	import CodeBlock from '#lib/CodeBlock.svelte';
	import Callout from '#lib/Callout.svelte';
	import { changes } from '#lib/changes.js';

	const links = /** @type {Array<[string, string]>} */ ([['tool', 'The Tool'], ...changes.map((c) => [c.id, c.title]), ['quiet', 'Quiet Changes']]);
	const tool = `go install github.com/gofiber/cli/fiber@latest
fiber migrate --to v3

git diff
go vet ./... && go test ./...`;
</script>

<Seo title="v2 to v3" description="Upgrade from Fiber v2 to v3: the migration tool, every common rename side by side, and the changes that won't show up as compile errors." />

<PageHead title="v2 to v3">The old way next to the new way. Also handy when a tutorial is from 2023.</PageHead>
<StickyBar><div class="wrap"><SectionLinks {links} /></div></StickyBar>

<div class="wrap">
	<Topic id="tool" title="Let the Tool Do It">
		{#snippet text()}
			<p>The CLI rewrites most of what’s on this page. Commit first, then read the diff.</p>
			<p>You need Go 1.26 or newer.</p>
		{/snippet}
		<CodeBlock code={tool} lang="shell" title="in your project" />
	</Topic>

	{#each changes as group (group.id)}
		<Topic id={group.id} title={group.title} wide>
			<div class="ref">
				<Table>
					<TableHead><TableHeadCell>v2</TableHeadCell><TableHeadCell>v3</TableHeadCell><TableHeadCell>Note</TableHeadCell></TableHead>
					<TableBody>
						{#each group.rows as [before, after, note] (before)}
							<TableBodyRow>
								<TableBodyCell class="w-[32%]"><code class="before">{before}</code></TableBodyCell>
								<TableBodyCell class="w-[36%]"><code>{after}</code></TableBodyCell>
								<TableBodyCell>{#if note}{@html note}{/if}</TableBodyCell>
							</TableBodyRow>
						{/each}
					</TableBody>
				</Table>
			</div>
		</Topic>
	{/each}

	<Topic id="quiet" title="Quiet Changes">
		{#snippet text()}
			<p>These compile fine and still behave differently.</p>
		{/snippet}
		<Callout kind="warn" title="Redirects send 303">
			<p>A <code>303</code> always becomes a <code>GET</code>. If an API client relied on <code>302</code>, set the status yourself.</p>
		</Callout>
		<Callout kind="warn" title="Old struct tags are ignored">
			<p>Forget to rename a <code>params</code> or <code>reqHeader</code> tag and the field just stays empty.</p>
		</Callout>
		<Callout kind="warn" title="Locals set by middleware moved">
			<p><code>c.Locals("requestid")</code> still compiles. It just returns <code>nil</code>.</p>
		</Callout>
	</Topic>
</div>

<style>
	.before { background: none; color: var(--bad); padding-inline: 0; }
</style>
