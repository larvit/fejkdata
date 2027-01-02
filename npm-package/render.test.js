import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { Buffer } from "node:buffer";
import { readFileSync, rmSync, writeFileSync, writeSync } from "node:fs";
import test, { beforeEach } from "node:test";
import { fileURLToPath } from "node:url";
import { inspect } from "node:util";

import * as returning from "./index.js";

const { FejkdataError } = returning;

// Node's --test-timeout can't stop a test stuck in synchronous WebAssembly, so the Dockerfile kills
// the whole run instead. The last name printed here is then the test that hung.
beforeEach((t) => writeSync(2, `running ${t.name}\n`));

const DAY = "2026-01-15";
const PERSON = '{"format": "{/sv_SE.person as p}", "first": "{p.first}", "last": "{p.last}", "born": "{born(18,90,\'2006-01-02\')}"}';

// No call of the package throws: each returns { value, warnings, error }. The tests read an outcome as
// assert.equal and assert.throws take one, so unwrapped gives a result's value, or throws its error.
function unwrapped(result) {
	assert.deepEqual(Object.keys(result), ["value", "warnings", "error"]);
	assert.deepEqual(result.warnings, []);
	if (result.error === undefined) {
		return result.value;
	}
	assert.equal(result.value, undefined);
	assert.ok(result.error instanceof FejkdataError, result.error);
	throw result.error;
}

// A call that throws by itself fails the test, under a message no test expects.
function unwrapping(call) {
	const threw = () => assert.fail("the call threw, where it returns its error");
	return (...args) => {
		let result;
		try {
			result = call(...args);
		} catch {
			threw();
		}
		return result instanceof Promise ? result.then(unwrapped, threw) : unwrapped(result);
	};
}

const isTemplate = unwrapping(returning.isTemplate);
const load = async (...args) => {
	const loaded = await unwrapping(returning.load)(...args);
	return Object.fromEntries(Object.entries(loaded).map(([name, call]) => [name, unwrapping(call)]));
};
const fejkdata = await load();
const OPTIONS = { seed: 1, today: DAY };
const LISTED = goCLI("", "--list").split("\n").filter(Boolean);
const MODULES = [...new Set(LISTED.map((path) => path.split(".").slice(0, path.startsWith("geo.") ? 2 : 1).join(".")))];

// goCLI is what the Go build of the CLI, at $FEJKDATA_CLI, prints for template under flags.
function goCLI(template, ...flags) {
	return execFileSync(process.env.FEJKDATA_CLI, flags, { input: template, encoding: "utf8", maxBuffer: 1 << 28 });
}

for (const format of ["csv", "json", "ndjson", "pgcopy", "sql", "tsv"]) {
	for (const seed of [1, 7, 4242]) {
		test(`renders what the Go build prints, byte for byte, as ${format} under seed ${seed}`, () => {
			const want = goCLI(PERSON, "--seed", String(seed), "--today", DAY, "--repeat", "40", "--format", format);
			assert.equal(fejkdata.render(PERSON, { seed, today: DAY, repeat: 40, format }), want);
		});
	}
}

for (const locale of ["da_DK", "de_DE", "en_US", "et_EE", "fi_FI", "fr_FR", "lt_LT", "lv_LV", "nb_NO", "nn_NO", "sv_SE"]) {
	test(`renders the text the Go build prints for a person and an address of ${locale}`, () => {
		const template = `{/${locale}.person}, {/${locale}.address}\n`;
		const want = goCLI(template, "--seed", "3", "--today", DAY, "--repeat", "25");
		assert.equal(fejkdata.render(template, { seed: 3, today: DAY, repeat: 25 }), want);
	});
}

test("renders a hundred thousand rows as the Go build does", () => {
	const want = goCLI(PERSON, "--seed", "5", "--today", DAY, "--repeat", "100000", "--format", "csv");
	assert.equal(fejkdata.render(PERSON, { seed: 5, today: DAY, repeat: 100000, format: "csv" }), want);
});

test("the same seed and day render the same text, and another seed another", () => {
	const first = fejkdata.render("{/sv_SE.person}", { seed: 7, today: DAY });
	assert.equal(fejkdata.render("{/sv_SE.person}", { seed: 7, today: DAY }), first);
	assert.notEqual(fejkdata.render("{/sv_SE.person}", { seed: 8, today: DAY }), first);
});

test("a render doesn't leave anything behind for the next one", () => {
	const alone = fejkdata.render("{seq()} {/sv_SE.person}", { seed: 7, today: DAY });
	fejkdata.render("{seq()} {/en_US.person}", { seed: 9, today: "2001-02-03", repeat: 5 });
	assert.equal(fejkdata.render("{seq()} {/sv_SE.person}", { seed: 7, today: DAY }), alone);
});

test("load leaves no global of its own behind", () => {
	assert.equal("__fejkdataRun" in globalThis, false);
});

