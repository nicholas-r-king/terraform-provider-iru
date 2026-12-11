# SPDX-License-Identifier: MPL-2.0

terraform {
  required_providers {
    iru = {
      source  = "nicholas-r-king/iru"
      version = "= 0.2.0-alpha.2"
    }
  }
}

provider "iru" {}
