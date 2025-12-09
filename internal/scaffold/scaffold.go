package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
)

// CreateProject creates a new site project with sample content
func CreateProject(targetDir string) error {
	// Create directory structure
	dirs := []string{
		filepath.Join(targetDir, "content"),
		filepath.Join(targetDir, "content", "posts"),
		filepath.Join(targetDir, "templates"),
		filepath.Join(targetDir, "assets"),
		filepath.Join(targetDir, "assets", "css"),
		filepath.Join(targetDir, "assets", "js"),
		filepath.Join(targetDir, "assets", "images"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Create files
	files := map[string]string{
		filepath.Join(targetDir, "config.yaml"):                      configYAML,
		filepath.Join(targetDir, "content", "index.md"):              indexMarkdown,
		filepath.Join(targetDir, "content", "posts", "hello-world.md"): helloWorldMarkdown,
		filepath.Join(targetDir, "content", "about.md"):              aboutMarkdown,
		filepath.Join(targetDir, "templates", "base.html"):           baseTemplate,
		filepath.Join(targetDir, "templates", "post.html"):           postTemplate,
		filepath.Join(targetDir, "assets", "css", "styles.css"):      stylesCSS,
		filepath.Join(targetDir, "assets", "js", "main.js"):          mainJS,
		filepath.Join(targetDir, ".gitignore"):                       gitignore,
	}

	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return fmt.Errorf("failed to create file %s: %w", path, err)
		}
	}

	return nil
}

const configYAML = `site_title: "My Awesome Site"
base_url: "/"
content_dir: "content"
template_dir: "templates"
asset_dir: "assets"
output_dir: "dist"
default_layout: "base"
syntax_highlight: true
`

const indexMarkdown = `---
title: "Welcome to My Site"
author: "Your Name"
date: 2024-01-15T10:00:00Z
layout: "base"
tags: ["welcome", "introduction"]
---

# Welcome to My Static Site

This is a **static site** generated with SSG, a modern static site generator built with Go.

## Features

- ⚡ Fast and efficient
- 📝 Markdown support with frontmatter
- 🎨 Customizable themes
- 🔄 Live reload during development
- 🎯 Syntax highlighting
- 📦 Easy asset management

## Getting Started

1. Edit content in the \`content/\` directory
2. Customize templates in \`templates/\` 
3. Add assets (CSS, JS, images) to \`assets/\`
4. Build your site with \`ssg build\`
5. Serve locally with \`ssg serve\`

### Example Code Block

\`\`\`go
package main

import "fmt"

func main() {
    fmt.Println("Hello, SSG!")
}
\`\`\`

### Links and More

Check out the [About](/about) page to learn more, or read the [first blog post](/posts/hello-world).

---

**Happy building!** 🚀
`

const helloWorldMarkdown = `---
title: "Hello World - My First Post"
author: "Your Name"
date: 2024-01-20T14:30:00Z
layout: "post"
tags: ["blog", "first-post", "hello-world"]
---

# Hello World!

This is my first blog post using the static site generator. I'm excited to share my thoughts and experiences here.

## What is Static Site Generation?

Static site generation is a method of building websites where:

1. **Content is written in Markdown** - Easy to write and maintain
2. **Templates define the layout** - Reusable HTML structures
3. **Generated at build time** - Fast loading, no database needed

### Benefits

- **Performance**: Pre-rendered HTML loads instantly
- **Security**: No backend to hack
- **Scalability**: Serve from CDN easily
- **Cost**: Host for free on many platforms

## Code Example

Here's a simple example in Python:

\`\`\`python
def hello_world():
    print("Hello, World!")
    return "Welcome to my blog"

if __name__ == "__main__":
    message = hello_world()
    print(message)
\`\`\`

## Lists and Tables

### My Favorite Technologies

- Go
- Markdown
- Static Sites
- Open Source

### Comparison Table

| Feature | Static Site | Dynamic Site |
|---------|------------|--------------|
| Speed | ⚡ Very Fast | 🐌 Slower |
| Security | 🔒 High | ⚠️ Requires Updates |
| Cost | 💰 Low | 💸 Higher |

## Conclusion

I'm looking forward to writing more posts and building out this site. Stay tuned!

---

*Published on January 20, 2024*
`

