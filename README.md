# ele-a-be app template

Opinionated starting point for ele-a-be applications:

- **Backend**: Go 1.26, standard library HTTP server (`/healthz`, `/api/info`), embedded SPA.
- **Frontend**: Svelte 5 + Vite + Tailwind CSS v4, localized UI (`en`, `es`, `fr`, `de`, `pt`, `it`), minimal dark design.
- **Build & tests**: Nix flake (`nix flake check` runs the Go HTTP handler tests in `main_test.go`; `nix build .#container` produces a reproducible OCI image).
- **CI/CD**: GitHub Actions runs `nix flake check`, builds the image, pushes it to `ghcr.io/<owner>/<repo>:<sha>` and authenticates to the Hub with short-lived GitHub Actions OIDC tokens (`id-token: write`, audience `ele-a-be-hub`, no repo secret) to request preview/production deployments. A failing test or secret scan blocks the preview and production deploy. The Hub orchestrates PR creation, automated review, merge and production verification.

## Local development

```sh
nix develop
cd web && npm install && npm run build && cd ..
go run .
```

The server listens on `PORT` (default `8080`). `APP_ENV` labels the runtime (`development`, `preview`, `production`).

## Create an app

1. Use this repository as a template (`gh repo create ele-a-be/<app> --template ele-a-be/app-template --public`), or run `scripts/new-app.sh <app>` on `cl4nk` for full automation.
2. No deploy secret is needed: the workflow and Hub use GitHub Actions OIDC (`id-token: write`).
3. Push any commit; the workflow builds the image, publishes it and asks the Hub for a preview at
   `https://<repo>-<sha7>.preview.ele-a-be.com` (basic auth credentials are shown in the Hub).
4. Pushes to `main` also deploy production at `https://<repo>.apps.ele-a-be.com` with blue/green
   replacement and automatic rollback if the new container fails `/healthz`.
5. Workers push `agent/<task-id>` branches; the Hub waits for CI and the healthy preview, runs the
   automated reviewer and merges the pull request with its GitHub App token, then verifies production
   and rolls back automatically if `/healthz` fails. See `AGENTS.md`.
6. The scheduled `GHCR prune` workflow keeps the newest 30 image versions and anything younger than
   7 days (configurable via manual dispatch), deleting older package versions to bound storage.
