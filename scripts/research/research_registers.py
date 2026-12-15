"""Build and check the Argos research registers using reviewed terminal inputs."""
import argparse
from collections import Counter
import csv
import io
import json
from pathlib import Path
import re
import subprocess
import sys
import tarfile
import zipfile
from urllib.parse import urlencode

from register_csv import MAX_BYTES, multipart, records, reconstruct, sha256, write_csv

REPO = Path(__file__).resolve().parents[2]
ARTEX = REPO / "docs/research/references/artex"
SPEC = Path(__file__).with_name("r5_4.json")
INVENTORY = "argos-research/revision-documentaire-R3/R3_INVENTAIRE_MIGRATION.csv"
ARTEX_PREFIX = "docs/research/references/artex/"
IDENTIFIER = re.compile(r"[A-Za-z0-9._:-]+")
STUDY = re.compile(r"(?:0[1-9]|1[0-2])_[A-Z_]+")
LOCAL = re.compile(
    r"(?<![\w/])(?:/home/|/mnt/[a-z]/|/tmp/|[A-Z]:[\\/](?:Users|Documents)[\\/]|file://)",
    re.I,
)
PORTABLE_ROOTS = (
    (re.compile(r"/home/[^/\s]+/work/"), "work:"),
    (re.compile(r"/mnt/[a-z]/Users/[^/\s]+/Downloads/", re.I), "historical-downloads:"),
    (re.compile(r"/home/[^/\s]+/(?=acp-kernel/)"), "fixture-checkout:"),
)
PROHIBITED = re.compile(
    r"-----BEGIN [A-Z ]*PRIVATE KEY|\b(?:gh[pousr]_|github_pat_|sk-(?:live-|proj-)?)[a-z0-9_-]{20,}"
    r"|\bAKIA[A-Z0-9]{16}\b|\bBearer\s+eyJ[a-z0-9_.-]{15,}"
    r"|https?://[^/\s:@]+:[^/\s@]+@|(?m:^\s*```\w*\s*\n)"
    r"|\b(?:msfconsole|sqlmap|hydra)\s+-|/dev/tcp/|\breverse shell\b",
    re.I,
)
ALIAS = {
    "AGENT_ARCHITECTURE": "04",
    "DOUBLE_GRAPH": "05",
    "TOOLS": "06",
    "KNOWLEDGE_AND_SKILLS": "07",
    "MEMORY_AND_LESSONS": "08",
    "EXECUTION_AND_TRUST": "09",
    "OBSERVABILITY_LIFECYCLE": "10",
    "BENCHMARKS": "11",
    "RECOMMENDATIONS": "12",
    "NORMA_SDK": "03",
}
SOURCE_FIELDS = (
    "source_ref", "owner", "role", "historical_path", "member", "pinned_ref",
    "container_sha256", "reference_sha256", "reference_bytes", "reference_records",
    "selector", "current_ref", "access", "representation", "representation_sha256",
)
COMMON = ("rang_index_origine", "instantane_origine", "repere_actuel", "acces_preuve")
TRANSFER = ("codes_destination_confirmes", "responsabilite_origine_ref", "responsabilite_destination_ref")
SCREENED = "[cellule réservée dans l’original]"


def require(condition, message):
    if not condition:
        raise ValueError(message)


def relative_path(path):
    value = Path(path)
    require(not value.is_absolute() and ".." not in value.parts, "Invalid relative path")
    return value


def source_bytes(workspace, entry):
    source = entry["path"]
    if entry["kind"] == "git":
        require(re.fullmatch(r"[a-f0-9]{40}", entry["pin"]), "Invalid Git pin")
        data = subprocess.check_output(["git", "show", f"{entry['pin']}:{source}"], cwd=REPO)
    else:
        path = workspace / relative_path(source)
        member = entry.get("member")
        if not member:
            data = path.read_bytes()
        elif path.suffix == ".zip":
            with zipfile.ZipFile(path) as archive:
                data = archive.read(member)
        else:
            with tarfile.open(path) as archive:
                info = archive.getmember(member)
                require(info.isfile(), f"{entry['ref']}: expected a regular archive member")
                with archive.extractfile(info) as stream:
                    data = stream.read()
    require((len(data), sha256(data)) == (entry["bytes"], entry["sha256"]),
            f"{entry['ref']}: unexpected reference size or SHA-256")
    return data


def table(data, entry):
    source = records(data, entry.get("delimiter", ","))
    names, _ = next(source)
    require(names == entry["schema"], f"{entry['ref']}: unsupported schema")
    return names, source


def portable_text(value):
    for pattern, alias in PORTABLE_ROOTS:
        value = pattern.sub(alias, value)
    return value


