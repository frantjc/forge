# forge [![CI](https://github.com/frantjc/forge/actions/workflows/ci.yml/badge.svg?branch=main&event=push)](https://github.com/frantjc/forge/actions) [![godoc](https://pkg.go.dev/badge/github.com/frantjc/forge.svg)](https://pkg.go.dev/github.com/frantjc/forge) [![license](https://img.shields.io/github/license/frantjc/forge)](LICENSE)

Have you ever had to swap to using a new CI system? Twice? Three times? Done with searching for a replacement for each Action, CloudBuilder or resource that you were using in your old one? Tired of waiting minutes for feedback on each iteration of figuring out the quirks of your new one?

Forge is here to help.

Forge is a library and CLI for running reusable steps from various proprietary CI systems using a pluggable container runtime. This, for example, makes the functionality provided to GitHub Actions easily consumable (or testable) by users of other CI systems.

**See the [docs](docs/index.md) for how to [install](docs/index.md#install) and use `forge`**: running [GitHub Actions](docs/github-actions.md), [Concourse resources](docs/concourse.md) and [Google CloudBuild steps](docs/google-cloudbuild.md); importing it as a [Go module](docs/module.md); and its [gotchas](docs/gotchas.md).
