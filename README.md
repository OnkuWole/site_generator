# SSG - Static Site Generator

A fast, modern static site generator written in Go that converts Markdown content into beautiful HTML websites.

## Features

- 🚀 **Fast Build Times** - Built with Go for maximum performance
- 📝 **Markdown Support** - Write content in Markdown with full GitHub Flavored Markdown support
- 🎨 **Flexible Theming** - Customizable templates using Go's template engine
- 🔄 **Live Reload** - Development server with automatic browser refresh
- 🎯 **Syntax Highlighting** - Beautiful code highlighting out of the box
- 📦 **Asset Management** - Automatic copying of CSS, JS, and images
- 🏷️ **Frontmatter Support** - YAML frontmatter for metadata (title, author, date, tags, custom fields)
- 📱 **Responsive** - Mobile-friendly default theme

## Installation

### From Source

```bash
git clone https://github.com/user/ssg.git
cd ssg
go build -o ssg ./cmd/ssg
```

Move the binary to your PATH:

```bash
# Linux/macOS
sudo mv ssg /usr/local/bin/

# Windows (add to PATH or move to a directory in PATH)
```

### Using Go Install

```bash
go install github.com/user/ssg/cmd/ssg@latest
```

## Quick Start

### 1. Initialize a New Project

```bash
ssg init my-website
cd my-website
```

This creates a project structure:

```
my-website/
├── config.yaml
├── content/
│   ├── index.md
│   ├── about.md
│   └── posts/
│       └── hello-world.md
├── templates/
│   ├── base.html
│   └── post.html
└── assets/
    ├── css/
    │   └── styles.css
    ├── js/
    │   └── main.js
    └── images/
```

### 2. Build Your Site

```bash
ssg build
```

This generates your static site in the `dist/` directory.

### 3. Preview Locally

```bash
ssg serve
```

Visit `http://localhost:8080` to see your site. The server watches for file changes and automatically rebuilds and reloads your browser.

## Commands

### `ssg init [directory]`

Initialize a new site project with sample content, templates, and assets.

```bash
ssg init my-site
```

### `ssg build`

Build the static site from Markdown content.

**Options:**
- `-s, --source` - Source directory (default: current directory)
- `-o, --output` - Output directory (default: dist)

```bash
ssg build
ssg build --source ./my-site --output ./public
```

### `ssg serve`

Start a development server with live reload.

**Options:**
- `-p, --port` - Port to serve on (default: 8080)
- `-s, --source` - Source directory (default: current directory)
- `-o, --output` - Output directory (default: dist)

```bash
ssg serve
ssg serve --port 3000
```

### `ssg clean`

Remove the output directory.

**Options:**
- `-s, --source` - Source directory (default: current directory)
- `-o, --output` - Output directory (default: dist)

```bash
ssg clean
```

## Configuration

Create a `config.yaml` in your project root:

```yaml
site_title: "My Awesome Site"
base_url: "/"
content_dir: "content"
template_dir: "templates"
asset_dir: "assets"
output_dir: "dist"
default_layout: "base"
syntax_highlight: true
```

## Content

### Writing Markdown

Create `.md` files in your `content/` directory:

```markdown
---
title: "My First Post"
author: "John Doe"
date: 2024-01-15T10:00:00Z
layout: "post"
tags: ["blog", "tutorial"]
---

# Hello World

This is my first post with **bold** and *italic* text.

## Code Example

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, SSG!")
}
```
```

### Frontmatter

Supported fields:
- `title` - Page title
- `author` - Author name
- `date` - Publication date (ISO 8601 format)
- `layout` - Template to use (default: "base")
- `tags` - Array of tags
- `draft` - Set to `true` to skip building this page
- Custom fields - Any additional fields will be available in templates

### Markdown Features

SSG supports GitHub Flavored Markdown including:

- Headings (`#`, `##`, `###`, etc.)
- Lists (ordered and unordered)
- Code blocks with syntax highlighting
- Tables
- Links and images
- Inline formatting (bold, italic, strikethrough)
- Blockquotes
- Task lists
- Automatic URL linking

