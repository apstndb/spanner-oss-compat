"""Exercise the launcher without a Docker daemon, credentials or a Go toolchain."""
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


class RuntimeLauncherTests(unittest.TestCase):
    def test_failure_paths(self):
        launcher = Path("scripts/runtime.sh").resolve()
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            (root / "python3").symlink_to(sys.executable)
            docker = root / "docker"
            docker.write_text("""#!/bin/bash
echo "docker $*" >> trace
case "$1" in
  create) echo fixture ;;
  start) exit "$START" ;;
  port) echo "$ENDPOINT" ;;
  logs) exit 0 ;;
  rm) test "$2 $3" = "-fv fixture" ;;
  *) exit 80 ;;
esac
""")
            go = root / "go"
            go.write_text("""#!/bin/bash
echo "go $*" >> trace
test "$SPANNER_EMULATOR_HOST" = "127.0.0.1:15000" || exit 81
test -z "$GOOGLE_CLOUD_SPANNER_MULTIPLEXED_SESSIONS" || exit 82
if [[ "$1" == "-C" ]]; then exit 27; fi
exit "$FIRST"
""")
            docker.chmod(0o700)
            go.chmod(0o700)
            trace = root / "trace"
            for endpoint, start, first, expected, calls in [
                ("127.0.0.1:15000", 18, 0, 18, 0),
                ("0.0.0.0:15000", 0, 0, 1, 0),
                ("127.0.0.1:15000", 0, 22, 22, 1),
                ("127.0.0.1:15000", 0, 0, 27, 2),
            ]:
                with self.subTest(endpoint=endpoint, start=start, first=first):
                    trace.write_text("")
                    env = dict(PATH=work + os.pathsep + os.defpath, ENDPOINT=endpoint,
                               START=str(start), FIRST=str(first),
                               GOOGLE_CLOUD_SPANNER_MULTIPLEXED_SESSIONS="external")
                    result = subprocess.run(["bash", launcher, "omni-lts"], cwd=root, env=env,
                                            capture_output=True, text=True, timeout=10)
                    self.assertEqual(result.returncode, expected, result.stderr)
                    commands = trace.read_text().splitlines()
                    self.assertIn("127.0.0.1::15000", commands[0])
                    self.assertEqual(sum(c.startswith("go ") for c in commands), calls)
                    self.assertEqual(commands[-1], "docker rm -fv fixture")
                    self.assertEqual(list((root / ".tmp/runtime").iterdir()), [])
