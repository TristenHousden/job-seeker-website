-- PGVector, for semantic search
CREATE EXTENSION IF NOT EXISTS vector;

-- PG_trigram, for fuzzy job title search
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Extensions for Haversine geographic distance (built into Postgres)
CREATE EXTENSION IF NOT EXISTS cube;
CREATE EXTENSION IF NOT EXISTS earthdistance;

-- Define Enums for consistency
CREATE TYPE user_role AS ENUM ('candidate', 'employer');
CREATE TYPE work_mode AS ENUM ('Remote', 'On-site', 'Hybrid');
CREATE TYPE education_level AS ENUM (
    'High School', 
    'Diploma', 
    'Bachelors Degree', 
    'Masters Degree', 
    'PhD'
);
CREATE TYPE application_status AS ENUM ('pending', 'accepted', 'rejected', 'withdrawn');

-- Base Users Table (Handles Authentication)
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role user_role NOT NULL,
    is_premium BOOLEAN NOT NULL DEFAULT FALSE,
    premium_expires_at TIMESTAMP WITH TIME ZONE NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Base Candidate Profiles
CREATE TABLE candidate_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    full_name VARCHAR(255) NOT NULL,
    phone VARCHAR(50),
    education education_level NOT NULL,
    major VARCHAR(255),
    years_of_experience INT DEFAULT 0,
    skills TEXT[] DEFAULT '{}', 
    resume_file_url TEXT,

    -- What the candidate is looking for (filters, titles, locations, etc. — consumed by search & ranking)
    job_search_preferences JSONB NOT NULL DEFAULT '{}'::jsonb,
    -- Structured alternative questionnaire (free-form JSON; shape defined by app/forms)
    questionnaire_responses JSONB NOT NULL DEFAULT '{}'::jsonb,
    
    -- Geolocation Columns
    location_name VARCHAR(255),
    latitude NUMERIC(9,6),  -- Standard precision for GPS coords
    longitude NUMERIC(9,6),
    
    -- Embeddings for Top-N Recommendation matching 
    profile_embedding vector(384), 
    
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Companies / Employer Profiles
CREATE TABLE companies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    company_name VARCHAR(255) NOT NULL,
    description TEXT,
    website VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Standard Job Titles (Created BEFORE jobs table for FK referencing)
CREATE TABLE standard_job_titles (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) UNIQUE NOT NULL,
    title_embedding vector(384) NOT NULL
);

-- Job Postings
CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id UUID REFERENCES companies(id) ON DELETE CASCADE,
    
    -- References standard titles instead of storing redundant embeddings
    standard_title_id INT REFERENCES standard_job_titles(id),
    title VARCHAR(255) NOT NULL, -- Keep raw title in case employer entered something slightly different
    description TEXT NOT NULL,
    
    required_education education_level NOT NULL,
    required_skills TEXT[] DEFAULT '{}',
    years_of_experience INT DEFAULT 0,
    mode work_mode NOT NULL,
    
    -- Geolocation Columns
    location_name VARCHAR(255),
    latitude NUMERIC(9,6),
    longitude NUMERIC(9,6),
    
    -- Full Text Search column for fast keyword search on JD
    search_vector tsvector GENERATED ALWAYS AS (to_tsvector('english', description)) STORED,
    
    -- Semantic Search Embeddings (Title embedding removed, handled by standard_job_titles)
    job_embedding vector(384),   -- Full job embedding for Top-K recommendations
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    -- Job Listing Expiry Management
    -- end_date: When the job listing expires. Jobs auto-deactivate after this date but can be manually reactivated.
    -- is_active: Manual override flag. Set to FALSE to deactivate immediately, TRUE to reactivate.
    -- Note: Application logic should check both end_date and is_active when filtering active jobs:
    --   A job is active if: is_active = TRUE AND (end_date IS NULL OR end_date > NOW())
    end_date TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT TRUE
);

-- Job applications (candidate applies once per job; employer updates status)
CREATE TABLE applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id UUID NOT NULL REFERENCES candidate_profiles(id) ON DELETE CASCADE,
    job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    status application_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (candidate_id, job_id)
);


-- AUDIT LOGGING
-- Comprehensive audit trail for all entity changes (INSERT, UPDATE, DELETE)
-- Tracks: action type, timestamp, user performing action, entity type and ID, and changed fields
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    action VARCHAR(10) NOT NULL CHECK (action IN ('INSERT', 'UPDATE', 'DELETE')),
    table_name VARCHAR(255) NOT NULL,
    entity_id UUID NOT NULL,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    changed_fields JSONB, -- NULL for INSERT/DELETE, contains field changes for UPDATE
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- INDEXES FOR PERFORMANCE

-- Standard Job Titles: Vector & Trigram (Fuzzy) Indexes
CREATE INDEX idx_standard_title_embed ON standard_job_titles USING hnsw (title_embedding vector_cosine_ops);
CREATE INDEX idx_standard_titles_trgm ON standard_job_titles USING GIN (title gin_trgm_ops);

-- Candidate Profiles: Filtering & Vector Indexes
CREATE INDEX idx_candidate_exp ON candidate_profiles(years_of_experience);
CREATE INDEX idx_candidate_edu ON candidate_profiles(education);
CREATE INDEX idx_candidate_skills ON candidate_profiles USING GIN (skills);
CREATE INDEX idx_candidate_embed ON candidate_profiles USING hnsw (profile_embedding vector_cosine_ops);

-- Jobs: Search & Vector Indexes
CREATE INDEX idx_job_search ON jobs USING GIN (search_vector);
CREATE INDEX idx_job_embed ON jobs USING hnsw (job_embedding vector_cosine_ops);

-- GEOSPATIAL INDEXES (Fast Haversine Distance Search)
CREATE INDEX idx_candidate_location ON candidate_profiles USING gist (ll_to_earth(latitude, longitude));
CREATE INDEX idx_job_location ON jobs USING gist (ll_to_earth(latitude, longitude));

-- Audit Logs Indexes (Efficient querying by table_name, entity_id, user_id, and time range)
CREATE INDEX idx_audit_table_name ON audit_logs(table_name);
CREATE INDEX idx_audit_entity_id ON audit_logs(entity_id);
CREATE INDEX idx_audit_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_created_at ON audit_logs(created_at);
CREATE INDEX idx_audit_table_entity ON audit_logs(table_name, entity_id);

CREATE INDEX idx_applications_candidate ON applications(candidate_id);
CREATE INDEX idx_applications_job ON applications(job_id);
CREATE INDEX idx_applications_status ON applications(status);