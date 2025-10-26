-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    bio TEXT,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at DESC);

-- Insert seed data
INSERT INTO users (id, name, email, bio, metadata, created_at, updated_at) VALUES
    (uuid_generate_v4(), 'Alice Johnson', 'alice@example.com', 'Software engineer with 5 years experience', '{"skills": ["Go", "Rust", "Python"], "level": "senior"}', NOW(), NOW()),
    (uuid_generate_v4(), 'Bob Smith', 'bob@example.com', 'DevOps specialist', '{"skills": ["Docker", "Kubernetes", "AWS"], "level": "mid"}', NOW(), NOW()),
    (uuid_generate_v4(), 'Carol Williams', 'carol@example.com', 'Full stack developer', '{"skills": ["JavaScript", "React", "Node.js"], "level": "senior"}', NOW(), NOW()),
    (uuid_generate_v4(), 'David Brown', 'david@example.com', 'Database administrator', '{"skills": ["PostgreSQL", "MySQL", "MongoDB"], "level": "expert"}', NOW(), NOW()),
    (uuid_generate_v4(), 'Eve Davis', 'eve@example.com', 'Security engineer', '{"skills": ["Security", "Penetration Testing", "Cryptography"], "level": "senior"}', NOW(), NOW())
ON CONFLICT DO NOTHING;
