<figure class="fig">
	<div class="fig-scroll">
		<svg viewBox="0 0 720 230" style="min-width:560px" role="img" aria-label="With prefork the parent starts one child process per core. The kernel spreads connections on port 3000 between them, and each child has its own memory.">
			<path class="box-on" d="M20 92 h120 l-10 40 h-120 z" /><text class="on mono" x="75" y="118" text-anchor="middle" font-size="16">:3000</text>
			<text class="dim" x="75" y="156" text-anchor="middle" font-size="14">the kernel picks</text>
			{#each [0, 1, 2, 3] as i (i)}
				<path class="line-go" d="M138 112 C220 112 200 {32 + i * 54} 290 {32 + i * 54}" />
				<path class="box" d="M304 {13 + i * 54} h180 l-9 38 h-180 z" />
				<text x="390" y={38 + i * 54} text-anchor="middle" font-size="16" font-weight="650">child {i + 1}</text>
				<text class="dim" x="500" y={38 + i * 54} font-size="14">own memory, own cache</text>
			{/each}
		</svg>
	</div>
	<figcaption>A counter in memory becomes four counters. Put anything shared in Redis or a database.</figcaption>
</figure>
