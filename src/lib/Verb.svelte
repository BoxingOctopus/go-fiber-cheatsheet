<script>
	/** @type {{ m: string }} */
	let { m } = $props();
	/** @type {Record<string, string>} */
	const colours = { GET: '#007fa3', POST: '#1f7a45', PUT: '#8a5a00', PATCH: '#8a5a00', DELETE: '#b3331f' };
</script>

<span class="verb" style:--verb={colours[m] ?? '#35506f'}><span>{m}</span></span>