def safe_cell(value, portable_path):
    if PROHIBITED.search(value):
        return SCREENED, "contenu à diffusion réservée"
    derived = portable_text(value) if portable_path or "/home/" in value else value
    if LOCAL.search(derived) or (portable_path and derived.startswith("/")):
        return SCREENED, "coordonnée locale réservée"
    return derived, "racine locale remplacée" if derived != value else ""


def register_data(data, entry):
    names, source = table(data, entry)
    changes = Counter()
    path_columns = set(entry.get("path_alias_columns", ()))
    key = entry.get("selector", "").split(",")
    key_columns = [names.index(k) for k in key if k in names]
    require(key in ([""], ["rank"]) or len(key_columns) == len(key),
            f"{entry['ref']}: unknown identifier column")
    unique = set()
    count = 0

    delimiter = entry.get("delimiter", ",")
    _, raw_header = next(records(data, delimiter))
    projected = bytearray(raw_header)
    with io.StringIO(newline="") as stream:
        writer = csv.writer(stream, delimiter=delimiter)
        for count, (cells, raw) in enumerate(source, 1):
            if key_columns:
                identity = tuple(cells[k] for k in key_columns)
                require(all(identity) and identity not in unique,
                        f"{entry['ref']}: ambiguous identifier at record {count}")
                unique.add(identity)
            output = []
            for name, value in zip(names, cells, strict=True):
                value, reason = safe_cell(value, name in path_columns)
                if reason:
                    require(name not in key, f"{entry['ref']}: restricted structural key at record {count}")
                    changes[(name, reason)] += 1
                output.append(value)
            if cells == output:
                projected.extend(raw)
                continue
            writer.writerow(output)
            eol = b"\r\n" if raw.endswith(b"\r\n") else raw[-1:] if raw.endswith((b"\r", b"\n")) else b""
            projected.extend(stream.getvalue().encode("utf-8").removesuffix(b"\r\n") + eol)
            stream.seek(0)
            stream.truncate()
    require(count == entry["records"], f"{entry['ref']}: record count mismatch")
    policies = [{"column": k, "reason": r, "cells": n} for (k, r), n in sorted(changes.items())]
    return (bytes(projected) if changes else data), policies


def confirmed_codes(destination, status):
    if status != "declaree":
        return ""
    if re.fullmatch(r"(?:0[1-9]|1[0-2])(?:/(?:0[1-9]|1[0-2]))*", destination):
        return destination
    tokens = destination.split(", ")
    if all(token in ALIAS for token in tokens):
        return "/".join(ALIAS[token] for token in tokens)
    if len(tokens) > 1 and all(token in ALIAS or token == "README" for token in tokens):
        return "/".join(ALIAS[token] for token in tokens if token in ALIAS)
    code, sep, title = destination.partition(" ")
    if sep and title in ALIAS and code == ALIAS[title]:
        return code
    return ""


def lookup_ref(row, source):
    identifier = row["id_source"]
    if source["kind"] == "register":
        selector = {"unite_id": identifier, "revision": row["commit"]} if source["selector"] == "unite_id,revision" else {
            source["selector"]: identifier,
        }
        return f"{register_location(source)}?{urlencode(selector)}"
    if source["ref"] == "02-q":
        return f"{source['current']}#{identifier.lower()}"
    return source["current"]


def transfer_refs(row, source, sources, destinations):
    codes = confirmed_codes(row["destination"], row["statut_destination"])
    origin = lookup_ref(row, source)
    if row["nature"] == "reprise et disposition 06":
        prefix, _, identifier = row["id_source"].partition(":")
        require(prefix in {"H02", "H04"} and identifier == row["id_origine"], "Invalid resumption identity")
        subjects = {"H02": "02-composants", "H04": "04-maitre"}
        subject = sources[subjects[prefix]]
        origin = f"{register_location(subject)}?id={identifier}"
    destination = ""
    if source["ref"] == "04-maitre" and row["nature"] == "transfert émis":
        code, receiver = destinations[row["id_source"]]
        require(code == row["destination"], "04: transfer destination changed")
        destination = f"{register_location(source)}?id={receiver}"
    return codes, origin, destination


def source_key(raw, sources, workspace):
    if raw in sources:
        return raw
    workspace_prefix = str(workspace.resolve()) + "/"
    raw = raw.removeprefix(workspace_prefix)
    raw = PORTABLE_ROOTS[0][0].sub("", raw, count=1)
    if raw.startswith("02_COMPONENTS/"):
        raw = "argos-research/" + raw
    for ref, entry in sources.items():
        historical = entry["path"]
        if entry.get("member"):
            historical += "!" + entry["member"]
        if raw == historical:
            return ref
    raise ValueError("Unrecognised historical index source")


