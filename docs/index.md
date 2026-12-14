---
page_title: "Autotouch Provider"
subcategory: ""
description: |-
  Terraform provider for managing leads and companies in Autotouch AI.
---

# Autotouch Provider

[Autotouch](https://www.autotouch.ai) is the AI-first sales engagement platform for growing sales teams. AI agents research accounts, find verified emails and mobiles, build sequences, and queue parallel-dialer calls. Reps approve every email and message before it goes out, and have the conversations.

Use the Autotouch Terraform provider to manage leads and companies declaratively and verify Developer API Key credentials against the Autotouch REST API.

## Example Usage

```terraform
terraform {
  required_providers {
    autotouch = {
      source  = "Autotouch-AI/autotouch"
      version = "~> 0.1"
    }
  }
}

provider "autotouch" {
  # Or set the AUTOTOUCH_API_KEY environment variable.
  api_key = var.autotouch_api_key

  # Optional: override the default https://app.autotouch.ai/api base URL,
  # or set the AUTOTOUCH_BASE_URL environment variable.
  # base_url = "https://app.autotouch.ai/api"
}
```

## Authentication

The provider authenticates requests with `Authorization: Bearer <api_key>`. Provide a Developer API Key using either:

- The `api_key` provider attribute (recommended via a sensitive Terraform variable), or
- The `AUTOTOUCH_API_KEY` environment variable.

## Schema

### Optional

- `api_key` (String, Sensitive) Autotouch Developer API Key (`Authorization: Bearer <api_key>`). Can also be set via the `AUTOTOUCH_API_KEY` environment variable.
- `base_url` (String) Autotouch REST API base URL. Defaults to `https://app.autotouch.ai/api`. Can also be set via the `AUTOTOUCH_BASE_URL` environment variable.
