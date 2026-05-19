# Job Seeker Website Data Generator

This project generates synthetic job data for testing or development purposes. It uses the `Faker` library to create realistic-looking company names and addresses, and it randomly assigns job attributes like education level, work mode, and location based on predefined configurations.

## Prerequisites

- Python 3.x
- `pip` (Python package installer)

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

## Running the Script

To generate the job data, run:
```bash
python fetch_jobs.py
```

After running, a file named `output.json` will be created in the root directory containing 50 generated job entries.

## Output Format

The `output.json` file will contain an array of objects, each representing a job:
```json
[
  {
    "company_name": "Smith-Watkins",
    "required_education": "Bachelors Degree",
    "work_mode": "Hybrid",
    "address": "96836 Jones Squares, Sydney",
    "coordinates": {
      "lat": "-33.812345",
      "long": "151.254321"
    },
    "prefix": "Senior"
  },
  ...
]
```
