<!-- SPDX-License-Identifier: MPL-2.0 -->

# Contributing

Requires Go 1.25 or later and Terraform 1.11.1 or later.

```sh
go run ./tools verify -check-docs   # format, build, vet, unit and mocked Terraform CLI tests, docs check
go test ./...                       # unit tests only
go run ./tools docs                 # regenerate docs/ from templates/ and examples/
```

Tests use a local mock API and never call a real tenant. Use synthetic values in fixtures, never real tokens or tenant data. Don't edit `docs/` directly; change the templates, examples or schema descriptions and regenerate.

## Local build

```sh
go build -o .cache/bin/terraform-provider-iru .
```

Point a development override at that directory in a CLI config file referenced by `TF_CLI_CONFIG_FILE`:

```hcl
provider_installation {
  dev_overrides {
    "nicholas-r-king/iru" = "/absolute/path/to/repo/.cache/bin"
  }
  direct {}
}
```
