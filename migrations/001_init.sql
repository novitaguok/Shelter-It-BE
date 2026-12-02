CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "postgis";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

CREATE TABLE users (
    id UUID PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE,
    username VARCHAR(50) NOT NULL UNIQUE,
    full_name VARCHAR(100) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role in ('adopter', 'shelter', 'organization', 'volunteer')),
    title VARCHAR(100),
    avatar_url TEXT,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    location GEOGRAPHY(Point, 4326),
    followers_count INT NOT NULL DEFAULT 0 CHECK (followers_count >= 0),
    following_count INT NOT NULL DEFAULT 0 CHECK (following_count >= 0),
    pets_count INT NOT NULL DEFAULT 0 CHECK (pets_count >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE SEQUENCE pet_id_seq START WITH 1 INCREMENT BY 1;

CREATE TABLE pets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pet_code VARCHAR(20) NOT NULL UNIQUE,
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    shelter_id UUID REFERENCES users(id) ON DELETE SET NULL,
    name VARCHAR(100) NOT NULL,
    species VARCHAR(20) NOT NULL CHECK (species IN ('Dog', 'Cat', 'Bird', 'Rabbit', 'Other')),
    breed VARCHAR(100) NOT NULL,
    gender VARCHAR(10) NOT NULL CHECK (gender IN ('Male', 'Female')),
    date_of_birth DATE NOT NULL,
    age_display VARCHAR(50) NOT NULL,
    microchip_number VARCHAR(100),
    is_vaccinated BOOLEAN NOT NULL DEFAULT FALSE,
    is_spayed BOOLEAN NOT NULL DEFAULT FALSE,
    is_microchipped BOOLEAN NOT NULL DEFAULT FALSE,
    description TEXT NOT NULL,
    photos TEXT[] NOT NULL DEFAULT '{}',
    listing_status VARCHAR(20) NOT NULL DEFAULT 'pending_review'
        CHECK (listing_status IN ('private_pet_id', 'pending_review', 'available', 'updated')),
    is_featured BOOLEAN NOT NULL DEFAULT FALSE,
    location GEOGRAPHY(Point, 4326),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE pet_favorites (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    pet_id UUID NOT NULL REFERENCES pets(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, pet_id)
);

CREATE TABLE adoption_applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pet_id UUID NOT NULL REFERENCES pets(id) ON DELETE CASCADE,
    applicant_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    shelter_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'meet_greet_booked', 'approved', 'declined')),
    message TEXT NOT NULL,
    meet_greet_at TIMESTAMPTZ,
    reply_deadline_at TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '3 days'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT unique_pet_applicant UNIQUE (pet_id, applicant_id)
);

CREATE TABLE user_follows (
    follower_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    following_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (follower_id, following_id),
    CONSTRAINT check_cannot_follow_self CHECK (following_id <> follower_id)
);

CREATE INDEX idx_pets_location ON pets USING GIST (location);
CREATE INDEX idx_users_location ON users USING GIST (location);
CREATE INDEX idx_pets_search ON pets USING GIN ((name || ' ' || breed || ' ' || species) gin_trgm_ops);
CREATE INDEX idx_pets_available ON pets (created_at DESC) WHERE listing_status = 'available';
CREATE INDEX idx_pets_owner_id ON pets (owner_id);