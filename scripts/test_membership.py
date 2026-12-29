"""Negative checks for the shared syntax and nullable-reader expectations."""
from collections import Counter
import json
import unittest

from check_reference import parse_status
from sqlc_pair import FIXTURES, MEMBERSHIP, matches_membership, membership_cases, reader_type


class MembershipTests(unittest.TestCase):
    def setUp(self):
        self.base = json.loads((FIXTURES / "cases.json").read_bytes())["cases"]
        self.suite = json.loads(MEMBERSHIP.read_bytes())
        self.cases = membership_cases(self.base, self.suite)

    def test_shared_inputs(self):
        original = {row["id"]: row["sql"] for row in self.base}
        self.assertEqual(self.cases["in-hint"]["sql"], original["in-hint"])
        self.assertEqual(len(set(original.values()) | {c["sql"] for c in self.cases.values()}), 103)
        self.assertEqual(Counter(c["reference"] for c in self.cases.values()), {"ok": 66, "error": 16})
        self.assertEqual(Counter(c["sqlc"] for c in self.cases.values()),
                         {"at": 48, "[]bool": 27, "[]sql.NullInt64": 7})
        for prefix in ("in", "not-in"):
            for hint in ("none", "type"):
                case = self.cases[f"{prefix}-null-{hint}"]
                self.assertEqual(case["value"], "NULL")
                self.assertEqual(case["sqlc"], "[]bool" if hint == "none" else "at")
            self.assertEqual(self.cases[f"{prefix}-is-true-none"]["value"], "false")

    def test_missing_duplicate_or_changed_inputs(self):
        rows = self.suite["cases"]
        for invalid in [rows[1:], rows[1:] + [rows[1]], [{**rows[0], "sql": "SELECT 1"}, *rows[1:]]]:
            with self.assertRaises(ValueError):
                membership_cases(self.base, {**self.suite, "cases": invalid})
        next(row for row in self.base if row["id"] == "in-hint")["sql"] += " "
        with self.assertRaisesRegex(ValueError, "references changed"):
            membership_cases(self.base, self.suite)

    def test_reference_syntax_error_is_specific(self):
        self.assertEqual(parse_status("QueryStatement [0-8]"), "ok")
        self.assertEqual(parse_status("ERROR: INVALID_ARGUMENT: Syntax error: Unexpected"), "error")
        for output in ["", "ERROR: INVALID_ARGUMENT: unknown flag", "ERROR: INTERNAL: unexpected"]:
            with self.assertRaises(ValueError):
                parse_status(output)

    def test_unexpected_hint_success_or_diagnostic(self):
        case = self.cases["in-hint"]
        stages = {stage: {"status": "error", "exit": 1,
                          "error": f'Syntax error: Unexpected "@" [at {line}:13]'}
                  for stage, line in (("parse", 1), ("analyze", 2), ("generate", 2))}
        self.assertTrue(matches_membership(case, stages))
        for failure in [dict(status="ok", exit=0), dict(status="error", exit=1, error="unrelated")]:
            self.assertFalse(matches_membership(case, {**stages, "generate": failure}))

    def test_fixed_reader_or_rewritten_query_changes_the_baseline(self):
        case = self.cases["in-null-none"]
        got = {"parse": {"status": "ok", "exit": 0, "nodes": 1},
               "analyze": {"status": "ok", "exit": 0, "types": ["BOOL"]},
               "generate": {"status": "ok", "exit": 0, "preserves_sql": True}}
        for typ in ("[]bool", "[]sql.NullBool"):
            go = f"func (q *Queries) Probe(ctx context.Context) ({typ}, error) {{"
            got["generate"]["reader"] = reader_type(go)
            self.assertEqual(got["generate"]["reader"], typ)
            self.assertEqual(matches_membership(case, got), typ == "[]bool")
        got["generate"].update(reader="[]bool", preserves_sql=False)
        self.assertFalse(matches_membership(case, got))
