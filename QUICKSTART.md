# Quick Start Guide

Get started with SSG in 5 minutes!

## Step 1: Build the CLI

```bash
go build -o ssg ./cmd/ssg
```

Or use the Makefile:

```bash
make build
```

## Step 2: Create Your First Site

```bash
./ssg init my-website
cd my-website
```

This creates:
- `config.yaml` - Site configuration
- `content/` - Your Markdown files
- `templates/` - HTML templates
- `assets/` - CSS, JS, images

## Step 3: Preview Your Site

```bash
../ssg serve
```

Open your browser to `http://localhost:8080` 🚀

The site will automatically reload when you edit files!

## Step 4: Edit Content

Edit `content/index.md`:

```markdown
---
title: "Welcome to My Site"
author: "Your Name"
date: 2024-01-15T10:00:00Z
layout: "base"
---

# Hello World!

This is my **awesome** new website built with SSG.
```

Save and watch your browser auto-reload!

## Step 5: Build for Production

```bash
../ssg build
```

Your static site is now in the `dist/` folder. Upload it anywhere!

## Common Commands

```bash
ssg init [dir]        # Create new site
ssg build             # Build static site
ssg serve             # Dev server with live reload
ssg clean             # Remove dist/ folder
ssg --version         # Show version
ssg --help            # Show help
```

## What's Next?

- Customize `templates/base.html` for your layout
- Add more content in `content/`
- Style your site in `assets/css/styles.css`
- Create blog posts in `content/posts/`

## Deploy Your Site

Deploy `dist/` to:
- **GitHub Pages**: Push to gh-pages branch
- **Netlify**: Build command: `ssg build`, Publish dir: `dist`
- **Vercel**: Same as Netlify
- **Any static host**: Just upload the `dist/` folder

Happy building! 🎉

For detailed documentation, see [README.md](README.md) and [USAGE.md](docs/USAGE.md).