const aboutMarkdown = `---
title: "About Me"
author: "Your Name"
date: 2024-01-10T09:00:00Z
layout: "base"
tags: ["about"]
---

# About Me

Hi! I'm a developer passionate about **web technologies** and **static site generation**.

## My Interests

- 💻 Software Development
- 📚 Technical Writing
- 🌐 Web Performance
- 🛠️ Building Tools

## Projects

I enjoy building tools that help developers be more productive. This static site generator is one such project.

### Technologies I Use

- **Go** - For fast, efficient backend tools
- **Markdown** - For writing content
- **HTML/CSS** - For beautiful web pages
- **JavaScript** - For interactivity

## Contact

Feel free to reach out if you'd like to collaborate or just chat about tech!

- GitHub: [yourusername](https://github.com/yourusername)
- Twitter: [@yourusername](https://twitter.com/yourusername)
- Email: your.email@example.com

---

Thanks for visiting my site! 🙏
`

const baseTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{if .PageTitle}}{{.PageTitle}} - {{end}}{{.Site.Title}}</title>
    <link rel="stylesheet" href="/assets/css/styles.css">
    <meta name="description" content="{{if .Page.Title}}{{.Page.Title}}{{else}}{{.Site.Title}}{{end}}">
</head>
<body>
    <header class="site-header">
        <div class="container">
            <h1 class="site-title"><a href="/">{{.Site.Title}}</a></h1>
            <nav class="site-nav">
                <a href="/">Home</a>
                <a href="/about">About</a>
                <a href="/posts/hello-world">Blog</a>
            </nav>
        </div>
    </header>

    <main class="site-main">
        <div class="container">
            {{if .Page.Title}}
            <article class="page-content">
                <header class="page-header">
                    <h1 class="page-title">{{.Page.Title}}</h1>
                    {{if .Page.Date}}
                    <p class="page-meta">
                        {{if .Page.Author}}<span class="author">By {{.Page.Author}}</span> • {{end}}
                        <time datetime="{{.Page.DateRaw}}">{{.Page.Date}}</time>
                    </p>
                    {{end}}
                    {{if .Page.Tags}}
                    <div class="page-tags">
                        {{range .Page.Tags}}
                        <span class="tag">{{.}}</span>
                        {{end}}
                    </div>
                    {{end}}
                </header>
                <div class="content">
                    {{.Content}}
                </div>
            </article>
            {{else}}
            <div class="content">
                {{.Content}}
            </div>
            {{end}}
        </div>
    </main>

    <footer class="site-footer">
        <div class="container">
            <p>&copy; 2024 {{.Site.Title}}. Built with SSG.</p>
        </div>
    </footer>

    <script src="/assets/js/main.js"></script>
</body>
</html>
`

const postTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{if .PageTitle}}{{.PageTitle}} - {{end}}{{.Site.Title}}</title>
    <link rel="stylesheet" href="/assets/css/styles.css">
    <meta name="description" content="{{.Page.Title}}">
</head>
<body>
    <header class="site-header">
        <div class="container">
            <h1 class="site-title"><a href="/">{{.Site.Title}}</a></h1>
            <nav class="site-nav">
                <a href="/">Home</a>
                <a href="/about">About</a>
                <a href="/posts/hello-world">Blog</a>
            </nav>
        </div>
    </header>

    <main class="site-main">
        <div class="container">
            <article class="post">
                <header class="post-header">
                    <h1 class="post-title">{{.Page.Title}}</h1>
                    <div class="post-meta">
                        {{if .Page.Author}}<span class="author">By {{.Page.Author}}</span>{{end}}
                        {{if .Page.Date}}
                        <time datetime="{{.Page.DateRaw}}">{{.Page.Date}}</time>
                        {{end}}
                    </div>
                    {{if .Page.Tags}}
                    <div class="post-tags">
                        {{range .Page.Tags}}
                        <span class="tag">{{.}}</span>
                        {{end}}
                    </div>
                    {{end}}
                </header>

                <div class="post-content">
                    {{.Content}}
                </div>

                <footer class="post-footer">
                    <a href="/" class="back-link">← Back to home</a>
                </footer>
            </article>
        </div>
    </main>

    <footer class="site-footer">
        <div class="container">
            <p>&copy; 2024 {{.Site.Title}}. Built with SSG.</p>
        </div>
    </footer>

    <script src="/assets/js/main.js"></script>
</body>
</html>
`

