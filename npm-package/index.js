import "./wasm_exec.js";

export class FejkdataError extends Error {
	constructor(message, exitCode, kind, options) {
		super(message, options);
		this.name = "FejkdataError";
		this.exitCode = exitCode;
		this.kind = kind;
	}
}

let starting;
let shipped;

export function load(options) {
	if (options === undefined) {
		shipped ??= loaded({}).then((result) => {
			if (result.error) {
				shipped = undefined;
			}
			return result;
		});
		return shipped;
	}
	return loaded(options);
}

export function isTemplate(text) {
	return outcome(() => templateShaped(text));
}

// outcome and failed are the one place that turns a throw into a result, so no call throws. The code below throws a
// FejkdataError for what it refuses, and the runtime throws anything else, as where the WebAssembly
// program doesn't start: a call returns either as its result's error.
//
// call gets the list its result's warnings come from, and adds to it whether it returns or throws.
function outcome(call) {
	const warnings = [];
	try {
		return resultOf(call(warnings), undefined, warnings);
	} catch (thrown) {
		return failed(thrown, warnings);
	}
}

function failed(thrown, warnings) {
	const error = thrown instanceof FejkdataError ? thrown : new FejkdataError(textOf(thrown), 1, "other", { cause: thrown });
	return resultOf(undefined, error, warnings);
}

// Reading a thrown value's message, or making it a string, runs that value's own code, which may throw too.
function textOf(thrown) {
	try {
		return String(thrown instanceof Error ? thrown.message : thrown);
	} catch {
		return "fejkdata: what was thrown has no text to read";
	}
}

// Every result is frozen, so that none differs from the one load() without options hands all its callers.
// The object load gives is shared with them, so it is frozen too. An error stays writable, so that a caller
// can add to its message.
const resultOf = (value, error, warnings = []) => Object.freeze({ value, warnings: Object.freeze(warnings), error });

const loaded = (options) => open(options).then((value) => resultOf(value), (thrown) => failed(thrown));

const misuse = (message, options) => new FejkdataError(message, 2, "misuse", options);

function templateShaped(text) {
	if (typeof text !== "string") {
		throw misuse("fejkdata: isTemplate reads a string");
	}
	if (text.includes("{")) {
		return true;
	}
	if (!['"', "["].includes(text.trimStart()[0])) {
		return false;
	}
	try {
		JSON.parse(text);
		return true;
	} catch {
		return false;
	}
}

async function open(options) {
	if (typeof options !== "object" || options === null) {
		throw misuse('fejkdata: load takes an object, such as { data: ["sv_SE"] }');
	}
	const { data, files = {} } = options;
	if (data !== undefined && !(Array.isArray(data) && data.every((name) => typeof name === "string"))) {
		throw misuse('fejkdata: data is an array of module names, such as ["sv_SE"]');
	}
	if (typeof files !== "object" || files === null) {
		throw misuse('fejkdata: files is an object of file names and their text, such as { "mydata/team.json": "[]" }');
	}
	const names = data === undefined ? null : [...data];
	const pairs = Object.entries(files).map(([path, body]) => [path, bytes(path, body)]);
	const bridge = await started();
	const opened = (call) => (...args) => bridge[call](names, pairs, ...args);
	answer(opened("check")());
	return Object.freeze({
		render: (template, options) => outcome((warnings) => render(opened("render"), template, options, warnings)),
		fake: (path, options) => outcome((warnings) => fake(opened("fake"), path, options, warnings)),
		records: (template, options) => outcome((warnings) => records(opened("records"), template, options, warnings)),
		paths: () => outcome((warnings) => answer(opened("paths")(), warnings).paths),
	});
}

function bytes(path, body) {
	if (typeof body === "string") {
		return new TextEncoder().encode(body);
	}
	if (body instanceof Uint8Array) {
		return new Uint8Array(body);
	}
	throw misuse(`fejkdata: files["${path}"] is a string or a Uint8Array`);
}

