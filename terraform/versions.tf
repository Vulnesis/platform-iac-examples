terraform {
  # Write-only arguments (secrets) need Terraform 1.11 or OpenTofu 1.11.
  required_version = ">= 1.11.0"

  required_providers {
    vulnesis = {
      # The full address, so that Terraform finds it too: its own registry has no release yet.
      source  = "registry.opentofu.org/vulnesis/resolve"
      version = "~> 0.0"
    }
  }
}
