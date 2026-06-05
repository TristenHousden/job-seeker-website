#!/usr/bin/env python3
"""
Load mock-generator/output.json into Postgres as employer accounts and job listings.

Prerequisites:
  - Docker Postgres running (default: localhost:5432, db myapp, user/password)
  - Postgres schema initialized (docker compose up); optional standard_job_titles via db/init/02-seed.sql

Usage:
  python fetch_jobs.py          # generate output.json
  python seed_jobs.py           # import into database
  python seed_jobs.py --reset   # remove prior mock employers/jobs, then import
"""

from __future__ import annotations

import argparse
import json
import os
import re
import sys
from pathlib import Path

import bcrypt
import psycopg

SCRIPT_DIR = Path(__file__).resolve().parent
OUTPUT_JSON = SCRIPT_DIR / "output.json"

DEFAULT_DB_URL = "postgres://user:password@localhost:5432/myapp?sslmode=disable"
DEFAULT_PASSWORD = "MockSeed123!"
MOCK_EMAIL_DOMAIN = "mock.job-seeker.test"

WORK_MODE_MAP = {
    "On-Site": "On-site",
    "On-site": "On-site",
    "Remote": "Remote",
    "Hybrid": "Hybrid",
}

EDUCATION_LEVELS = {
    "High School",
    "Diploma",
    "Bachelors Degree",
    "Masters Degree",
    "PhD",
}


def slugify(name: str) -> str:
    slug = re.sub(r"[^a-z0-9]+", "-", name.lower()).strip("-")
    return slug[:48] or "company"


def normalize_work_mode(mode: str) -> str:
    normalized = WORK_MODE_MAP.get(mode)
    if not normalized:
        raise ValueError(f"invalid work_mode {mode!r}; expected Remote, On-site, or Hybrid")
    return normalized


def job_title(entry: dict) -> str:
    if entry.get("title"):
        return str(entry["title"]).strip()
    prefix = str(entry.get("prefix", "")).strip()
    role = str(entry.get("role", "Professional")).strip()
    combined = f"{prefix} {role}".strip()
    return combined or "Open Role"


def job_description(entry: dict) -> str:
    if entry.get("description"):
        return str(entry["description"]).strip()
    company = entry.get("company_name", "our team")
    title = job_title(entry)
    return (
        f"{company} is hiring a {title}. "
        "You will collaborate with a cross-functional team to deliver high-quality work. "
        "We offer flexible arrangements and opportunities for growth."
    )


def job_skills(entry: dict) -> list[str]:
    raw = entry.get("required_skills")
    if raw is None:
        return []
    if isinstance(raw, list):
        return [str(s).strip() for s in raw if str(s).strip()]
    return [s.strip() for s in str(raw).split(",") if s.strip()]


def reset_mock_data(conn: psycopg.Connection) -> int:
    with conn.cursor() as cur:
        cur.execute(
            "DELETE FROM users WHERE email LIKE %s",
            (f"%@{MOCK_EMAIL_DOMAIN}",),
        )
        deleted = cur.rowcount
    conn.commit()
    return deleted


def get_or_create_employer(
    cur: psycopg.Cursor,
    company_name: str,
    password: str,
) -> tuple[str, str, str]:
    slug = slugify(company_name)
    email = f"employer-{slug}@{MOCK_EMAIL_DOMAIN}"

    cur.execute("SELECT id FROM users WHERE email = %s", (email,))
    row = cur.fetchone()
    if row:
        user_id = row[0]
    else:
        pw_hash = bcrypt.hashpw(password.encode("utf-8"), bcrypt.gensalt()).decode("utf-8")
        cur.execute(
            """
            INSERT INTO users (email, password_hash, role)
            VALUES (%s, %s, 'employer')
            RETURNING id
            """,
            (email, pw_hash),
        )
        user_id = cur.fetchone()[0]

    cur.execute("SELECT id FROM companies WHERE user_id = %s", (user_id,))
    row = cur.fetchone()
    if row:
        company_id = row[0]
    else:
        cur.execute(
            """
            INSERT INTO companies (user_id, company_name, description, website)
            VALUES (%s, %s, %s, %s)
            RETURNING id
            """,
            (
                user_id,
                company_name,
                f"Mock employer profile for {company_name}.",
                "https://example.com",
            ),
        )
        company_id = cur.fetchone()[0]

    return str(user_id), str(company_id), email


def match_standard_title_id(cur: psycopg.Cursor, title: str) -> int | None:
    cur.execute(
        "SELECT id FROM standard_job_titles ORDER BY title <-> %s LIMIT 1",
        (title,),
    )
    row = cur.fetchone()
    return int(row[0]) if row else None


def job_exists(cur: psycopg.Cursor, company_id: str, title: str) -> bool:
    cur.execute(
        "SELECT 1 FROM jobs WHERE company_id = %s AND title = %s",
        (company_id, title),
    )
    return cur.fetchone() is not None


