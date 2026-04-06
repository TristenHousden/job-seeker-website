-- Parameterize [VECTOR_ARRAY]: Depending on your ORM/SQL builder (Prisma, TypeORM, psycopg2),
-- make sure you cast your arrays into the Postgres vector type like this: CAST($1 AS vector) or $1::vector.

-- <=> vs <#> vs <->:
-- <=> is Cosine Distance (Best for OpenAI/HuggingFace embeddings).
-- <#> is Inner Product.
-- <-> is Euclidean Distance.

-- Ranking by FTS vs Vector:
-- For pure keyword search, use ts_rank (Query 3). For semantic matching, ORDER BY ... <=> is faster and uses the HNSW indexes.


/* ====================================================================
   INTELLIGENT TALENT MATCHING PLATFORM - QUERY CHEAT SHEET
   Note: Wherever you see '[VECTOR_ARRAY]', your backend should inject 
   the actual 4096-dimension array obtained from your LLM embedding model.
==================================================================== */


-- 1. UI AUTOCOMPLETE & FUZZY MATCHING (Candidate typing in search bar)

-- Scenario: User typos "Softwaer Engin" in the search bar.
-- We want to suggest standard titles instantly.
SELECT id, title 
FROM standard_job_titles
WHERE title % 'Softwaer Engin'               -- Uses pg_trgm for fuzzy match threshold
ORDER BY title <-> 'Softwaer Engin'          -- Sorts by closest match first
LIMIT 5;

-- Scenario: Autocomplete dropdown as user types "Data"
SELECT id, title 
FROM standard_job_titles
WHERE title ILIKE '%Data%'
ORDER BY title <-> 'Data'
LIMIT 5;


-- 2. CANDIDATE SEARCHING FOR JOBS (Title Semantic + Location)

-- Scenario: Candidate searches for "Software Developer" within 50km of NYC (Lat: 40.7128, Lon: -74.0060)
-- Flow: Backend gets standard title vector from Redis, passes it to Postgres.
WITH matched_titles AS (
    -- Step 1: Find standard titles semantically similar to "Software Developer"
    SELECT id 
    FROM standard_job_titles
    ORDER BY title_embedding <=> '[VECTOR_ARRAY]'::vector 
    LIMIT 5
)
SELECT 
    j.id AS job_id,
    j.title AS job_title,
    c.company_name,
    j.location_name,
    j.mode,
    -- Calculate distance in KM
    (earth_distance(ll_to_earth(40.7128, -74.0060), ll_to_earth(j.latitude, j.longitude)) / 1000)::INT AS distance_km
FROM jobs j
JOIN companies c ON j.company_id = c.id
WHERE j.standard_title_id IN (SELECT id FROM matched_titles)
  AND j.is_active = TRUE
  -- Step 2: Bounding box filter for spatial index (50km = 50,000 meters)
  AND earth_box(ll_to_earth(40.7128, -74.0060), 50000) @> ll_to_earth(j.latitude, j.longitude)
  -- Exact distance calculation
  AND earth_distance(ll_to_earth(40.7128, -74.0060), ll_to_earth(j.latitude, j.longitude)) <= 50000
ORDER BY distance_km ASC;


-- 3. CANDIDATE KEYWORD SEARCH (Job Description Only)

-- Scenario: Candidate types "machine learning data pipelines"
-- Uses Postgres Full-Text Search (tsvector)
SELECT 
    j.title, 
    c.company_name, 
    j.location_name 
FROM jobs j
JOIN companies c ON j.company_id = c.id
WHERE j.is_active = TRUE 
  AND j.search_vector @@ plainto_tsquery('english', 'machine learning data pipelines')
-- Optional: Rank results by keyword relevance
ORDER BY ts_rank(j.search_vector, plainto_tsquery('english', 'machine learning data pipelines')) DESC;


-- 4. INTELLIGENT JOB RECOMMENDATIONS FOR CANDIDATE (Top-K)

