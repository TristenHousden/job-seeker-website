#!/usr/bin/env python3
"""
Generate mock SQL seed data for job listings.

Reads joblist.txt, skills-list.txt, prefixes.json, location.json.
Calls LM Studio (gemma-4-26b-a4b) to generate ~60-word descriptions per job title.
Outputs a single SQL file with employer users + companies + 1000 job listings.

Usage:
    python3 generate_mock_sql.py

Optional env vars:
    LM_STUDIO_URL=http://127.0.0.1:1234/v1   (default)
    NUM_JOBS=1000                              (default)
"""

from __future__ import annotations

import json
import os
import random
import sys
import time
import urllib.error
import urllib.request
from concurrent.futures import ThreadPoolExecutor, as_completed
from pathlib import Path

SCRIPT_DIR = Path(__file__).resolve().parent
REPO_ROOT = SCRIPT_DIR.parents[0]

JOBLIST = REPO_ROOT / "db" / "scripts" / "joblist.txt"
SKILLS_FILE = SCRIPT_DIR / "skills-list.txt"
PREFIXES_FILE = SCRIPT_DIR / "prefixes.json"
LOCATIONS_FILE = SCRIPT_DIR / "location.json"
OUTPUT_SQL = SCRIPT_DIR / "mock_data.sql"

NUM_JOBS = int(os.environ.get("NUM_JOBS", "1000"))
LM_STUDIO_URL = os.environ.get("LM_STUDIO_URL", "http://127.0.0.1:1234/v1").rstrip("/")
MODEL = "gemma-4-e2b-it-mlx"
CONCURRENCY = 5
MAX_DESC_RUNES = 600
TIMEOUT_SECS = 120
RETRIES = 1

MOCK_PASSWORD_HASH = "$2a$12$gaknwPnR/mKyDcGJye3ObO924OmKUNCTPjDMk8l2j3bLS9Ao3G.JG"

EMPLOYER_UUIDS = [
    "a1000000-0000-0000-0000-000000000001",
    "a1000000-0000-0000-0000-000000000002",
    "a1000000-0000-0000-0000-000000000003",
]
COMPANY_UUIDS = [
    "b2000000-0000-0000-0000-000000000001",
    "b2000000-0000-0000-0000-000000000002",
    "b2000000-0000-0000-0000-000000000003",
]
COMPANY_NAMES = [
    "Apex Innovations",
    "Pinnacle Solutions",
    "Meridian Group",
]

EDUCATION_LEVELS = [
    "High School",
    "Diploma",
    "Bachelors Degree",
    "Masters Degree",
    "PhD",
]

WORK_MODES = ["Remote", "On-site", "Hybrid"]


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


def load_skills() -> list[str]:
    raw = SKILLS_FILE.read_text(encoding="utf-8").splitlines()
    return [s.strip() for s in raw if s.strip()]


def load_prefixes() -> list[str]:
    return json.loads(PREFIXES_FILE.read_text(encoding="utf-8"))


def load_locations() -> list[dict]:
    return json.loads(LOCATIONS_FILE.read_text(encoding="utf-8"))


def esc_sql_str(s: str) -> str:
    return s.replace("'", "''")


def sql_array(items: list[str]) -> str:
    escaped = [esc_sql_str(x) for x in items]
    return "ARRAY[" + ", ".join(f"'{x}'" for x in escaped) + "]"


def random_location(locations: list[dict]) -> tuple[str, float, float]:
    loc = random.choice(locations)
    lat = loc["lat"] + random.uniform(-loc["width"], loc["width"])
    lng = loc["long"] + random.uniform(-loc["height"], loc["height"])
    name = f"{loc['city']}, {loc['state']}"
    return name, round(lat, 6), round(lng, 6)


def fallback_description(title: str) -> str:
    return (
        f"We are seeking a skilled {title} to join our growing team. "
        f"The ideal candidate will bring relevant experience and a strong work ethic. "
        f"Key responsibilities include managing daily tasks, collaborating across departments, "
        f"and contributing to company goals. We value professionalism, adaptability, and a commitment to quality."
    )


def generate_description(title: str) -> str:
    url = LM_STUDIO_URL + "/chat/completions"
    prompt = (
        f"Write a concise job description of 50-70 words for the role: {title}. "
        f"Include key responsibilities and required qualifications. Be professional and realistic."
    )
    payload = json.dumps({
        "model": MODEL,
        "messages": [
            {"role": "system", "content": "You are a professional job description writer."},
            {"role": "user", "content": prompt},
        ],
        "max_tokens": 150,
        "temperature": 0.7,
    }).encode("utf-8")

    headers = {"Content-Type": "application/json"}
    last_err = None
    for attempt in range(RETRIES + 1):
        try:
            req = urllib.request.Request(url, data=payload, headers=headers, method="POST")
            with urllib.request.urlopen(req, timeout=TIMEOUT_SECS) as resp:
                body = resp.read().decode("utf-8")
            data = json.loads(body)
            content = data["choices"][0]["message"]["content"].strip()
            if content:
                if len(content) > MAX_DESC_RUNES:
                    content = content[:MAX_DESC_RUNES]
                return content
        except Exception as e:
            last_err = e
            if attempt < RETRIES:
                time.sleep(2)
    sys.stderr.write(f"WARN: description API failed for '{title}': {last_err}. Using fallback.\n")
    return fallback_description(title)


