CREATE TABLE IF NOT EXISTS crud_example (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create index for name field
CREATE INDEX IF NOT EXISTS idx_crud_example_name ON crud_example(name);

-- Create index for status field
CREATE INDEX IF NOT EXISTS idx_crud_example_status ON crud_example(status);
