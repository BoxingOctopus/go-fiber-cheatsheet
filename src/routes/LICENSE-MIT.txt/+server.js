// Serves LICENSE-MIT from the site itself, since the GitHub repo is private and a link to it would 404.
import text from '../../../LICENSE-MIT?raw';

export const prerender = true;

export function GET() {
	return new Response(text, { headers: { 'content-type': 'text/plain; charset=utf-8' } });
}
