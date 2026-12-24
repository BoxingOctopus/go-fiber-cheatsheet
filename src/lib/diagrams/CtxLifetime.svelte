<figure class="fig">
	<div class="fig-scroll">
		<svg viewBox="0 0 760 230" style="min-width:640px" role="img" aria-label="Request A borrows c. When its handler returns, c goes back to the pool and request B reuses it. A goroutine from A that still holds a string from c now reads B's data.">
			<text x="0" y="52" font-size="15" class="dim">memory of c</text>
			<text x="0" y="152" font-size="15" class="dim">your goroutine</text>
			<path class="box-on" d="M130 28 h230 l-10 40 h-230 z" /><text class="on mono" x="236" y="54" text-anchor="middle" font-size="16">A: id = "42"</text>
			<path d="M420 28 h260 l-10 40 h-260 z" fill="var(--bad)" /><text class="mono" x="540" y="54" text-anchor="middle" font-size="16" style="fill:var(--surface)">B: id = "97"</text>
			<text x="384" y="96" text-anchor="middle" font-size="14" class="dim">handler A returns</text>
			<path class="line" d="M384 20 V80" stroke-dasharray="4 4" />
			<path class="line" d="M200 68 V147 H560" />
			<path class="line-bad" d="M560 147 V74" /><path class="line-bad" d="M553 83 L560 72 L567 83" />
			<circle cx="560" cy="147" r="6" fill="var(--bad)" />
			<text x="208" y="138" font-size="14.5" class="mono">go audit(id)</text>
			<text x="560" y="180" text-anchor="middle" font-size="16" font-weight="700" class="t-bad">reads "97"</text>
			<text x="0" y="216" font-size="14" class="dim">time runs left to right</text>
		</svg>
	</div>
	<figcaption>Strings from <code>c</code> point into a buffer that gets reused. That’s where the speed comes from, and also this bug.</figcaption>
</figure>
