# Job Seeker Website Data Generator

This project generates synthetic job data for testing or development purposes. It uses the `Faker` library to create realistic-looking company names and addresses, and it randomly assigns job attributes like education level, work mode, and location based on predefined configurations.

Generated data can be imported into the running Postgres database with `seed_jobs.py`.

## Prerequisites

- Python 3.x
- `pip` (Python package installer)
- Docker stack running (`docker compose up -d`) so Postgres is available on `localhost:5432`
- Docker stack running (`docker compose up -d`) with schema initialized from `db/init/`
- `standard_job_titles` reference data is loaded automatically from `db/init/02-seed.sql` on first database init (improves title search and vector matching)

## Setup

1. **Create a virtual environment**:
   ```bash
   python -m venv .venv
   ```

2. **Activate the virtual environment**:
   - On Windows:
     ```bash
     .venv\Scripts\activate
     ```
   - On macOS/Linux:
     ```bash
     source .venv/bin/activate
     ```

3. **Install dependencies**:
   ```bash
   pip install -r requirements.txt
   ```

## Configuration

The script uses two JSON files for configuration:
- `location.json`: Contains a list of cities with their geographic coordinates (latitude, longitude) and a "radius" (width, height) for generating random nearby points.
- `prefixes.json`: A list of job title prefixes (e.g., "Junior", "Senior", "Lead") used to categorize jobs.

## Generate and seed mock jobs

```bash
python fetch_jobs.py
python seed_jobs.py
```

`fetch_jobs.py` writes `output.json` (50 entries). `seed_jobs.py` creates one mock employer account per company, inserts the job listings, and copies each job's `standard_title_id` embedding into `job_embedding` so vector recommendations can match candidates.

Re-run `python seed_jobs.py` after importing to backfill `job_embedding` on any jobs that were inserted before this step existed.

To replace prior mock data before re-importing:

```bash
python seed_jobs.py --reset
```

### Mock employer logins

Each company gets a deterministic employer account:

- **Email:** `employer-<company-slug>@mock.job-seeker.test` (slug derived from company name)
- **Password:** `MockSeed123!` (override with `MOCK_SEED_PASSWORD` or `--password`)

### Environment

| Variable | Default | Purpose |
|----------|---------|---------|
| `DB_URL` | `postgres://user:password@localhost:5432/myapp?sslmode=disable` | Postgres connection (host `postgres` is rewritten to `localhost` for host-side scripts) |
| `MOCK_SEED_PASSWORD` | `MockSeed123!` | Password for generated employer accounts |

## Output Format

The `output.json` file contains an array of job objects:

```json
[
  {
    "company_name": "Smith-Watkins",
    "required_education": "Bachelors Degree",
    "work_mode": "Hybrid",
    "address": "96836 Jones Squares, Sydney NSW",
    "coordinates": {
      "lat": "-33.812345",
      "long": "151.254321"
    },
    "prefix": "Senior",
    "title": "Senior Software Engineer",
    "description": "...",
    "required_skills": ["Python", "SQL", "Docker"],
    "years_of_experience": 3
  }
]
```
