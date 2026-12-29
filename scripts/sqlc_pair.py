"""Compare actual GoogleSQL parser, analyzer and generator outcomes with the recorded baseline."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile

FIXTURES = Path("cases/sqlc")
BIN = Path(".tmp/bin")


def digest(data):
    return hashlib.sha256(data).hexdigest()


def run(directory, *args, sql=None):
    env = {k: os.environ[k] for k in ("PATH", "HOME", "TMPDIR", "LANG") if k in os.environ}
    env.update(GOTOOLCHAIN=os.environ.get("GOTOOLCHAIN", "local"), GOWORK="off",
               GOPROXY="off", GOMAXPROCS="2")
    proc = subprocess.run(args, cwd=directory, env=env, text=True, encoding="utf-8",
                          input=sql, capture_output=True, timeout=45)
    if proc.returncode < 0:
        raise RuntimeError(f"{args[0]} terminated by signal {-proc.returncode}")
    return proc


def identify(binary, revision):
    binary = Path(binary).resolve(strict=True)
    stamp = run(binary.parent, "go", "version", "-m", binary)
    stamp.check_returncode()
    if not any(line.split() == ["path", "github.com/sqlc-dev/sqlc/cmd/sqlc"]
               for line in stamp.stdout.splitlines()):
        raise ValueError(f"Not a sqlc command: {binary}")
    info = dict(re.findall(r"\b(vcs\.[a-z]+)=(\S+)", stamp.stdout))
    if info.get("vcs.revision") != revision or info.get("vcs.modified") != "false":
        raise ValueError(f"Expected clean commit {revision}. Found {info}")
    version = run(binary.parent, binary, "version")
    version.check_returncode()
    return {"revision": revision, "version": version.stdout.strip(),
            "sha256": digest(binary.read_bytes())}


def column_type(t):
    if not t:
        return "?"
    name = t["name"].upper()
    if name in ("ARRAY", "STRUCT"):
        args = (column_type(a.get("type")) for a in t.get("args", []))
        return name + "<" + ",".join(args) + ">"
    return name


def reader_status(src, check_quote):
    if not re.search(r"func \(q \*Queries\) Probe\(", src):
        return "missing-method"
    statement = src.split("const probe = ", 1)[-1].split("\n\n", 1)[0]
    if check_quote and '"ALL"' in statement:
        return "string-for-column"
    return "ok"


def probe(exe, case, schemas, directory):
    def command(*args, sql=None):
        r = run(directory, exe, *args, sql=sql)
        if r.returncode:
            error = r.stderr.replace(str(directory.resolve()), "<case>").strip()
            error = re.sub(r"\S*/sqlc-[a-z-]+-\d+(\.sql)?", "<stdin>", error)
            return {"status": "error", "exit": r.returncode, "error": error}, None
        return {"status": "ok", "exit": 0}, r.stdout

    sql = case["sql"]
    result = {}
    r, raw = command("parse", "--dialect", "googlesql", sql=sql)
    if raw is not None:
        ast = json.loads(raw)
        if not isinstance(ast, list):
            raise ValueError(f"Unexpected AST for {case['id']}")
        r["nodes"] = len(ast)
        if not ast:
            r["status"] = "empty"
        r["sha256"] = digest(raw.encode())
    result["parse"] = r
    if case["kind"] == "ddl":
        return result

    (directory / "schema.sql").write_text(schemas[case["schema"]], encoding="utf-8")
    query = "-- name: Probe " + case.get("cmd", ":many") + "\n" + sql
    (directory / "query.sql").write_text(query, encoding="utf-8")
    config = {"version": "2", "sql": [{
        "engine": "googlesql", "schema": "schema.sql", "queries": "query.sql",
        "gen": {"go": {"package": "example", "out": "gen", "sql_package": "database/sql"}},
    }]}
    (directory / "sqlc.yaml").write_text(json.dumps(config), encoding="utf-8")
    r, raw = command("analyze", "--dialect", "googlesql", "--schema", "schema.sql", sql=query)
    if raw is not None:
        resolved = json.loads(raw)
        r["sha256"] = digest(raw.encode())
        if len(resolved) == 1:
            r["types"] = [column_type(x.get("type")) for x in resolved[0].get("columns") or []]
            if r["types"] != case["types"]:
                r["status"] = "shape-diff"
        else:
            r["status"] = "missing-query"
    result["analyze"] = r

    r, _ = command("generate")
    if r["status"] == "ok":
        files = {p.name: p.read_text(encoding="utf-8") for p in (directory / "gen").glob("*.go")}
        src = files.get("query.sql.go", "")
        r["status"] = reader_status(src, case.get("check_quote", False))
        # Normalize only the version banner when hashing generated sources.
        normalized = {k: re.sub(r"^//   sqlc .*$", "//   sqlc CHECK", v, flags=re.M)
                      for k, v in files.items()}
        r["sha256"] = digest(json.dumps(normalized, sort_keys=True).encode())
    result["generate"] = r
    return result


def matches(observed, expected):
    if observed.keys() != expected.keys():
        return False
    for stage, want in expected.items():
        got = observed[stage].copy()
        if want.get("status") == "error":
            marker = want.get("diagnostic")
            if not marker or marker not in got.pop("error", ""):
                return False
            got["diagnostic"] = marker
        if got != want:
            return False
    return True


def compare(tools, output=None):
    spec = (FIXTURES / "cases.json").read_bytes()
    baseline = json.loads((FIXTURES / "expected.json").read_bytes())
    dataset = json.loads(spec)
    cases = dataset["cases"]
    if digest(spec) != baseline["suite_sha256"]:
        raise ValueError("SQL or DDL inputs changed")
    ids = [c["id"] for c in cases]
    if len(ids) != 22 or len(set(ids)) != 22 or set(ids) != set(baseline["cases"]):
        raise ValueError("Expected 22 distinct cases with matching observations")
    if not tools:
        tools = [(BIN / ("sqlc-" + k), v) for k, v in
                 zip(("release", "main"), baseline["commits"], strict=True)]
    report = {"suite_sha256": digest(spec), "tools": [], "cases": {}}
    changes = 0
    for i, (label, (binary, revision)) in enumerate(zip(("release", "main"), tools, strict=True)):
        exe = Path(binary).resolve(strict=True)
        info = identify(exe, revision)
        print(label, info["revision"], info["version"])
        report["tools"].append(info)
        for case in cases:
            name = case["id"]
            with tempfile.TemporaryDirectory() as tmp:
                directory = Path(tmp)
                got = probe(exe, case, dataset["schemas"], directory)
                want = baseline["cases"][name][i]
                report["cases"].setdefault(name, {})[label] = got
                print(label, name, "/".join(r["status"] for r in got.values()))
                if not matches(got, want):
                    print("CHANGED", name, "expected", want, "observed", got)
                    changes += 1
                elif output and got.get("generate", {}).get("exit") == 0:
                    shutil.copytree(directory / "gen", output / label / name.replace("-", "_"))
        if digest(exe.read_bytes()) != info["sha256"]:
            raise RuntimeError("binary changed during the run")
    print(f"sqlc: 22 cases x 2 revisions, {changes} changed outcomes")
    return report, changes


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    for side in ("left", "right"):
        parser.add_argument("--" + side, nargs=2, metavar=("BINARY", "COMMIT"), required=True)
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    result, changed = compare([args.left, args.right])
    args.out.write_text(json.dumps(result, indent=2) + "\n")
    raise SystemExit(int(changed != 0))
