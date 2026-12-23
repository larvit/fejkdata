import * as everything from "@larvit/fejkdata";
import { FejkdataError, isTemplate, load } from "@larvit/fejkdata";
import type { ColumnValue, FakeOptions, Fejkdata, FejkdataErrorKind, LoadOptions, RecordsOptions, RenderOptions, Result, ShippedPath } from "@larvit/fejkdata";

type Same<A, B> = (<T>() => T extends A ? 1 : 2) extends <T>() => T extends B ? 1 : 2 ? true : false;

function expectSame<_ extends true>() {}

expectSame<Same<keyof typeof everything, "FejkdataError" | "isTemplate" | "load">>();
expectSame<Same<typeof load, (options?: LoadOptions) => Promise<Result<Readonly<Fejkdata>>>>>();
expectSame<Same<typeof isTemplate, (text: string) => Result<boolean>>>();
expectSame<Same<LoadOptions, {
	data?: readonly string[];
	files?: Readonly<Record<string, string | Uint8Array>>;
}>>();
expectSame<Same<keyof Fejkdata, "render" | "fake" | "records" | "paths">>();
expectSame<Same<Fejkdata["render"], (template: string, options: RenderOptions) => Result<string>>>();
expectSame<Same<Fejkdata["fake"], (path: ShippedPath | (string & {}), options: FakeOptions) => Result<string>>>();
expectSame<Same<Fejkdata["paths"], () => Result<string[]>>>();
expectSame<Same<RenderOptions, {
	seed: number | bigint;
	today: string | Date;
	repeat?: number;
	format?: "text" | "csv" | "json" | "ndjson" | "pgcopy" | "sql" | "tsv";
}>>();
expectSame<Same<FakeOptions, { seed: number | bigint; today: string | Date }>>();
expectSame<Same<RecordsOptions, { seed: number | bigint; today: string | Date; repeat?: number }>>();
expectSame<Same<ColumnValue, string | number | bigint | boolean | null>>();
expectSame<Same<FejkdataErrorKind, "misuse" | "load" | "limit" | "internal" | "other">>();
expectSame<Same<ConstructorParameters<typeof FejkdataError>, [message: string, exitCode: number, kind: FejkdataErrorKind, options?: { cause?: unknown }]>>();
expectSame<Same<keyof FejkdataError, keyof Error | "exitCode" | "kind">>();
expectSame<Same<FejkdataError["exitCode"], number>>();
expectSame<Same<FejkdataError["kind"], FejkdataErrorKind>>();
expectSame<Same<Result<string>,
	| { readonly value: string; readonly warnings: readonly string[]; readonly error: undefined }
	| { readonly value: undefined; readonly warnings: readonly string[]; readonly error: FejkdataError }
>>();

const loaded = await load();
// @ts-expect-error: a load that failed holds no value
loaded.value.paths();
if (loaded.error) {
	throw loaded.error;
}
const fejkdata = loaded.value;
// @ts-expect-error: what load gives is frozen
fejkdata.paths = () => fejkdata.paths();
await load({ data: ["sv_SE", "misc"], files: { "mydata/users.json": "{}", "mydata/teams.json": new Uint8Array() } });
const day = { seed: 1, today: "2026-01-15" };
const { value: rendered, warnings, error: refused } = fejkdata.render("{/sv_SE.first-name}", day);
expectSame<Same<typeof warnings, readonly string[]>>();
// @ts-expect-error: a render that was refused holds no text
rendered.length;
if (!refused) {
	expectSame<Same<typeof rendered, string>>();
}
fejkdata.render("x", { seed: 2n ** 64n - 1n, today: new Date(0), repeat: 3, format: "text" });
fejkdata.fake("sv_SE.address.postal-code", day);
fejkdata.fake("mydata.users", { seed: 1n, today: new Date(0) });

const rows = fejkdata.records({
	format: "{/sv_SE.person as p}",
	hidden: { last: "{p.last}" },
	greeting: "Hej {p.first}",
	first: "{p.first}",
	score: "{/src.score}",
	person: "{p}",
	answer: 42,
	id: { format: "{seq()}", datatype: "integer" },
	share: { format: "{float(0,1,2)}", datatype: "number" },
	paid: { format: "{p}", p: ["true", "false"], datatype: "boolean" },
	color: { format: "{/sv_SE.color}", datatype: "string" },
	read: { format: "{/src.score}" },
	nothing: null,
	maybe: ["x", null],
	maybeId: [{ format: "{seq()}", datatype: "integer" }, null],
}, { ...day, repeat: 2 });
expectSame<Same<typeof rows, Result<{
	greeting: string;
	first: ColumnValue;
	score: ColumnValue;
	person: ColumnValue;
	answer: string;
	id: bigint;
	share: number;
	paid: boolean;
	color: string;
	read: ColumnValue;
	nothing: null;
	maybe: string | null;
	maybeId: bigint | null;
}[]>>>();

