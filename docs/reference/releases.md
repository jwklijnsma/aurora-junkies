# Releases and updates

- Every merged PR starts a release (patch by default; label the PR `release:minor` or
  `release:major` for more, `no-release` for none). Dependency updates from Renovate go
  out with the weekly release on Monday.
- A release is only tagged on a commit that passes CI. It publishes
  `ghcr.io/jwklijnsma/aurora-junkies:X.Y.Z`, `:X.Y` and `:latest` (amd64 and arm64).
- Renovate keeps the Go toolchain, npm packages and GitHub Actions current; patch and
  minor updates merge themselves once every check is green.
- Containers with `AutoUpdate=registry` (Podman) pick up `:latest` by themselves.