def project_index(data, entry, sources, workspace, snapshots=(), destinations=None):
    names, source = table(data, entry)
    extra = COMMON + (TRANSFER if entry["name"] == "RESEARCH_TRANSFERS" else ())
    header = ["source_ref" if value == "source" else value for value in names] + list(extra)
    allowed = {ref: v for ref, v in sources.items() if v["kind"] in {"register", "git"}}
    exclusions = Counter()

    def convert(input_rows, fingerprint):
        for rank, (cells, _) in enumerate(input_rows, 1):
            row = dict(zip(names, cells, strict=True))
            ref = source_key(row.pop("source"), allowed, workspace)
            src = allowed[ref]
            require(bool(row["id_source"]), "Empty source selector")
            output = []
            for name in names:
                if name == "source":
                    output.append(ref)
                    continue
                value, reason = safe_cell(row[name], False)
                if reason:
                    require(name in {
                        "preuve", "preuves", "passage", "perimetre", "portee", "limite",
                        "disposition", "contrat_local",
                    }, f"{entry['ref']}: restricted structural cell at record {rank}")
                    exclusions[(name, reason)] += 1
                output.append(value)
            output += [str(rank), fingerprint, lookup_ref(row, src), "git"]
            if entry["name"] == "RESEARCH_TRANSFERS":
                output += list(transfer_refs(row, src, sources, destinations or {}))
            yield output

    rows = list(convert(source, entry["sha256"]))
    require(len(rows) == entry["records"], f"{entry['ref']}: record count mismatch")
    identities = {tuple(row[:len(names)]) for row in rows}
    require(len(identities) == len(rows), f"{entry['ref']}: unexpected historical collision")
    for metadata, content in snapshots:
        _, additions = table(content, {**entry, **metadata, "schema": names})
        additional = list(convert(additions, metadata["sha256"]))
        require(len(additional) == metadata["records"], f"{metadata['ref']}: unexpected record count")
        for row in additional:
            identity = tuple(row[:len(names)])
            require(identity not in identities, f"{metadata['ref']}: collision with an existing index row")
            identities.add(identity)
        rows.extend(additional)
    changes = [{"column": k, "reason": r, "cells": n} for (k, r), n in sorted(exclusions.items())]
    return write_csv(header, rows), changes, len(rows)


def register_location(entry):
    stem = f"{entry['owner']}/traceability/registers/{entry['name']}"
    return stem + ("/MANIFEST.json" if entry["bytes"] > MAX_BYTES else ".csv")


def proof_data(data, entry):
    text = data.decode("utf-8")
    reason = []
    if entry["ref"] == "03-bilan":
        text, changes = re.subn(r"\]\((NORMA_SDK(?:_INTEGRATION|_DIFF)?\.md(?:#[^)]+)?)\)", r"](../\1)", text)
        require(changes >= 14, "BILAN_C3: expected canonical links")
        # The source manifest itself remains inside the signed-off historical container.
        text = text.replace("](SHA256SUMS)", "](#manifeste-historique)")
        text += ("\n## Manifeste historique\n\n"
                 "Membre `argos-c3/out/SHA256SUMS` de `argos-norma-study-20261211.tar.gz`. "
                 "SHA-256 `afabc3a0fd57393be5ed50f4f24e84158bba917e0b519861769812ca488e0e4d`. "
                 "Il identifie les octets historiques des trois références et du bilan.\n")
        reason.append("liens C4-FIX et localisateur du manifeste")
    if entry["ref"] == "03-validation":
        text, count = re.subn(
            r"(?m)^```go\n[^\n]*\n^```",
            "La décision exige deux prédicats. Le premier est satisfait si la mesure avant "
            "compaction est nulle ou si la mesure après compaction lui est strictement inférieure. "
            "Le second est satisfait si le seuil `floor` est nul ou si la mesure après "
            "compaction est inférieure ou égale à ce seuil.",
            text,
        )
        require(count == 1, "C4: unexpected source excerpt count")
        reason.append("expression Go remplacée par une restitution en prose")
        text, count = re.subn(r"(?m)^(\*\*(?:Date|Mission) :\*\*.*?) {2}$", r"\1\\", text)
        require(count == 2, "C4: unexpected Markdown line breaks")
        reason.append("deux sauts Markdown conservés par échappement explicite")
    if entry["ref"] == "06-bilan-p3":
        text = portable_text(text)
        reason.append("racines locales des références historiques remplacées")
    if entry["ref"] == "06-bilan-p4":
        prefix = ("https://github.com/JN13012/argos/blob/94e4b2b99959bcb7583eec1f9198de6f4da8f61d/"
                  "docs/research/references/artex/TOOLS.md")
        text = text.replace("](TOOLS.md#", f"]({prefix}#")
        reason.append("liens des constats historiques épinglés à l’état Git antérieur à D13")
    require(not LOCAL.search(text) and not PROHIBITED.search(text),
            f"{entry['ref']}: document à contrôler pour son admissibilité")
    return text.encode("utf-8"), reason


