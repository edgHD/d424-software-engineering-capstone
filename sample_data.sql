-- Create database
CREATE DATABASE neolibreread;

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(50) PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) DEFAULT 'user',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Resources table  
CREATE TABLE IF NOT EXISTS resources (
    id VARCHAR(50) PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    author VARCHAR(100),
    publication_date DATE,
    type VARCHAR(10) CHECK (type IN ('EPUB', 'PDF')),
    tags TEXT[],
    description TEXT,
    url VARCHAR(500),
    uploader VARCHAR(50) REFERENCES users(username) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Reports table
CREATE TABLE IF NOT EXISTS reports (
    id VARCHAR(50) PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    generated_by VARCHAR(50) REFERENCES users(username) ON DELETE CASCADE,
    date_from DATE,
    date_to DATE,
    format VARCHAR(10) DEFAULT 'CSV',
    resource_ids TEXT[],
    file_path TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_resources_uploader ON resources(uploader);
CREATE INDEX IF NOT EXISTS idx_resources_type ON resources(type);
CREATE INDEX IF NOT EXISTS idx_resources_created_at ON resources(created_at);
CREATE INDEX IF NOT EXISTS idx_reports_generated_by ON reports(generated_by);

-- Insert default admin user (password is admin123)
INSERT INTO users (id, username, email, password_hash, role) 
VALUES (
    'admin-001', 
    'admin', 
    'admin@neolibreread.local',
    '$argon2id$v=19$m=65536,t=3,p=2$YNZ2FpjMHpXcBgsVGpy2IQ$WV5RGTVlooaSNs5YR931dskU/xVPiN5BB5tjz0wslYE',
    'admin'
) ON CONFLICT (username) DO NOTHING;

-- Insert sample users (password is user123 for all)
INSERT INTO users (id, username, email, password_hash, role) VALUES
('user-001', 'user1', 'user1@neolibreread.local', '$argon2id$v=19$m=65536,t=3,p=2$AI+krnbnVy1efSHOcDNMAQ$YOTFJIt4/jJsg+tAdVGI7M1p3w9GJ8xKPnmRzxReOgU', 'user'),
('user-002', 'user2', 'user2@neolibreread.local', '$argon2id$v=19$m=65536,t=3,p=2$AI+krnbnVy1efSHOcDNMAQ$YOTFJIt4/jJsg+tAdVGI7M1p3w9GJ8xKPnmRzxReOgU', 'user'),
('user-003', 'user3', 'user3@neolibreread.local', '$argon2id$v=19$m=65536,t=3,p=2$AI+krnbnVy1efSHOcDNMAQ$YOTFJIt4/jJsg+tAdVGI7M1p3w9GJ8xKPnmRzxReOgU', 'user'),
('user-004', 'user4', 'user4@neolibreread.local', '$argon2id$v=19$m=65536,t=3,p=2$AI+krnbnVy1efSHOcDNMAQ$YOTFJIt4/jJsg+tAdVGI7M1p3w9GJ8xKPnmRzxReOgU', 'user'),
('user-005', 'user5', 'user5@neolibreread.local', '$argon2id$v=19$m=65536,t=3,p=2$AI+krnbnVy1efSHOcDNMAQ$YOTFJIt4/jJsg+tAdVGI7M1p3w9GJ8xKPnmRzxReOgU', 'user')
ON CONFLICT (username) DO NOTHING;

-- Insert sample resources
INSERT INTO resources (
  id, title, author, publication_date, type, tags, description, url, uploader
) VALUES
('resource-001', 'Sample Resource 1', 'Author One', '2023-01-01', 'EPUB', ARRAY['tag1', 'tag2'], 'Description for sample EPUB', 'http://example.com/resource-001', 'user1'),
('resource-002', 'Sample Resource 2', 'Author Two', '2023-02-01', 'PDF', ARRAY['tag3'], 'Description for sample PDF', 'http://example.com/resource-002', 'user2'),
('resource-003', 'Sample Resource 3', 'Author Three', '2023-03-01', 'EPUB', ARRAY['tag1', 'tag4'], 'Description for sample resource', 'http://example.com/resource-003', 'user3'),
('resource-004', 'Sample Resource 4', 'Author Four', '2023-04-01', 'PDF', ARRAY['tag2', 'tag5'], 'Description for sample resource', 'http://example.com/resource-004', 'user4'),
('resource-005', 'Sample Resource 5', 'Author Five', '2023-05-01', 'EPUB', ARRAY['tag1', 'tag3'], 'Description for sample resource', 'http://example.com/resource-005', 'user5'),
('resource-006', 'Sample Resource 6', 'Author Six', '2023-06-01', 'PDF', ARRAY['tag4', 'tag5'], 'Description for sample resource', 'http://example.com/resource-006', 'user1'),
('resource-007', 'Sample Resource 7', 'Author Seven', '2023-07-01', 'EPUB', ARRAY['tag1', 'tag2'], 'Description for sample resource', 'http://example.com/resource-007', 'user2'),
('resource-008', 'Sample Resource 8', 'Author Eight', '2023-08-01', 'PDF', ARRAY['tag3', 'tag4'], 'Description for sample resource', 'http://example.com/resource-008', 'user3'),
('resource-009', 'Sample Resource 9', 'Author Nine', '2023-09-01', 'EPUB', ARRAY['tag1', 'tag5'], 'Description for sample resource', 'http://example.com/resource-009', 'user4'),
('resource-010', 'Sample Resource 10', 'Author Ten', '2023-10-01', 'PDF', ARRAY['tag2', 'tag3'], 'Description for sample resource', 'http://example.com/resource-010', 'user5')
ON CONFLICT (id) DO NOTHING;

