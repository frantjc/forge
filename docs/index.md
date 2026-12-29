# Forge

Have you ever had to swap to using a new CI system? Twice? Three times? Done with searching for a replacement for each Action, CloudBuilder or resource that you were using in your old one? Tired of waiting minutes for feedback on each iteration of figuring out the quirks of your new one?

Forge is here to help.

Forge is a library and CLI for running reusable steps from various proprietary CI systems using Docker. This, for example, makes the functionality provided to GitHub Actions easily consumable (or testable) by users of other CI systems.

Forge currently exposes running:

- [GitHub Actions](github-actions.md) (e.g. [`actions/setup-go`](https://github.com/actions/setup-go))
- [Concourse resources](concourse.md) (e.g. [`concourse/git-resource`](https://github.com/concourse/git-resource))
- [Google CloudBuild steps](google-cloudbuild.md) (e.g. [`gcr.io/cloud-builders/docker`](https://cloud.google.com/build/docs/building/build-containers))
- _and more_ in its [Go module](module.md).

## Install

With [Homebrew](https://brew.sh), from [frantjc/homebrew-tap](https://github.com/frantjc/homebrew-tap):

```sh
brew install --cask frantjc/tap/forge
```

With [mise](https://mise.jdx.dev):

```sh
mise use --global github:frantjc/forge
```

With [Dagger](https://dagger.io), build it from source:

```sh
dagger api call -W github.com/frantjc/forge binary -o ./forge
```

Or download a binary for Linux or macOS, on amd64 or arm64, from the [latest GitHub release](https://github.com/frantjc/forge/releases/latest).

Check that it works:

```sh
forge version
```

In GitHub Actions:

```yml
- uses: frantjc/actions/setup-tool@v1
  with:
    repo: frantjc/forge
```

To use it as a library, see its [Go module](module.md).

## Flags

<!-- forge --help -->

```
Usage:
  forge [command]

Available Commands:
  cache       Interact with the Forge cache
  check       Check a Concourse resource
  cloudbuild  Run a Google Cloud Build step
  completion  Generate the autocompletion script for the specified shell
  get         Get a Concourse resource
  help        Help about any command
  put         Put a Concourse resource
  use         Use a GitHub Action
  version     Print the version of forge

Flags:
      --bind-mounts   Allow use of bind mounts (for Docker running locally) (default true)
      --fix-dind      Intercept and fix traffic to docker.sock
  -h, --help          Help for forge
      --no-dind       Disable Docker in Docker

Use "forge [command] --help" for more information about a command.
```

<!-- /forge --help -->

### `forge cache`

<!-- forge cache --help -->

```
Interact with the Forge cache

Usage:
  forge cache [name] [--clean] [flags]

Flags:
      --clean      Clean the cache and exit
      --fix-dind   Intercept and fix traffic to docker.sock
  -h, --help       Help for cache
      --no-dind    Disable Docker in Docker

Global Flags:
      --bind-mounts   Allow use of bind mounts (for Docker running locally) (default true)
```

<!-- /forge cache --help -->
