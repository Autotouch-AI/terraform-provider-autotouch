---
page_title: "autotouch_company Resource - autotouch"
subcategory: ""
description: |-
  Manages a company record in Autotouch AI.
---

# autotouch_company (Resource)

Manages a company record in Autotouch AI.

`employee_count` is always serialized as a string per the Autotouch REST API contract. Company `domain` is immutable on update (`PATCH /companies/{id}` omits `domain`), so changing `domain` forces replacement of the resource. Deletion uses `POST /companies/delete` with the canonical `{"selection":{"mode":"ids","ids":[...]}}` request body.

## Example Usage

```terraform
resource "autotouch_company" "acme" {
  name           = "Acme Corp"
  domain         = "acme.example"
  industry       = "B2B Software"
  employee_count = "51-200"
  phone          = "+14155550199"
  linkedin_url   = "https://www.linkedin.com/company/acme-example"
  city           = "Austin"
  state          = "TX"
  country        = "United States"
  timezone       = "America/Chicago"
}
```

## Schema

### Required

- `name` (String) Display name of the company.

### Optional

- `city` (String) City where the company is headquartered.
- `country` (String) Country where the company is headquartered.
- `domain` (String) Primary website domain of the company (for example, `acme.example`). Immutable after creation; modifying this forces replacement.
- `employee_count` (String) Employee headcount or range as a string (for example, `51-200` or `120`).
- `industry` (String) Industry classification for the company.
- `linkedin_url` (String) LinkedIn company page URL.
- `location` (String) Free-form headquarters location string.
- `phone` (String) Main phone number for the company.
- `state` (String) State or region where the company is headquartered.
- `timezone` (String) IANA timezone identifier (for example, `America/New_York`).
- `zip_code` (String) Postal or ZIP code.

### Read-Only

- `created_at` (String) ISO-8601 timestamp when the company was created.
- `id` (String) Unique identifier of the company.
- `updated_at` (String) ISO-8601 timestamp when the company was last updated.

## Import

Import an existing company using its Autotouch company ID:

```shell
terraform import autotouch_company.acme <company_id>
```
