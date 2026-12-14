data "autotouch_auth_check" "current" {}

output "autotouch_organization_id" {
  value = data.autotouch_auth_check.current.organization_id
}

output "autotouch_granted_scopes" {
  value = data.autotouch_auth_check.current.granted_scopes
}
