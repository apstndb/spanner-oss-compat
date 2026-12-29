"""Keep only checked observations from a successful pair of Go test runs."""
import hashlib
import json
from pathlib import Path
import sys

OUTPUT = Path(".tmp/runtime")
IMAGES = {
    "emulator": "gcr.io/cloud-spanner-emulator/emulator:1.5.63"
                "@sha256:914500962181ddda88e9a9e4ab58dc2115abbe82920c82989a7e1def05f998a2",
    "omni-lts": "us-docker.pkg.dev/spanner-omni/images/spanner-omni:2026.r4-lts.5"
                "@sha256:50cb4ab55dccfb4e01e910284af321cf7f385c99b3dd14e7d705deac46d216d0",
    "omni-r6": "us-docker.pkg.dev/spanner-omni/images/spanner-omni:2026.r6.3"
               "@sha256:18672908b28dda72e3361e69d66df5fbbd98e556713993a81cddf879818b19f1",
}
SCOPES = ("all", "prefix", "declared", "missing")


def expected():
    inputs = json.loads(Path("cases/sqlc/cases.json").read_bytes())
    static = json.loads(Path("cases/sqlc/expected.json").read_bytes())
    members = json.loads(Path("cases/membership.json").read_bytes())
    readers = json.loads(Path("cases/yo/readers.json").read_bytes())
    return [
        *[("ddl/" if c["kind"] == "ddl" else "native/") + c["id"] for c in inputs["cases"]],
        *["generated/" + name for name, pair in static["cases"].items()
          if all(side.get("generate", {}).get("exit") == 0 for side in pair)],
        *["membership/" + tc["id"] for tc in members["cases"] if "value" in tc],
        *["yo/" + tc["case"] for tc in readers],
        *[f"legacy/multiplexed={flag}/{scope}" for flag in ("unset", "false", "true") for scope in SCOPES],
    ]


def collect(lines):
    results = {}
    for line in lines:
        if line.startswith("COMPAT\t"):
            _, name, value = line.rstrip("\n").split("\t")
            if name in results or not value:
                raise ValueError(f"Duplicate or empty result for {name}")
            results[name] = value
    missing_or_extra = set(results) ^ set(expected())
    if missing_or_extra:
        raise ValueError(f"Unexpected or missing cases: {sorted(missing_or_extra)}")
    return results


def manifest_digest():
    return hashlib.sha256(Path("gen/manifest.json").read_bytes()).hexdigest()


def harness_digest():
    # A local report may survive a branch change. Also bind it to the tests,
    # launcher, comparison code and clients, which the L0 manifest excludes.
    paths = [Path("scripts/runtime.sh"), Path("scripts/runtime_report.py")]
    for module in (Path("."), Path("legacy")):
        paths.extend([module / "go.mod", module / "go.sum"])
    for folder in (Path("checks"), Path("legacy")):
        paths.extend(sorted(folder.glob("*.go")))
    hashes = {str(p): hashlib.sha256(p.read_bytes()).hexdigest() for p in paths}
    return hashlib.sha256(json.dumps(hashes, sort_keys=True).encode()).hexdigest()


def compare(reports):
    columns = []
    cases = expected()
    digest, harness = manifest_digest(), harness_digest()
    for target, report in zip(IMAGES, reports, strict=True):
        if report["target"] != target or report["manifest"] != digest:
            raise ValueError(f"Wrong target or generated sources for {target}")
        if report["image"] != IMAGES[target] or report["harness"] != harness:
            raise ValueError(f"Wrong image or test harness for {target}")
        if set(report["results"]) != set(cases):
            raise ValueError(f"Incorrect case set for {target}")
        columns.append(report["results"])

    # Compare the normalized outcomes after the tests checked the actual
    # values. The two Omni pins must agree, including both drift controls.
    differences = {"native/pipe"}
    for mode in ("unset", "false"):
        differences.update(f"legacy/multiplexed={mode}/{s}" for s in SCOPES)
    rows = [
        "## Runtime comparison", "",
        "Bold cases differ between the Emulator and Omni. Generated pairs list sqlc "
        "v1.32.0 / pinned main. The yo counts show calls and AllKeys value slots. "
        "An arrow compares each original projection with its reduced form.", "",
        "| Case | " + " | ".join(r["image"].split("@")[0].split("/")[-1] for r in reports) + " |",
        "| --- | --- | --- | --- |",
    ]
    for key in cases:
        emu, lts, r6 = (c[key] for c in columns)
        if lts != r6 or (emu != lts) != (key in differences):
            raise ValueError(f"Unexpected runtime comparison for {key}: {emu}, {lts}, {r6}")
        label = f"`{key}`"
        if key in differences:
            label = f"**{label}**"
        rows.append(f"| {label} | {emu} | {lts} | {r6} |")
    return "\n".join(rows) + "\n"


if __name__ == "__main__":
    if len(sys.argv) == 3 and sys.argv[1] == "--image":
        print(IMAGES[sys.argv[2]])
    elif len(sys.argv) == 3 and sys.argv[1] in IMAGES:
        target, image = sys.argv[1:]
        if image != IMAGES[target]:
            raise ValueError(f"Unexpected image for {target}")
        data = {"target": target, "image": image, "manifest": manifest_digest(),
                "harness": harness_digest(), "results": collect(sys.stdin)}
        (OUTPUT / f"{target}.json").write_text(json.dumps(data, indent=2) + "\n")
    elif len(sys.argv) == 1:
        data = [json.loads((OUTPUT / f"{name}.json").read_bytes()) for name in IMAGES]
        print(compare(data), end="")
    else:
        raise SystemExit("Usage: python3 scripts/runtime_report.py [--image target | target image < test.log]")
