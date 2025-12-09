# Contributing to SSG

Thank you for your interest in contributing to SSG! This document provides guidelines for contributing to the project.

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone https://github.com/your-username/ssg.git`
3. Create a new branch: `git checkout -b feature/your-feature-name`
4. Make your changes
5. Run tests: `make test`
6. Commit your changes: `git commit -am 'Add some feature'`
7. Push to the branch: `git push origin feature/your-feature-name`
8. Submit a pull request

## Development Setup

### Prerequisites

- Go 1.21 or higher
- Git

### Building from Source

```bash
# Clone the repository
git clone https://github.com/user/ssg.git
cd ssg

# Download dependencies
make deps

# Build the binary
make build

# Run tests
make test
```

## Code Style

- Follow standard Go conventions
- Run `make fmt` before committing
- Use meaningful variable and function names
- Add comments for exported functions and types
- Keep functions focused and small

## Testing

- Write tests for new features
- Ensure all tests pass before submitting PR
- Run `make test` to execute all tests
- Run `make test-race` to check for race conditions

## Pull Request Guidelines

1. **One feature per PR** - Keep PRs focused on a single feature or fix
2. **Update documentation** - Update README.md if needed
3. **Add tests** - Include tests for new functionality
4. **Descriptive commits** - Write clear commit messages
5. **Update CHANGELOG** - Add entry describing your changes

## Reporting Bugs

When reporting bugs, please include:

- Go version
- Operating system
- Steps to reproduce
- Expected behavior
- Actual behavior
- Error messages (if any)

## Feature Requests

We welcome feature requests! Please:

- Check if the feature already exists
- Describe the use case
- Explain why it would be useful
- Provide examples if possible

## Code of Conduct

- Be respectful and inclusive
- Welcome newcomers
- Accept constructive criticism
- Focus on what's best for the community

## Questions?

Feel free to open an issue for questions or discussion.

Thank you for contributing! 🎉

