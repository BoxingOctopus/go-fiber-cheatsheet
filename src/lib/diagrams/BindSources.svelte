<script>
	const src = [
		['Path', '/users/42', 'uri'],
		['Body', '{"name":"Ada"}', 'json, form'],
		['Query', '?dry_run=true', 'query'],
		['Headers', 'X-Team: core', 'header'],
		['Cookies', 'theme=dark', 'cookie']
	];
</script>

<figure class="fig">
	<div class="fig-scroll">
		<svg viewBox="0 0 760 290" style="min-width:620px" role="img" aria-label="Bind().All fills a struct from five sources in order: path, body, query, headers, cookies.">
			{#each src as [name, sample, tag], i (name)}
				<g transform="translate(0 {i * 56})">
					<text x="0" y="36" font-size="26" font-weight="800" class="rank">{i + 1}</text>
					<path class="box" d="M46 10 h350 l-10 40 h-350 z" />
					<text x="58" y="36" font-size="17" font-weight="650">{name}</text>
					<text x="378" y="35" font-size="14" class="mono dim" text-anchor="end">{sample}</text>
					<path class="line-go" d="M398 30 C450 30 450 {145 - i * 56} 500 {145 - i * 56}" opacity={1 - i * 0.17} />
					<text x="136" y="35" font-size="13" class="mono dim">{tag}</text>
				</g>
			{/each}
			<path class="box-on" d="M514 95 h236 l-22 100 h-236 z" />
			<text class="on mono" x="621" y="139" font-size="17" text-anchor="middle">your struct</text>
			<text class="on" x="619" y="166" font-size="15" text-anchor="middle">first non-zero value wins</text>
		</svg>
	</div>
	<figcaption>Order of <code>c.Bind().All()</code>. A field that’s already filled is left alone by later sources.</figcaption>
</figure>
