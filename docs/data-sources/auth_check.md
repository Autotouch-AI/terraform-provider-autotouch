---
page_title: "autotouch_auth_check Data Source - autotouch"
subcategory: ""
description: |-
  Verifies the configured Autotouch Developer API Key via GET /auth/check.
---

# autotouch_auth_check (Data Source)

Verifies the configured Autotouch Developer API Key via `GET /auth/check` and returns the authenticated user, organization, API key metadata, and granted scopes.

## Example Usage

```terraform
data "autotouch_auth_check" "current" {}

output "autotouch_organization_id" {
  value = data.autotouch_auth_check.current.organization_id
}

output "autotouch_granted_scopes" {
  value = data.autotouch_auth_check.current.granted_scopes
}
```

## Schema

### Read-Only

- `api_key_id` (String) Identifier of the Developer API Key.
- `api_key_name` (String) Display name of the Developer API Key.
- `auth_type` (String) Authentication type reported by the API (for example, `api_key`).
- `email` (String) Email address of the authenticated user.
- `granted_scopes` (List of String) Scopes granted to the configured API key.
- `id` (String) Identifier for this data source reading.
- `missing_sales_scopes` (List of String) Sales scopes not granted to the configured API key.
- `ok` (Boolean) Whether authentication succeeded.
- `organization_id` (String) Organization identifier associated with the API key.
- `user_id` (String) Authenticated Autotouch user identifier.
