# Example Blog Site

This is an example blog site demonstrating SSG capabilities.

## Structure

```
blog/
├── config.yaml
├── content/
│   ├── index.md
│   ├── about.md
│   └── posts/
│       ├── 2024-01-01-new-year.md
│       └── 2024-01-15-static-sites.md
├── templates/
│   ├── base.html
│   └── post.html
└── assets/
    └── css/
        └── styles.css
```

## Usage

```bash
# From this directory
ssg build
ssg serve
```

The site will be generated in the `dist/` directory and served at http://localhost:8080.

