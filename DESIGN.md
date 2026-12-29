# Compatibility checks

## Scope

This repository tests specific open-source releases and snapshots against small synthetic Cloud Spanner GoogleSQL fixtures. [spanalyzer](https://github.com/apstndb/spanalyzer) owns its analyzer and generator, and [spanalyzer-research](https://github.com/apstndb/spanalyzer-research) holds broader runtime experiments. These checks run from an independent checkout.

## Evidence at each gate

1. L0 checks the Go VCS revision and clean flag of each `sqlc` binary, because separate builds can report the same CLI version. For each of 7 DDL inputs and 15 queries, [the baseline](cases/sqlc/expected.json) records parse output or an expected diagnostic. Queries also record analyzer and code-generation outcomes, and an empty list from a successful parse is tracked as a separate outcome. Type comparisons cover positional type shapes and exclude field labels, length, and nullability. Source hashes normalize the `sqlc` version banner. The `yo` generators use checksum-pinned Go modules and load DDL from files.
2. L1 compiles all successful outputs in both Go modules. An offline recorder stops each current `yo` index reader at `ReadUsingIndex` and checks table, index, and column order. Three separate packages keep only the first occurrence of each projected name, and the original generated packages stay unchanged. An isolated Go module keeps the current client dependency graph from replacing the historical client.
3. L2 starts an official Emulator 1.5.63 container and destroys it on exit. The native client runs all 15 original queries, and DDL runs through the SQL driver. The Emulator rejects the pipe query in this fixture, and the remaining native queries return the expected shapes. Both sets of 7 generated readers run through `database/sql` with `go-sql-spanner` v1.28.0. The `IDENTITY` fixture sets `default_sequence_kind` to `bit_reversed_positive` and reads both a non-NULL value and a NULL value.

The current `yo` L2 checks use Go Spanner v1.96.1 and separate databases to avoid name reuse after schema changes. Six scopes cover empty data, all rows, prefix, declared key, an extra primary key component, and a missing key. An explicit index key containing the primary key can accept the wider key. Of 218 calls, 193 succeed and 25 deliberately invalid reads must fail for key width. The historical control reads the same seeded `Items` database with Go Spanner v1.76.1.

## Upstream constraints & workarounds

- [sqlc GoogleSQL support](https://github.com/sqlc-dev/sqlc/issues/1505) has several distinct stages. A skipped index in the type model does not imply a runtime result error, so compare the source SQL with the generated SQL before interpreting a difference. The [identifier quoting change](https://github.com/sqlc-dev/sqlc/commit/937613ee93eb74f3843b9243a35214b33a32e5ea) fixes the quoted `ALL` example. Explicitly selecting that column works on both builds. For `UNNEST`, the v1.32.0 release returns two literal strings and the main snapshot references an unknown identifier. The struct-array case separates an incorrect static shape from a limitation of the default SQL driver decoder.
- [yo #206](https://github.com/cloudspannerecosystem/yo/issues/206) concerns repeated columns in index projections. On four rows, the three original and reduced value counts are 12/8, 16/12, and 20/16. The interceptor counts value slots for these small unchunked inputs, and these counts do not measure bytes or latency. A generated `Find` method executes SQL, and its existence alone does not establish the physical access path.

## Compare a new sqlc build

Supply absolute binary paths and full clean Go VCS commit IDs. The comparison writes a local report and exits nonzero on changed observations.

```sh
python3 scripts/sqlc_pair.py --left "$RELEASE" "$RELEASE_SHA" --right "$CANDIDATE" "$CANDIDATE_SHA" --out comparison.json
```

Regenerate the case index with `python3 scripts/matrix.py > cases/README.md` after editing expectations. For changed inputs, move the ignored `gen/` and `legacy/gen/` directories aside before rerunning L0.

Review the affected input, stage, diagnostic, and result values before updating a pin or expectation. The [sqlc](notices/sqlc.txt) and [yo](notices/yo.txt) notices cover the upstream tools. Generated source and run logs stay outside version control.
