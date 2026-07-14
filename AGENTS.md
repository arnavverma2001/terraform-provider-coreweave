# AGENTS.md

## Cursor Cloud specific instructions

This repo is a single Go product: the **CoreWeave Terraform Provider** (a Terraform plugin binary). There is no frontend, database, or long-running server.

### Toolchain
Dev tools are pinned in `.config/mise.toml` and managed by [mise](https://mise.jdx.dev/). The startup update script installs mise (if missing) and runs `mise install` + `go mod download`. `mise` is activated for shells via `~/.bashrc` (shims), and global defaults are set so `go`/`terraform`/`golangci-lint` resolve outside `/workspace` too.

- Non-obvious: the `terraform` (and other) mise shims only resolve a version when a mise config is in scope. Running `terraform`/`./devtf` from a directory *outside* `/workspace` (e.g. a scratch config dir) fails with "No version is set for shim" unless a global default exists (`mise use -g terraform@1.15.7`). This global default is already set in this environment.

### Build / lint / test / run
Standard targets live in `GNUmakefile` — use those rather than re-deriving commands:
- Build: `make build`
- Lint: `make lint` (golangci-lint v2)
- Unit tests: `make test` (no backend/credentials needed — `internal/testutil/env.go` sets dummy defaults)
- Format: `make fmt`
- Docs codegen: `make generate` (runs in the separate `tools/` Go module)

### Running the provider (dev build)
Use `./devtf <terraform-args>` (see `README.md`). It builds+installs the provider into `dist/dev/plugin` and runs your local `terraform` with `dev_overrides`, so **no `terraform init` is needed**.

- The provider's `Configure` requires a non-empty token, so set `COREWEAVE_API_TOKEN` (any value like `CW-SECRET-test`) even for local-only work.
- Most resources/data sources hit the real CoreWeave API (`COREWEAVE_API_ENDPOINT`, default `https://api.coreweave.com/`) and need a valid token. The `coreweave_object_storage_bucket_policy_document` data source is purely local (renders a JSON policy, no network) and is a good offline smoke test.

### Acceptance tests
`make testacc` (sets `TF_ACC=1`) hits real CoreWeave APIs and needs valid credentials — not runnable offline. Plain `make test` is sufficient for CI-equivalent unit testing.
