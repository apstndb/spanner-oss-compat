"""Render the case index from the committed expectations."""
import json
from pathlib import Path


def matrix():
    sqlc = json.loads(Path("cases/sqlc/expected.json").read_bytes())
    members = json.loads(Path("cases/membership.json").read_bytes())["cases"]
    memefish = {c["id"]: c["memefish"] for c in members}
    yo = json.loads(Path("cases/yo/readers.json").read_bytes())

    def summary(stage, pair):
        labels = [side.get(stage, {}).get("status", "-") for side in pair]
        return labels[0] if labels[0] == labels[1] else " / ".join(labels)

    lines = [
        "# Case index", "",
        "<!-- Generated with python3 scripts/matrix.py > cases/README.md -->", "",
        "## Original inputs", "",
        "The memefish column applies to both pins. `ok` requires an error-free AST round trip. "
        "`at` means the parser recovered at the `@` token and returned a syntax error.", "",
        "The sqlc columns show [static outcomes](sqlc/expected.json) for the [22 inputs](sqlc/cases.json). "
        "A single label applies to both revisions. Paired labels show "
        + " / ".join("`" + ref[:8] + "`" for ref in sqlc["commits"]) + " in that order. "
        "A dash marks a stage outside the case. In Generate, `ok` means the tool produced a reader. "
        "The `unnest-star` and `struct-array` readers still return incorrect values or fail at runtime. "
        "See [the runtime checks](../DESIGN.md) for details.", "",
        "| Case | memefish | sqlc parse | Analyze | Generate |", "| --- | --- | --- | --- | --- |",
    ]
    for name, pair in sqlc["cases"].items():
        stages = [summary(key, pair) for key in ("parse", "analyze", "generate")]
        lines.append(f"| {name} | {memefish.get(name, 'ok')} | " + " | ".join(stages) + " |")
    lines.extend([
        "", "## Membership and subquery hints", "",
        "The [82 cases](membership.json) reuse `in-hint` from the original 22. "
        "GoogleSQL shows recorded parse results. The other columns show L0 expectations. "
        "`at` marks rejection at `@`, `param` at `@values`, and `cte` inside a nested `WITH`. "
        "A Go type means both sqlc revisions generate a reader preserving the original SQL. "
        "The last column covers only the 12 [runtime controls](../checks/membership_test.go).", "",
        "| Case | GoogleSQL | memefish | zetajones | sqlc | Native value / reader |",
        "| --- | --- | --- | --- | --- | --- |",
    ])
    for c in members:
        outcome = "-"
        if "value" in c:
            result = c["value"]
            reader = "no reader" if c["sqlc"] == "at" else "scan error" if result == "NULL" else result
            outcome = f"{result} / {reader}"
        lines.append(f"| {c['id']} | {c['reference']} | {c['memefish']} | {c['zetajones']} "
                     f"| `{c['sqlc']}` | {outcome} |")
    lines.extend([
        "", "## Direct parser controls", "",
        "The [100 synthetic inputs](parser.json) run only through the direct parsers, with source links giving "
        "syntax context (linked PRs may still be open). `reject` marks an input parse error, `partial` marks a "
        "zetajones error with a surviving statement, and `reparse` marks memefish output that fails to parse "
        "again. `type` loses the quoted PROTO name, `span` excludes the trailing comma, and `filter` inserts "
        "`WHERE`. A memefish `ok` includes an AST round trip, and a zetajones `ok` confirms one statement of "
        "the recorded kind with no error.", "",
        "| Case | Reference | memefish v0.9.0 | memefish main | zetajones v0.3.0 |",
        "| --- | --- | --- | --- | --- |",
    ])
    for case in json.loads(Path("cases/parser.json").read_bytes())["cases"]:
        source = case["source"]
        if source.startswith("https://"):
            label = "Spanner DDL" if source.startswith("https://docs.cloud.google.com/") else "GoogleSQL DML"
            if source.startswith("https://github.com/apstndb/spanalyzer-research/"):
                label = "Omni example"
            link = f"[{label}]({source})"
        else:
            kind, number = source.split("/")
            label = "PR" if kind == "pull" else "Issue"
            link = f"[{label} #{number}](https://github.com/cloudspannerecosystem/memefish/{source})"
        main = case["memefish"]
        release = "reject" if "release_error" in case else main
        zeta = "ok"
        if "zetajones_error" in case:
            zeta = "reject" if case["zetajones"] == "reject" else "partial"
        lines.append(f"| {case['id']} | {link} | {release} | {main} | {zeta} |")

    lines.extend([
        "", "## yo", "",
        "Each [reader](yo/readers.json) has a DDL fixture. The comparison packages preserve the first occurrence of each name.", "",
        "| DDL | Index | Projected columns in order | Repeated |", "| --- | --- | --- | --- |",
    ])
    for tc in yo:
        name = tc["case"]
        columns = ", ".join(tc["columns"])
        repeated = ", ".join(tc["duplicates"]) or "-"
        lines.append(f"| [{name}](yo/ddl/{name}.sql) | {tc['index']} | `{columns}` | {repeated} |")
    return "\n".join(lines) + "\n"


if __name__ == "__main__":
    print(matrix(), end="")
