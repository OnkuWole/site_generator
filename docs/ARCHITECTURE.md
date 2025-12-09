# SSG Architecture

This document describes the architecture and design of the SSG static site generator.

## Overview

SSG is a command-line tool that transforms Markdown content into static HTML websites. It follows a modular architecture with clear separation of concerns.

## Architecture Diagram

```
┌─────────────────────────────────────────────────┐
│                   CLI Layer                      │
│  (commands: init, build, serve, clean)          │
└──────────────────┬──────────────────────────────┘
                   │
┌──────────────────┴──────────────────────────────┐
│              Core Components                     │
│  ┌────────────┐  ┌─────────────┐  ┌──────────┐ │
│  │  Builder   │  │  Template   │  │  Config  │ │
│  │            │  │  Renderer   │  │          │ │
│  └────────────┘  └─────────────┘  └──────────┘ │
│  ┌────────────┐  ┌─────────────┐                │
│  │ Markdown   │  │ Frontmatter │                │
│  │ Converter  │  │   Parser    │                │
│  └────────────┘  └─────────────┘                │
└──────────────────┬──────────────────────────────┘
                   │
┌──────────────────┴──────────────────────────────┐
│            Development Server                    │
│  ┌────────────┐  ┌─────────────┐                │
│  │   Server   │  │   Watcher   │                │
│  │            │  │             │                │
│  └────────────┘  └─────────────┘                │
└──────────────────────────────────────────────────┘
```

## Directory Structure

```
ssg/
├── cmd/ssg/              # Application entry point
│   └── main.go
├── internal/             # Internal packages
│   ├── commands/         # CLI commands
│   │   ├── root.go       # Root command
│   │   ├── init.go       # Init command
│   │   ├── build.go      # Build command
│   │   ├── serve.go      # Serve command
│   │   └── clean.go      # Clean command
│   ├── builder/          # Build system
│   │   ├── builder.go    # Main builder
│   │   ├── frontmatter.go # Frontmatter parser
│   │   ├── markdown.go   # Markdown converter
│   │   └── template.go   # Template renderer
│   ├── config/           # Configuration
│   │   └── config.go
│   ├── server/           # Dev server
│   │   ├── server.go     # HTTP server
│   │   └── watcher.go    # File watcher
│   ├── scaffold/         # Project scaffolding
│   │   └── scaffold.go
│   ├── utils/            # Utilities
│   │   ├── file.go       # File operations
│   │   ├── string.go     # String utilities
│   │   └── time.go       # Time utilities
│   └── version/          # Version info
│       └── version.go
├── docs/                 # Documentation
├── examples/             # Example sites
├── go.mod
└── go.sum
```

## Core Components

### 1. CLI Layer (`internal/commands/`)

The CLI layer uses the Cobra library to provide a user-friendly command-line interface.

**Commands:**
- `init` - Scaffolds a new project
- `build` - Builds the static site
- `serve` - Starts development server
- `clean` - Removes build artifacts

Each command is self-contained and delegates to core components.

### 2. Builder (`internal/builder/`)

The builder is responsible for the entire build process.

**Builder Component** (`builder.go`):
- Orchestrates the build process
- Processes content files
- Renders templates
- Copies assets
- Manages the page collection

**Markdown Converter** (`markdown.go`):
- Converts Markdown to HTML
- Uses Goldmark library
- Supports GitHub Flavored Markdown
- Optional syntax highlighting

**Frontmatter Parser** (`frontmatter.go`):
- Extracts YAML frontmatter from Markdown
- Parses metadata (title, author, date, etc.)
- Supports custom fields

**Template Renderer** (`template.go`):
- Loads and compiles templates
- Renders pages with data
- Provides template functions

### 3. Configuration (`internal/config/`)

Manages site configuration loaded from `config.yaml`.

**Features:**
- Default configuration
- YAML parsing
- Path resolution
- Configuration validation

### 4. Development Server (`internal/server/`)

Provides live development experience.

**Server Component** (`server.go`):
- HTTP server for static files
- WebSocket endpoint for live reload
- Automatic browser refresh
- Injects reload script into HTML

**Watcher Component** (`watcher.go`):
- Monitors file system for changes
- Triggers rebuilds
- Debounces rapid changes
- Notifies connected clients

### 5. Scaffolding (`internal/scaffold/`)

Creates new project structure with sample content.

**Features:**
- Directory structure creation
- Sample content generation
- Default templates
- Starter CSS and JavaScript

### 6. Utilities (`internal/utils/`)

