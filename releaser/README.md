Releaser
========

# Build

```
go build
```

# Usage

`releaser` requires a few environments variables.
For simplicity, you can put them in an `.env` file.

`GITHUB_TOKEN`: Create a token with "Read and Write" `Contents` permission at https://github.com/settings/personal-access-tokens/new on `DataDog/auto_inject` and `Datadog/dd-apm-inject`
`GITLAB_PERSONAL_TOKEN`: Create a token with `read_api` permission at https://gitlab.ddbuild.io/-/user_settings/personal_access_tokens

```shell
$> ./releaser release
Commands to manage the releases of the injector.

Usage:
  releaser release [command]

Available Commands:
  create      Create a new release
  list        List all releases
  publish     Publish a release
  rollback    Rollback a release
  show        Show a release

Flags:
  -h, --help   help for release

Use "releaser release [command] --help" for more information about a command.
```