def markdown_anchors(text):
    explicit = set(re.findall(r'\bid="([^"]+)"', text))
    for title in re.findall(r"^#{1,6}\s+(.+)$", text, re.M):
        explicit.add(re.sub(r"[^\w -]", "", title.lower()).replace(" ", "-"))
    return explicit


def verify_proof_anchors(proofs):
    bilan = proofs["03-bilan"].decode()
    targets = set(re.findall(r"\]\(\.\./(NORMA_SDK\w*\.md)#([^)]+)\)", bilan))
    require(len(targets) == 14, "C4-FIX: changed distinct target count")
    for file, fragment in targets:
        require(fragment in markdown_anchors((ARTEX / "03_NORMA_SDK" / file).read_text(encoding="utf-8")),
                f"C4-FIX: missing target {file}#{fragment}")
    validation = proofs["04-validation"].decode()
    ids = {value.lower() for value in re.findall(r"VAL-04-\d{3}", validation)}
    canonical = (ARTEX / "04_AGENT_ARCHITECTURE/AGENT_ARCHITECTURE.md").read_text(encoding="utf-8")
    require(len(ids) == 26 and ids <= markdown_anchors(canonical), "Invalid VAL-04 anchors")
    canonical = (ARTEX / "06_TOOLS/TOOLS.md").read_text(encoding="utf-8")
    require({"clause-024", "clause-090"} <= markdown_anchors(canonical), "Invalid V10 anchors")
    return {"C4-FIX": len(targets), "VAL-04": len(ids), "V10": 2}


def reserve_data(workspace, config):
    original = (workspace / INVENTORY).read_bytes()
    require(sha256(original) == config["inventory_sha256"], "Unexpected R3 inventory hash")
    stream = records(original)
    header, _ = next(stream)
    reserves = []
    for rank, (cells, _) in enumerate(stream, 1):
        row = dict(zip(header, cells, strict=True))
        if row["sobriete_proposition_r4"] == "Réserve historique":
            source = PORTABLE_ROOTS[0][0].sub("", row["source"], count=1)
            reserves.append([rank, row["etude"], source, row["sha256_reference"], row["controle"]])
    require(len(reserves) == 24, "Unexpected historical reservation population")
    return write_csv(("rang_r3", "etude", "source_historique", "sha256_attendu", "etat_r3"), reserves)


class Output:
    def __init__(self, base, mode):
        self.base = base
        self.mode = mode
        self.results = {}

    def add(self, path, data):
        require(path not in self.results, f"Output collision: {path}")
        target = self.base / relative_path(path)
        key = sha256(data)
        before = sha256(target.read_bytes()) if target.is_file() else ""
        if self.mode == "verify":
            require(key == before, f"{path}: missing or different")
        elif self.mode == "write":
            if before != key:
                target.parent.mkdir(parents=True, exist_ok=True)
                scratch = target.with_name(target.name + ".pending")
                with scratch.open("xb") as stream:
                    stream.write(data)
                scratch.replace(target)
        self.results[path] = {"before": before, "sha256": key, "bytes": len(data)}

    def registry(self, location, data, meta):
        if location.endswith("/MANIFEST.json"):
            prefix = location.rsplit("/", 1)[0]
            parts = multipart(data, meta)
            if (self.base / prefix).is_dir():
                extras = {p.name for p in (self.base / prefix).iterdir()} - set(parts)
                require(not extras, f"{prefix}: obsolete or unknown partitions {sorted(extras)}")
            for name, content in parts.items():
                self.add(f"{prefix}/{name}", content)
            if self.mode != "simulate":
                restored, _ = reconstruct(self.base / prefix)
                require(restored == data, f"{prefix}: failed round trip")
        else:
            self.add(location, data)


def safe_config(config):
    refs = set()
    for entry in config["entries"]:
        ref = entry["ref"]
        require(IDENTIFIER.fullmatch(ref) and ref not in refs, "Duplicate or invalid source reference")
        refs.add(ref)
        require(entry["owner"] == "artex" or STUDY.fullmatch(entry["owner"]), "Unknown study")
        require(entry["kind"] in {"register", "git", "index", "proof"}, "Unknown source role")
        require(entry["owner"] != "artex" or entry["kind"] == "index", "Register owner required")
        relative_path(entry["path"])
        if "member" in entry:
            relative_path(entry["member"])
        if "name" in entry:
            require(IDENTIFIER.fullmatch(entry["name"]), "Invalid logical name")
    return {entry["ref"]: entry for entry in config["entries"]}


def identify(data, entry):
    header, rows = table(data, entry)
    selector = entry.get("selector", "")
    if selector == "rank":
        keys = [header.index("path" if "path" in header else "chemin"), header.index("commit")]
        return [tuple(row[k] for k in keys) for row, _ in rows]
    if selector:
        keys = [header.index(k) for k in selector.split(",")]
        return {tuple(row[k] for k in keys) for row, _ in rows}
    return None


