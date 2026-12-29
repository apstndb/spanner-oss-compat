"""Tests for comparing local reports to the fixed managed sqlc observation."""
import json
import unittest
from unittest.mock import patch

from compare_managed_sqlc import REPLAY, SNAPSHOT, compare
import runtime_report as runtime


class ManagedSQLCTests(unittest.TestCase):
    def setUp(self):
        self.saved = json.loads(SNAPSHOT.read_bytes())
        local = json.loads(REPLAY.read_bytes())["expanded"]
        self.reports = []
        for target, image in runtime.IMAGES.items():
            results = dict.fromkeys(runtime.expected(), "same")
            results.update(self.saved["results"])
            if target == "emulator":
                results["native/pipe"] = "InvalidArgument (pipe syntax)"
                for mode in ("unset", "false"):
                    for scope in runtime.SCOPES:
                        results[f"legacy/multiplexed={mode}/{scope}"] = "other"
            self.reports.append({"target": target, "image": image, "results": results,
                                 "harness": local["harness"], "manifest": local["manifest"]})
        for name, field in [("manifest_digest", "manifest"), ("harness_digest", "harness")]:
            guard = patch.object(runtime, name, return_value=local[field])
            guard.start()
            self.addCleanup(guard.stop)

    def test_sqlc_only(self):
        table = compare(self.saved, self.reports)
        self.assertEqual(table.count("| `"), 29)
        self.assertIn("`native/pipe` | rows=1, columns=1 | InvalidArgument (pipe syntax)", table)
        self.assertNotIn("yo/", table)
        self.assertNotIn("membership/", table)

    def test_matching_but_unreviewed_local_reports(self):
        for field in ("manifest", "harness"):
            with self.subTest(field=field), patch.object(runtime, field + "_digest", return_value="other"):
                reports = [{**r, field: "other"} for r in self.reports]
                with self.assertRaisesRegex(ValueError, "pinned snapshot"):
                    compare(self.saved, reports)

    def test_stale_or_incomplete_snapshot(self):
        for field in ["target", "manifest", "local_harness"]:
            with self.subTest(field=field), self.assertRaises(ValueError):
                compare({**self.saved, field: "other"}, self.reports)
        del self.saved["results"]["ddl/index"]
        with self.assertRaises(ValueError):
            compare(self.saved, self.reports)

    def test_shared_local_drift(self):
        for report in self.reports:
            report["results"]["generated/unnest-star"] = "changed"
        with self.assertRaisesRegex(ValueError, "generated/unnest-star"):
            compare(self.saved, self.reports)

    def test_pipe_requires_the_specific_failure(self):
        self.reports[0]["results"]["native/pipe"] = "different failure"
        with self.assertRaisesRegex(ValueError, "native/pipe"):
            compare(self.saved, self.reports)
