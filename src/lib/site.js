/* global __SITE_URL__ */
// Site-wide metadata used by the nav, <Seo>, the sitemap and robots.txt.

export const siteName = 'Go Fiber Cheat Sheet';

/** The Fiber release the samples are compiled and tested against (samples/go.mod). */
export const fiberVersion = 'v3.8.0';

/** Absolute origin, e.g. "https://example.vercel.app", or '' when unknown (local dev). */
export const siteUrl = __SITE_URL__;

/** Social share image, served from /static. */
export const shareImage = {
	path: '/og-image.png',
	width: 1200,
	height: 630,
	alt: 'Go Fiber Cheat Sheet: routing, middleware, binding and recipes for Fiber v3'
};

/** Every page, in nav order. @type {Array<{ path: string, label: string }>} */
export const nav = [
	{ path: '/', label: 'Cheat Sheet' },
	{ path: '/routing', label: 'Routing' },
	{ path: '/middleware', label: 'Middleware' },
	{ path: '/data', label: 'Data & Errors' },
	{ path: '/recipes', label: 'Recipes' },
	{ path: '/production', label: 'Production' },
	{ path: '/upgrade', label: 'v2 to v3' }
];

export const pages = nav.map((p) => p.path);

/** @param {string} path */
export const absolute = (path) => (siteUrl ? siteUrl + path : path);
