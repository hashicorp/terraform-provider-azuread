# Copyright IBM Corp. 2019, 2026
# SPDX-License-Identifier: MPL-2.0

provider {
  name = "azuread"
  type = "sdkv2"
}

registry_format = "docs"

integration {
  sdkv2 {
    package = "github.com/hashicorp/terraform-provider-azuread/internal/provider"
    factory = "AzureADProvider"
  }
}

extraction {
  sdkv2_validators = true
}

# Generation is opt-in by entity category. Enable only the documents owned by this tool.
generation {
  provider_index      = false
  resources           = true
  data_sources        = true
  ephemeral_resources = false
  list_resources      = false
  actions             = false
  functions           = false
}

templates {
  format = "flat"
  templates_directory = "documentation/templates"
  examples_directory = "documentation/examples"
}