test("a result warns about each unique column that joins drawn parts, beside a value and beside an error", async () => {
	const { render, records } = (await returning.load()).value;
	const joined = `{"columns":{"n":{"format":"{w where length 1 to 2}{v}","w":["a","aa","aaa"],"v":["a","aa"],"unique":true}}}`;
	const warns = (result, opens) => {
		assert.equal(result.warnings.length, 1);
		assert.ok(result.warnings[0].startsWith(opens), result.warnings[0]);
		assert.throws(() => result.warnings.push("mine"), TypeError);
		return result;
	};
	const column = 'fejkdata: column "n" is unique and joins several drawn parts';
	assert.equal(warns(render(joined, { ...OPTIONS, format: "csv" }), column).error, undefined);
	assert.equal(warns(records(joined, OPTIONS), column).value.length, 1);
	const dataset = `{"output":"csv","dataset":{"s":${joined}}}`;
	assert.equal(warns(render(dataset, OPTIONS), "fejkdata: s: column").error, undefined);
	assert.match(warns(records(joined, { ...OPTIONS, repeat: -1 }), column).error.message, /repeat/);
	const stopped = warns(render(joined, { ...OPTIONS, format: "csv", repeat: 4 }), column);
	assert.match(stopped.error.message, /row 4/);
	assert.equal(stopped.value, undefined);
	assert.deepEqual(render("{/sv_SE.person}", OPTIONS).warnings, []);
});

test("a result, its warnings and what load gives are frozen, so no caller changes what another reads", async () => {
	const shared = await returning.load();
	const results = [shared, await returning.load({ data: 1 }), returning.isTemplate("{a}"), returning.isTemplate(1), shared.value.render("{", OPTIONS)];
	for (const result of results) {
		assert.throws(() => (result.value = "mine"), TypeError);
		assert.throws(() => result.warnings.push("mine"), TypeError);
	}
	assert.throws(() => (shared.value.render = () => "mine"), TypeError);
	const again = await returning.load();
	assert.deepEqual([Object.keys(unwrapped(again)), again.warnings], [["render", "fake", "records", "paths"], []]);
});

// unforeseen is the message of a result whose call met a failure the package can't recover from: an
// error of the kind "other", holding what the runtime threw as its cause. module is the import that
// returned it, since each import of the package has a FejkdataError of its own.
function unforeseen(result, module = returning) {
	assert.equal(result.value, undefined);
	assert.deepEqual(result.warnings, []);
	assert.ok(result.error instanceof module.FejkdataError, result.error);
	assert.deepEqual([result.error.kind, result.error.exitCode], ["other", 1]);
	assert.ok(result.error.cause instanceof Error);
	assert.equal(result.error.cause.message, result.error.message);
	return result.error.message;
}

test("a load that fails returns its error, and is tried again by the next call", async () => {
	const fresh = await import("./index.js?failing-load");
	const { compile } = WebAssembly;
	WebAssembly.compile = () => Promise.reject(new Error("no file"));
	try {
		assert.match(unforeseen(await fresh.load(), fresh), /no file/);
	} finally {
		WebAssembly.compile = compile;
	}
	const loaded = unwrapped(await fresh.load());
	assert.equal(unwrapped(loaded.render("{/sv_SE.person}", { seed: 7, today: DAY })), fejkdata.render("{/sv_SE.person}", { seed: 7, today: DAY }));
});

test("a runtime with no process.getBuiltinModule fetches the WebAssembly, as a browser does", async () => {
	const fresh = await import("./index.js?no-getbuiltinmodule");
	const { compileStreaming } = WebAssembly;
	const { getBuiltinModule } = process;
	WebAssembly.compileStreaming = async (response) => {
		await response.catch(() => {});
		throw new Error("streamed");
	};
	let loading;
	try {
		// load reads process.getBuiltinModule before it returns, so it is hidden only while load starts.
		process.getBuiltinModule = undefined;
		loading = fresh.load();
	} finally {
		process.getBuiltinModule = getBuiltinModule;
	}
	try {
		assert.equal(unforeseen(await loading, fresh), "streamed");
	} finally {
		WebAssembly.compileStreaming = compileStreaming;
	}
});

test("a program that stops while loading fails the load, and leaves no global behind", async () => {
	const fresh = await import("./index.js?stopping-load");
	const { Go } = globalThis;
	const { instantiate } = WebAssembly;
	globalThis.Go = class {
		importObject = {};
		run() {
			return Promise.resolve();
		}
	};
	WebAssembly.instantiate = () => Promise.resolve({});
	try {
		assert.match(unforeseen(await fresh.load(), fresh), /stopped while loading/);
	} finally {
		globalThis.Go = Go;
		WebAssembly.instantiate = instantiate;
	}
	assert.equal("__fejkdataRun" in globalThis, false);
});

test("an output longer than a JavaScript string holds is refused, each time, and the next render works", () => {
	const wide = "x".repeat(70000) + "\n";
	for (let i = 0; i < 2; i++) {
		assert.throws(
			() => fejkdata.render(wide, { seed: 1, today: DAY, repeat: 10000 }),
			(error) => error instanceof FejkdataError && error.exitCode === 1 && error.kind === "limit" && /512 MB/.test(error.message),
		);
	}
	assert.equal(fejkdata.render("{/misc.territory[SE].alpha2}", { seed: 1, today: DAY }), "SE");
});