def master_destinations(data, entry):
    header, rows = table(data, entry)
    required = ("id", "type", "destination", "cible")
    columns = [header.index(name) for name in required]
    emitted = {}
    receivers = {}
    for cells, _ in rows:
        identity, kind, code, target = (cells[i] for i in columns)
        if kind == "DESTINATION":
            receivers[identity] = code
        elif kind == "TRANSFERT":
            emitted[identity] = (code, target)
    require(len(receivers) == 8 and all(receivers.get(ref) == code for code, ref in emitted.values()),
            "04: unresolved destination authority")
    return emitted


def original_selector(row, source):
    kind = source["selector"]
    if kind == "rank":
        return int(row["id_source"]), row["chemin"], row["commit"]
    if kind == "unite_id,revision":
        return row["id_source"], row["commit"]
    return (row["id_source"],)


def validate_joins(indexes, identities, sources):
    population = Counter()
    pairs = Counter()
    emitted = set()
    h04 = []
    h02 = []
    snapshots = set()
    for name in ("RESEARCH_FILES", "RESEARCH_TRANSFERS"):
        stream = records(indexes[name])
        header, _ = next(stream)
        for cells, _ in stream:
            row = dict(zip(header, cells, strict=True))
            src = sources[row["source_ref"]]
            ref = row["source_ref"]
            identifier = row["id_source"]
            snapshots.add(row["instantane_origine"])
            population[(name, row["etude"])] += 1
            if src["selector"] == "rank":
                rank, path, commit = original_selector(row, src)
                entries = identities[ref]
                require(1 <= rank <= len(entries) and entries[rank - 1] == (path, commit),
                        f"{ref}: invalid rank/path/revision join")
            elif src["kind"] == "register":
                require(original_selector(row, src) in identities[ref], f"{ref}: unresolved selector")
            elif ref == "02-q":
                require(re.fullmatch(r"Q-(0[1-9]|1\d|2[01])", identifier), "Invalid question selector")
            elif ref == "03-transferts":
                require(identifier in {f"table:{i:02}" for i in range(4, 13)}, "Invalid table selector")
            if ref == "03-browser":
                pairs[(identifier, row["unite"])] += 1
            if name == "RESEARCH_TRANSFERS":
                if row["etude"] == "04" and row["nature"] == "transfert émis" and row["destination"] == "06":
                    emitted.add(identifier)
                if identifier.startswith("H04:"):
                    h04.append(row["id_origine"])
                if identifier.startswith("H02:"):
                    h02.append(row["id_origine"])
                if row["statut_destination"] == "ambigue":
                    require(not row["codes_destination_confirmes"], "Unjustified ambiguous destination")
                    population[("ambiguous", row["etude"])] += 1
    require(all((identifier,) in identities["02-composants"] for identifier in h02), "Unresolved H02")
    require(all(identifier in emitted for identifier in h04), "Unresolved H04")
    require(len(h04) == len(set(h04)) and len(h02) == len(set(h02)), "Duplicate resumption")
    if len(snapshots) == 2:
        expected = {
            "RESEARCH_FILES": (8035, 7820, 2438, 7195),
            "RESEARCH_TRANSFERS": (125, 9, 3598, 6),
        }
        for name, counts in expected.items():
            require(tuple(population[(name, e)] for e in ("02", "03", "04", "06")) == counts,
                    f"{name}: historical population changed")
        require(len(h04) == len(emitted) == 321 and len(h02) == 104, "Historical resumption counts")
        require(sum(size == 2 for size in pairs.values()) == 748, "Browser variants lost")
        require(sum(n for (kind, _), n in population.items() if kind == "ambiguous") == 380,
                "Ambiguous destination count changed")
    return {"populations": {f"{kind}/{study}": n for (kind, study), n in sorted(population.items())},
            "H02": len(h02), "H04": len(h04)}


def verify_cells(original, published, entry, sources, workspace):
    original_rows = records(original)
    old_header, _ = next(original_rows)
    published_rows = records(published)
    new_header, _ = next(published_rows)
    source_column = new_header.index("source_ref")
    rank_column = new_header.index("rang_index_origine")
    pin_column = new_header.index("instantane_origine")
    counts = Counter()
    for rank in range(1, entry["records"] + 1):
        try:
            old, _ = next(original_rows)
            new, _ = next(published_rows)
        except StopIteration:
            raise ValueError(f"{entry['ref']}: missing original or projected row {rank}") from None
        require(new[rank_column] == str(rank) and new[pin_column] == entry["sha256"],
                f"{entry['ref']}: lost original identity at record {rank}")
        for at, (column, cell) in enumerate(zip(old_header, old, strict=True)):
            if column == "source":
                require(new[source_column] == source_key(cell, sources, workspace),
                        f"{entry['ref']}: source resolution mismatch at record {rank}")
                counts["resolved_source"] += 1
                continue
            if new[at] != cell:
                corrected, reason = safe_cell(cell, False)
                require(reason and new[at] == corrected,
                        f"{entry['ref']}: changed cell at record {rank}, {column}")
                counts[reason] += 1
            else:
                counts["equal"] += 1
    require(next(original_rows, None) is None, f"{entry['ref']}: original population changed")
    return dict(counts)


