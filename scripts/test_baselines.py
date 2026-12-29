"""Regression checks for the acceptance rules. No database or generators needed."""
import json
from pathlib import Path
import tempfile
import unittest

from matrix import matrix
from generate import MANIFEST, PROJECTION, YO, manifest, validate_projection, verify
from sqlc_pair import FIXTURES, column_type, digest, matches, reader_status


class BaselineTests(unittest.TestCase):
    def test_published_case_index(self):
        self.assertEqual(Path("cases/README.md").read_text(), matrix())

    def test_parser_only_controls(self):
        rows = json.loads(Path("cases/parser.json").read_bytes())["cases"]
        originals = json.loads((FIXTURES / "cases.json").read_bytes())["cases"]
        membership = json.loads(Path("cases/membership.json").read_bytes())["cases"]
        combined = originals + [c for c in membership if c["id"] != "in-hint"] + rows
        self.assertEqual(len({c["id"] for c in combined}), 203)
        self.assertEqual(len({c["sql"].strip() for c in combined}), 203)
        for row in rows:
            with self.subTest(case=row["id"]):
                self.assertRegex(row["id"], r"^[a-z][a-z0-9-]+$")
                self.assertTrue(row["sql"].strip())
                self.assertRegex(row["source"], r"^(?:(issues|pull)/[0-9]+|https://[^ ]+)$")
                self.assertEqual(bool(row.get("error")), row["memefish"] in {"reject", "reparse"})
                self.assertEqual(bool(row.get("rendered")), row["memefish"] not in {"ok", "reject"})
                if "release_error" in row:
                    self.assertEqual(row["memefish"], "ok")
                    self.assertTrue(row["release_error"].startswith("syntax error:"))
                if row["zetajones"] == "reject":
                    self.assertTrue(row["zetajones_error"])
        self.assertEqual(sum(c["memefish"] == "reject" for c in rows), 67)
        self.assertEqual(sum("release_error" in c for c in rows), 7)
        self.assertEqual(sum("zetajones_error" in c for c in rows), 14)
        self.assertEqual(sum(c["zetajones"] == "reject" for c in rows), 11)

    def test_diagnostic_is_required(self):
        want = {"generate": {"status": "error", "exit": 1, "diagnostic": "U+003F"}}
        self.assertTrue(matches({"generate": {"status": "error", "exit": 1,
                                                "error": "illegal character U+003F"}}, want))
        self.assertFalse(matches({"generate": {"status": "error", "exit": 1,
                                                 "error": "missing file"}}, want))
        self.assertFalse(matches({"generate": {"status": "ok", "exit": 0}}, want))
        self.assertFalse(matches({}, want))

    def test_missing_method_precedes_quote_check(self):
        sql = 'const probe = `SELECT "ALL" FROM T`\n\n'
        self.assertEqual(reader_status(sql, True), "missing-method")
        self.assertEqual(reader_status(sql + 'func (q *Queries) Probe() {}', True),
                         "string-for-column")

    def test_generated_sources_survive_transfer(self):
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            src = root / "gen/main.go"
            legacy = root / "legacy/gen/client.go"
            for p in (src, legacy):
                p.parent.mkdir(parents=True)
                p.write_text("package compat\n")
            (root / MANIFEST).write_text(json.dumps(manifest(root)))
            (src.parent / ".DS_Store").write_bytes(b"ignored")
            verify(root)
            src.write_text("package changed\n")
            with self.assertRaises(ValueError):
                verify(root)
            src.write_text("package compat\n")
            legacy.unlink()
            with self.assertRaises(ValueError):
                verify(root)

    def test_successful_empty_ast_is_distinct(self):
        skipped = {"parse": {"status": "empty", "nodes": 0, "exit": 0}}
        accepted = {"parse": {"status": "ok", "nodes": 1, "exit": 0}}
        self.assertFalse(matches(skipped, accepted))
        self.assertFalse(matches(accepted, skipped))

    def test_nested_shape(self):
        leaf = {"type": {"name": "int64"}}
        scalar = {"name": "array", "args": [leaf]}
        nested = {"name": "array", "args": [{"type": {"name": "struct", "args": [leaf]}}]}
        self.assertEqual(column_type(scalar), "ARRAY<INT64>")
        self.assertEqual(column_type(nested), "ARRAY<STRUCT<INT64>>")

    def test_cli_pair(self):
        data = json.loads((FIXTURES / "expected.json").read_bytes())
        self.assertEqual(len(set(data["commits"])), 2)
        self.assertEqual(len(data["cases"]), 22)
        for pair in data["cases"].values():
            self.assertEqual(len(pair), 2)
            for side in pair:
                for stage in side.values():
                    if stage["status"] == "error":
                        self.assertTrue(stage["diagnostic"])
        for i in range(2):
            readers = {name for name, pair in data["cases"].items()
                       if pair[i].get("generate", {}).get("exit") == 0}
            self.assertEqual(readers, {"alias", "by-id", "reserved-star", "reserved-explicit",
                                       "catalog-star", "unnest-star", "struct-array"})

    def test_reduced_control_only_changes_the_projection(self):
        meta = next(x for x in json.loads((YO / "readers.json").read_bytes()) if x["case"] == "items")
        fragment = ('columns := []string{\n\t\t"ParentId",\n\t\t"ItemId",\n\t\t"ItemId",\n\t}\n\n'
                    '\tdecoder := newItem_Decoder(columns)\n\n'
                    '\trows := db.ReadUsingIndex(ctx, "Items", "ItemsByItemId", keys, columns)')
        source = '"ItemId"\n' + fragment + '\n"ItemId"'
        self.assertEqual(digest(PROJECTION.search(source)[0].encode()), meta["snippet_sha256"])
        reduced = validate_projection(meta, source)
        self.assertEqual(reduced, source.replace('\t\t"ItemId",\n', '', 1))
        with self.assertRaises(ValueError):
            validate_projection(meta, reduced)
