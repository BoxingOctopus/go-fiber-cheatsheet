<script>
	// Interactive: step one request through a middleware stack and watch the order.
	import { Button, ButtonGroup } from 'flowbite-svelte';
	import { ChevronLeft, ChevronRight } from '@lucide/svelte';

	/** @typedef {{ at: number, back?: boolean, text: string, bad?: boolean }} Step */

	const layers = ['logger', 'recover', 'auth', 'handler'];
	/** @type {Record<string, { label: string, status: string, steps: Step[] }>} */
	const cases = {
		ok: {
			label: 'All good', status: '200 OK',
			steps: [
				{ at: 0, text: 'logger notes the start time, then calls c.Next().' },
				{ at: 1, text: 'recover sets a deferred recover(), then calls c.Next().' },
				{ at: 2, text: 'auth checks the token. It’s fine, so c.Next().' },
				{ at: 3, text: 'Your handler writes the JSON and returns nil.' },
				{ at: 2, back: true, text: 'auth returns what c.Next() gave it.' },
				{ at: 1, back: true, text: 'recover has nothing to catch.' },
				{ at: 0, back: true, text: 'logger writes: 200, 1.2ms.' }
			]
		},
		denied: {
			label: 'Bad token', status: '401 Unauthorized',
			steps: [
				{ at: 0, text: 'logger notes the start time, then calls c.Next().' },
				{ at: 1, text: 'recover sets a deferred recover(), then calls c.Next().' },
				{ at: 2, bad: true, text: 'auth returns fiber.ErrUnauthorized and never calls c.Next(). The handler doesn’t run.' },
				{ at: 1, back: true, bad: true, text: 'recover passes the error along. It wasn’t a panic.' },
				{ at: 0, back: true, bad: true, text: 'logger has the ErrorHandler answer now, so it can write: 401.' }
			]
		},
		panic: {
			label: 'Handler panics', status: '500 Internal Server Error',
			steps: [
				{ at: 0, text: 'logger notes the start time, then calls c.Next().' },
				{ at: 1, text: 'recover sets a deferred recover(), then calls c.Next().' },
				{ at: 2, text: 'auth checks the token. It’s fine, so c.Next().' },
				{ at: 3, bad: true, text: 'Your handler hits a nil map and panics.' },
				{ at: 1, back: true, bad: true, text: 'The panic flies past auth. recover catches it and returns it as an error.' },
				{ at: 0, back: true, bad: true, text: 'logger is outside recover, so it still gets to write: 500.' }
			]
		}
	};

	let which = $state('ok');
	let n = $state(0);
	let run = $derived(cases[which]);
	let step = $derived(run.steps[n]);
	let last = $derived(n === run.steps.length - 1);

	/** @param {string} key */
	function pick(key) {
		which = key;
		n = 0;
	}
	const reached = $derived(Math.max(...run.steps.slice(0, n + 1).map((s) => s.at)));
</script>

<figure class="fig">
	<ButtonGroup class="flex-wrap shadow-none" aria-label="Pick a request">
		{#each Object.entries(cases) as [key, c] (key)}
			<Button size="sm" color={which === key ? 'primary' : 'alternative'} class={which === key ? 'bg-primary-700 dark:bg-primary-700' : ''} aria-pressed={which === key} onclick={() => pick(key)}>{c.label}</Button>
		{/each}
	</ButtonGroup>

	<div class="layers mt-5" aria-hidden="true">
		{#each layers as name, i (name)}
			<div class={['layer', { reached: i <= reached, here: step.at === i, bad: step.at === i && step.bad }]} style:--i={i}>
				<span class="name">{name}</span>
				{#if step.at === i}<span class="way">{i === 3 ? 'your code' : step.back ? 'after c.Next()' : 'before c.Next()'}</span>{/if}
			</div>
		{/each}
	</div>

	<p class="mt-4 min-h-[3.4em]" aria-live="polite">
		<strong>{n + 1} of {run.steps.length}.</strong> {step.text}
		{#if last}<strong class={step.bad ? 'text-[var(--bad)]' : 'text-[var(--good)]'}>The client gets {run.status}.</strong>{/if}
	</p>
	<div class="mt-2 flex gap-2">
		<Button size="sm" color="alternative" class="whitespace-nowrap" disabled={n === 0} onclick={() => n--}><ChevronLeft size={16} class="shrink-0" aria-hidden="true" /> Back</Button>
		<Button size="sm" class="bg-primary-700 whitespace-nowrap dark:bg-primary-700" onclick={() => (last ? (n = 0) : n++)}>{last ? 'Start over' : 'Next step'} {#if !last}<ChevronRight size={16} class="shrink-0" aria-hidden="true" />{/if}</Button>
	</div>
</figure>

<style>
	.layers { display: grid; gap: 6px; }
	.layer { margin-inline: calc(var(--i) * clamp(8px, 4%, 34px)) 0; display: flex; justify-content: space-between; align-items: center; gap: 12px; min-height: 46px; padding: 6px 16px; background: var(--chip); color: var(--muted); border-radius: 3px; transition: background 0.18s, color 0.18s; }
	.layer.reached { color: var(--fg); }
	.layer.here { background: #006a8a; color: #fff; }
	.layer.here.bad { background: #a5341f; }
	.name { font: italic 700 18px var(--font-display); }
	.way { font: 500 13.5px var(--font-mono); }
</style>
