<figure class="fig">
	<div class="fig-scroll">
		<svg viewBox="0 10 760 154" style="min-width:640px" role="img" aria-label="On SIGTERM, OnPreShutdown runs, the server stops accepting and drains requests in flight, then OnPostShutdown runs and Listen returns.">
			<path class="line" d="M0 90 H750" />
			<path class="box-on" d="M10 70 h160 l-10 40 h-160 z" /><text class="on" x="85" y="96" text-anchor="middle" font-size="16" font-weight="650">serving</text>
			<path class="box" d="M210 70 h130 l-10 40 h-130 z" /><text class="mono" x="270" y="95" text-anchor="middle" font-size="14">PreShutdown</text>
			<path d="M350 70 h200 l-10 40 h-200 z" fill="#006a8a" /><text class="on" x="445" y="96" text-anchor="middle" font-size="16" font-weight="650">draining</text>
			<path class="box" d="M560 70 h140 l-10 40 h-140 z" /><text class="mono" x="625" y="95" text-anchor="middle" font-size="14">PostShutdown</text>
			<path class="line-bad" d="M188 40 V126" /><text x="188" y="28" text-anchor="middle" font-size="15" font-weight="700" class="t-bad">SIGTERM</text>
			<text x="445" y="136" text-anchor="middle" font-size="14" class="dim">no new connections,</text>
			<text x="445" y="155" text-anchor="middle" font-size="14" class="dim">up to ShutdownTimeout</text>
			<text x="625" y="136" text-anchor="middle" font-size="14" class="dim">close the database</text>
			<text x="736" y="60" text-anchor="end" font-size="14" class="mono">Listen returns</text>
			<path class="line" d="M728 68 V96" />
		</svg>
	</div>
</figure>
