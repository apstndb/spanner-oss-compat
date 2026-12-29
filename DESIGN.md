# Compatibility checks

## Scope

This repository tests specific open-source releases and snapshots against small synthetic Cloud Spanner GoogleSQL fixtures. [spanalyzer](https://github.com/apstndb/spanalyzer) owns its analyzer and generator, and [spanalyzer-research](https://github.com/apstndb/spanalyzer-research) holds broader runtime experiments. These checks run from an independent checkout.

## Evidence at each gate

1. L0 checks the Go VCS revision and clean flag of each `sqlc` binary, because separate builds can report the same CLI version. For each of 7 DDL inputs and 15 queries, [the baseline](cases/sqlc/expected.json) records parse output or an expected diagnostic. Queries also record analyzer and code-generation outcomes, and an empty list from a successful parse is tracked as a separate outcome. Type comparisons cover positional type shapes and exclude field labels, length, and nullability. Source hashes normalize the `sqlc` version banner. The `yo` generators use checksum-pinned Go modules and load DDL from files.
2. L1 compiles all successful outputs in both Go modules. An offline recorder stops each current `yo` index reader at `ReadUsingIndex` and checks table, index, and column order. Three separate packages keep only the first occurrence of each projected name, and the original generated packages stay unchanged. An isolated Go module keeps the current client dependency graph from replacing the historical client.
3. L2 starts an official Emulator 1.5.63 container and destroys it on exit. The native client runs all 15 original queries, and the SQL driver applies the seven DDL fixtures and their table definitions in one ordered batch. An applied result means the entire batch completed. The database option and the change stream use separate statements. The Emulator rejects the pipe query in this fixture, and the remaining native queries return the expected shapes. Both sets of 7 generated readers run through `database/sql` with `go-sql-spanner` v1.28.0. The `IDENTITY` fixture sets `default_sequence_kind` to `bit_reversed_positive` and reads both a non-NULL value and a NULL value.
4. L3 repeats the same checks on fresh single-server Spanner Omni 2026.r4-lts.5 and 2026.r6.3 containers. The launcher pins multi-platform image digests and publishes only a loopback port. It directs both Go modules to that local endpoint through `SPANNER_EMULATOR_HOST`, including for Omni. The Emulator starts with no instance, and Omni starts with an instance containing a `spanner-info` database. The runner checks the catalog before applying fixture DDL and removes the container and its anonymous volumes on exit.

The current `yo` L2 and L3 checks use Go Spanner v1.96.1 and separate databases to avoid name reuse after schema changes. Six scopes cover empty data, all rows, prefix, declared key, an extra primary key component, and a missing key. An explicit index key containing the primary key can accept the wider key. Of 218 calls, 193 succeed and 25 deliberately invalid reads must fail for key width. The historical control reads the same seeded `Items` database with Go Spanner v1.76.1.

## Reading the comparison

Each report covers one ordered batch of seven DDL fixtures, fifteen native queries, seven generated query pairs, ten `yo` readers, and twelve historical reads (four per setting with `GOOGLE_CLOUD_SPANNER_MULTIPLEXED_SESSIONS` unset, false, or true on each runtime). L2 and L3 check the original SQL even when generation fails. Two separate runtime differences appear. On the native pipe query, both Omni images return one INT64 value of 1 and the Emulator rejects it with `InvalidArgument`. Both `sqlc` builds produce an empty parse result. Separately, the historical `yo` v0.7.0 reads fail on Omni when session multiplexing is unset or false and pass across all three images when it is true. The ordered DDL batch and the other fourteen native queries pass the same checks, and the generated readers reproduce the same expected values, incorrect literals, and expected failures on all three images.

The [comparison](scripts/runtime_report.py) requires complete cases, matching generated source manifests, the current test harness, and the exact image pins. After the Go tests verify individual outcomes, it compares normalized values and result categories. It does not compare timing or raw request IDs. Any new difference, loss of an expected difference, or disagreement between the two Omni pins fails the comparison. These observations apply only to the pinned images and clients.

## Upstream constraints & workarounds

- The [direct parser check](probes/zetajones/parser_test.go) runs in its own Go module during L0, calling the parser version linked into each binary before comparing diagnostics with sqlc. The [managed snapshot](evidence/sqlc-20261229/README.md) records a separate GoogleSQL run. Its optional offline comparison reads local reports, rejects mismatched inputs, and adds no cloud access to any gate.
- [sqlc GoogleSQL support](https://github.com/sqlc-dev/sqlc/issues/1505) has several distinct stages. A skipped index in the type model does not imply a runtime result error, so compare the source SQL with the generated SQL before interpreting a difference. The [identifier quoting change](https://github.com/sqlc-dev/sqlc/commit/937613ee93eb74f3843b9243a35214b33a32e5ea) fixes the quoted `ALL` example. Explicitly selecting that column works on both builds. For `UNNEST`, the v1.32.0 release returns two literal strings and the main snapshot references an unknown identifier. The struct-array case separates an incorrect static shape from a limitation of the default SQL driver decoder.
- [yo #206](https://github.com/cloudspannerecosystem/yo/issues/206) concerns repeated columns in index projections. On four rows, the three original and reduced value counts are 12/8, 16/12, and 20/16. The interceptor counts value slots for these small unchunked inputs, and these counts do not measure bytes or latency. A generated `Find` method executes SQL, and its existence alone does not establish the physical access path.
- The [historical client](https://github.com/googleapis/google-cloud-go/blob/e59ac00a0153d33e5d09e02a54606d3d6932c7fb/spanner/client.go#L490-L495) reads `GOOGLE_CLOUD_SPANNER_MULTIPLEXED_SESSIONS`. The launcher clears inherited session settings. Leaving this variable unset or setting it to false produces four `InvalidArgument` session errors before decoding on each Omni image, and the Emulator returns the expected rows. Setting it to true returns the expected rows across all three images, separating historical session setup from the duplicate projection.

## Compare a new sqlc build

Supply absolute binary paths and full clean Go VCS commit IDs. The comparison writes a local report and exits nonzero on changed observations.

```sh
python3 scripts/sqlc_pair.py --left "$RELEASE" "$RELEASE_SHA" --right "$CANDIDATE" "$CANDIDATE_SHA" --out comparison.json
```

Regenerate the case index with `python3 scripts/matrix.py > cases/README.md` after editing expectations. For changed inputs, move the ignored `gen/` and `legacy/gen/` directories aside before rerunning L0.

Review the affected input, stage, diagnostic, and result values before updating a pin or expectation. The [sqlc](notices/sqlc.txt) and [yo](notices/yo.txt) notices cover the upstream tools. Generated source and run logs stay outside version control.
