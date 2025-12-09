# SSG Usage Guide

## Table of Contents

- [Installation](#installation)
- [Quick Start](#quick-start)
- [Commands](#commands)
- [Configuration](#configuration)
- [Content Creation](#content-creation)
- [Templates](#templates)
- [Assets](#assets)
- [Deployment](#deployment)

## Installation

### From Source

```bash
git clone https://github.com/user/ssg.git
cd ssg
make build
sudo make install
```

### Using Go

```bash
go install github.com/user/ssg/cmd/ssg@latest
```

## Quick Start

### Create a New Site

```bash
ssg init my-blog
cd my-blog
```

### Project Structure

```
my-blog/
├── config.yaml       # Site configuration
├── content/          # Your Markdown files
├── templates/        # HTML templates
└── assets/          # CSS, JS, images
```

### Build and Serve

```bash
# Build the site
ssg build

# Start development server
ssg serve
```

Visit `http://localhost:8080` to see your site.

## Commands

### ssg init

Create a new site project.

```bash
ssg init [directory]
```

**Examples:**
```bash
ssg init                    # Initialize in current directory
ssg init my-website         # Initialize in my-website/
```

### ssg build

Build your static site.

```bash
ssg build [flags]
```

**Flags:**
- `-s, --source` - Source directory (default: ".")
- `-o, --output` - Output directory (default: "dist")

**Examples:**
```bash
ssg build                              # Build with defaults
ssg build --source ./site              # Custom source
ssg build --output ./public            # Custom output
```

### ssg serve

Start development server with live reload.

```bash
ssg serve [flags]
```

**Flags:**
- `-p, --port` - Server port (default: 8080)
- `-s, --source` - Source directory (default: ".")
- `-o, --output` - Output directory (default: "dist")

**Examples:**
```bash
ssg serve                    # Serve on port 8080
ssg serve --port 3000        # Serve on port 3000
```

### ssg clean

Remove the output directory.

```bash
ssg clean [flags]
```

**Flags:**
- `-s, --source` - Source directory (default: ".")
- `-o, --output` - Output directory (default: "dist")

## Configuration

Create `config.yaml` in your project root:

```yaml
# Site Settings
site_title: "My Blog"
base_url: "https://example.com"

# Directory Configuration
content_dir: "content"
template_dir: "templates"
asset_dir: "assets"
output_dir: "dist"

# Build Settings
default_layout: "base"
syntax_highlight: true

# Custom Metadata (optional)
metadata:
  author: "Your Name"
  description: "My awesome blog"
```

### Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `site_title` | string | "My Static Site" | Site title |
| `base_url` | string | "/" | Base URL for links |
| `content_dir` | string | "content" | Content directory |
| `template_dir` | string | "templates" | Template directory |
| `asset_dir` | string | "assets" | Asset directory |
| `output_dir` | string | "dist" | Output directory |
| `default_layout` | string | "base" | Default template |
| `syntax_highlight` | bool | true | Enable syntax highlighting |

## Content Creation

### Writing Markdown

Create `.md` files in your `content/` directory:

```markdown
---
title: "My First Post"
author: "John Doe"
date: 2024-01-15T10:00:00Z
layout: "post"
tags: ["tutorial", "getting-started"]
---

# My First Post

Content goes here...
```

### Frontmatter Reference

#### Standard Fields

```yaml
title: "Post Title"              # Page title
author: "Author Name"            # Author name
date: 2024-01-15T10:00:00Z      # Publication date (ISO 8601)
layout: "base"                   # Template to use
tags: ["tag1", "tag2"]          # Array of tags
draft: false                     # Draft status (true/false)
```

#### Custom Fields

Add any custom fields you need:

```yaml
category: "Technology"
series: "Go Tutorial"
reading_time: "5 min"
featured_image: "/images/hero.jpg"
```

Access in templates as `{{.Page.Category}}`, `{{.Page.Series}}`, etc.

### URL Structure

Content files map to URLs:

```
content/index.md              → /index.html        → /
content/about.md              → /about.html        → /about
content/posts/hello.md        → /posts/hello.html  → /posts/hello
```

### Draft Posts

Mark posts as drafts to exclude from builds:

```yaml
---
title: "Work in Progress"
draft: true
---
```

## Templates

### Template Files

Create templates in `templates/`:

```
templates/
├── base.html          # Default template
├── post.html          # Blog post template
└── page.html          # Page template
```

### Basic Template

```html
<!DOCTYPE html>
<html>
<head>
    <title>{{.PageTitle}} - {{.Site.Title}}</title>
</head>
<body>
    <h1>{{.Site.Title}}</h1>
    
    {{if .Page.Title}}
    <h2>{{.Page.Title}}</h2>
    {{end}}
    
    {{.Content}}
</body>
</html>
```

### Template Variables

**Site Variables:**
- `{{.Site.Title}}` - Site title
- `{{.Site.BaseURL}}` - Base URL
- `{{.Site.Pages}}` - All pages

**Page Variables:**
- `{{.Content}}` - Rendered HTML content
- `{{.PageTitle}}` - Page title
- `{{.URL}}` - Page URL
- `{{.Page.Title}}` - Frontmatter title
- `{{.Page.Author}}` - Author
- `{{.Page.Date}}` - Formatted date
- `{{.Page.DateRaw}}` - Raw date object
- `{{.Page.Tags}}` - Tags array
- `{{.Page.CustomField}}` - Any custom frontmatter field

### Template Functions

```html
<!-- Format dates -->
{{formatDate .Page.DateRaw "January 2, 2006"}}

<!-- Current time -->
{{now}}

<!-- Join arrays -->
{{join .Page.Tags ", "}}

<!-- String manipulation -->
{{lower "TEXT"}}        <!-- → text -->
{{upper "text"}}        <!-- → TEXT -->
{{title "hello world"}} <!-- → Hello World -->
```

### Conditionals

```html
{{if .Page.Author}}
    <p>By {{.Page.Author}}</p>
{{end}}

{{if .Page.Tags}}
    <ul>
    {{range .Page.Tags}}
        <li>{{.}}</li>
    {{end}}
    </ul>
{{end}}
```

## Assets

### Directory Structure

```
assets/
├── css/
│   └── styles.css
├── js/
│   └── main.js
└── images/
    └── logo.png
```

### Linking Assets

In templates:

```html
<link rel="stylesheet" href="/assets/css/styles.css">
<script src="/assets/js/main.js"></script>
<img src="/assets/images/logo.png" alt="Logo">
```

In Markdown:

```markdown
![Logo](/assets/images/logo.png)
```

### Asset Copying

All files in `assets/` are automatically copied to `dist/assets/` during build.

## Deployment

### GitHub Pages

```bash
# Build the site
ssg build

# Deploy to gh-pages branch
cd dist
git init
git add .
git commit -m "Deploy"
git remote add origin <your-repo>
git push -f origin master:gh-pages
```

### Netlify

1. Connect your repository
2. Set build command: `ssg build`
3. Set publish directory: `dist`

### Vercel

1. Import your repository
2. Framework: Other
3. Build command: `ssg build`
4. Output directory: `dist`

### AWS S3

```bash
# Build
ssg build

# Upload
aws s3 sync dist/ s3://your-bucket --delete
```

### Manual Upload

Upload the entire `dist/` directory to any web server or static hosting service.

## Tips and Tricks

### Live Reload

The `ssg serve` command watches for changes and automatically:
- Rebuilds the site
- Refreshes your browser

### Custom Layouts

Create different templates for different content types:

```yaml
# content/posts/article.md
layout: "post"

# content/pages/landing.md
layout: "landing"
```

### Navigation Menu

In your template:

```html
<nav>
    <a href="/">Home</a>
    <a href="/about">About</a>
    <a href="/blog">Blog</a>
</nav>
```

### Blog Index

Create `content/blog.md`:

```markdown
---
title: "Blog"
layout: "blog-index"
---

# All Posts
```

Then in `templates/blog-index.html`, loop through pages with tag "blog".

## Troubleshooting

### Port Already in Use

```bash
ssg serve --port 3000
```

### Template Not Found

- Check template name matches frontmatter `layout` field
- Verify template exists in `templates/` directory
- Template name is case-sensitive

### Assets Not Loading

- Ensure paths start with `/assets/`
- Check files exist in `assets/` directory
- Verify assets copied to `dist/assets/`

### Live Reload Not Working

- Check browser console for WebSocket errors
- Try hard refresh (Ctrl+Shift+R)
- Restart the server

## Advanced Usage

### Multiple Content Types

Organize content by type:

```
content/
├── posts/
│   ├── 2024-01-01-post.md
│   └── 2024-01-15-post.md
├── projects/
│   └── my-project.md
└── pages/
    ├── about.md
    └── contact.md
```

### Custom Template Functions

Templates support Go's built-in functions and custom ones defined in the builder.

### Environment-Specific Builds

Use different configs:

```bash
# Development
ssg build --config config.dev.yaml

# Production
ssg build --config config.prod.yaml
```

---

For more information, see the [README](../README.md) or [GitHub Issues](https://github.com/user/ssg/issues).

