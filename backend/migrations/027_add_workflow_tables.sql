-- 027_add_workflow_tables.sql

-- workflow_projects table
CREATE TABLE IF NOT EXISTS workflow_projects (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id BIGINT NOT NULL,
    title VARCHAR(500),
    idea TEXT,
    status VARCHAR(20) DEFAULT 'draft',
    config TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE INDEX idx_workflow_projects_user_id ON workflow_projects(user_id);

-- workflow_stages table
CREATE TABLE IF NOT EXISTS workflow_stages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id BIGINT NOT NULL,
    stage VARCHAR(50) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    input_data TEXT,
    result_data TEXT,
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    progress INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (project_id) REFERENCES workflow_projects(id)
);

CREATE INDEX idx_workflow_stages_project_id ON workflow_stages(project_id);
CREATE INDEX idx_workflow_stages_stage ON workflow_stages(stage);

-- workflow_media_assets table
CREATE TABLE IF NOT EXISTS workflow_media_assets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id BIGINT NOT NULL,
    stage VARCHAR(50),
    asset_type VARCHAR(20),
    file_url VARCHAR(500),
    metadata TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (project_id) REFERENCES workflow_projects(id)
);

CREATE INDEX idx_workflow_media_assets_project_id ON workflow_media_assets(project_id);
CREATE INDEX idx_workflow_media_assets_stage ON workflow_media_assets(stage);