def main() -> int:
    titles = load_unique_titles()
    if not titles:
        sys.stderr.write(f"Error: no titles in {JOBLIST}\n")
        return 1

    skills = load_skills()
    if not skills:
        sys.stderr.write(f"Error: no skills in {SKILLS_FILE}\n")
        return 1

    prefixes = load_prefixes()
    locations = load_locations()

    random.seed()

    job_entries: list[dict] = []
    title_combos: list[str] = []

    for _ in range(NUM_JOBS):
        prefix = random.choice(prefixes)
        base = random.choice(titles)
        std_id = titles.index(base) + 1
        full_title = f"{prefix} {base}"
        edu = random.choice(EDUCATION_LEVELS)
        mode = random.choice(WORK_MODES)
        exp = random.randint(0, 15)
        num_skills = random.randint(3, 5)
        job_skills = random.sample(skills, min(num_skills, len(skills)))
        company_idx = random.randrange(len(COMPANY_UUIDS))
        loc_name, lat, lng = random_location(locations)

        job_entries.append({
            "company_id": COMPANY_UUIDS[company_idx],
            "std_title_id": std_id,
            "full_title": full_title,
            "education": edu,
            "mode": mode,
            "experience": exp,
            "skills": job_skills,
            "location_name": loc_name,
            "latitude": lat,
            "longitude": lng,
        })
        title_combos.append(full_title)

    unique_titles = list(dict.fromkeys(title_combos))
    sys.stderr.write(f"Generating {len(unique_titles)} unique descriptions via {MODEL} ...\n")

    desc_map: dict[str, str] = {}
    completed = 0
    with ThreadPoolExecutor(max_workers=CONCURRENCY) as pool:
        fut_to_title = {pool.submit(generate_description, t): t for t in unique_titles}
        for fut in as_completed(fut_to_title):
            t = fut_to_title[fut]
            desc_map[t] = fut.result()
            completed += 1
            if completed % 50 == 0 or completed == len(unique_titles):
                sys.stderr.write(f"  descriptions: {completed}/{len(unique_titles)}\n")

    for entry in job_entries:
        entry["description"] = desc_map[entry["full_title"]]

    lines: list[str] = []
    lines.append("-- Mock seed data: employer users + companies + job listings\n")
    lines.append("BEGIN;\n\n")

    lines.append("-- Employer users (password: password123)\n")
    lines.append("INSERT INTO users (id, email, password_hash, role) VALUES\n")
    for i, uid in enumerate(EMPLOYER_UUIDS):
        email = f"employer{i+1}@test.com"
        comma = "," if i < len(EMPLOYER_UUIDS) - 1 else ""
        lines.append(f"  ('{uid}', '{email}', '{MOCK_PASSWORD_HASH}', 'employer'){comma}\n")
    lines.append(";\n\n")

    lines.append("-- Employer companies\n")
    lines.append("INSERT INTO companies (id, user_id, company_name) VALUES\n")
    for i, cid in enumerate(COMPANY_UUIDS):
        name = COMPANY_NAMES[i]
        uid = EMPLOYER_UUIDS[i]
        comma = "," if i < len(COMPANY_UUIDS) - 1 else ""
        lines.append(f"  ('{cid}', '{uid}', '{name}'){comma}\n")
    lines.append(";\n\n")

    lines.append("-- Job listings\n")
    lines.append("INSERT INTO jobs (company_id, standard_title_id, title, description, required_education, required_skills, years_of_experience, mode, location_name, latitude, longitude) VALUES\n")
    for i, entry in enumerate(job_entries):
        comma = "," if i < len(job_entries) - 1 else ""
        title_esc = esc_sql_str(entry["full_title"])
        desc_esc = esc_sql_str(entry["description"])
        skills_lit = sql_array(entry["skills"])
        lat_str = f"{entry['latitude']:.6f}"
        lng_str = f"{entry['longitude']:.6f}"
        loc_esc = esc_sql_str(entry["location_name"])
        lines.append(
            f"  ('{entry['company_id']}', {entry['std_title_id']}, "
            f"'{title_esc}', '{desc_esc}', "
            f"'{entry['education']}', {skills_lit}, "
            f"{entry['experience']}, '{entry['mode']}', "
            f"'{loc_esc}', {lat_str}, {lng_str}){comma}\n"
        )
    lines.append(";\n\n")

    lines.append("COMMIT;\n")

    OUTPUT_SQL.write_text("".join(lines), encoding="utf-8")
    print(f"Wrote {OUTPUT_SQL} with {NUM_JOBS} jobs, {len(EMPLOYER_UUIDS)} employers, {len(COMPANY_UUIDS)} companies")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
