<figure class="fig">
	<div class="fig-scroll">
		<svg viewBox="0 0 720 250" style="min-width:600px" role="img" aria-label="Route tree: app, then /api, then /v1. Under v1, /users is open and /admin runs requireAdmin before /users/:id.">
			<path class="line" d="M100 60 H140 M230 60 H270 M350 60 H400 M370 60 V170 H400" />
			<path class="line-go" d="M500 170 H540" />
			<g text-anchor="middle" font-size="16">
				<path class="box-on" d="M18 40 h90 l-10 40 h-90 z" /><text class="on mono" x="58" y="66">app</text>
				<path class="box" d="M148 40 h90 l-10 40 h-90 z" /><text class="mono" x="188" y="66">/api</text>
				<path class="box" d="M278 40 h80 l-10 40 h-80 z" /><text class="mono" x="313" y="66">/v1</text>
				<path class="box" d="M408 40 h110 l-10 40 h-110 z" /><text class="mono" x="458" y="66">/users</text>
				<path class="box" d="M408 150 h100 l-10 40 h-100 z" /><text class="mono" x="453" y="176">/admin</text>
				<path class="box" d="M548 150 h140 l-10 40 h-140 z" /><text class="mono" x="613" y="176">/users/:id</text>
			</g>
			<text class="dim" x="458" y="28" text-anchor="middle" font-size="14">open to everyone</text>
			<text x="520" y="222" text-anchor="middle" font-size="14">requireAdmin runs here, for all of /admin</text>
			<path class="line" d="M520 206 V178" stroke-dasharray="4 4" />
		</svg>
	</div>
	<figcaption>Middleware on a group covers that branch and nothing else.</figcaption>
</figure>