test("a unique column prints each value once, and a row too many is misuse", () => {
	const template = '{"columns":{"code":{"format":"{letter}{digit}","letter":["A","B"],"digit":["1","2","3"],"unique":true}}}';
	const written = fejkdata.render(template, { seed: 1, today: DAY, repeat: 6, format: "csv" });
	assert.deepEqual(written.split("\n").filter(Boolean).sort(), ["A1", "A2", "A3", "B1", "B2", "B3", "code"]);
	assert.throws(
		() => fejkdata.render(template, { seed: 1, today: DAY, repeat: 7, format: "csv" }),
		(error) => error instanceof FejkdataError && error.exitCode === 2 && /\{seq\(\)\}/.test(error.message),
	);
});

test("a unique column refuses a repeat the template declares", () => {
	const template = '{"columns":{"code":{"format":"{letter}{digit}","letter":["A","B"],"digit":["1","2","3"],"unique":true}},"repeat":7,"output":"csv"}';
	assert.throws(
		() => fejkdata.render(template, { seed: 1, today: DAY }),
		(error) => error instanceof FejkdataError && error.exitCode === 2 && /prints 6 values.*7 rows.*\{seq\(\)\}/.test(error.message),
	);
});

test("an error leaves out the CLI's advice about a shell", () => {
	assert.throws(
		() => fejkdata.render("{/sv_SE.personnummer-12}", { seed: 1, today: DAY, format: "csv" }),
		(error) => error instanceof FejkdataError && error.exitCode === 1 && !/\n|shell/.test(error.message),
	);
});

for (const template of ["{/sv_SE.personnummer-12}", "{/sv_SE.color}"]) {
	test(`${template} under a format is misuse, though the CLI exits 1`, () => {
		assert.throws(() => fejkdata.render(template, { seed: 1, today: DAY, format: "json" }), errorOf("misuse", 1));
	});
}

test("a seed is a number or a bigint, up to 2^64 - 1", () => {
	const top = 18446744073709551615n;
	assert.equal(fejkdata.render("{uuid()}", { seed: top, today: DAY }), goCLI("{uuid()}", "--seed", String(top), "--today", DAY));
	assert.equal(fejkdata.render("{uuid()}", { seed: 12n, today: DAY }), fejkdata.render("{uuid()}", { seed: 12, today: DAY }));
});

test("a number too large to be exact is refused, naming bigint", () => {
	assert.throws(
		() => fejkdata.render("x", { seed: 2 ** 53, today: DAY }),
		(error) => error instanceof FejkdataError && error.exitCode === 2 && error.kind === "misuse" && /bigint/.test(error.message),
	);
});

test("today is the day builtins read, as a string or the UTC day of a Date", () => {
	const template = "{date(today,today,'2006-01-02')}";
	assert.equal(fejkdata.render(template, { seed: 1, today: DAY }), DAY);
	assert.equal(fejkdata.render(template, { seed: 1, today: new Date("2025-03-09T23:30:00Z") }), "2025-03-09");
	assert.equal(fejkdata.render(template, { seed: 1, today: new Date("2025-03-09T23:30:00-05:00") }), "2025-03-10");
});

test("a Date that holds no day is refused", () => {
	assert.throws(
		() => fejkdata.render("x", { seed: 1, today: new Date("nonsense") }),
		(error) => error instanceof FejkdataError && error.exitCode === 2 && /--today/.test(error.message),
	);
});

test("a template's own repeat and output hold where the options give none", () => {
	assert.equal(fejkdata.render('{"format": "{seq()} ", "repeat": 3}', { seed: 1, today: DAY }), "1 2 3 ");
	const template = '{"columns": {"id": "{seq()}"}, "repeat": 2, "output": "csv"}';
	assert.equal(fejkdata.render(template, { seed: 1, today: DAY }), "id\n1\n2\n");
	assert.equal(fejkdata.render(template, { seed: 1, today: DAY, repeat: undefined, format: undefined }), "id\n1\n2\n");
	assert.equal(fejkdata.render(template, { seed: 1, today: DAY, repeat: 1, format: "tsv" }), "id\n1\n");
});

test("repeat defaults to one render and format to text", () => {
	assert.equal(fejkdata.render("{/misc.territory[SE].alpha2} ", { seed: 1, today: DAY }), "SE ");
	assert.equal(fejkdata.render("{/misc.territory[SE].alpha2} ", { seed: 1, today: DAY, repeat: 3 }), "SE SE SE ");
});

test("text outside ASCII comes back whole", () => {
	assert.equal(fejkdata.render("Malmö 🙂 {/misc.territory[SE].alpha2}", { seed: 1, today: DAY }), "Malmö 🙂 SE");
});

test("a template that does not compile returns the Go error text and exit code 2", () => {
	assert.throws(
		() => fejkdata.render("{/nope.x}", { seed: 1, today: DAY }),
		(error) => {
			assert.ok(error instanceof FejkdataError);
			assert.equal(error.name, "FejkdataError");
			assert.equal(error.exitCode, 2);
			assert.equal(error.kind, "misuse");
			assert.equal(error.message, 'fejkdata: template: reference {/nope.x}: no entry "nope"');
			return true;
		},
	);
});