def validate_records(original, derived, entry, changes):
    if not changes:
        require(original == derived, f"{entry['ref']}: exact representation modified")
        return
    before = records(original, entry.get("delimiter", ","))
    after = records(derived, entry.get("delimiter", ","))
    names, _ = next(before)
    require(names == next(after)[0], f"{entry['ref']}: schema changed")
    path_columns = set(entry.get("path_alias_columns", ()))
    actual = Counter()
    for i, ((old, _), (new, _)) in enumerate(zip(before, after, strict=True), 1):
        if old == new:
            continue
        for name, a, b in zip(names, old, new, strict=True):
            if a != b:
                expected, reason = safe_cell(a, name in path_columns)
                require(reason and b == expected, f"{entry['ref']}: changed cell at {i}, {name}")
                actual[(name, reason)] += 1
    expected = {(row["column"], row["reason"]): row["cells"] for row in changes}
    require(actual == expected, f"{entry['ref']}: transformation inventory mismatch")


def master_metadata(data, entry, wanted):
    header, source = table(data, entry)
    items = {}
    for number, (cells, _) in enumerate(source, 1):
        row = dict(zip(header, cells, strict=True))
        if row["id"] in wanted:
            items[row["id"]] = (number, row)
    require(wanted <= items.keys(), f"{entry['ref']}: missing proof graph vertex")
    return items


def excerpts(output, workspace, sources):
    definitions = (
        ("04-maitre", "VAL-04-026", {"R-E069", "P-R-E069", "L-db37a4ebd8a558f7e329b7c7"}),
        ("06-maitre", "V10", {
            "K:clause:024", "P1-A:A06-D022", "P2-B:P2B-UNITE-A-A06-D022",
            "P2-A:P2A-10158",
            "P1-A:A06-K026", "P2-B:P2B-UNITE-A-A06-K026",
            "P2-B:P2B-CHEMIN-0848", "P2-B:P2B-CHEMIN-0887",
            "R:006568", "R:006617", "R:006571", "R:006620", "R:169850", "R:169851",
            "R:169852", "E:00041", "E:00042", "R:000778", "R:000779",
            "P1-A:A06-K026-E01", "P1-A:A06-K026-E02",
        }),
    )
    for reference, name, wanted in definitions:
        entry = sources[reference]
        master = source_bytes(workspace, entry)
        items = master_metadata(master, entry, wanted)
        del master
        if name == "VAL-04-026":
            provenance = items["R-E069"][1]
            link = items["L-db37a4ebd8a558f7e329b7c7"][1]
            require((provenance["source_fichier"], provenance["id_origine"]) ==
                    ("RECONCILIATION_A.csv", "R-E069"), "VAL-04-026 provenance changed")
            require((link["source"], link["relation"], link["cible"]) ==
                    ("R-E069", "DESTINATION", "P-R-E069"), "VAL-04-026 edge changed")
            require(items["P-R-E069"][1]["qualification"] == "P", "VAL-04-026 qualification changed")
        else:
            assert_v10(items)
        fields = ("ref_maitre", "rang_maitre", "id", "type", "relation", "source", "cible", "id_origine",
                  "registre_origine", "rang_origine", "sha256_piece_origine", "commit", "chemin", "blob",
                  "ligne_debut", "ligne_fin", "passage_historique", "url_historique",
                  "qualification_origine", "qualification_effective", "disposition_corrective", "repere_correctif")
        rows = []
        for number, row in sorted(items.values(), key=lambda item: item[0]):
            invalid = row["id"] in {"R:006568", "R:006617"}
            disposition = ("invalidé en R3 et R5 · A06-D022 relève du contrat de lecture des credentials"
                           if invalid else "")
            corrected = {
                "K:clause:024": "../TOOLS.md#clause-024",
                "P1-A:A06-D022": "../TOOLS.md#outil-list-task-credentials",
                "P2-A:P2A-10158": "../TOOLS.md#outil-list-task-credentials",
            }.get(row["id"], "")
            rows.append((
                reference, number, row["id"], row["type"], row["relation"],
                row.get("source_id", row.get("source", "")), row.get("cible_id", row.get("cible", "")),
                row["id_origine"], row.get("registre", row.get("source_fichier", "")),
                row.get("rang", ""), row.get("sha256_fichier", ""),
                row["commit"], row["chemin"], row.get("blob", row.get("blob_sha", "")),
                row["ligne_debut"], row["ligne_fin"], row.get("passage", ""), row["url"],
                row.get("qualification_origine", ""), row.get("qualification_effective", row.get("qualification", "")),
                disposition, corrected,
            ))
        output.add(f"{entry['owner']}/traceability/{name}.csv", write_csv(fields, rows))