function started() {
	starting ??= start().catch((error) => {
		starting = undefined;
		throw error;
	});
	return starting;
}

async function start() {
	const go = new globalThis.Go();
	const instance = await WebAssembly.instantiate(await compiled(new URL("./fejkdata.wasm", import.meta.url)), go.importObject);
	return new Promise((resolve, reject) => {
		// The Go program can reach only globals, so it hands its functions over through this one.
		globalThis.__fejkdataRun = resolve;
		go.run(instance).then(() => reject(new Error("fejkdata: the WebAssembly program stopped while loading")), reject);
	}).finally(() => delete globalThis.__fejkdataRun);
}

// Node's fetch refuses a file: URL, so a runtime with Node's fs reads a file on disk. A browser fetches.
// wasm_exec.js gives a runtime with no process a stub of one, which has no getBuiltinModule.
async function compiled(url) {
	const fs = url.protocol === "file:" && globalThis.process.getBuiltinModule?.("node:fs/promises");
	return fs ? WebAssembly.compile(await fs.readFile(url)) : WebAssembly.compileStreaming(fetch(url));
}

function drawArguments(seed, today) {
	if (typeof seed === "number" && !Number.isSafeInteger(seed)) {
		throw misuse(`fejkdata: seed ${seed} is not a whole number from 0 to ${Number.MAX_SAFE_INTEGER}; write a seed above ${Number.MAX_SAFE_INTEGER} as a bigint, such as 9007199254740993n`);
	}
	const day = today instanceof Date && !Number.isNaN(today.getTime()) ? today.toISOString().slice(0, 10) : String(today);
	return [String(seed), day];
}

function drawOptions(options) {
	if (typeof options !== "object" || options === null) {
		throw misuse('fejkdata: the options are missing; pass { seed, today } last, such as { seed: 1, today: "2026-01-01" }');
	}
	return options;
}

const given = (option) => (option === undefined ? undefined : String(option));

function render(run, template, options, warnings) {
	const { seed, today, repeat, format } = drawOptions(options);
	if (typeof template !== "string") {
		throw misuse("fejkdata: a template is a string; pass an object through JSON.stringify first");
	}
	return answer(run(...drawArguments(seed, today), given(repeat), given(format), template), warnings).stdout;
}

function fake(run, path, options, warnings) {
	const { seed, today } = drawOptions(options);
	if (typeof path !== "string") {
		throw misuse("fejkdata: a path is a string, such as \"sv_SE.address.postal-code\"");
	}
	return answer(run(...drawArguments(seed, today), path), warnings).value;
}

const READ = { integer: BigInt, number: Number, boolean: (text) => text === "true", string: String };

function records(run, template, options, warnings) {
	const { seed, today, repeat } = drawOptions(options);
	const text = typeof template === "object" && template !== null ? written(template) : template;
	if (typeof text !== "string") {
		throw misuse("fejkdata: a record template is JSON text or an object");
	}
	const drawn = answer(run(...drawArguments(seed, today), given(repeat), text), warnings);
	return drawn.entries ? Object.fromEntries(drawn.entries.map((entry) => [entry.name, rowsOf(entry)])) : rowsOf(drawn);
}

function written(template) {
	try {
		return JSON.stringify(template);
	} catch (thrown) {
		throw misuse(`fejkdata: JSON.stringify refuses the record template: ${textOf(thrown)}`, { cause: thrown });
	}
}

function rowsOf({ names, types, values }) {
	const reads = types.map((type) => READ[type]);
	const rows = [];
	for (let i = 0; i < values.length; i += names.length) {
		rows.push(Object.fromEntries(names.map((name, j) => [name, values[i + j] === null ? null : reads[j](values[i + j])])));
	}
	return rows;
}

function answer(done, warnings) {
	for (const warning of done.warnings ?? []) {
		warnings.push(warning);
	}
	if (done.error) {
		throw new FejkdataError(done.error, done.exitCode, done.kind);
	}
	return done;
}
