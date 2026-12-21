# AGENTS.md — ele-a-be app template

- The Hub prepares the repository under `/home/lucas/ele-a-be/<repo>` and
  checks out a task branch named `agent/<task-id>`. Work only in that branch;
  never push directly to `main`.
- Make the smallest complete change. Keep all repository code, comments,
  identifiers, docs and commit messages in English. Visible UI text must be
  localized in `en`, `es`, `fr`, `de`, `pt`, `it`.
- Run `nix flake check` (and `go test ./...` after a frontend build) and
  `nix build .#container` when the change affects packaging. Commit with a
  clear English message and `git push -u origin HEAD`.
- Pushing the branch starts the repository workflow: secret scan, flake checks,
  OCI image build and push to GHCR, then a preview deployment at
  `https://<repo>-<sha7>.preview.ele-a-be.com` (Basic auth credentials are in
  the Hub). Do not open, merge or close pull requests yourself, and do not
  deploy.
- After the push, the Hub waits for all checks and the healthy preview, runs
  a read-only reviewer and security review, creates/merges the pull request
  with its GitHub App token when everything passes, and requests the
  production deployment on `main`. A failing check or preview is sent back to
  the session for fixes. The Hub keeps the previous production container
  serving if the new one fails `/healthz`.
- If a check fails, inspect the failing output, fix the branch and push again;
  never bypass `main` or edit production by hand.
- Never commit secrets, tokens or private keys. Environment-specific values
  come from GitHub OIDC, the Hub deployment API or runtime secrets.
- Record durable engineering knowledge and sources in your final summary so
  the Hub's automatic knowledge capture step can file it.
