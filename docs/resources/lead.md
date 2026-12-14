---
page_title: "autotouch_lead Resource - autotouch"
subcategory: ""
description: |-
  Manages a lead record in Autotouch AI.
---

# autotouch_lead (Resource)

Manages a lead record in Autotouch AI.

Scalar profile updates are sent via `PUT /leads/{id}` (which never sends email or phone fields). When `email` or `phone_number` changes on an existing lead, the new channel is merged via `POST /leads/{id}/contact-channels`. Deletion uses `POST /leads/delete` with the canonical `{"selection":{"mode":"ids","ids":[...]}}` request body.

## Example Usage

```terraform
resource "autotouch_lead" "vp_sales" {
  email          = "alex.rivera@acme.example"
  first_name     = "Alex"
  last_name      = "Rivera"
  title          = "VP of Sales"
  company_name   = "Acme Corp"
  company_domain = "acme.example"
  phone_number   = "+14155550100"
  city           = "Austin"
  state          = "TX"
  country        = "United States"
  lead_status    = "qualified"
  notes          = "Managed via Terraform"
}
```

## Schema

### Optional

- `city` (String) City where the lead is located.
- `company_domain` (String) Website domain of the lead's company (for example, `acme.example`).
- `company_name` (String) Name of the company where the lead works.
- `country` (String) Country where the lead is located.
- `email` (String) Primary email address of the lead. On update, changing this value merges the new email via `POST /leads/{id}/contact-channels`.
- `first_name` (String) First name of the lead.
- `last_name` (String) Last name of the lead.
- `lead_status` (String) Workflow status of the lead.
- `linkedin_url` (String) LinkedIn profile URL for the lead.
- `location` (String) Free-form location string for the lead.
- `notes` (String) Notes attached to the lead.
- `phone_number` (String) Phone number for the lead. On update, changing this value merges the new number via `POST /leads/{id}/contact-channels`.
- `state` (String) State or region where the lead is located.
- `title` (String) Job title of the lead.

### Read-Only

- `company_id` (String) Associated company identifier in Autotouch, if linked.
- `created_at` (String) ISO-8601 timestamp when the lead was created.
- `full_name` (String) Full display name of the lead returned by Autotouch.
- `id` (String) Unique identifier of the lead.
- `updated_at` (String) ISO-8601 timestamp when the lead was last updated.

## Import

Import an existing lead using its Autotouch lead ID:

```shell
terraform import autotouch_lead.vp_sales <lead_id>
```
