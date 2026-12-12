# trace-me-if-you-can

Event-driven system with distributed observability using OpenTelemetry (FastAPI + Go + NATS + LGTM Stack).

## Commits & Versions

This repository follows **Conventional Commits** and **Semantic Versioning (`vX.Y.Z`)**:

- `feat`: new feature (bumps `MINOR`).
- `fix`: bug fix (bumps `PATCH`).
- `chore`: maintenance tasks, dependencies, or repository structure.
- `ci`: changes to CI/CD pipelines and workflows.
- `docs`: documentation updates.

### Releases

Versions are published manually using annotated tags and auto-generated release notes via the GitHub CLI:

```bash
git tag -a v0.1.0 -m "release: v0.1.0"
git push origin v0.1.0
gh release create v0.1.0 --generate-notes
```
