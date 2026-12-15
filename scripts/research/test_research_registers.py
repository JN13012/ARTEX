import json
from pathlib import Path
import tempfile
import unittest

from register_csv import multipart, reconstruct, sha256, write_csv
from research_registers import bounded_query, confirmed_codes, project_index, register_data, verify_cells


class PartitionTests(unittest.TestCase):
    def setUp(self):
        self.data = b'\xef\xbb\xbf"id",note\r\nA,"one\r\ntwo"\r\nB,"line, quote ""x"""\r\nC,end'
        self.reference = {"representation": "exact", "reference_sha256": sha256(self.data)}

    def write(self, tree, parts):
        for name, payload in parts.items():
            (tree / name).write_bytes(payload)

    def test_exact_multiline_with_bom_and_partial_last_line(self):
        parts = multipart(self.data, self.reference, target=32)
        self.assertEqual(parts, multipart(self.data, self.reference, target=32))
        with tempfile.TemporaryDirectory() as folder:
            tree = Path(folder)
            self.write(tree, parts)
            reconstructed, manifest = reconstruct(tree)
            self.assertEqual(self.data, reconstructed)
            self.assertEqual(3, manifest["records"])
            found = bounded_query(tree, {"id": "A"}, ["id", "note"], 1)
            self.assertEqual("one\r\ntwo", found[0]["note"])
            self.assertEqual(1, found[0]["record"])
            self.assertEqual([], bounded_query(tree, {"id": "missing"}, ["id"], 1))

    def test_corruption_and_wrong_schema(self):
        with tempfile.TemporaryDirectory() as folder:
            tree = Path(folder)
            self.write(tree, multipart(self.data, self.reference, target=32))
            (tree / "part-0002.csv").write_bytes(b"corruption")
            with self.assertRaisesRegex(ValueError, "SHA-256"):
                reconstruct(tree)
        with self.assertRaisesRegex(ValueError, "expected 2 fields"):
            multipart(b"id,note\nA\n", self.reference)
        with self.assertRaisesRegex(ValueError, "Invalid CSV header"):
            multipart(b'id,id\na,b\n', self.reference)

    def test_append_changes_only_open_partition_and_manifest(self):
        baseline = b"id,note\nA,longer\nB,longer\nC,short\n"
        old = multipart(baseline, {"representation": "index dérivé"}, target=18)
        new = multipart(baseline + b"D,added\n", {"representation": "index dérivé"}, target=18)
        manifest = json.loads(old["MANIFEST.json"])
        for part in manifest["partitions"][:-1]:
            self.assertEqual(old[part["file"]], new[part["file"]])
        self.assertNotEqual(old["MANIFEST.json"], new["MANIFEST.json"])


class IndexTests(unittest.TestCase):
    def test_destinations(self):
        self.assertEqual("05/07/09/11", confirmed_codes("05/07/09/11", "declaree"))
        self.assertEqual("05/10", confirmed_codes("DOUBLE_GRAPH, OBSERVABILITY_LIFECYCLE", "declaree"))
        self.assertEqual("05", confirmed_codes("05 DOUBLE_GRAPH", "declaree"))
        self.assertEqual("", confirmed_codes("06 puis 05 selon la responsabilité citée.", "ambigue"))
        self.assertEqual("", confirmed_codes("README", "declaree"))

    def test_repeated_browser_keys_and_append(self):
        header = "etude source id_source unite commit preuve".split()
        a = ("03", "03-browser", "B01", "Browser A", "r1", "")
        b = ("03", "03-browser", "B01", "Browser A", "r2", "")
        base = write_csv(header, [a, b])
        entry = {"schema": header, "records": 2, "sha256": sha256(base),
                 "name": "RESEARCH_FILES", "ref": "files"}
        browser = {"ref": "03-browser", "path": "browser.csv", "kind": "register",
                   "name": "BROWSER", "owner": "03_NORMA_SDK",
                   "bytes": 100, "selector": "unite_id,revision"}
        sources = {browser["ref"]: browser}
        result, changes, count = project_index(base, entry, sources, Path("/tmp"))
        self.assertEqual(2, count)
        self.assertFalse(changes)
        self.assertIn(b"unite_id=B01&revision=r1", result)
        self.assertIn(b"unite_id=B01&revision=r2", result)
        self.assertEqual(10, verify_cells(base, result, entry, sources, Path("/tmp"))["equal"])
        add = write_csv(header, [b[:-2] + ("r3", "")])
        meta = {"ref": "addition", "records": 1, "sha256": sha256(add)}
        updated, _, count = project_index(base, entry, sources, Path("/tmp"), [(meta, add)])
        self.assertEqual(3, count)
        self.assertTrue(updated.startswith(result))
        with self.assertRaisesRegex(ValueError, "collision"):
            project_index(base, entry, sources, Path("/tmp"), [(meta, write_csv(header, [b]))])
        with self.assertRaisesRegex(ValueError, "unsupported schema"):
            project_index(base.replace(b"id_source", b"unknown", 1), entry, sources, Path("/tmp"))

    def test_project_only_identified_local_cell(self):
        raw = b'id,coord,proof\nA,/home/example/work/archive.csv,"line\nspan"\nB,portable,x\n'
        spec = {"ref": "test", "schema": ["id", "coord", "proof"], "selector": "id",
                "records": 2, "path_alias_columns": ["coord"]}
        projected, changes = register_data(raw, spec)
        self.assertEqual(raw.replace(b"/home/example/work/", b"work:", 1), projected)
        self.assertEqual(changes[0]["column"], "coord")
        self.assertEqual(changes[0]["cells"], 1)
        with self.assertRaisesRegex(ValueError, "ambiguous identifier"):
            register_data(raw.replace(b"B,portable", b"A,portable"), spec)


if __name__ == "__main__":
    unittest.main()