test("an option the Go build refuses returns its error text", () => {
	assert.throws(
		() => fejkdata.render("x", { seed: -1, today: DAY }),
		(error) => error instanceof FejkdataError && error.exitCode === 2 && error.kind === "misuse" && error.message === 'fejkdata: --seed needs an unsigned integer, got "-1"',
	);
});

test("a missing seed or day is refused, never filled in", () => {
	assert.throws(() => fejkdata.render("x", { today: DAY }), FejkdataError);
	assert.throws(() => fejkdata.render("x", { seed: 1 }), FejkdataError);
	for (const call of [() => fejkdata.render("x"), () => fejkdata.fake("sv_SE.time"), () => fejkdata.records("{/sv_SE.person}"), () => fejkdata.render("x", null)]) {
		assert.throws(call, (error) => errorOf("misuse", 2)(error) && error.message.includes("{ seed, today }"));
	}
});

test("a template that is not a string is refused, naming JSON.stringify", () => {
	assert.throws(() => fejkdata.render({ format: "x" }, { seed: 1, today: DAY }), (error) => errorOf("misuse", 2)(error) && /JSON\.stringify/.test(error.message));
});

test("the typed formats are the ones the Go build names", () => {
	const typed = readFileSync(new URL("./index.d.ts", import.meta.url), "utf8").match(/format\?: (.*);/)[1];
	const named = goCLI("", "--help").match(/output form: (.*)\n/)[1];
	assert.deepEqual(typed.match(/\w+/g).sort(), named.replace("(default)", "").replace(" or ", " ").match(/\w+/g).sort());
});

function errorOf(kind, exitCode) {
	return (error) => {
		assert.ok(error instanceof FejkdataError, error);
		assert.equal(error.kind, kind, error.message);
		assert.equal(error.exitCode, exitCode, error.message);
		return true;
	};
}

test("paths lists what the Go build lists", () => {
	assert.deepEqual(fejkdata.paths(), LISTED);
});

test("load with no argument gives the same object each time, and load with options a new one", async () => {
	const { value } = await returning.load();
	assert.equal((await returning.load()).value, value);
	assert.notEqual((await returning.load({})).value, value);
});

test("every load shares one compile of the WebAssembly", async (t) => {
	const fresh = await import("./index.js?one-compile");
	const compile = t.mock.method(WebAssembly, "compile");
	const compileStreaming = t.mock.method(WebAssembly, "compileStreaming");
	await Promise.all([fresh.load(), fresh.load({ data: ["misc"] }), fresh.load({ files: {} })]);
	await fresh.load({ data: ["sv_SE"] });
	assert.equal(compile.mock.callCount() + compileStreaming.mock.callCount(), 1);
});

test("naming every shipped module loads what load() does", async () => {
	assert.deepEqual((await load({ data: MODULES })).paths(), LISTED);
});

test("naming a module loads the modules it reads and leaves out the rest", async () => {
	const swedish = await load({ data: ["sv_SE"] });
	const paths = swedish.paths();
	assert.ok(paths.includes("sv_SE.address.postal-code"));
	assert.ok(paths.includes("geo.SE.address"));
	assert.ok(!paths.some((path) => path.startsWith("en_US.") || path.startsWith("geo.US.")));
	assert.equal(swedish.render("{/sv_SE.address}", OPTIONS), fejkdata.render("{/sv_SE.address}", OPTIONS));
});

test("a module name the package doesn't ship is refused, naming every shipped one", async () => {
	await assert.rejects(load({ data: ["sv_SE", "xx_XX"] }), (error) => {
		errorOf("misuse", 2)(error);
		assert.match(error.message, /"xx_XX"/);
		for (const name of MODULES) {
			assert.ok(error.message.includes(name), `${error.message} names ${name}`);
		}
		return true;
	});
});

for (const options of [5, "sv_SE", null, true]) {
	test(`load refuses options of ${inspect(options)}, naming the object it takes`, async () => {
		await assert.rejects(load(options), (error) => errorOf("misuse", 2)(error) && /load takes an object/.test(error.message));
	});
}

for (const data of ["sv_SE", [5], ["sv_SE", 5], [5, "sv_SE"], null, {}]) {
	test(`load refuses data of ${inspect(data)}, naming the array of module names it takes`, async () => {
		await assert.rejects(load({ data }), (error) => errorOf("misuse", 2)(error) && /data is an array of module names/.test(error.message));
	});
}

for (const files of ["mydata/team.json", 5, null, true]) {
	test(`load refuses files of ${inspect(files)}, naming the object of file names it takes`, async () => {
		await assert.rejects(load({ files }), (error) => errorOf("misuse", 2)(error) && /files is an object of file names/.test(error.message));
	});
}

const swedish = await load({ data: ["sv_SE"] });
const leftOut = {
	render: () => swedish.render("{/en_US.person}", OPTIONS),
	fake: () => swedish.fake("en_US.person", OPTIONS),
	records: () => swedish.records({ columns: { person: "{/en_US.person}" } }, OPTIONS),
};
for (const [call, run] of Object.entries(leftOut)) {
	test(`${call} reading a module that data leaves out is a load error, naming the module to add`, () => {
		assert.throws(run, (error) => errorOf("load", 2)(error) && error.message.endsWith('; add "en_US" to load\'s data'));
	});
}

