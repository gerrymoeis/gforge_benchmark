-- Benchmark test data
-- This creates a simple posts table for benchmark testing
-- Run this migration if you want to test database scenarios

-- Create posts table if it doesn't exist
CREATE TABLE IF NOT EXISTS posts (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert sample data for benchmarking (only if table is empty)
INSERT INTO posts (title, content, created_at)
SELECT 
    'Sample Post ' || generate_series,
    'This is sample content for post ' || generate_series || '. Lorem ipsum dolor sit amet, consectetur adipiscing elit.',
    CURRENT_TIMESTAMP - (generate_series || ' days')::INTERVAL
FROM generate_series(1, 100)
WHERE NOT EXISTS (SELECT 1 FROM posts LIMIT 1);

-- Create index for better query performance
CREATE INDEX IF NOT EXISTS idx_posts_created_at ON posts(created_at DESC);
