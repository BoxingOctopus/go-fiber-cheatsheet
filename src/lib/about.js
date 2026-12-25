// The "what and why" section on the home page. Trusted, hand-written HTML.
export const about = {
	title: 'What Is Fiber, and Why Use It?',
	what: 'Fiber is a web framework for Go, modelled on Express. You get routing, middleware and JSON in a few lines, on top of fasthttp, a faster stand-in for Go’s own HTTP server.',
	why: [
		'<strong>It feels like Express.</strong> If you’ve written Node servers, you’ll be useful on day one.',
		'<strong>It’s quick.</strong> fasthttp reuses memory from one request to the next, so there’s less garbage to collect.',
		'<strong>The usual middleware is in the box.</strong> CORS, rate limits, sessions, caching and logging all ship with Fiber.',
		'<strong>It’s still Go.</strong> You get one binary, cheap goroutines and the same tools. New to it? Start with the <a href="https://golang.cheatsheets.boxingoctopus.io">Go sheet</a>.'
	],
	not: [
		'<strong>The standard library would do.</strong> <code>net/http</code> has matched methods and path parameters since Go 1.22. For a small API that’s often enough.',
		'<strong>You live on net/http middleware.</strong> Fiber isn’t built on <code>net/http</code>. There’s an <a href="/routing#nethttp">adaptor</a>, but it gives back some of the speed.',
		'<strong>The app itself has to speak HTTP/2.</strong> Fiber speaks HTTP/1.1. You can put a proxy in front, but gRPC needs its own server.'
	]
};
