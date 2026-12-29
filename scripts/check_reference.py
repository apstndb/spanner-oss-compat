"""Optional replay of the stored GoogleSQL syntax observations. No database."""
from collections import Counter
import json
import subprocess

from sqlc_pair import FIXTURES, MEMBERSHIP, membership_cases, reference_digest


def parse_status(output):
    # The reference tool returns zero even for a SQL syntax error. A flag
    # error or a failed binary must never satisfy a negative control.
    if output.startswith("QueryStatement"):
        return "ok"
    if output.startswith("ERROR: INVALID_ARGUMENT: Syntax error:"):
        return "error"
    raise ValueError(f"Unexpected execute_query output: {output[:240]}")


def main():
    suite = json.loads(MEMBERSHIP.read_bytes())
    print("Recorded reference:", suite["parser"])
    print("Replaying with execute_query from PATH. Its version is not checked.")
    base = json.loads((FIXTURES / "cases.json").read_bytes())
    cases = membership_cases(base["cases"], suite, check_digest=False)
    counts = Counter()
    changed = []
    for name, case in cases.items():
        proc = subprocess.run(["execute_query", "--mode=parse", case["sql"]],
                              text=True, capture_output=True, timeout=30, check=True)
        result = parse_status((proc.stdout + proc.stderr).strip())
        counts[result] += 1
        if result != case["reference"]:
            changed.append(f"{name}: expected {case['reference']}, got {result}")
    print(f"{len(cases)} inputs, {counts['ok']} parsed, {counts['error']} syntax errors")
    if changed:
        raise SystemExit("\n".join(changed))
    signature = reference_digest(suite["parser"], cases)
    if signature != suite["reference_sha256"]:
        raise SystemExit(f"Verified new inputs. Review reference_sha256: {signature}")


if __name__ == "__main__":
    main()
