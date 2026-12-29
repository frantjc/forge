# Execute Concourse resources

Forge can be used to run, test and debug [Concourse resources](https://concourse-ci.org/resources.html) (e.g. [`concourse/git-resource`](https://github.com/concourse/git-resource)) or to utilize them within other CI systems.

Forge is specifically focused on running individual Concourse _resources_ (e.g. `concourse/git-resource`), not entire [Concourse pipelines](https://concourse-ci.org/pipelines.html). For example, Forge is **not** intended to run a pipeline such as:

```yml
# pipeline.yml
resources:
  - name: forge-git
    type: git
    source:
      uri: https://github.com/frantjc/forge
jobs:
  - name: example
    plan:
      - get: forge-git
        trigger: true
```

Rather, it is intended to run a single resource from within a pipeline, like so:

```sh
forge get forge-git --config pipeline.yml
```

Forge mounts the current working directory to the resource's. So, after the previous command is ran, if it succeeds, the working directory should have [`frantjc/forge`](https://github.com/frantjc/forge) cloned into it.

Forge can also execute a Concourse resource's `check` and `put` commands by simply replacing the `get` in the above command, as seen below:

```sh
forge check forge-git --config pipeline.yml
```

When executing Concourse resources, Forge will source `resource_types` and `resources` from the working directory's [`.forge.yml`](https://github.com/frantjc/forge/blob/main/.forge.yml) (overridable with `--config` as seen previously). This schema is conveniently compatible with Concourse's pipeline schema.

Just like Concourse itself, Forge ships with [some resource types builtin](https://github.com/frantjc/forge/blob/main/concourse/builtin.go) which can also be overridden. This is why the `git` resource type did not need explicitly defined in the above examples.

You can also attach to the container executing the resource to snoop around:

```sh
forge get --attach forge-git
```

> The resource's image must have `bash` or `sh` on its `PATH` for the attach to work.

## Flags

### `forge get`

<!-- forge get --help -->

```
Get a Concourse resource

Usage:
  forge get [flags] (resource)

Flags:
  -a, --attach                      Attach to container before executing get
  -c, --conf string                 Config file for  get (default ".forge.yml")
      --fix-dind                    Intercept and fix traffic to docker.sock
  -h, --help                        Help for get
      --no-dind                     Disable Docker in Docker
  -p, --param stringToPrimitive     Params for get (default [])
  -v, --version stringToPrimitive   Version for get (default [])

Global Flags:
      --bind-mounts   Allow use of bind mounts (for Docker running locally) (default true)
```

<!-- /forge get --help -->

### `forge put`

<!-- forge put --help -->

```
Put a Concourse resource

Usage:
  forge put [flags] (resource)

Flags:
  -a, --attach                      Attach to container before executing put
  -c, --conf string                 Config file for  put (default ".forge.yml")
      --fix-dind                    Intercept and fix traffic to docker.sock
  -h, --help                        Help for put
      --no-dind                     Disable Docker in Docker
  -p, --param stringToPrimitive     Params for put (default [])
  -v, --version stringToPrimitive   Version for put (default [])

Global Flags:
      --bind-mounts   Allow use of bind mounts (for Docker running locally) (default true)
```

<!-- /forge put --help -->

### `forge check`

<!-- forge check --help -->

```
Check a Concourse resource

Usage:
  forge check [flags] (resource)

Flags:
  -a, --attach                      Attach to container before executing check
  -c, --conf string                 Config file for  check (default ".forge.yml")
      --fix-dind                    Intercept and fix traffic to docker.sock
  -h, --help                        Help for check
      --no-dind                     Disable Docker in Docker
  -v, --version stringToPrimitive   Version for check (default [])

Global Flags:
      --bind-mounts   Allow use of bind mounts (for Docker running locally) (default true)
```

<!-- /forge check --help -->
