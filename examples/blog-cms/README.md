# Blog CMS Example

A content management system built with Supabase Go client demonstrating:

- Post management (CRUD)
- Rich text content handling
- Media uploads
- Author management and RBAC
- Comment system
- SEO metadata

## Database Schema

```sql
-- Authors table (extends auth.users)
CREATE TABLE authors (
    id UUID PRIMARY KEY REFERENCES auth.users(id),
    name TEXT NOT NULL,
    bio TEXT,
    avatar_url TEXT,
    role TEXT DEFAULT 'contributor',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Posts table
CREATE TABLE posts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id UUID REFERENCES authors(id),
    title TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    content TEXT, -- Markdown or HTML
    excerpt TEXT,
    featured_image TEXT,
    status TEXT DEFAULT 'draft', -- draft, published, archived
    published_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Tags table
CREATE TABLE tags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT UNIQUE NOT NULL,
    slug TEXT UNIQUE NOT NULL
);

-- Post tags junction
CREATE TABLE post_tags (
    post_id UUID REFERENCES posts(id) ON DELETE CASCADE,
    tag_id UUID REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, tag_id)
);

-- Comments table
CREATE TABLE comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id UUID REFERENCES posts(id) ON DELETE CASCADE,
    user_id UUID REFERENCES auth.users(id), -- Optional for guest comments
    author_name TEXT, -- For guests
    content TEXT NOT NULL,
    is_approved BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Enable RLS
ALTER TABLE posts ENABLE ROW LEVEL SECURITY;
ALTER TABLE comments ENABLE ROW LEVEL SECURITY;

-- Policies
CREATE POLICY "Published posts are public" ON posts FOR SELECT USING (status = 'published');
CREATE POLICY "Authors can manage own posts" ON posts FOR ALL USING (auth.uid() = author_id);
```

## Features

### 1. Content Management

- Create/Edit/Delete posts
- Slug generation
- Status workflow (Draft -> Published)
- Tag management

### 2. Media Handling

- Image upload to Storage
- Image optimization/resizing
- Featured image management

### 3. Access Control

- Role-based access (Admin vs Contributor)
- Public vs Private content
- Author profiles

### 4. Engagement

- Comment system
- Comment moderation
- View counting (via RPC)

## Usage

```go
// Initialize CMS service
cms := NewCMSService(url, key)

// Create a post
post, err := cms.CreatePost(ctx, &Post{
    Title:   "Getting Started with Supabase Go",
    Content: "Supabase is awesome...",
    Status:  "draft",
})

// Publish post
err := cms.PublishPost(ctx, post.ID)

// Upload image
url, err := cms.UploadImage(ctx, "header.jpg", fileData)
```

## Running the Example

```bash
export SUPABASE_URL=...
export SUPABASE_KEY=...
go run main.go
```
