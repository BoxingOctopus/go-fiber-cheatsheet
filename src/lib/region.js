/**
 * Pull one sample out of a Go source file. Samples are marked in the file with
 * `// region:name` and `// endregion`; the lines between are returned with their
 * shared indentation removed. An unknown name throws, so the build fails.
 * @param {string} src
 * @param {string} name
 */
export function region(src, name) {
	const lines = src.split('\n');
	const start = lines.findIndex((l) => l.trim() === `// region:${name}`);
	if (start < 0) throw new Error(`No region "${name}" in sample`);
	const end = lines.findIndex((l, i) => i > start && l.trim() === '// endregion');
	const body = lines.slice(start + 1, end);
	const indent = Math.min(...body.filter((l) => l.trim()).map((l) => /^\t*/.exec(l)?.[0].length ?? 0));
	return body.map((l) => l.slice(indent)).join('\n').trim();
}
