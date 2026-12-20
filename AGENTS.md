# AGENTS.md — ele-a-be app template

- Work only in a feature branch named `agent/<short-slug>`; never push directly
  to `main`.
- Make the smallest complete change, run `nix flake check` (or at least
  `go test ./...` after a frontend build) and `nix build .#container` when the
  change affects packaging, then commit with a clear message and push the
  branch to `origin`.
- Pushing an `agent/**` branch triggers this pipeline automatically:
  1. Nix builds the OCI image and pushes `ghcr.io/<repo>:<sha>`.
  2. The Hub deploys a preview at
     `https://<repo>-<sha7>.preview.ele-a-be.com` (basic auth, visible in the
     Hub).
  3. A workflow job opens a PR, squash-merges it into `main` and requests the
     production deployment at `https://<repo>.apps.ele-a-be.com` using the
     same image. If the production healthcheck fails, the Hub keeps the
     previous container serving.
- If the branch pipeline fails, inspect the Actions run, fix the branch and
  push again; do not bypass `main` or edit production by hand.
- Never commit secrets, tokens or private keys. Environment-specific values
  come from secrets and the Hub deployment API.
- Keep UI text localized (`en`, `es`, `fr`, `de`, `pt`, `it`) and code/docs
  in English.