const stylesCSS = `/* Reset and Base Styles */
* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

:root {
    --primary-color: #2563eb;
    --secondary-color: #1e40af;
    --text-color: #1f2937;
    --text-light: #6b7280;
    --bg-color: #ffffff;
    --bg-secondary: #f9fafb;
    --border-color: #e5e7eb;
    --code-bg: #1f2937;
    --shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
    --shadow-lg: 0 10px 25px rgba(0, 0, 0, 0.1);
}

body {
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
    line-height: 1.6;
    color: var(--text-color);
    background-color: var(--bg-color);
}

/* Container */
.container {
    max-width: 800px;
    margin: 0 auto;
    padding: 0 20px;
}

/* Header */
.site-header {
    background: var(--bg-color);
    border-bottom: 1px solid var(--border-color);
    padding: 1.5rem 0;
    margin-bottom: 3rem;
}

.site-title {
    font-size: 1.5rem;
    font-weight: 700;
    margin-bottom: 0.5rem;
}

.site-title a {
    color: var(--primary-color);
    text-decoration: none;
}

.site-nav {
    display: flex;
    gap: 1.5rem;
}

.site-nav a {
    color: var(--text-light);
    text-decoration: none;
    font-weight: 500;
    transition: color 0.2s;
}

.site-nav a:hover {
    color: var(--primary-color);
}

/* Main Content */
.site-main {
    min-height: calc(100vh - 250px);
    padding-bottom: 3rem;
}

/* Page/Post Headers */
.page-header,
.post-header {
    margin-bottom: 2rem;
    padding-bottom: 1rem;
    border-bottom: 2px solid var(--border-color);
}

.page-title,
.post-title {
    font-size: 2.5rem;
    font-weight: 800;
    margin-bottom: 0.5rem;
    color: var(--text-color);
    line-height: 1.2;
}

.page-meta,
.post-meta {
    color: var(--text-light);
    font-size: 0.95rem;
    margin-bottom: 1rem;
}

.page-tags,
.post-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem;
    margin-top: 1rem;
}

.tag {
    background: var(--bg-secondary);
    color: var(--primary-color);
    padding: 0.25rem 0.75rem;
    border-radius: 0.25rem;
    font-size: 0.85rem;
    font-weight: 500;
    border: 1px solid var(--border-color);
}

/* Content */
.content,
.post-content {
    font-size: 1.1rem;
    line-height: 1.8;
}

.content h1,
.post-content h1 {
    font-size: 2rem;
    margin: 2rem 0 1rem;
    font-weight: 700;
}

.content h2,
.post-content h2 {
    font-size: 1.6rem;
    margin: 1.75rem 0 0.875rem;
    font-weight: 600;
    color: var(--text-color);
}

.content h3,
.post-content h3 {
    font-size: 1.3rem;
    margin: 1.5rem 0 0.75rem;
    font-weight: 600;
}

.content p,
.post-content p {
    margin-bottom: 1.25rem;
}

.content a,
.post-content a {
    color: var(--primary-color);
    text-decoration: none;
    border-bottom: 1px solid var(--primary-color);
    transition: all 0.2s;
}

.content a:hover,
.post-content a:hover {
    color: var(--secondary-color);
    border-bottom-color: var(--secondary-color);
}

.content ul,
.post-content ul,
.content ol,
.post-content ol {
    margin-bottom: 1.25rem;
    padding-left: 2rem;
}

.content li,
.post-content li {
    margin-bottom: 0.5rem;
}

.content strong,
.post-content strong {
    font-weight: 600;
    color: var(--text-color);
}

.content em,
.post-content em {
    font-style: italic;
}

/* Code Blocks */
.content pre,
.post-content pre {
    background: var(--code-bg);
    color: #f3f4f6;
    padding: 1.5rem;
    border-radius: 0.5rem;
    overflow-x: auto;
    margin-bottom: 1.5rem;
    font-size: 0.9rem;
    line-height: 1.6;
}

.content code,
.post-content code {
    font-family: 'Monaco', 'Courier New', monospace;
}

.content p code,
.post-content p code,
.content li code,
.post-content li code {
    background: var(--bg-secondary);
    color: var(--primary-color);
    padding: 0.2rem 0.4rem;
    border-radius: 0.25rem;
    font-size: 0.9em;
    border: 1px solid var(--border-color);
}

/* Tables */
.content table,
.post-content table {
    width: 100%;
    border-collapse: collapse;
    margin-bottom: 1.5rem;
    border: 1px solid var(--border-color);
}

.content th,
.post-content th {
    background: var(--bg-secondary);
    padding: 0.75rem;
    text-align: left;
    font-weight: 600;
    border-bottom: 2px solid var(--border-color);
}

.content td,
.post-content td {
    padding: 0.75rem;
    border-bottom: 1px solid var(--border-color);
}

.content tr:last-child td,
.post-content tr:last-child td {
    border-bottom: none;
}

/* Images */
.content img,
.post-content img {
    max-width: 100%;
    height: auto;
    border-radius: 0.5rem;
    margin: 1.5rem 0;
    box-shadow: var(--shadow);
}

/* Blockquotes */
.content blockquote,
.post-content blockquote {
    border-left: 4px solid var(--primary-color);
    padding-left: 1.5rem;
    margin: 1.5rem 0;
    color: var(--text-light);
    font-style: italic;
}

/* Horizontal Rules */
.content hr,
.post-content hr {
    border: none;
    border-top: 2px solid var(--border-color);
    margin: 2rem 0;
}

/* Post Footer */
.post-footer {
    margin-top: 3rem;
    padding-top: 2rem;
    border-top: 1px solid var(--border-color);
}

.back-link {
    color: var(--primary-color);
    text-decoration: none;
    font-weight: 500;
}

.back-link:hover {
    text-decoration: underline;
}

/* Footer */
.site-footer {
    background: var(--bg-secondary);
    border-top: 1px solid var(--border-color);
    padding: 2rem 0;
    margin-top: 4rem;
    text-align: center;
    color: var(--text-light);
}

/* Syntax Highlighting Support */
.chroma {
    background-color: var(--code-bg);
}

/* Responsive */
@media (max-width: 768px) {
    .page-title,
    .post-title {
        font-size: 2rem;
    }

    .content,
    .post-content {
        font-size: 1rem;
    }

    .site-nav {
        gap: 1rem;
    }
}
`

