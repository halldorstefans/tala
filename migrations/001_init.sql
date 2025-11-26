CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Vehicles table
CREATE TABLE vehicles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    make VARCHAR(50) NOT NULL,
    model VARCHAR(100) NOT NULL,
    year INTEGER NOT NULL CHECK (year >= 1900 AND year <= 2030),
    vin VARCHAR(17),
    registration_number VARCHAR(20),
    colour VARCHAR(50),
    nickname VARCHAR(100),
    odometer INTEGER DEFAULT 0 CHECK (odometer >= 0),
    purchase_date DATE,
    notes TEXT,
    photo_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id UUID NOT NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    title VARCHAR(100) NOT NULL,
    start_date DATE,
    end_date DATE,
    status VARCHAR(50) DEFAULT 'planned' CHECK (status IN ('planned', 'in_progress', 'completed')),
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Jobs table
CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id UUID NOT NULL REFERENCES vehicles(id) ON DELETE CASCADE,
    title VARCHAR(100) NOT NULL,
    start_date DATE,
    completion_date DATE,
    status VARCHAR(50) DEFAULT 'planned' CHECK (status IN ('planned', 'in_progress', 'completed')),
    odometer INTEGER CHECK (odometer >= 0),
    category VARCHAR(100), -- e.g. maintenance, repair, restoration, inspection, upgrade
    description TEXT,
    cost DECIMAL(12,2),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE project_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE job_photos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    caption TEXT,              -- optional description or note
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE attachments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vehicle_id UUID REFERENCES vehicles(id) ON DELETE CASCADE,
    project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
    job_id UUID REFERENCES jobs(id) ON DELETE CASCADE,
    type VARCHAR(50) DEFAULT 'photo' CHECK (type IN ('photo', 'receipt', 'document', 'other')),
    url TEXT NOT NULL,
    caption TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);


-- Parts table
CREATE TABLE parts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(200) NOT NULL,
    part_number VARCHAR(100),
    brand VARCHAR(100),
    supplier VARCHAR(100),
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE TABLE job_parts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    part_id UUID NOT NULL REFERENCES parts(id) ON DELETE CASCADE,
    unit_cost DECIMAL(12,2),
    quantity INTEGER DEFAULT 1 CHECK (quantity > 0),
    total_cost DECIMAL(12,2) GENERATED ALWAYS AS (unit_cost * quantity) STORED,
    purchase_date DATE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_vehicle_owner_id ON vehicles(owner_id);
CREATE INDEX idx_job_vehicle_id ON jobs(vehicle_id);
CREATE INDEX idx_job_date ON jobs(completion_date);
CREATE INDEX idx_job_date_desc ON jobs(completion_date DESC NULLS LAST);
CREATE INDEX idx_job_photos_job_id ON job_photos(job_id);

-- Create a generic trigger function
CREATE OR REPLACE FUNCTION update_timestamp_if_changed()
RETURNS TRIGGER AS $$
BEGIN
  IF ROW(NEW.*) IS DISTINCT FROM ROW(OLD.*) THEN
    NEW.updated_at = NOW();
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Users
CREATE TRIGGER trg_users_update_timestamp_if_changed
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION update_timestamp_if_changed();

-- Vehicles
CREATE TRIGGER trg_vehicles_update_timestamp_if_changed
BEFORE UPDATE ON vehicles
FOR EACH ROW
EXECUTE FUNCTION update_timestamp_if_changed();

-- Jobs
CREATE TRIGGER trg_jobs_update_timestamp_if_changed
BEFORE UPDATE ON jobs
FOR EACH ROW
EXECUTE FUNCTION update_timestamp_if_changed();

-- Job Photos
CREATE TRIGGER trg_job_photos_update_timestamp_if_changed
BEFORE UPDATE ON job_photos
FOR EACH ROW
EXECUTE FUNCTION update_timestamp_if_changed();

-- Parts
CREATE TRIGGER trg_parts_update_timestamp_if_changed
BEFORE UPDATE ON parts
FOR EACH ROW
EXECUTE FUNCTION update_timestamp_if_changed();

-- Job Parts
CREATE TRIGGER trg_job_parts_update_timestamp_if_changed
BEFORE UPDATE ON job_parts
FOR EACH ROW
EXECUTE FUNCTION update_timestamp_if_changed();
