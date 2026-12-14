# Prodantix provider for OpenTofu and Terraform

Manages Prodantix feature flags as code through the Prodantix REST API.

```hcl
provider "prodantix" {
  project = "your-project-id"   # or PRODANTIX_PROJECT
  # token from PRODANTIX_TOKEN, a member's access token
}

resource "prodantix_flag" "new_checkout" {
  key                = "new-checkout"
  description        = "The redesigned checkout"
  enabled            = true
  rollout_percentage = 25
}

data "prodantix_flags" "all" {}
```

Destroying a `prodantix_flag` archives the flag. An existing flag is imported by its key: `tofu import prodantix_flag.new_checkout new-checkout`.
