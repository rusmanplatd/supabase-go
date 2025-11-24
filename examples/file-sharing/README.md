# File Sharing Example

A secure file sharing application built with Supabase Go client demonstrating:

- Secure file uploads
- Folder management
- Signed URLs for sharing
- Access control
- Storage analytics
- Image transformations

## Database Schema

```sql
-- Folders table (virtual structure)
CREATE TABLE folders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    parent_id UUID REFERENCES folders(id),
    owner_id UUID REFERENCES auth.users(id),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- File metadata (optional, for search/organization)
CREATE TABLE files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    folder_id UUID REFERENCES folders(id),
    storage_path TEXT NOT NULL,
    filename TEXT NOT NULL,
    size BIGINT,
    mime_type TEXT,
    owner_id UUID REFERENCES auth.users(id),
    is_public BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Enable RLS
ALTER TABLE folders ENABLE ROW LEVEL SECURITY;
ALTER TABLE files ENABLE ROW LEVEL SECURITY;

-- Storage Policies
-- 1. Allow authenticated uploads
-- 2. Allow owners to read/update/delete
-- 3. Allow public read if is_public is true
```

## Features

### 1. File Management

- Upload files (streaming support)
- Download files
- Move/Copy files
- Delete files

### 2. Sharing

- Generate time-limited signed URLs
- Create public links
- Revoke access

### 3. Organization

- Create folders
- Move files between folders
- List directory contents

## Usage

```go
// Initialize service
fs := NewFileService(url, key)

// Upload file
fs.UploadFile("documents/report.pdf", fileReader)

// Share file (valid for 1 hour)
url, err := fs.ShareFile("documents/report.pdf", 3600)

// List files
files, err := fs.ListFiles("documents")
```

## Running the Example

```bash
export SUPABASE_URL=...
export SUPABASE_KEY=...
go run main.go
```