const declaredRows = fejkdata.records({
	hidden: { last: "x" },
	columns: { id: { format: "{seq()}", datatype: "integer" }, name: "Ada", gone: null },
	repeat: 1,
}, day);
expectSame<Same<typeof declaredRows, Result<{ id: bigint; name: string; gone: null }[]>>>();

const template = {
	format: "{/sv_SE.person as p}",
	hidden: { last: "{p.last}" },
	id: { format: "{seq()}", datatype: "integer" },
	name: "{p.first} {last}",
	member: { format: "{m}", m: ["true", "false"], datatype: "boolean" },
};
const heldRows = fejkdata.records(template, { ...day, repeat: 2 });
expectSame<Same<typeof heldRows, Result<{ id: ColumnValue; name: ColumnValue; member: ColumnValue }[]>>>();

const fixedTemplate = {
	format: "{/sv_SE.person as p}",
	hidden: { last: "{p.last}" },
	id: { format: "{seq()}", datatype: "integer" },
	name: "{p.first} {last}",
	member: { format: "{m}", m: ["true", "false"], datatype: "boolean" },
} as const;
const fixedRows = fejkdata.records(fixedTemplate, day);
expectSame<Same<typeof fixedRows, Result<{ id: bigint; name: string; member: boolean }[]>>>();

const shop = fejkdata.records({
	output: "sql",
	dataset: {
		customers: { columns: { id: { format: "{seq()}", datatype: "integer" }, name: "x {int(1,2)}" }, repeat: 2 },
		orders: { format: "", customer: "{/dataset.customers.name}", total: { format: "1", datatype: "number" }, per: "customers", output: { sql: { table: "t" } } },
		people: { format: "{/sv_SE.person}", repeat: 3 },
	},
}, day);
expectSame<Same<typeof shop, Result<{
	customers: { id: bigint; name: string }[];
	orders: { customer: ColumnValue; total: number }[];
	people: Record<string, ColumnValue>[];
}>>>();

const ownRepeat = fejkdata.records({ columns: { id: { format: "{seq()}", datatype: "integer" } }, repeat: 3, output: "csv" }, day);
expectSame<Same<typeof ownRepeat, Result<{ id: bigint }[]>>>();

const fieldsAndOutput = fejkdata.records({ format: "", per: "a b", repeat: 3, output: "csv" }, day);
expectSame<Same<typeof fieldsAndOutput, Result<{ per: string }[]>>>();

const untyped: Record<string, unknown> = JSON.parse("{}");
fejkdata.records(untyped, { ...day, repeat: 2 });

const textRows = fejkdata.records('{"columns": {"id": "{uuid()}"}}', day);
expectSame<Same<typeof textRows, Result<Record<string, ColumnValue>[]>>>();

const shipped: ShippedPath = "sv_SE.first-name";
void shipped;
// @ts-expect-error: no shipped path is spelled so
const unshipped: ShippedPath = "sv_SE.no-such-path";
void unshipped;

// @ts-expect-error: a path is a string
fejkdata.fake(5, day);
// @ts-expect-error: records takes no format
fejkdata.records('{"columns": {"id": "{uuid()}"}}', { ...day, format: "csv" });
// @ts-expect-error: each entry of a dataset holds its own repeat
fejkdata.records({ dataset: { a: { columns: { id: "{uuid()}" } } } }, { ...day, repeat: 2 });
// @ts-expect-error: fake takes no repeat
fejkdata.fake("misc.uuid", { ...day, repeat: 2 });
// @ts-expect-error: data is an array of module names
await load({ data: "sv_SE" });
// @ts-expect-error: a file is text or bytes
await load({ files: { "mydata/users.json": 5 } });
// @ts-expect-error: isTemplate reads a string
isTemplate(5);

const error = new FejkdataError("refused", 2, "misuse");
const anError: Error = error;
void anError;
// @ts-expect-error: exitCode is read-only
error.exitCode = 1;
// @ts-expect-error: kind is read-only
error.kind = "load";
// @ts-expect-error: no kind is spelled so
new FejkdataError("refused", 2, "template");