test("a template refused for its own repeat is misuse, though it loads once a flag replaces that repeat", () => {
	assert.throws(() => swedish.render('{"format":"x","repeat":-1}', OPTIONS), (error) => errorOf("misuse", 2)(error) && /repeat/.test(error.message) && !/load's data/.test(error.message));
});

test("a geo module that data leaves out is named whole", async () => {
	const shared = await load({ data: ["misc"] });
	assert.throws(() => shared.render("{/geo.SE.address.locality}", OPTIONS), (error) => errorOf("load", 2)(error) && error.message.endsWith('; add "geo.SE" to load\'s data'));
});

test("a reference to no module is misuse, though data leaves modules out", () => {
	assert.throws(() => swedish.render("{/xx_XX.person}", OPTIONS), errorOf("misuse", 2));
});

test("a bad argument is misuse, though the template reads a module data leaves out", () => {
	assert.throws(() => swedish.render("{/en_US.person}", { seed: -1, today: DAY }), errorOf("misuse", 2));
});

test("a format fejkdata doesn't write is misuse, though the template reads a module data leaves out", () => {
	assert.throws(() => swedish.render("{/en_US.person}", { ...OPTIONS, format: "bogus" }), errorOf("misuse", 2));
});

test("files layer over the shipped data, as text or bytes", async () => {
	const mine = await load({
		data: ["sv_SE"],
		files: {
			"mydata/team.json": '["Red"]',
			"mydata/user.json": new TextEncoder().encode('{"format": "{/sv_SE.first-name} of {/mydata.team}"}'),
			"sv_SE/color.json": '["Ultraviolett"]',
		},
	});
	assert.ok(mine.paths().includes("mydata.user"));
	assert.match(mine.fake("mydata.user", OPTIONS), /^\S+ of Red$/);
	assert.equal(mine.fake("sv_SE.color", OPTIONS), "Ultraviolett");
	assert.equal(fejkdata.paths().includes("mydata.user"), false);
});

test("a Buffer changed after load doesn't change a later draw", async () => {
	const team = Buffer.from('["Red"]');
	const mine = await load({ files: { "mydata/team.json": team } });
	team.write('["Tan"]');
	assert.equal(mine.fake("mydata.team", OPTIONS), "Red");
});

test("a file that is no text or bytes, or whose path is none, is refused at load", async () => {
	await assert.rejects(load({ files: { "mydata/team.json": 5 } }), (error) => errorOf("misuse", 2)(error) && /files\["mydata\/team\.json"\] is a string or a Uint8Array/.test(error.message));
	await assert.rejects(load({ files: { "../team.json": "[]" } }), errorOf("misuse", 2));
});

test("a file that fails to load fails load, as a load error", async () => {
	await assert.rejects(load({ files: { "mydata/team.json": "[" } }), errorOf("load", 1));
});

const FAKED = {
	"sv_SE.address.postal-code": /^\d{3} \d{2}$/,
	"en_US.person": /^\S.* \S+$/,
	"misc.territory[SE].alpha2": /^SE$/,
};
for (const [path, shape] of Object.entries(FAKED)) {
	test(`fake draws a value of ${path}, the same for the same seed and day`, () => {
		assert.match(fejkdata.fake(path, OPTIONS), shape);
		assert.equal(fejkdata.fake(path, OPTIONS), fejkdata.fake(path, OPTIONS));
	});
}

test("fake reads a path with a leading slash", () => {
	assert.equal(fejkdata.fake("/sv_SE.person", OPTIONS), fejkdata.fake("sv_SE.person", OPTIONS));
});

for (const text of ["{/sv_SE.person}", "sv_SE.person} {/en_US.person", "sv_SE.nope", "sv_SE.first-name|/en_US.first-name", "sv_SE.person as p", "sv_SE.first-name where length 3", "//sv_SE.color"]) {
	test(`fake refuses ${JSON.stringify(text)}, which is no path to a value`, () => {
		assert.throws(() => fejkdata.fake(text, OPTIONS), errorOf("misuse", 2));
	});
}

test("a load keeps the data it was given, though the caller changes the array afterwards", async () => {
	const data = ["sv_SE"];
	const kept = await load({ data });
	data.push(5);
	data[0] = "misc";
	assert.match(kept.render("{/sv_SE.color}", OPTIONS), /\S/);
});

test("fake refuses a path that isn't a string", () => {
	assert.throws(() => fejkdata.fake(5, OPTIONS), (error) => errorOf("misuse", 2)(error) && /a path is a string/.test(error.message));
});

const TYPED = {
	columns: {
		zeta: "{/sv_SE.first-name}",
		id: { format: "{seq()}", datatype: "integer" },
		share: { format: "{float(0,1,2)}", datatype: "number" },
		paid: { format: "{p}", p: ["true", "false"], datatype: "boolean" },
		nothing: null,
		maybe: ["x", null],
		color: { format: "{/sv_SE.color}", datatype: "string" },
	},
};

test("records are the rows render writes as ndjson, each column read by its datatype", () => {
	const options = { seed: 4, today: DAY, repeat: 30 };
	const rows = fejkdata.records(TYPED, options);
	const written = fejkdata.render(JSON.stringify(TYPED), { ...options, format: "ndjson" }).trimEnd().split("\n").map((line) => JSON.parse(line));
	assert.equal(rows.length, 30);
	assert.deepEqual(rows.map((row) => ({ ...row, id: Number(row.id) })), written);
	for (const row of rows) {
		assert.deepEqual(Object.keys(row), ["zeta", "id", "share", "paid", "nothing", "maybe", "color"]);
		assert.equal(typeof row.id, "bigint");
		assert.equal(typeof row.share, "number");
		assert.equal(typeof row.paid, "boolean");
		assert.equal(row.nothing, null);
	}
	assert.ok(rows.some((row) => row.maybe === null) && rows.some((row) => row.maybe === "x"));
});

test("an integer column is a bigint, exact beyond 2^53", () => {
	const [row] = fejkdata.records({ columns: { big: { format: "9007199254740993", datatype: "integer" } } }, OPTIONS);
	assert.equal(row.big, 9007199254740993n);
});

test("records takes JSON text as it takes an object, and a lone reference as its record", () => {
	const options = { seed: 2, today: DAY, repeat: 3 };
	assert.deepEqual(fejkdata.records(JSON.stringify(TYPED), options), fejkdata.records(TYPED, options));
	const written = fejkdata.render("{/sv_SE.address}", { ...options, format: "ndjson" }).trimEnd().split("\n").map((line) => JSON.parse(line));
	assert.deepEqual(fejkdata.records("{/sv_SE.address}", options), written);
	assert.deepEqual(fejkdata.records('"{/sv_SE.address}"\n', options), written);
});

test("records gives one row unless repeat says otherwise", () => {
	assert.equal(fejkdata.records(TYPED, OPTIONS).length, 1);
	assert.deepEqual(fejkdata.records(TYPED, { ...OPTIONS, repeat: 0 }), []);
});

for (const template of [{ format: "x" }, '{"format": "{/nope.x}", "a": "b"}', "{/sv_SE.color}"]) {
	test(`records refuses ${JSON.stringify(template)} as misuse`, () => {
		assert.throws(() => fejkdata.records(template, OPTIONS), errorOf("misuse", 2));
	});
}

const SHOP = {
	dataset: {
		orders: { columns: { id: { format: "{seq()}", datatype: "integer" }, customer: "{/dataset.customers.name}" }, per: "customers", repeat: 2 },
		customers: { columns: { id: { format: "{seq()}", datatype: "integer" }, name: "{/sv_SE.person.first}" }, repeat: 3 },
	},
};

test("records over a dataset gives each entry's rows by name, parents first", () => {
	const drawn = fejkdata.records(SHOP, OPTIONS);
	assert.deepEqual(Object.keys(drawn), ["customers", "orders"]);
	assert.deepEqual(drawn.customers.map((row) => row.id), [1n, 2n, 3n]);
	assert.deepEqual(drawn.orders.map((row) => row.id), [1n, 2n, 3n, 4n, 5n, 6n]);
	assert.deepEqual([...new Set(drawn.orders.map((row) => row.customer))], [...new Set(drawn.customers.map((row) => row.name))]);
	assert.deepEqual(fejkdata.records(JSON.stringify(SHOP), OPTIONS), drawn);
});

test("records over a dataset gives the rows render writes", () => {
	const drawn = fejkdata.records(SHOP, OPTIONS);
	const written = fejkdata.render(JSON.stringify({ ...SHOP, output: "sql" }), OPTIONS);
	const rows = [...written.matchAll(/\((\d+), ?'(.*?)'\)/g)].map(([, id, name]) => [BigInt(id), name]);
	assert.deepEqual(rows, [...drawn.customers, ...drawn.orders].map((row) => [row.id, row.name ?? row.customer]));
});

test("records over a dataset keeps an entry of no rows and one named __proto__", () => {
	const drawn = fejkdata.records('{"dataset":{"none":{"columns":{"a":"x"},"repeat":0},"__proto__":{"columns":{"b":"y"}}}}', OPTIONS);
	assert.deepEqual(Object.entries(drawn), [["none", []], ["__proto__", [{ b: "y" }]]]);
});

test("records over a dataset refuses the repeat option, which counts one template's rows", () => {
	assert.throws(() => fejkdata.records(SHOP, { ...OPTIONS, repeat: 2 }), (error) => errorOf("misuse", 2)(error) && /"repeat"/.test(error.message) && /entry/.test(error.message) && !/--/.test(error.message));
});

test("records over a dataset names an entry's mistake, as misuse", () => {
	assert.throws(() => fejkdata.records({ dataset: { a: { columns: { id: "{nope}" } } } }, OPTIONS), (error) => errorOf("misuse", 2)(error) && /nope/.test(error.message));
});

test("the entries of a dataset share the 512 MB limit", () => {
	const wide = { columns: { wide: "x".repeat(70000) }, repeat: 5000 };
	assert.throws(() => fejkdata.records({ dataset: { a: wide, b: wide } }, OPTIONS), errorOf("limit", 1));
});

test("a parent whose rows pass 512 MB is refused as a limit before a child reads them, and the next call works", () => {
	const template = {
		output: "sql",
		dataset: {
			parents: { columns: { wide: "x".repeat(20000) }, repeat: 400000 },
			children: { columns: { of: "{/dataset.parents.wide}" } },
		},
	};
	const refusal = (error) => errorOf("limit", 1)(error) && /parents/.test(error.message) && /512 MB/.test(error.message);
	assert.throws(() => fejkdata.records(template, OPTIONS), refusal);
	assert.throws(() => fejkdata.render(JSON.stringify(template), OPTIONS), refusal);
	assert.equal(fejkdata.records(TYPED, OPTIONS).length, 1);
});

test("a parent of many short cells is refused as a limit before they fill the memory", () => {
	const keys = Array.from({ length: 40 }, (_, i) => `c${i}`);
	const columnsOf = (value) => Object.fromEntries(keys.map((key) => [key, value(key)]));
	const template = {
		dataset: {
			parents: { columns: columnsOf(() => "x"), repeat: 360000 },
			children: { columns: columnsOf((key) => `{/dataset.parents.${key}}`) },
		},
	};
	assert.throws(() => fejkdata.records(template, OPTIONS), errorOf("limit", 1));
	assert.equal(fejkdata.records(TYPED, OPTIONS).length, 1);
});

test("a dataset whose child needs a row far down its parent still names the module it misses", () => {
	const template = {
		output: "sql",
		dataset: {
			parents: { columns: { id: "{seq()}" }, repeat: 20000 },
			children: { columns: { name: "{/en_US.person.first}", of: "{/dataset.parents.id where length 5}" } },
		},
	};
	for (const run of [() => swedish.records(template, OPTIONS), () => swedish.render(JSON.stringify(template), OPTIONS)]) {
		assert.throws(run, (error) => errorOf("load", 2)(error) && error.message.endsWith('; add "en_US" to load\'s data'));
	}
});

const FOREIGN = { dataset: { people: { columns: { name: "{/en_US.person.first}" } } } };
for (const [call, run] of Object.entries({
	records: () => swedish.records(FOREIGN, OPTIONS),
	render: () => swedish.render(JSON.stringify({ ...FOREIGN, output: "sql" }), OPTIONS),
})) {
	test(`${call} of a dataset reading a module that data leaves out is a load error, naming the module to add`, () => {
		assert.throws(run, (error) => errorOf("load", 2)(error) && error.message.endsWith('; add "en_US" to load\'s data'));
	});
}

test("render of a dataset of several entries refuses csv, naming the formats one text can hold", () => {
	assert.throws(() => fejkdata.render(JSON.stringify({ ...SHOP, output: "csv" }), OPTIONS), (error) => errorOf("misuse", 2)(error) && /sql or pgcopy/.test(error.message));
});

test("records reads a template's own repeat, and the option replaces it", () => {
	const template = { ...TYPED, repeat: 3, output: "csv" };
	assert.equal(fejkdata.records(template, OPTIONS).length, 3);
	assert.equal(fejkdata.records(template, { ...OPTIONS, repeat: 2 }).length, 2);
	assert.deepEqual(fejkdata.records(template, OPTIONS), fejkdata.records(TYPED, { ...OPTIONS, repeat: 3 }));
});

test("records refuses a template's own repeat that is no count, as misuse", () => {
	assert.throws(() => fejkdata.records({ ...TYPED, repeat: -1 }, OPTIONS), (error) => errorOf("misuse", 2)(error) && /repeat/.test(error.message));
});

test("records refuses a template that fails on its first draw, though repeat is 0", () => {
	assert.throws(() => fejkdata.records("{/sv_SE.color}", { ...OPTIONS, repeat: 0 }), errorOf("misuse", 2));
});

for (const options of [{ seed: -1, today: DAY }, { seed: 1, today: "15/01/2026" }, { seed: 1, today: DAY, repeat: -1 }, { seed: 2 ** 53, today: DAY }, { today: DAY }]) {
	test(`records refuses the options ${JSON.stringify(options)} as misuse`, () => {
		assert.throws(() => fejkdata.records(TYPED, options), errorOf("misuse", 2));
	});
}

for (const template of [5, null, undefined]) {
	test(`records refuses a template of ${inspect(template)}, naming JSON text or an object`, () => {
		assert.throws(() => fejkdata.records(template, OPTIONS), (error) => errorOf("misuse", 2)(error) && /a record template is JSON text or an object/.test(error.message));
	});
}

const cyclic = { columns: { a: "x" } };
cyclic.self = cyclic;

for (const [held, template] of [["a bigint", { columns: { a: "x" }, repeat: 2n }], ["itself", cyclic]]) {
	test(`records refuses a template object holding ${held}, naming the template`, () => {
		assert.throws(() => fejkdata.records(template, OPTIONS), (error) => errorOf("misuse", 2)(error) && /record template/.test(error.message) && error.cause instanceof TypeError);
	});
}

test("records tells whitespace around a lone reference, as render does", () => {
	const written = () => fejkdata.render(" {/sv_SE.address} ", { ...OPTIONS, format: "ndjson" });
	const drawn = () => fejkdata.records(" {/sv_SE.address} ", OPTIONS);
	assert.throws(written, /the whitespace around \{\/sv_SE\.address\} makes it text/);
	assert.throws(drawn, (error) => errorOf("misuse", 2)(error) && /the whitespace around \{\/sv_SE\.address\} makes it text/.test(error.message));
});

test("records keeps a column named __proto__", () => {
	const [row] = fejkdata.records('{"columns": {"__proto__": "x", "a": "y"}}', OPTIONS);
	assert.deepEqual(Object.entries(row), [["__proto__", "x"], ["a", "y"]]);
});

test("records past 512 MB are refused as a limit, and the next call works", () => {
	assert.throws(() => fejkdata.records({ columns: { wide: "x".repeat(70000) } }, { ...OPTIONS, repeat: 10000 }), errorOf("limit", 1));
	assert.equal(fejkdata.records(TYPED, OPTIONS).length, 1);
});

for (const [cell, json] of [["null", "null"], ["empty", '""']]) {
	test(`records of 1024 ${cell} columns past 512 MB are refused as a limit before they are drawn`, () => {
		const template = `{"columns": {${Array.from({ length: 1024 }, (_, i) => `"c${i}": ${json}`).join(", ")}}}`;
		assert.throws(() => fejkdata.records(template, { ...OPTIONS, repeat: 20000 }), errorOf("limit", 1));
		assert.throws(() => fejkdata.records(template, { ...OPTIONS, repeat: Number.MAX_SAFE_INTEGER }), errorOf("limit", 1));
	});
}

const IS_TEMPLATE = JSON.parse(readFileSync(new URL("../testdata/is_template.json", import.meta.url), "utf8"));

for (const arg of IS_TEMPLATE.template) {
	test(`isTemplate takes ${JSON.stringify(arg)} as a template, as Go's IsTemplate does`, () => {
		assert.equal(isTemplate(arg), true);
	});
}

for (const arg of [...IS_TEMPLATE.path, ...Object.keys(IS_TEMPLATE.malformed)]) {
	test(`isTemplate takes ${JSON.stringify(arg)} as no template, as Go's IsTemplate does`, () => {
		assert.equal(isTemplate(arg), false);
	});
}

for (const arg of [5, null, ["{"], { includes: () => true }]) {
	test(`isTemplate refuses ${inspect(arg)}, which isn't a string`, () => {
		assert.throws(() => isTemplate(arg), (error) => errorOf("misuse", 2)(error) && /isTemplate reads a string/.test(error.message));
	});
}

// runBlocks runs each `js` block of markdown as a file of this folder, where the package's own name
// resolves. It fails unless the block prints the `text` block after it, and returns how many it ran.
function runBlocks(markdown) {
	const blocks = [...markdown.matchAll(/^```(\w+)\n(.*?)^```$/gms)].map(([, language, code]) => ({ language, code }));
	let ran = 0;
	blocks.forEach(({ language, code }, i) => {
		if (language !== "js") {
			return;
		}
		assert.equal(blocks[i + 1]?.language, "text", code);
		const file = new URL("./readme-block.mjs", import.meta.url);
		writeFileSync(file, code);
		const done = spawnSync(process.execPath, [fileURLToPath(file)], { encoding: "utf8" });
		rmSync(file);
		assert.equal(done.stderr, "", code);
		assert.equal(done.stdout, blocks[i + 1].code, code);
		ran++;
	});
	return ran;
}

test("a call that fails in a way the package can't recover from returns an error of the kind other", async () => {
	const { value } = await returning.load();
	const { fromEntries } = Object;
	Object.fromEntries = () => {
		throw new RangeError("out of memory");
	};
	let result;
	try {
		result = value.records({ columns: { a: "x" } }, OPTIONS);
	} finally {
		Object.fromEntries = fromEntries;
	}
	assert.equal(unforeseen(result), "out of memory");
});

test("a thrown value whose text can't be read still comes back as an error of the kind other", async () => {
	const { value } = await returning.load();
	const noText = Object.create(null);
	class NoMessage extends Error {
		get message() {
			throw new Error("no message");
		}
	}
	for (const thrown of [noText, new NoMessage()]) {
		const result = value.records(
			{ columns: { a: "x" } },
			{
				get seed() {
					throw thrown;
				},
			},
		);
		assert.equal(result.value, undefined);
		assert.deepEqual(result.warnings, []);
		assert.ok(result.error instanceof returning.FejkdataError);
		assert.equal(result.error.kind, "other");
		assert.equal(result.error.exitCode, 1);
		assert.equal(result.error.cause, thrown);
		assert.equal(result.error.message, "fejkdata: what was thrown has no text to read");
	}
});

test("the package's README prints what its text blocks show", () => {
	assert.equal(runBlocks(readFileSync(new URL("./README.md", import.meta.url), "utf8")), 10);
});

test("the repository's README prints what its text blocks show", () => {
	assert.equal(runBlocks(readFileSync(new URL("../README.md", import.meta.url), "utf8")), 1);
});

test("a js block with no text block after it fails", () => {
	assert.throws(() => runBlocks("```js\nconsole.log(1);\n```\n\nIt prints 1.\n"), assert.AssertionError);
});

test("a js block that prints something else fails", () => {
	assert.throws(() => runBlocks("```js\nconsole.log(1);\n```\n\n```text\n2\n```\n"), assert.AssertionError);
});
