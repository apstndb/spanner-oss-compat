"""Render the case index from the committed expectations."""
import json
from pathlib import Path


def matrix():
    sqlc = json.loads(Path("cases/sqlc/expected.json").read_bytes())
    yo = json.loads(Path("cases/yo/readers.json").read_bytes())

    def summary(stage, pair):
        labels = [side.get(stage, {}).get("status", "-") for side in pair]
        return labels[0] if labels[0] == labels[1] else " / ".join(labels)

    lines = [
        "# Case index", "",
        "<!-- Generated with python3 scripts/matrix.py > cases/README.md -->", "",
        "## sqlc", "",
        "The columns show [static outcomes](sqlc/expected.json) for the [22 inputs](sqlc/cases.json). "
        "A single label applies to both revisions. Paired labels show "
        + " / ".join("`" + ref[:8] + "`" for ref in sqlc["commits"]) + " in that order. "
        "A dash marks a stage outside the case. In Generate, `ok` means the tool produced a reader. "
        "The `unnest-star` and `struct-array` readers still return incorrect values or fail at runtime. "
        "See [the runtime checks](../DESIGN.md) for details.", "",
        "| Case | Parse | Analyze | Generate |", "| --- | --- | --- | --- |",
    ]
    for name, pair in sqlc["cases"].items():
        stages = [summary(key, pair) for key in ("parse", "analyze", "generate")]
        lines.append(f"| {name} | " + " | ".join(stages) + " |")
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
