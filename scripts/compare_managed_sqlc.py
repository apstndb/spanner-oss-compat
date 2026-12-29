"""Compare local sqlc observations with a saved managed Spanner run. No cloud access."""
import json
from pathlib import Path

import generate
import runtime_report as runtime

SNAPSHOT = Path("evidence/sqlc-20261229/managed.json")


def compare(snapshot, reports):
    # Reuse the normal checks for report coverage, image pins and source identity.
    runtime.compare(reports)
    if (snapshot["target"] != "managed-google-sql"
            or snapshot["manifest"] != runtime.manifest_digest()
            or snapshot["local_harness"] != runtime.harness_digest()):
        raise ValueError("Managed comparison requires the original inputs and local harness")

    keys = [k for k in runtime.expected() if k.startswith(("ddl/", "native/", "generated/"))]
    saved = snapshot["results"]
    if set(keys) != set(saved) or any(not v or not isinstance(v, str) for v in saved.values()):
        raise ValueError("Missing, extra or empty managed sqlc result")

    rows = [
        "## sqlc comparison", "",
        "The managed column is a saved observation. Generated pairs show release / pinned main.", "",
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
