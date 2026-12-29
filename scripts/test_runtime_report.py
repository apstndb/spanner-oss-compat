"""Regression tests for runtime coverage and the comparison between engines."""
import unittest
from unittest.mock import patch

from runtime_report import IMAGES, SCOPES, collect, compare, expected, harness_digest


class RuntimeReportTests(unittest.TestCase):
    def test_complete_and_unique_results(self):
        names = expected()
        self.assertEqual(len(set(names)), 22 + 7 + 12 + 10 + 12)
        self.assertIn("membership/not-in-null-none", names)
        self.assertIn("membership/in-null-type", names)
        lines = [f"COMPAT\t{name}\tvalue\n" for name in names]
        self.assertEqual(list(collect(["PASS\n", *lines])), names)
        for bad in [lines[:-1], lines + lines[:1], lines + ["COMPAT\textra\tbad\n"]]:
            with self.assertRaises(ValueError):
                collect(bad)

    def setUp(self):
        self.reports = []
        for target, image in IMAGES.items():
            values = dict.fromkeys(expected(), "matched")
            if target != "emulator":
                values["native/pipe"] = "one"
                for scope in SCOPES:
                    values["legacy/multiplexed=false/" + scope] = "session rejected"
                    values["legacy/multiplexed=unset/" + scope] = "session rejected"
            self.reports.append({"target": target, "image": image, "harness": harness_digest(),
                                 "manifest": "same", "results": values})
        guard = patch("runtime_report.manifest_digest", return_value="same")
        guard.start()
        self.addCleanup(guard.stop)

    def test_compare(self):
        report = compare(self.reports)
        self.assertIn("**`native/pipe`** | matched | one | one", report)
        self.assertEqual(report.count("**`legacy/"), 8)

    def test_compare_requires_matched_inputs(self):
        for field in ["image", "harness"]:
            with self.subTest(field=field), patch.dict(self.reports[1], {field: "stale"}):
                with self.assertRaisesRegex(ValueError, "image or test harness"):
                    compare(self.reports)
        self.reports[0]["manifest"] = "unrelated"
        with self.assertRaisesRegex(ValueError, "sources"):
            compare(self.reports)
        with self.assertRaisesRegex(ValueError, "target"):
            compare(self.reports[::-1])

    def test_compare_rejects_new_or_disappearing_differences(self):
        for key, value in [("native/pipe", "matched"), ("generated/alias", "changed")]:
            with self.subTest(key=key):
                with patch.dict(self.reports[2]["results"], {key: value}):
                    with self.assertRaisesRegex(ValueError, key):
                        compare(self.reports)
        self.reports[0]["results"]["native/pipe"] = "one"
        with self.assertRaisesRegex(ValueError, "native/pipe"):
            compare(self.reports)
