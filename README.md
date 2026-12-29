# spanner-oss-compat

Reproduce how open-source tools behave on Cloud Spanner GoogleSQL. When a table has a column named `ALL` storing ordinary row data, a generated reader can compile, execute cleanly, and return the literal string `ALL`. This suite verifies both compilation and returned values.

## Run locally

Install Go 1.27.5, Python 3.10 or newer, Git, Make, and Bash. L2 also needs a local Docker daemon. Run these commands from the repository root with `SPANNER_EMULATOR_HOST` unset.

```sh
make tools
make l0
make l1
make l2
```

| Gate | Command | What it checks |
| --- | --- | --- |
| L0 | `make l0` | Build inputs, static SQL shapes and diagnostics, generated source fingerprints, and yo projections |
| L1 | `make l1` | Compile generated code in both Go modules and intercept `ReadUsingIndex` arguments offline |
| L2 | `make l2` | Execute the original SQL and generated readers on an isolated official Emulator 1.5.63 |

Tool setup (`make tools`) downloads pinned revisions to the local build area, and a fresh Go module cache requires network access. The database tests run on loopback with synthetic data, need no cloud credentials, and do not contact managed Spanner or Omni.

## Read the results

The [case index](cases/README.md) lists the outcomes by stage and the columns requested by each reader. A passing run confirms that the observed outputs match the recorded baseline. A fix to a known incompatibility also changes that baseline.

- **[sqlc](cases/sqlc/cases.json)** checks 22 cases against [v1.32.0](https://github.com/sqlc-dev/sqlc/commit/75191a250b5f7726179b8144639913b2daaa6da7) and a [pinned main snapshot](https://github.com/sqlc-dev/sqlc/commit/88419d897d20ccbe733ba3c5222ef7d3a1ee836d). Both accept the [identity example](https://github.com/sqlc-dev/sqlc/issues/1505#issuecomment-5334556915). Seven queries per revision produce Go readers. The main snapshot fixes the reserved-column `ALL` example. Both revisions still mishandle `SELECT *` over the two-field `UNNEST` fixture.
- **[yo #206](https://github.com/cloudspannerecosystem/yo/issues/206)** covers [ten generated readers](cases/yo/readers.json) from v0.11.0 and four historical reads with v0.7.0. Three readers request a column twice. Positional decoding succeeds. Ambiguous name lookup and struct decoding fail on the raw rows. Removing the repeated name in a comparison package preserves the decoded values and reduces the number of returned slots.

See [DESIGN.md](DESIGN.md) for evidence limits, build comparison steps, and baseline review guidance. [TODO.md](TODO.md) tracks follow-up work.