-- Scenario: User opens the homepage. The system uses their full profile 
-- embedding to find the Top 10 most relevant jobs globally.
-- (Assumes you know the candidate's User ID: '123e4567-e89b-12d3-a456-426614174000')
SELECT 
    j.title, 
    c.company_name, 
    j.required_skills,
    -- (Optional) show the distance score (0 = perfect match, 2 = completely opposite)
    (j.job_embedding <=> cp.profile_embedding) AS semantic_distance
FROM jobs j
JOIN companies c ON j.company_id = c.id
CROSS JOIN (
    -- Fetch the specific candidate's vector
    SELECT profile_embedding 
    FROM candidate_profiles 
    WHERE user_id = '123e4567-e89b-12d3-a456-426614174000'
) cp
WHERE j.is_active = TRUE
ORDER BY j.job_embedding <=> cp.profile_embedding
LIMIT 10;


-- 5. EMPLOYER FILTERING CANDIDATE PROFILES (Structured Data)

-- Scenario: Employer wants a candidate with:
-- 1. At least 3 years experience
-- 2. Bachelors or Masters degree
-- 3. Skills MUST include both 'React' AND 'Node.js'
-- 4. Within 25km of London (Lat: 51.5072, Lon: -0.1276)
SELECT 
    full_name, 
    years_of_experience, 
    education,
    skills,
    (earth_distance(ll_to_earth(51.5072, -0.1276), ll_to_earth(latitude, longitude)) / 1000)::INT AS distance_km
FROM candidate_profiles
WHERE years_of_experience >= 3 
  AND education IN ('Bachelors Degree', 'Masters Degree')
  -- @> is the Array "Contains" operator
  AND skills @> ARRAY['React', 'Node.js']::TEXT[] 
  -- 25,000 meters = 25km
  AND earth_box(ll_to_earth(51.5072, -0.1276), 25000) @> ll_to_earth(latitude, longitude)
ORDER BY years_of_experience DESC;


-- 6. INTELLIGENT CANDIDATE RECOMMENDATIONS FOR EMPLOYER (Top-N)

-- Scenario: An employer just posted a job, or opens their job dashboard.
-- Recommend the Top 10 best matching candidates for a specific Job ID.
-- (Assumes specific Job ID: '987e6543-e21b-34d5-c678-426614174999')
SELECT 
    cp.full_name, 
    cp.skills, 
    cp.years_of_experience,
    cp.education,
    (cp.profile_embedding <=> j.job_embedding) AS semantic_distance
FROM candidate_profiles cp
CROSS JOIN (
    -- Fetch the specific job's vector
    SELECT job_embedding 
    FROM jobs 
    WHERE id = '987e6543-e21b-34d5-c678-426614174999'
) j
ORDER BY cp.profile_embedding <=> j.job_embedding
LIMIT 10;



-- 7. EMPLOYER ASSIGNING A STANDARD TITLE UPON JOB CREATION

-- Scenario: Employer enters "Sr. Frontend Dev". 
-- Backend converts this to a vector via LLM API, then asks Postgres 
-- which standard title it belongs to.
SELECT id, title 
FROM standard_job_titles 
ORDER BY title_embedding <=> '[VECTOR_ARRAY_FOR_SR_FRONTEND_DEV]'::vector 
LIMIT 1;

-- Backend takes that 'id' (e.g., 42), and uses it to INSERT the job:
INSERT INTO jobs (
    company_id, standard_title_id, title, description, 
    required_education, required_skills, years_of_experience, mode, 
    location_name, latitude, longitude, job_embedding
) VALUES (
    'company-uuid-here', 
    42, 
    'Sr. Frontend Dev', 
    'We are looking for...', 
    'Bachelors Degree', 
    ARRAY['React', 'TypeScript', 'CSS'], 
    5, 
    'Hybrid',
    'San Francisco, CA', 
    37.7749, 
    -122.4194, 
    '[FULL_JOB_EMBEDDING_VECTOR_ARRAY]'::vector
);

