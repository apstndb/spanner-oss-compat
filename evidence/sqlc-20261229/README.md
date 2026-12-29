# sqlc on managed Spanner, Omni, and the Emulator

On 2026-12-29 UTC, managed Spanner matched both Spanner Omni images on all 22 sqlc inputs and all seven pairs of generated Go readers. The official Emulator rejected the original pipe query. Everything else matched. On all four runtimes, the release readers for `reserved-star` and `unnest-star` silently returned literals.

## What ran

A dedicated temporary GoogleSQL database ran the [fixture setup](../../checks/sqlc_test.go) from [c29182f8](https://github.com/apstndb/spanner-oss-compat/tree/c29182f8456f7e18d213699fb7e0748c4355d808), substituting the assigned database name in the database option statement and expecting the pipe query to succeed. All seven DDL cases and their prerequisite tables ran in one ordered batch, with the database option and change stream applied separately. The database was deleted afterward and its absence verified. This comparison covers sqlc only.

The runs used `cloud.google.com/go/spanner` v1.96.1 and `go-sql-spanner` v1.28.0. Both sqlc binaries report v1.32.0, so the [case index](../../cases/README.md) distinguishes the release (`75191a25`) from pinned main (`88419d89`) by Go build metadata.

| Check | Managed | Omni 2026.r4-lts.5 | Omni 2026.r6.3 | Emulator 1.5.63 |
| --- | --- | --- | --- | --- |
| DDL fixtures in the successful batch | 7 | 7 | 7 | 7 |
| Original queries executed successfully | 15/15 | 15/15 | 15/15 | 14/15 |
| Original pipe query | x = 1 | x = 1 | x = 1 | InvalidArgument |
| Generated reader pairs matching the recorded managed outcomes, including errors | 7 | 7 | 7 | 7 |

## What the generated readers returned

Seven of the fifteen queries produced a reader in each build. Invoking each generated reader, including both a string and a NULL name for the by-ID case, executed 16 reader calls per runtime. The other eight queries still have native controls.

| Case | Original SQL | Release reader | Pinned main reader |
| --- | --- | --- | --- |
| alias | 1 | 1 | 1 |
| by-id | Matching key, `sample` or NULL | Both match | Both match |
| reserved-star | `not-the-column-name` | Literal `ALL` | Stored value |
| reserved-explicit | `not-the-column-name` | Stored value | Stored value |
| catalog-star | Boolean `ALL` is true for `TrackT` | String-to-bool conversion fails | true |
| unnest-star | `(1, "a")` and `(2, "b")` | Two literal `unnest` strings | Unknown identifier `unnest` |
| struct-array | `ARRAY<STRUCT<x INT64>>` | Driver error | Driver error |

A second pass executed the exact SQL from each generated Go constant through the native client alongside the original queries, comparing SQL text, field names, types, returned values, and RPC codes across runtimes. Generated keys were checked against the bound values before normalization, and rows were compared without ordering while retaining duplicates. Of 32 checks per runtime (16 original and 16 generated statements counting both keys), only the Emulator's original pipe query differed from managed Spanner.

For the affected star projections, the release build sends `"ALL"` and `"unnest"` as string literals, whereas the main build quotes those names as identifiers. That fixes the reserved column while leaving `unnest` unresolved. On the struct-array case, both generated statements returned the expected nested type through the native client, while static analysis reported `ARRAY<INT64>` and the generated readers separately failed in the SQL driver with `unsupported array element type ARRAY<STRUCT>`.

## Separate the parser from sqlc

Both sqlc builds link [zetajones v0.3.0](https://github.com/sqlc-dev/zetajones/tree/ce9da5ba26b5b3a86a00601f764bf7702091f68b). Calling `parser.Parse` directly on each of the 22 fixture inputs gives this breakdown.

- **8 direct syntax errors.** Tokens and positions matched both builds across two ON UPDATE statements, three interleave changes, two hinted queries, and GRAPH_TABLE. A non-nil error counts as a parse failure even if the parser returns a partial statement.
- **14 parsed statements (2 skipped, 12 nonempty).** For CREATE INDEX and the pipe query, [sqlc's converter](https://github.com/sqlc-dev/sqlc/blob/88419d897d20ccbe733ba3c5222ef7d3a1ee836d/internal/engine/googlesql/convert.go#L19-L58) yields a top-level TODO node that [sqlc skips](https://github.com/sqlc-dev/sqlc/blob/88419d897d20ccbe733ba3c5222ef7d3a1ee836d/internal/engine/googlesql/parse.go#L26-L47), so the CLI prints `[]` with exit status 0. The other 12 inputs produce nonempty output.
- **Information lost within a statement.** In a separate inspection of both syntax trees, zetajones retained the EXCEPT and REPLACE modifiers and sqlc emitted TODO expressions. We also changed only the identity counter from 11000 to 11001. That changed the zetajones tree and left the sqlc JSON identical. Index and counter metadata may be irrelevant to row typing.

### Why does GRAPH_TABLE fail?

The default `parser.Parse` call fails at `MATCH`. Running the same 22 inputs with [`ReserveGraphTable: true`](https://github.com/sqlc-dev/zetajones/blob/ce9da5ba26b5b3a86a00601f764bf7702091f68b/parser/parser.go#L413-L417) parses the graph query as `GraphTableQuery` while leaving the other seven syntax errors unchanged. A separate control highlights the tradeoff. Enabling this option causes `SELECT * FROM GRAPH_TABLE` to fail when `GRAPH_TABLE` is an unquoted table name.

To isolate the next stage, we rebuilt both sqlc revisions with a local Go overlay that replaces the usual `parser.Parse` call with `parser.ParseMultipleWithOptions(string(blob), parser.Options{ReserveGraphTable: true})`. Compared with the two unmodified builds, only the graph case changed across all 22 inputs. The [FROM converter](https://github.com/sqlc-dev/sqlc/blob/88419d897d20ccbe733ba3c5222ef7d3a1ee836d/internal/engine/googlesql/convert.go#L205-L229) produced a TODO node, and both analysis and generation stopped with `scope: unsupported FROM item *ast.TODO`. L0 checks the direct parser option and the unmodified sqlc builds, leaving these local overlay builds outside the gate.

## Compare with the saved results

The [local replay](local-replay.json) pins the original manifest and harness alongside the expanded local suite. When updating these pins, we compared the generated outputs against [the previous suite](https://github.com/apstndb/spanner-oss-compat/tree/dffccff9fc40418a3c7b1a480156b5ba443359fd). All 72 original generated files and notices matched byte for byte. The managed comparison still covers only the original 22 inputs and seven generated reader pairs. It excludes the new membership controls. The fingerprints cover the shared harness and generation inputs, including all of `cases/`. Changes to yo fixtures, `cases/parser.json` or the generated `cases/README.md` also require a new comparison before updating the pins.

Run these commands from the repository root after the [prerequisites](../../README.md#run-locally). L0 includes the [direct parser check](../../probes/zetajones/parser_test.go), and the offline comparison reads [29 saved outcomes](managed.json) alongside the three fresh L2/L3 reports while checking the generated source manifest and local harness hashes. The second pass above was a separate cross-check, and this offline comparison reads normalized results only. No command here contacts a managed database.

```sh
make tools
make l0
make l1
make compare
python3 scripts/compare_managed_sqlc.py
```
