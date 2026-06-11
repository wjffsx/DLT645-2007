# Contributing

Thank you for your interest in contributing to this project!

## How to Contribute

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/your-feature`)
3. Make your changes
4. Run tests: `go test ./...`
5. Run vet: `go vet ./...`
6. Commit your changes (`git commit -m "feat: add your feature"`)
7. Push to your branch (`git push origin feature/your-feature`)
8. Open a Pull Request

## Commit Style

This project uses [Conventional Commits](https://www.conventionalcommits.org/):

- `feat:` — new feature
- `fix:` — bug fix
- `docs:` — documentation
- `refactor:` — code refactoring
- `test:` — testing
- `chore:` — maintenance

## Code Style

- Run `go fmt ./...` before committing
- Run `go vet ./...` to check for issues
- Add tests for new functionality
- Keep backward compatibility when possible

## Reporting Issues

Open an issue with a clear description of the problem, including:
- What you were trying to do
- What happened vs what you expected
- Code or test case to reproduce the issue