const mainJS = `// Main JavaScript file
console.log('SSG site loaded successfully!');

// Smooth scrolling for anchor links
document.querySelectorAll('a[href^="#"]').forEach(anchor => {
    anchor.addEventListener('click', function (e) {
        e.preventDefault();
        const target = document.querySelector(this.getAttribute('href'));
        if (target) {
            target.scrollIntoView({
                behavior: 'smooth',
                block: 'start'
            });
        }
    });
});

// Add copy button to code blocks
document.addEventListener('DOMContentLoaded', function() {
    const codeBlocks = document.querySelectorAll('pre');
    
    codeBlocks.forEach(block => {
        const button = document.createElement('button');
        button.className = 'copy-button';
        button.textContent = 'Copy';
        button.style.cssText = 'position: absolute; top: 5px; right: 5px; padding: 5px 10px; background: #4b5563; color: white; border: none; border-radius: 3px; cursor: pointer; font-size: 12px;';
        
        block.style.position = 'relative';
        block.appendChild(button);
        
        button.addEventListener('click', async () => {
            const code = block.querySelector('code')?.textContent || block.textContent;
            try {
                await navigator.clipboard.writeText(code);
                button.textContent = 'Copied!';
                setTimeout(() => {
                    button.textContent = 'Copy';
                }, 2000);
            } catch (err) {
                console.error('Failed to copy:', err);
            }
        });
    });
});
`

const gitignore = `# Build output
dist/
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary
*.test

# Output of go coverage tool
*.out

# Dependency directories
vendor/

# Go workspace file
go.work

# IDE
.idea/
.vscode/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db
`

