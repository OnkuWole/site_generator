# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2024-01-15

### Added
- Initial release of SSG static site generator
- `init` command to scaffold new projects
- `build` command to generate static sites from Markdown
- `serve` command with live reload for development
- `clean` command to remove build artifacts
- Markdown parsing with GitHub Flavored Markdown support
- YAML frontmatter support (title, author, date, layout, tags, custom fields)
- Template rendering with Go templates
- Syntax highlighting for code blocks
- Asset management (CSS, JS, images)
- File watcher for automatic rebuilds
- WebSocket-based live reload
- Default responsive theme
- Comprehensive documentation

### Features
- Headings, lists, code blocks, tables, images, links
- Inline formatting (bold, italic, strikethrough)
- Task lists and blockquotes
- Multiple layout templates
- Custom template functions
- Draft page support
- Flexible directory structure
- Configuration via YAML

## [Unreleased]

### Planned
- RSS feed generation
- Sitemap generation
- Tag and category pages
- Search functionality
- Multiple theme support
- Plugin system
- Image optimization
- Minification (HTML, CSS, JS)