Common utility functions used throughout the application.

**File Utils** (`file.go`):
- File and directory operations
- Path manipulation
- Copy operations

**String Utils** (`string.go`):
- String transformations
- Slugification
- Text processing

**Time Utils** (`time.go`):
- Date formatting
- Time calculations
- Human-readable timestamps

## Data Flow

### Build Process

1. **Configuration Loading**
   ```
   Load config.yaml → Apply defaults → Validate paths
   ```

2. **Content Processing**
   ```
   Read .md files → Parse frontmatter → Convert Markdown → Create Page objects
   ```

3. **Template Rendering**
   ```
   Load templates → Prepare data → Render HTML → Write to disk
   ```

4. **Asset Copying**
   ```
   Scan asset directory → Copy files → Preserve structure
   ```

### Serve Process

1. **Initial Build**
   ```
   Run build process → Generate site
   ```

2. **Start Server**
   ```
   Start HTTP server → Open WebSocket endpoint
   ```

3. **Watch for Changes**
   ```
   Monitor directories → Detect changes → Rebuild → Notify clients
   ```

4. **Live Reload**
   ```
   Send WebSocket message → Browser receives → Reload page
   ```

## Key Design Decisions

### 1. Use of Go

- **Performance**: Fast compilation and build times
- **Simplicity**: Easy to understand and maintain
- **Single Binary**: No runtime dependencies
- **Concurrency**: Built-in support for parallel operations

### 2. Goldmark for Markdown

- **Standards Compliant**: CommonMark compatible
- **Extensible**: Plugin architecture
- **Fast**: Efficient parsing
- **Features**: GFM, syntax highlighting, tables

### 3. Go Templates

- **Built-in**: No external dependencies
- **Secure**: Auto-escaping
- **Flexible**: Custom functions
- **Fast**: Compiled templates

### 4. File Watching with fsnotify

- **Cross-platform**: Works on all major OS
- **Efficient**: Uses OS-level file system events
- **Reliable**: Well-tested library

### 5. WebSocket for Live Reload

- **Real-time**: Instant notifications
- **Bidirectional**: Can extend for more features
- **Standard**: Widely supported protocol

## Extension Points

### 1. Custom Template Functions

Add functions in `internal/builder/template.go`:

```go
funcMap := template.FuncMap{
    "myFunction": func(arg string) string {
        // Implementation
    },
}
```

### 2. Markdown Extensions

Add Goldmark extensions in `internal/builder/markdown.go`:

```go
extensions = append(extensions, myExtension.New())
```

### 3. Custom Commands

Add new commands in `internal/commands/`:

```go
var myCmd = &cobra.Command{
    Use:   "mycommand",
    Short: "Description",
    RunE:  runMyCommand,
}
```

### 4. Content Processors

Extend the builder to handle additional file types or transformations.

## Performance Considerations

### 1. Parallel Processing

The build system could be extended to process pages in parallel using goroutines.

### 2. Incremental Builds

Currently rebuilds everything. Could be optimized to only rebuild changed files.

### 3. Template Caching

Templates are loaded once and reused for all pages.

### 4. Asset Copying

Only copies assets that exist, skips if directory is missing.

## Security Considerations

### 1. Template Rendering

- Uses Go's built-in HTML escaping
- Prevents XSS attacks
- Safe handling of user content

### 2. File System Access

- Validates paths before operations
- Prevents directory traversal
- Checks permissions

### 3. WebSocket Origin

- Accepts all origins in development
- Should be restricted in production

## Testing Strategy

### 1. Unit Tests

- Test individual functions
- Mock dependencies
- Cover edge cases

### 2. Integration Tests

- Test full build process
- Use temporary directories
- Verify output

### 3. Manual Testing

- Test CLI commands
- Verify live reload
- Check cross-platform compatibility

## Future Enhancements

1. **Plugin System** - Allow third-party extensions
2. **Incremental Builds** - Only rebuild changed files
3. **RSS/Atom Feeds** - Generate feed files
4. **Sitemap** - Automatic sitemap generation
5. **Image Optimization** - Compress and resize images
6. **Minification** - Minify HTML, CSS, JavaScript
7. **Search** - Client-side search functionality
8. **Themes** - Downloadable theme packages
9. **Collections** - Group related content
10. **Pagination** - Paginate long lists

## Contributing

See [CONTRIBUTING.md](../CONTRIBUTING.md) for guidelines on contributing to the project.

## License

MIT License - see [LICENSE](../LICENSE) file.

