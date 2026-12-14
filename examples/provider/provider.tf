terraform {
  required_providers {
    autotouch = {
      source  = "Autotouch-AI/autotouch"
      version = "~> 0.1"
    }
  }
}

variable "autotouch_api_key" {
  type      = string
  sensitive = true
}

provider "autotouch" {
  api_key = var.autotouch_api_key
  # Optional: defaults to https://app.autotouch.ai/api
  # base_url = "https://app.autotouch.ai/api"
}