def insert_job(cur: psycopg.Cursor, company_id: str, entry: dict) -> None:
    title = job_title(entry)
    education = entry.get("required_education", "Bachelors Degree")
    if education not in EDUCATION_LEVELS:
        raise ValueError(f"invalid required_education {education!r}")

    work_mode = normalize_work_mode(entry["work_mode"])
    years = int(entry.get("years_of_experience", 0))
    skills = job_skills(entry)
    description = job_description(entry)
    location = entry.get("address") or entry.get("location_name")

    coords = entry.get("coordinates") or {}
    lat = float(coords["lat"]) if coords.get("lat") not in (None, "") else None
    lng = float(coords["long"]) if coords.get("long") not in (None, "") else None

    standard_title_id = match_standard_title_id(cur, title)

    cur.execute(
        """
        INSERT INTO jobs (
            company_id, standard_title_id, title, description,
            required_education, required_skills, years_of_experience, mode,
            location_name, latitude, longitude, job_embedding
        ) VALUES (
            %s, %s, %s, %s,
            %s::education_level, %s, %s, %s::work_mode,
            %s, %s, %s,
            (SELECT title_embedding FROM standard_job_titles WHERE id = %s)
        )
        """,
        (
            company_id,
            standard_title_id,
            title,
            description,
            education,
            skills,
            years,
            work_mode,
            location,
            lat,
            lng,
            standard_title_id,
        ),
    )


def backfill_job_embeddings(cur: psycopg.Cursor) -> int:
    """Copy standard title embeddings onto jobs missing job_embedding."""
    cur.execute(
        """
        UPDATE jobs j
        SET job_embedding = s.title_embedding
        FROM standard_job_titles s
        WHERE j.standard_title_id = s.id
          AND j.job_embedding IS NULL
          AND s.title_embedding IS NOT NULL
        """
    )
    return cur.rowcount


def load_entries(path: Path) -> list[dict]:
    if not path.is_file():
        raise FileNotFoundError(f"{path} not found — run fetch_jobs.py first")
    data = json.loads(path.read_text(encoding="utf-8"))
    if not isinstance(data, list):
        raise ValueError(f"{path} must contain a JSON array")
    return data


def seed(
    db_url: str,
    input_path: Path,
    password: str,
    reset: bool,
    dry_run: bool,
) -> int:
    entries = load_entries(input_path)
    if not entries:
        print("No entries in output.json", file=sys.stderr)
        return 1

    inserted = 0
    skipped = 0

    with psycopg.connect(db_url) as conn:
        if reset and not dry_run:
            deleted = reset_mock_data(conn)
            print(f"Removed {deleted} mock employer account(s).")

        with conn.cursor() as cur:
            cur.execute("SELECT COUNT(*) FROM standard_job_titles")
            title_count = cur.fetchone()[0]
            if title_count == 0:
                print(
                    "Error: standard_job_titles is empty. "
                    "Start the stack once with a fresh DB volume so db/init/02-seed.sql runs.",
                    file=sys.stderr,
                )
                return 1

            for entry in entries:
                company_name = entry.get("company_name")
                if not company_name:
                    print("Skipping entry without company_name", file=sys.stderr)
                    skipped += 1
                    continue

                title = job_title(entry)
                if dry_run:
                    print(f"[dry-run] would seed: {company_name} — {title}")
                    inserted += 1
                    continue

                _, company_id, email = get_or_create_employer(cur, company_name, password)
                if job_exists(cur, company_id, title):
                    skipped += 1
                    continue

                insert_job(cur, company_id, entry)
                inserted += 1
                print(f"Seeded job: {title} @ {company_name} ({email})")

        if not dry_run:
            with conn.cursor() as cur:
                backfilled = backfill_job_embeddings(cur)
            conn.commit()
            if backfilled:
                print(f"Backfilled job_embedding on {backfilled} job(s).")

    print(f"Done. inserted={inserted}, skipped={skipped}")
    if inserted and not dry_run:
        print(f"Mock employer password: {password}")
        print(f"Mock employer emails: employer-<company-slug>@{MOCK_EMAIL_DOMAIN}")
    return 0


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument(
        "--db-url",
        default=os.environ.get("DB_URL", DEFAULT_DB_URL).replace(
            "@postgres:", "@localhost:"
        ),
        help="Postgres URL (default: DB_URL with postgres host mapped to localhost)",
    )
    ap.add_argument(
        "--input",
        type=Path,
        default=OUTPUT_JSON,
        help="Path to output.json",
    )
    ap.add_argument(
        "--password",
        default=os.environ.get("MOCK_SEED_PASSWORD", DEFAULT_PASSWORD),
        help="Password for generated mock employer accounts",
    )
    ap.add_argument(
        "--reset",
        action="store_true",
        help="Delete existing mock employer users (and their companies/jobs) before import",
    )
    ap.add_argument(
        "--dry-run",
        action="store_true",
        help="Print actions without writing to the database",
    )
    args = ap.parse_args()

    try:
        return seed(args.db_url, args.input, args.password, args.reset, args.dry_run)
    except psycopg.OperationalError as e:
        print(f"Database connection failed: {e}", file=sys.stderr)
        print("Is Postgres running? Try: docker compose up -d", file=sys.stderr)
        return 1
    except Exception as e:
        print(f"Error: {e}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
