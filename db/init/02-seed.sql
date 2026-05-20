-- Demo candidate account (password: 1234)
-- bcrypt hash generated with cost 10

INSERT INTO users (id, email, password_hash, role)
VALUES (
    '11111111-1111-4111-8111-111111111101',
    'tyler.ware17@gmail.com',
    '$2b$10$tctuOBtbWrTRgZGdrzZr3.kIQg.7ZvQv0aExkg79gfmmKzQxtqfsO',
    'candidate'
);

INSERT INTO candidate_profiles (
    id,
    user_id,
    full_name,
    phone,
    education,
    major,
    years_of_experience,
    skills,
    location_name,
    latitude,
    longitude
)
VALUES (
    '22222222-2222-4222-8222-222222222201',
    '11111111-1111-4111-8111-111111111101',
    'Tyler Ware',
    NULL,
    'Bachelors Degree',
    'Computer Science',
    0,
    ARRAY['JavaScript', 'Python', 'SQL'],
    'Wollongong, NSW',
    -34.427811,
    150.893060
);
