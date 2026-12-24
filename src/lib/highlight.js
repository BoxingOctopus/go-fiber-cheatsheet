// Tiny syntax highlighter for the languages on this site. Returns HTML: input is escaped,
// then wrapped in <span class="tk-…"> tokens. Each language is a list of sticky regexes tried
// in order; it's tuned for short samples, not a full parser.

/** @param {string} s */
const esc = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');

const GO_KW = 'break|case|chan|const|continue|default|defer|else|for|func|go|goto|if|import|interface|map|package|range|return|select|struct|switch|type|var|nil|true|false';
const GO_TYPE = 'any|bool|byte|error|float64|int|int64|string|uint8';

/** @type {Record<string, Array<[RegExp, string]>>} */
const LANGS = {
	go: [
		[/\/\/.*/y, 'com'],
		[/"(?:[^"\\\n]|\\.)*"|`[^`]*`/y, 'str'],
		[new RegExp(`(?:${GO_KW})\\b`, 'y'), 'kw'],
		[new RegExp(`(?:${GO_TYPE})\\b`, 'y'), 'type'],
		[/[A-Za-z_]\w*(?=\()/y, 'fn'],
		[/[A-Za-z_]\w*/y, ''],
		[/\d[\d_.]*/y, 'num']
	],
	shell: [
		[/#.*/y, 'com'],
		[/"(?:[^"\\]|\\.)*"|'[^']*'/y, 'str'],
		[/(?<=^|\n|&& |\| )[\w./-]+/y, 'fn'],
		[/(?<=\s)--?[\w-]+/y, 'kw'],
		[/[\w./:@-]+/y, '']
	],
	docker: [
		[/#.*/y, 'com'],
		[/"[^"]*"/y, 'str'],
		[/(?:FROM|WORKDIR|COPY|RUN|EXPOSE|ENTRYPOINT|USER|AS)\b/y, 'kw'],
		[/[\w./:@-]+/y, '']
	],
	html: [
		[/\{\{.*?\}\}/y, 'fn'],
		[/<\/?[\w!]+[^>]*>/y, 'kw'],
		[/[\w]+/y, '']
	],
	js: [
		[/\/\/.*/y, 'com'],
		[/"(?:[^"\\\n]|\\.)*"|'(?:[^'\\\n]|\\.)*'|`[^`]*`/y, 'str'],
		[/(?:const|new|let|return|await|async|function)\b/y, 'kw'],
		[/[A-Za-z_$][\w$]*(?=\()/y, 'fn'],
		[/[A-Za-z_$][\w$]*/y, '']
	]
};

/** @param {string} code @param {string} lang */
export function highlight(code, lang) {
	const rules = LANGS[lang];
	if (!rules) return esc(code);
	let out = '';
	let i = 0;
	outer: while (i < code.length) {
		for (const [re, cls] of rules) {
			re.lastIndex = i;
			const m = re.exec(code);
			if (m && m[0]) {
				out += cls ? `<span class="tk-${cls}">${esc(m[0])}</span>` : esc(m[0]);
				i += m[0].length;
				continue outer;
			}
		}
		out += esc(code[i++]);
	}
	return out;
}
