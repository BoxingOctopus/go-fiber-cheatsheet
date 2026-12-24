<script>
	// A small sequence diagram. Steps run top to bottom between actors (by index).
	/** @type {{ actors: string[], steps: Array<{ from: number, to: number, text: string, mono?: boolean }>, label: string, caption?: string }} */
	let { actors, steps, label, caption } = $props();
	const W = 720;
	const ROW = 46;
	const col = (/** @type {number} */ i) => 90 + (i * (W - 180)) / (actors.length - 1);
	let h = $derived(70 + steps.length * ROW);
	let arrows = $derived(
		steps.map((s, i) => {
			const [x1, x2, y] = [col(s.from), col(s.to), 90 + i * ROW];
			const d = x2 > x1 ? -1 : 1; // which side of x2 the arrowhead sits on
			return { ...s, y, mid: (x1 + x2) / 2, path: `M${x1} ${y} H${x2 + d * 3} M${x2 + d * 11} ${y - 6} L${x2 + d * 2} ${y} L${x2 + d * 11} ${y + 6}` };
		})
	);
</script>

<figure class="fig">
	<div class="fig-scroll">
		<svg viewBox="0 0 {W} {h}" style="min-width:560px" role="img" aria-label={label}>
			{#each actors as a, i (a)}
				<path class="line" d="M{col(i)} 40 V{h - 6}" stroke-dasharray="2 5" />
				<path class={i ? 'box' : 'box-on'} d="M{col(i) - 75} 6 h160 l-9 36 h-160 z" />
				<text class={i ? '' : 'on'} x={col(i)} y="30" text-anchor="middle" font-size="16" font-weight="650">{a}</text>
			{/each}
			{#each arrows as a, i (i)}
				<path class={a.from ? 'line' : 'line-go'} d={a.path} />
				<text x={a.mid} y={a.y - 9} text-anchor="middle" font-size="14.5" class={['halo', a.mono && 'mono']}>{a.text}</text>
			{/each}
		</svg>
	</div>
	{#if caption}<figcaption>{@html caption}</figcaption>{/if}
</figure>
