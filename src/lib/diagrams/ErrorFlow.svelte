<figure class="fig">
	<div class="fig-scroll">
		<svg viewBox="0 0 760 270" style="min-width:640px" role="img" aria-label="A handler returning nil sends its response. A fiber.Error uses its own status. Any other error becomes a 500. A panic crashes the process unless recover turns it into an error.">
			<path class="line-go" d="M150 40 H560" />
			<path class="line" d="M150 105 H330 M150 170 H330 M500 105 H560 M500 170 H560" />
			<path class="line-bad" d="M150 235 H200" />
			<path class="line" d="M330 235 H420 V196" />
			<g font-size="16">
				<path class="box" d="M12 20 h140 l-10 40 h-140 z" /><text class="mono" x="24" y="46" font-size="14.5">return nil</text>
				<path class="box" d="M12 85 h140 l-10 40 h-140 z" /><text class="mono" x="24" y="111" font-size="14.5">*fiber.Error</text>
				<path class="box" d="M12 150 h140 l-10 40 h-140 z" /><text class="mono" x="24" y="176" font-size="14.5">other error</text>
				<path class="box" d="M12 215 h140 l-10 40 h-140 z" /><text class="mono" x="24" y="241" font-size="14.5">panic</text>

				<path class="box-on" d="M342 80 h166 l-28 116 h-166 z" />
				<text class="on" x="411" y="134" text-anchor="middle" font-weight="700">ErrorHandler</text>
				<text class="on mono" x="410" y="158" text-anchor="middle" font-size="13.5">func(c, err)</text>

				<path class="box" d="M212 215 h128 l-10 40 h-128 z" /><text class="mono" x="271" y="241" text-anchor="middle" font-size="14.5">recover</text>

				<text class="t-good" x="572" y="46" font-weight="700">what you wrote</text>
				<text x="572" y="111" font-weight="700">its status, its text</text>
				<text class="t-bad" x="572" y="176" font-weight="700">500</text>
				<text class="t-bad" x="440" y="241" font-weight="700">no recover: process exits</text>
			</g>
		</svg>
	</div>
	<figcaption>The defaults. The built-in handler sends <code>err.Error()</code> to the client, even for a 500, so write your own before you ship.</figcaption>
</figure>
