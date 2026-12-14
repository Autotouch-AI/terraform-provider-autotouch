# Terraform Provider for Autotouch AI

Official HashiCorp Terraform provider for [Autotouch AI](https://www.autotouch.ai) (`registry.terraform.io/Autotouch-AI/autotouch`), built with the Terraform Plugin Framework (Protocol v6).

Autotouch is the AI-first sales engagement platform for growing sales teams. AI agents research accounts, find verified emails and mobiles, build sequences, and queue parallel-dialer calls. Reps approve every email and message before it goes out, and have the conversations.

## Supported Resources & Data Sources

- **Resources**
  - [`autotouch_lead`](docs/resources/lead.md) — Create, read, update, import, and delete leads (`POST /leads/`, `GET /leads/{id}`, scalar-only `PUT /leads/{id}`, `POST /leads/{id}/contact-channels`, and canonical `POST /leads/delete`).
  - [`autotouch_company`](docs/resources/company.md) — Create, read, update, import, and delete companies (`POST /companies/`, `GET /companies/{id}`, `PATCH /companies/{id}`, and canonical `POST /companies/delete`).
- **Data Sources**
  - [`autotouch_auth_check`](docs/data-sources/auth_check.md) — Verify the configured Developer API Key and inspect granted scopes (`GET /auth/check`).

## Quick Start

```hcl
terraform {
  required_providers {
    autotouch = {
      source  = "Autotouch-AI/autotouch"
      version = "~> 0.1"
    }
  }
}

provider "autotouch" {
  # Or export AUTOTOUCH_API_KEY
  api_key = var.autotouch_api_key
}

data "autotouch_auth_check" "current" {}

resource "autotouch_company" "acme" {
  name           = "Acme Corp"
  domain         = "acme.example"
  industry       = "B2B Software"
  employee_count = "51-200"
}

resource "autotouch_lead" "vp_sales" {
  email          = "alex.rivera@acme.example"
  first_name     = "Alex"
  last_name      = "Rivera"
  title          = "VP of Sales"
  company_name   = autotouch_company.acme.name
  company_domain = autotouch_company.acme.domain
}
```

## Configuration

| Attribute  | Environment Variable  | Default                        | Description                                      |
| ---------- | --------------------- | ------------------------------ | ------------------------------------------------ |
| `api_key`  | `AUTOTOUCH_API_KEY`   | _(required)_                   | Autotouch Developer API Key (Bearer token).      |
| `base_url` | `AUTOTOUCH_BASE_URL`  | `https://app.autotouch.ai/api` | Override the Autotouch REST API base URL.        |

## Development & Testing

Requirements:
- Go 1.25+
- Terraform 1.0+ (for end-to-end local CLI usage)

```shell
go vet ./...
go test -race -v ./...
go build .
```

## Links

- Autotouch AI: https://www.autotouch.ai
- API Documentation: https://www.autotouch.ai/docs/api
- License: [MIT](LICENSE)
