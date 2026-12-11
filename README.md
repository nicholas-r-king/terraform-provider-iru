<!-- SPDX-License-Identifier: MPL-2.0 -->

# Terraform provider for Iru

A Terraform provider for [Iru](https://www.iru.com/) (formerly Kandji) endpoint management, built on the Terraform Plugin Framework. It is not affiliated with Iru.

It manages Custom Scripts, Custom Profiles, Custom Apps, In-House Apps, Tags, Blueprints, Blueprint Routing, ADE integrations, device settings and device notes. Data sources read configuration, inventory, Blueprint membership and Library Item status.

Assignment Map layout, routing rules and Iru's built-in Library Items can't be managed through Iru's API, so they stay in the Iru console.

## Usage

```hcl
terraform {
  required_providers {
    iru = {
      source  = "nicholas-r-king/iru"
      version = "= 0.2.0-alpha.2"
    }
  }
}

provider "iru" {}

resource "iru_custom_script" "example" {
  name                = "Example audit"
  script              = "#!/bin/sh\nexit 0\n"
  execution_frequency = "once"
  active              = false
}
```

Set `IRU_API_URL` to your tenant's API URL and `IRU_API_TOKEN` to an API token. Releases are prereleases, so pin the exact version.

Documentation is on the [Terraform Registry](https://registry.terraform.io/providers/nicholas-r-king/iru/latest/docs).

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md) and [RELEASING.md](RELEASING.md).

## License

[MPL-2.0](LICENSE)
