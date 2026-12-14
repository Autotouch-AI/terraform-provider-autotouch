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
