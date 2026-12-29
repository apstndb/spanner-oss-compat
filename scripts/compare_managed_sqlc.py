"""Compare local sqlc observations with a saved managed Spanner run. No cloud access."""
import json
from pathlib import Path

import generate
import runtime_report as runtime

SNAPSHOT = Path("evidence/sqlc-20261229/managed.json")
REPLAY = SNAPSHOT.with_name("local-replay.json")


def compare(snapshot, reports):
    # Reuse the normal checks for report coverage, image pins and source identity.
    runtime.compare(reports)
    # The saved 22 inputs predate membership. Pin both sides of this
    # specific replay rather than changing the archived run or accepting
    # arbitrary supersets of the generated sources.
    pins = json.loads(REPLAY.read_bytes())
    original = {"manifest": snapshot["manifest"], "harness": snapshot["local_harness"]}
    local = {"manifest": runtime.manifest_digest(), "harness": runtime.harness_digest()}
    if (snapshot["target"] != "managed-google-sql" or original != pins["original"]
            or local != pins["expanded"]):
        raise ValueError("Managed comparison requires the pinned snapshot and local replay")

    keys = [k for k in runtime.expected() if k.startswith(("ddl/", "native/", "generated/"))]
    saved = snapshot["results"]
    if set(keys) != set(saved) or any(not v or not isinstance(v, str) for v in saved.values()):
        raise ValueError("Missing, extra or empty managed sqlc result")

    rows = [
        "## sqlc comparison", "",
        "The managed column covers the original 22 inputs only. Generated pairs show release / pinned main.", "",
        "| Case | Managed " + snapshot["date_utc"] + " | Emulator | Omni LTS | Omni r6 |",
        "| --- | --- | --- | --- | --- |",
    ]
    for key in keys:
        values = [r["results"][key] for r in reports]
        expected = [saved[key]] * len(reports)
        if key == "native/pipe":
            expected[0] = "InvalidArgument (pipe syntax)"
        if values != expected:
            raise ValueError(f"{key}: local {values}, expected {expected}")
        rows.append(f"| `{key}` | " + " | ".join([saved[key], *values]) + " |")
    return "\n".join(rows)


if __name__ == "__main__":
    generate.verify()
    local = [json.loads((runtime.OUTPUT / f"{name}.json").read_bytes()) for name in runtime.IMAGES]
    print(compare(json.loads(SNAPSHOT.read_bytes()), local))
