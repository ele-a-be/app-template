# ele-a-be app template

Opinionated starting point for ele-a-be applications:

- **Backend**: Go 1.26, standard library HTTP server (`/healthz`, `/api/info`), embedded SPA.
- **Frontend**: Svelte 5 + Vite + Tailwind CSS v4, localized UI (`en`, `es`, `fr`, `de`, `pt`, `it`), minimal dark design.
- **Build & tests**: Nix flake (`nix flake check` runs the Go HTTP handler tests in `main_test.go`; `nix build .#container` produces a reproducible OCI image).
- **CI/CD**: GitHub Actions runs `nix flake check`, builds the image, pushes it to `ghcr.io/<owner>/<repo>:<sha>` and requests a preview deployment from the Hub at `https://deploy.ele-a-be.com/api/deployments/preview` (secret `HUB_DEPLOY_TOKEN`). A failing test blocks the preview, production deploy and agent auto-merge.

## Local development

```sh
nix develop
cd web && npm install && npm run build && cd ..
go run .
```

The server listens on `PORT` (default `8080`). `APP_ENV` labels the runtime (`development`, `preview`, `production`).

## Create an app

1. Use this repository as a template (`gh repo create ele-a-be/<app> --template ele-a-be/app-template --public`).
2. Add the `HUB_DEPLOY_TOKEN` Actions secret (same value as the Hub's `hub_deploy_token`).
3. Push any commit; the workflow builds the image, publishes it and asks the Hub for a preview at
   `https://<repo>-<sha7>.preview.ele-a-be.com` (basic auth credentials are shown in the Hub).
4. Pushes to `main` also deploy production at `https://<repo>.apps.ele-a-be.com` with blue/green
   replacement and automatic rollback if the new container fails `/healthz`.
5. Agents push `agent/<slug>` branches; after the preview job succeeds, a workflow job opens a PR,
   squash-merges it into `main` and deploys production using the same image. See `AGENTS.md`.
