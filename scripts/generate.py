"""Prepare source-only inputs for L1 and L2. Run from the repository root."""

import json
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

from sqlc_pair import BIN, compare, digest, run

YO = Path("cases/yo")
YO_SUM = {
    "v0.11.0": "h1:8QigZx2RW/akFkTENx07jEQ4t8j0br0QU/nuTpuXH8k=",
    "v0.7.0": "h1:2lzXrCJNFM4E2ygitCi7ZajkCafXesTwaU4t4/5Pdsk=",
}
OUTPUTS = (Path("gen"), Path("legacy/gen"))
MANIFEST = Path("gen/manifest.json")
PROJECTION = re.compile(
    r'columns := \[\]string\{([^}]+)\}\s*decoder := \w+\(columns\)\s*'
    r'rows := db.ReadUsingIndex\(ctx, "(\w+)", "(\w+)", keys, columns\)'
)


def yo_tool(version):
    binary = (BIN / version / "yo").resolve(strict=True)
    stamp = run(binary.parent, "go", "version", "-m", binary)
    stamp.check_returncode()
    if ["mod", "go.mercari.io/yo", version, YO_SUM[version]] not in [
        line.split() for line in stamp.stdout.splitlines()
    ]:
        raise ValueError(f"Expected checksum-pinned yo {version}")
    return binary


def validate_projection(meta, source):
    match, = PROJECTION.finditer(source)
    cols = re.findall(r'"(\w+)"', match[1])
    duplicate = list(dict.fromkeys(c for i, c in enumerate(cols) if c in cols[:i]))
    if (cols != meta["columns"] or duplicate != meta["duplicates"]
            or (match[2], match[3]) != (meta["table"], meta["index"])
            or digest(match[0].encode()) != meta["snippet_sha256"]):
        raise ValueError(f"{meta['case']} changed projection: {match[0]}")
    # DESIGN.md, Upstream constraints & workarounds, yo #206.
    # Only the comparison package loses repeated lines in the column list.
    lines = match[1].splitlines(keepends=True)
    return source[:match.start(1)] + "".join(dict.fromkeys(lines)) + source[match.end(1):]


def generate_reader(binary, meta, parent, legacy=False):
    name = meta["case"]
    package = name.replace("-", "_")
    ddl = YO / "ddl" / (name + ".sql")
    if digest(ddl.read_bytes()) != meta["input_sha256"]:
        raise ValueError(f"DDL changed for {name}")
    dest = parent / package
    dest.mkdir(parents=True)
    subprocess.run([binary, "generate", ddl, "--from-ddl", "-o", dest],
                   check=True, timeout=90)
    files = list(dest.glob("*.yo.go"))
    src, = (p for p in files if PROJECTION.search(p.read_text()))
    reduced = validate_projection(meta, src.read_text())
    if not legacy and meta["duplicates"]:
        control = parent / ("reduced_" + package)
        shutil.copytree(dest, control)
        (control / src.name).write_text(reduced)
    print("yo", "legacy" if legacy else "current", name, meta["columns"])


def generate_yo(stage):
    readers = json.loads((YO / "readers.json").read_bytes())
    names = [r["case"] for r in readers]
    if (len(names) != 10 or len(set(names)) != 10
            or set(names) != {p.stem for p in (YO / "ddl").glob("*.sql")}
            or {r["case"] for r in readers if r["duplicates"]} != {"items", "big-pk", "schema-pk"}):
        raise ValueError("Expected ten distinct yo readers and three duplicate projections")
    current = yo_tool("v0.11.0")
    for meta in readers:
        generate_reader(current, meta, stage / "gen/yo")
    items, = (r for r in readers if r["case"] == "items")
    generate_reader(yo_tool("v0.7.0"), items, stage / "legacy/gen", legacy=True)


def manifest(root):
    paths = [p for rel in OUTPUTS for p in (root / rel).rglob("*")
             if p.is_file() and p != root / MANIFEST and p.name != ".DS_Store"]
    inputs = [p for p in Path("cases").rglob("*") if p.is_file() and p.name != ".DS_Store"]
    inputs += [Path("scripts/generate.py"),
               Path("scripts/sqlc_pair.py"), Path("notices/sqlc.txt"), Path("notices/yo.txt")]
    return {"inputs": {str(p): digest(p.read_bytes()) for p in sorted(inputs)},
            "sources": {str(p.relative_to(root)): digest(p.read_bytes()) for p in sorted(paths)}}


def verify(root=Path(".")):
    saved = json.loads((root / MANIFEST).read_bytes())
    if not saved["sources"] or saved != manifest(root):
        raise ValueError("Generated inputs changed or missing. Regenerate with make l0")
    print("Verified", len(saved["sources"]), "generated files")


def prepare():
    with tempfile.TemporaryDirectory(dir=".tmp") as tmp:
        stage = Path(tmp)
        report, changes = compare(None, stage / "gen/sqlc")
        Path(".tmp/sqlc.json").write_text(json.dumps(report, indent=2) + "\n")
        if changes:
            raise ValueError("sqlc differs from the recorded baseline")
        generate_yo(stage)
        for filename in ("sqlc.txt", "yo.txt"):
            shutil.copyfile(Path("notices") / filename, stage / "gen" / filename)
        (stage / MANIFEST).write_text(json.dumps(manifest(stage), indent=2) + "\n")
        # Leave an identical previous build alone. Do not overwrite local experiments.
        if MANIFEST.is_file() and MANIFEST.read_bytes() == (stage / MANIFEST).read_bytes():
            verify()
            return
        for rel in OUTPUTS:
            if rel.exists():
                raise FileExistsError(f"Move previous output {rel} aside before regenerating")
        for rel in OUTPUTS:
            (stage / rel).rename(rel)
    verify()


if __name__ == "__main__":
    if sys.argv[1:] == ["verify"]:
        verify()
    elif len(sys.argv) == 1:
        prepare()
    else:
        raise SystemExit("Usage: python3 scripts/generate.py [verify]")