def assert_v10(items):
    clause = "K:clause:024"
    p2 = "P2-B:P2B-UNITE-A-A06-K026"
    edges = {
        "R:006568": (clause, "restitue", "P1-A:A06-D022"),
        "R:006617": (clause, "restitue", "P2-B:P2B-UNITE-A-A06-D022"),
        "R:006571": (clause, "restitue", "P1-A:A06-K026"),
        "R:006620": (clause, "restitue", p2),
        "R:169850": (p2, "appui documentaire P2", "P2-B:P2B-CHEMIN-0848"),
        "R:169851": (p2, "appui documentaire P2", "P2-B:P2B-CHEMIN-0887"),
        "R:169852": (p2, "rattachement déclaré", "P1-A:A06-K026"),
        "R:000778": ("E:00041", "provient de", "P1-A:A06-K026-E01"),
        "R:000779": ("E:00042", "provient de", "P1-A:A06-K026-E02"),
    }
    for key, expected in edges.items():
        row = items[key][1]
        require(tuple(row[k] for k in ("source_id", "relation", "cible_id")) == expected,
                f"V10: changed historical edge {key}")


def build(args):
    workspace = args.workspace.resolve()
    config = json.loads(SPEC.read_bytes())
    extension = {"entries": [], "index_additions": [], "containers": {}}
    if args.additions:
        extension = json.loads(args.additions.read_bytes())
        require(all(e["kind"] == "register" for e in extension["entries"]), "Only reviewed CSV register additions")
        require(not (config["containers"].keys() & extension["containers"].keys()), "Archive reference collision")
        config["entries"] += extension["entries"]
        config["containers"].update(extension["containers"])
    sources = safe_config(config)
    for name, ref in config["containers"].items():
        require(sha256((workspace / relative_path(name)).read_bytes()) == ref, "Terminal archive SHA-256 mismatch")
    mode = "verify" if args.command == "verify" else "simulate" if args.dry_run else "write"
    output = Output(args.output, mode)
    catalogue = []
    summary = []
    identities = {}
    indexes = {}
    proofs = {}
    destinations = {}
    for entry in sources.values():
        reference = entry["ref"]
        data = source_bytes(workspace, entry)
        kind = entry["kind"]
        changes = []
        derived = data
        current = entry.get("current", "")
        count = entry.get("records", "")
        if kind == "register":
            if entry.get("selector"):
                identities[reference] = identify(data, entry)
            if reference == "04-maitre":
                destinations = master_destinations(data, entry)
            derived, changes = register_data(data, entry)
            validate_records(data, derived, entry, changes)
            current = register_location(entry)
        elif kind == "proof":
            derived, changes = proof_data(data, entry)
            proofs[reference] = derived
            current = f"{entry['owner']}/traceability/{entry['name']}.md"
        elif kind == "index":
            reviewed_additions = [
                (addition, source_bytes(workspace, {**addition, "kind": "index"}))
                for addition in extension["index_additions"] if addition["registry"] == entry["name"]
            ]
            derived, changes, count = project_index(data, entry, sources, workspace, reviewed_additions, destinations)
            indexes[entry["name"]] = derived
            comparison = verify_cells(data, derived, entry, sources, workspace)
            summary.append({"comparison": reference, "historical_cells": comparison})
            stem = f"registers/{entry['name']}"
            current = stem + ("/MANIFEST.json" if len(derived) > MAX_BYTES else ".csv")
        representation = ("index dérivé" if kind == "index" else
                          "projection" if changes else "exact")
        meta = {"registry": entry.get("name", reference), "owner": entry["owner"],
                "source_ref": reference, "reference_sha256": entry["sha256"],
                "representation": representation, "delimiter": entry.get("delimiter", ","),
                "transformations": changes}
        if kind != "git":
            output.registry(current, derived, meta)
        catalogue.append((
            reference, entry["owner"], kind, entry["path"], entry.get("member", ""),
            entry.get("pin", ""), config["containers"].get(entry["path"], ""), entry["sha256"],
            entry["bytes"], entry.get("records", ""), entry.get("selector", ""), current, "git",
            representation, sha256(derived),
        ))
        summary.append({"ref": reference, "role": kind, "path": current, "records": count,
                        "original_sha256": entry["sha256"], "sha256": sha256(derived),
                        "original_bytes": entry["bytes"], "bytes": len(derived),
                        "transformations": changes})
    if extension["index_additions"]:
        for item in extension["index_additions"]:
            require(item["registry"] in indexes, "Unknown index in review list")
    joins = validate_joins(indexes, identities, sources)
    anchors = verify_proof_anchors(proofs)
    output.add("registers/RESEARCH_SOURCES.csv", write_csv(SOURCE_FIELDS, catalogue))
    excerpts(output, workspace, sources)
    reserves = reserve_data(workspace, config)
    terminal = {
        "mode": mode, "sources": summary, "joins": joins, "anchors": anchors,
        "reservations": {"count": 24, "sha256": sha256(reserves)},
        "generated_bytes": sum(item["bytes"] for item in output.results.values()),
        "files": output.results,
    }
    if args.report:
        require(mode != "simulate", "Simulation prints the report on standard output")
        args.report.write_text(json.dumps(terminal, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(json.dumps({k: v for k, v in terminal.items() if k != "files"}, ensure_ascii=False, indent=2))


def bounded_query(path, predicates, fields, limit, ordinal=None, destination=None, delimiter=","):
    if path.is_dir():
        manifest = json.loads((path / "MANIFEST.json").read_bytes())
        return lookup_partitions(path, manifest, predicates, fields, limit, ordinal, destination)
    return list(query(path.read_bytes(), 1, delimiter, predicates, fields, limit, ordinal, destination))


def lookup_partitions(path, manifest, predicates, fields, limit, ordinal, destination):
    result = []
    for part in manifest["partitions"]:
        if ordinal and not part["first_record"] <= ordinal <= part["last_record"]:
            continue
        name = part["file"]
        require(re.fullmatch(r"part-\d{4}\.csv", name), "Invalid partition filename")
        data = (path / name).read_bytes()
        require(sha256(data) == part["sha256"], f"{name}: corrupted partition")
        for item in query(data, part["first_record"], manifest["delimiter"], predicates, fields,
                          limit - len(result), ordinal, destination):
            result.append({"partition": name, **item})
        if len(result) >= limit:
            break
    return result


def query(data, start, delimiter, predicates, fields, limit, ordinal, destination):
    stream = records(data, delimiter)
    header, _ = next(stream)
    columns = {key: header.index(key) for key in fields}
    filters = {header.index(field): value for field, value in predicates.items()}
    code = header.index("codes_destination_confirmes") if destination else None
    for n, (cells, _) in enumerate(stream, start):
        if ordinal and n != ordinal:
            continue
        if code is not None and destination not in cells[code].split("/"):
            continue
        if all(cells[k] == value for k, value in filters.items()):
            # Bound expensive fields even if explicitly requested.
            yield {"record": n, **{key: cells[k][:300] for key, k in columns.items()}}
            limit -= 1
            if not limit:
                return


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    for name in ("build", "verify"):
        command = commands.add_parser(name)
        command.add_argument("--workspace", type=Path, required=True)
        command.add_argument("--output", type=Path, default=ARTEX)
        command.add_argument("--additions", type=Path)
        command.add_argument("--report", type=Path)
        command.add_argument("--dry-run", action="store_true")
    reconstruct_cmd = commands.add_parser("reconstruct")
    reconstruct_cmd.add_argument("directory", type=Path)
    reconstruct_cmd.add_argument("--output", type=Path)
    reservations = commands.add_parser("reservations")
    reservations.add_argument("--workspace", type=Path, required=True)
    lookup = commands.add_parser("lookup")
    lookup.add_argument("path", type=Path)
    lookup.add_argument("--where", action="append", default=[])
    lookup.add_argument("--fields", required=True)
    lookup.add_argument("--record", type=int)
    lookup.add_argument("--destination", metavar="NN")
    lookup.add_argument("--delimiter", choices=(",", ";"), default=",")
    lookup.add_argument("--limit", type=int, default=4)
    args = parser.parse_args()
    try:
        if args.command in {"build", "verify"}:
            build(args)
        elif args.command == "reconstruct":
            data, manifest = reconstruct(args.directory)
            if args.output:
                with args.output.open("xb") as stream:
                    stream.write(data)
            print(json.dumps({k: manifest[k] for k in ("records", "bytes", "representation_sha256")}))
        elif args.command == "reservations":
            sys.stdout.buffer.write(reserve_data(args.workspace, json.loads(SPEC.read_bytes())))
        elif args.command == "lookup":
            require(1 <= args.limit <= 20, "Lookup limit must be between 1 and 20")
            require(args.record is None or args.record > 0, "Record number starts at 1")
            require(all("=" in value for value in args.where), "Use --where field=value")
            filters = dict(value.split("=", 1) for value in args.where)
            if args.destination:
                require(re.fullmatch(r"0[1-9]|1[0-2]", args.destination), "Use a two-digit study code")
            result = bounded_query(args.path, filters, args.fields.split(","), args.limit, args.record,
                                   args.destination, args.delimiter)
            print(json.dumps(result, ensure_ascii=False, indent=2))
    except (ValueError, KeyError, TypeError, csv.Error, OSError, subprocess.SubprocessError) as error:
        parser.exit(1, f"Erreur · {error}\n")


if __name__ == "__main__":
    main()