## Templates

Templates use Go's `html/template` syntax.

### Base Template (`templates/base.html`)

```html
<!DOCTYPE html>
<html>
<head>
    <title>{{.PageTitle}} - {{.Site.Title}}</title>
    <link rel="stylesheet" href="/assets/css/styles.css">
</head>
<body>
    <header>
        <h1>{{.Site.Title}}</h1>
    </header>
    <main>
        {{.Content}}
    </main>
</body>
</html>
```

### Available Template Variables

- `{{.Content}}` - Rendered HTML content
- `{{.PageTitle}}` - Page title from frontmatter
- `{{.Page.Title}}` - Page title
- `{{.Page.Author}}` - Page author
- `{{.Page.Date}}` - Formatted date
- `{{.Page.Tags}}` - Array of tags
- `{{.Site.Title}}` - Site title from config
- `{{.Site.BaseURL}}` - Base URL from config
- `{{.URL}}` - Page URL

### Template Functions

- `{{formatDate .Page.DateRaw "2006-01-02"}}` - Format dates
- `{{now}}` - Current time
- `{{join .Page.Tags ", "}}` - Join arrays
- `{{lower "TEXT"}}` - Lowercase
- `{{upper "text"}}` - Uppercase

## Directory Structure

```
your-site/
├── config.yaml           # Site configuration
├── content/              # Markdown content
│   ├── index.md
│   ├── about.md
│   └── posts/
│       ├── post-1.md
│       └── post-2.md
├── templates/            # HTML templates
│   ├── base.html
│   └── post.html
├── assets/               # Static assets
│   ├── css/
│   ├── js/
│   └── images/
└── dist/                 # Generated site (git ignored)
```

## Development Workflow

1. **Write Content** - Create/edit Markdown files in `content/`
2. **Customize Design** - Edit templates in `templates/` and styles in `assets/css/`
3. **Preview** - Run `ssg serve` to see changes in real-time
4. **Build** - Run `ssg build` to generate the production site
5. **Deploy** - Upload the `dist/` folder to your hosting provider

## Deployment

The `dist/` directory contains your static site. You can deploy it to:

- **GitHub Pages** - Push to `gh-pages` branch
- **Netlify** - Connect your repo and set build command to `ssg build`
- **Vercel** - Similar to Netlify
- **AWS S3** - Upload `dist/` contents
- **Any static hosting** - Just upload the files

## Examples

### Blog Post with Code

```markdown
---
title: "Learning Go"
author: "Jane Developer"
date: 2024-01-20T14:00:00Z
layout: "post"
tags: ["golang", "programming"]
---

# Getting Started with Go

Here's a simple Go program:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```
```

### Custom Fields in Frontmatter

```markdown
---
title: "Product Page"
layout: "base"
price: "$99"
category: "Electronics"
---

Access custom fields in templates:
- Price: {{.Page.Price}}
- Category: {{.Page.Category}}
```

## Troubleshooting

### Build Fails

- Check that `content/`, `templates/`, and `assets/` directories exist
- Verify frontmatter YAML is valid (proper indentation, quotes)
- Ensure required template exists (check `layout` field in frontmatter)

### Live Reload Not Working

- Check browser console for WebSocket connection errors
- Make sure port is not already in use
- Try clearing browser cache

### Templates Not Found

- Verify template file is in `templates/` directory
- Check that template name in frontmatter matches filename (without .html)
- Template name is case-sensitive

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - see LICENSE file for details

## Credits

Built with:
- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Goldmark](https://github.com/yuin/goldmark) - Markdown parser
- [fsnotify](https://github.com/fsnotify/fsnotify) - File system watcher
- [Gorilla WebSocket](https://github.com/gorilla/websocket) - WebSocket for live reload

---

**Happy site building! 🚀**

