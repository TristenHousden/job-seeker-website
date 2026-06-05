#!/usr/bin/env python3
"""
Generate db/init/02-seed.sql with real 384-d embeddings for titles in db/joblist.txt.

Prerequisites:
  - LM Studio (or any OpenAI-compatible server) serving the same model as the backend:
    all-MiniLM-L6-v2 (384 dimensions, sentence-transformers style).

Usage (LM Studio default local port):
  export EMBEDDING_MODEL="all-minilm-l6-v2"  # shown on LM Studio Server tab
  python3 db/scripts/generate_title_seed_sql.py

Optional:
  EMBEDDING_BASE_URL=http://127.0.0.1:1234/v1   (default)
  EMBEDDING_API_KEY=lm-studio                   (LM Studio often ignores this)

Vectors are L2-normalized to match backend/internal/embedding/embedder.go (WithNormalization).
Titles are trimmed and truncated to 120 runes before embedding, matching Embed().
"""

from __future__ import annotations

import argparse
import json
import math
import os
import sys
import urllib.error
import urllib.request
from pathlib import Path

# Must match backend/internal/embedding/embedder.go
DIMENSIONS = 384
MAX_INPUT_RUNES = 120

SCRIPT_DIR = Path(__file__).resolve().parent
REPO_ROOT = SCRIPT_DIR.parents[1]
JOBLIST = SCRIPT_DIR / "joblist.txt"
OUT_SQL = REPO_ROOT / "db" / "init" / "02-seed.sql"


def load_unique_titles() -> list[str]:
    raw = JOBLIST.read_text(encoding="utf-8").splitlines()
    seen: set[str] = set()
    out: list[str] = []
    for line in raw:
        t = line.strip()
        if not t:
            continue
        if len(t) > 255:
            t = t[:255]
        if t not in seen:
            seen.add(t)
            out.append(t)
    return out


def truncate_runelike_backend(s: str) -> str:
    q = s.strip()
    if not q:
        return ""
    r = list(q)
    if len(r) > MAX_INPUT_RUNES:
        return "".join(r[:MAX_INPUT_RUNES])
    return q


def l2_normalize(vec: list[float]) -> list[float]:
    s = math.sqrt(sum(x * x for x in vec))
    if s == 0:
        return vec
    return [x / s for x in vec]


def post_json(url: str, headers: dict[str, str], payload: dict) -> dict:
    data = json.dumps(payload).encode("utf-8")
    req = urllib.request.Request(
        url,
        data=data,
        headers=headers,
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=600) as resp:
        body = resp.read().decode("utf-8")
    return json.loads(body)


def embed_batch(
    base_url: str,
    api_key: str,
    model: str,
    texts: list[str],
) -> list[list[float]]:
    """Call OpenAI-compatible /embeddings. Returns one vector per input in order."""
    url = base_url.rstrip("/") + "/embeddings"
    headers = {"Content-Type": "application/json"}
    if api_key:
        headers["Authorization"] = f"Bearer {api_key}"

    payload = {"model": model, "input": texts}
    try:
        resp = post_json(url, headers, payload)
    except urllib.error.HTTPError as e:
        err_body = e.read().decode("utf-8", errors="replace")
        raise RuntimeError(f"HTTP {e.code} from {url}: {err_body}") from e

    data = resp.get("data")
    if not data:
        raise RuntimeError(f"unexpected embeddings response (no data): {resp!r}")

    by_index: dict[int, list[float]] = {}
    for item in data:
        idx = item.get("index", len(by_index))
        emb = item.get("embedding")
        if emb is None:
            raise RuntimeError(f"missing embedding in item: {item!r}")
        by_index[int(idx)] = [float(x) for x in emb]

    ordered = [by_index[i] for i in range(len(texts))]
    for i, vec in enumerate(ordered):
        if len(vec) != DIMENSIONS:
            raise RuntimeError(
                f"expected {DIMENSIONS} dimensions, got {len(vec)} for input index {i}"
            )
    return ordered


def embed_all(
    base_url: str,
    api_key: str,
    model: str,
    titles: list[str],
    batch_size: int,
) -> list[list[float]]:
    truncated = [truncate_runelike_backend(t) for t in titles]
    if any(not t for t in truncated):
        raise RuntimeError("empty title after truncation (check joblist.txt)")

    all_vecs: list[list[float]] = []
    for start in range(0, len(truncated), batch_size):
        batch = truncated[start : start + batch_size]
        raw = embed_batch(base_url, api_key, model, batch)
        for v in raw:
            all_vecs.append(l2_normalize(v))
    return all_vecs


def vec_to_sql_literal(vec: list[float]) -> str:
    # json.dumps produces a bracketed list Postgres accepts for vector casts
    return json.dumps(vec)


def esc_sql_str(s: str) -> str:
    return s.replace("'", "''")


def write_seed_sql(titles: list[str], vectors: list[list[float]]) -> None:
    if len(titles) != len(vectors):
        raise RuntimeError("titles/vectors length mismatch")

    lines = [
        "-- standard_job_titles: embeddings from all-MiniLM-L6-v2 (384-d, L2-normalized).\n",
        "-- Regenerate: set EMBEDDING_MODEL and run db/scripts/generate_title_seed_sql.py\n",
        "INSERT INTO standard_job_titles (title, title_embedding) VALUES\n",
    ]
    for i, (title, vec) in enumerate(zip(titles, vectors)):
        comma = "," if i < len(titles) - 1 else ""
        lit = esc_sql_str(title)
        vec_lit = vec_to_sql_literal(vec)
        lines.append(f"  ('{lit}', '{vec_lit}'::vector){comma}\n")

    lines.append(";\n")
    OUT_SQL.write_text("".join(lines), encoding="utf-8")


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument(
        "--base-url",
        default=os.environ.get("EMBEDDING_BASE_URL", "http://127.0.0.1:1234/v1"),
        help="OpenAI-compatible API base (default: %(default)s)",
    )
    ap.add_argument(
        "--model",
        default=os.environ.get("EMBEDDING_MODEL", "all-minilm-l6-v2"),
        help="Model id as shown in LM Studio (or set EMBEDDING_MODEL)",
    )
    ap.add_argument(
        "--api-key",
        default=os.environ.get("EMBEDDING_API_KEY", "lm-studio"),
        help="Bearer token if required (LM Studio often accepts any)",
    )
    ap.add_argument(
        "--batch-size",
        type=int,
        default=32,
        help="Titles per /v1/embeddings request",
    )
    args = ap.parse_args()

    if not args.model.strip():
        print(
            "Error: pass --model or set EMBEDDING_MODEL to the loaded embedding model id in LM Studio.",
            file=sys.stderr,
        )
        return 1

    titles = load_unique_titles()
    if not titles:
        print(f"Error: no titles in {JOBLIST}", file=sys.stderr)
        return 1

    print(f"Embedding {len(titles)} titles via {args.base_url} model={args.model!r} ...")
    try:
        vectors = embed_all(
            args.base_url,
            args.api_key,
            args.model.strip(),
            titles,
            max(1, args.batch_size),
        )
    except Exception as e:
        print(f"Error: {e}", file=sys.stderr)
        return 1

    write_seed_sql(titles, vectors)
    print(f"Wrote {OUT_SQL}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
