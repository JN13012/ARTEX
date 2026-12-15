"""Lossless partitioning of UTF-8 research registers."""
import csv
import hashlib
import io
import json
from pathlib import Path

TARGET_BYTES = 6_000_000
MAX_BYTES = 8_000_000
csv.field_size_limit(16_000_000)


def sha256(data):
    return hashlib.sha256(data).hexdigest()


def records(data, delimiter=","):
    """Yield parsed cells and exact bytes, including embedded line endings."""
    with io.TextIOWrapper(io.BytesIO(data), encoding="utf-8", newline="") as stream:
        pending = []

        def capture():
            for number, line in enumerate(stream):
                pending.append(line)
                yield line.removeprefix("\ufeff") if number == 0 else line

        width = None
        for number, cells in enumerate(csv.reader(capture(), delimiter=delimiter, strict=True)):
            raw = "".join(pending).encode("utf-8")
            pending.clear()
            if number == 0:
                if not cells or len(set(cells)) != len(cells) or not all(cells):
                    raise ValueError("Invalid CSV header")
                width = len(cells)
            elif len(cells) != width:
                raise ValueError(f"CSV record {number}: expected {width} fields, got {len(cells)}")
            yield cells, raw
        if width is None:
            raise ValueError("Missing CSV header")


def write_csv(header, rows, delimiter=","):
    with io.StringIO(newline="") as stream:
        writer = csv.writer(stream, delimiter=delimiter)
        writer.writerow(header)
        writer.writerows(rows)
        return stream.getvalue().encode("utf-8")


def multipart(data, metadata, target=TARGET_BYTES):
    """Return canonical files in register order. Coordinate ranges are CSV records."""
    if target <= 0 or target > MAX_BYTES:
        raise ValueError("Invalid partition target")
    delimiter = metadata.get("delimiter", ",")
    source = records(data, delimiter)
    header, header_bytes = next(source)
    parts = {}
    manifest = {
        "format": 1,
        **metadata,
        "delimiter": delimiter,
        "encoding": "utf-8",
        "schema": header,
        "representation_sha256": sha256(data),
        "bytes": len(data),
        "coordinates": "1-based CSV data records; physical lines differ for multiline cells",
        "header_policy": "repeat_verbatim",
        "reconstruction": "Keep the first header verbatim. Strip exactly the first CSV record from subsequent partitions and concatenate in manifest order.",
        "target_bytes": target,
        "partitions": [],
    }
    buffer = bytearray(header_bytes)
    first = 1
    count = 0

    def flush(last):
        name = f"part-{len(parts) + 1:04}.csv"
        payload = bytes(buffer)
        parts[name] = payload
        manifest["partitions"].append({
            "file": name,
            "first_record": first,
            "last_record": last,
            "records": last - first + 1,
            "bytes": len(payload),
            "sha256": sha256(payload),
        })

    for _, raw in source:
        if len(header_bytes) + len(raw) > MAX_BYTES:
            raise ValueError(f"Record {count + 1} exceeds the partition limit")
        if count >= first and len(buffer) + len(raw) > target:
            flush(count)
            first = count + 1
            buffer = bytearray(header_bytes)
        buffer.extend(raw)
        count += 1
    flush(count)
    manifest["records"] = count
    parts["MANIFEST.json"] = (json.dumps(manifest, ensure_ascii=False, indent=2) + "\n").encode()
    return parts


def reconstruct(directory):
    """Verify all partitions and return the reconstructed bytes and manifest."""
    directory = Path(directory)
    manifest = json.loads((directory / "MANIFEST.json").read_bytes())
    if manifest.get("format") != 1 or manifest.get("encoding") != "utf-8":
        raise ValueError(f"{directory.name}: unsupported manifest")
    declared = [part["file"] for part in manifest["partitions"]]
    if not declared or len(set(declared)) != len(declared) or set(declared) != {
        p.name for p in directory.iterdir() if p.name != "MANIFEST.json"
    }:
        raise ValueError(f"{directory.name}: partition list mismatch")
    original_header = b""
    output = io.BytesIO()
    total = 0
    for number, part in enumerate(manifest["partitions"], 1):
        if part["file"] != f"part-{number:04}.csv":
            raise ValueError(f"{directory.name}: invalid partition order")
        payload = (directory / part["file"]).read_bytes()
        if sha256(payload) != part["sha256"] or len(payload) != part["bytes"]:
            raise ValueError(f"{directory.name}/{part['file']}: invalid SHA-256 or size")
        stream = records(payload, manifest["delimiter"])
        schema, raw_header = next(stream)
        if number == 1:
            original_header = raw_header
            output.write(raw_header)
        if schema != manifest["schema"] or original_header != raw_header:
            raise ValueError(f"{directory.name}/{part['file']}: wrong schema or header")
        if part["first_record"] != total + 1:
            raise ValueError(f"{directory.name}/{part['file']}: unexpected starting record")
        count = 0
        for _, raw in stream:
            output.write(raw)
            count += 1
        total += count
        if count != part["records"] or total != part["last_record"]:
            raise ValueError(f"{directory.name}/{part['file']}: invalid record count")
    result = output.getvalue()
    if (total, len(result), sha256(result)) != (
        manifest["records"], manifest["bytes"], manifest["representation_sha256"]
    ):
        raise ValueError(f"{directory.name}: reconstruction mismatch")
    if manifest.get("representation") == "exact" and sha256(result) != manifest["reference_sha256"]:
        raise ValueError(f"{directory.name}: historical original mismatch")
    return result, manifest
