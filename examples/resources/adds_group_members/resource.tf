resource "adds_group" "server_admins" {
  name  = "Server Admins"
  path  = "Contoso/Groups"
  scope = "DomainLocal"
}

resource "adds_group" "windows_admins" {
  name  = "Windows Admins"
  path  = "Contoso/Groups"
  scope = "Global"
}

resource "adds_group_members" "server_admins" {
  group = adds_group.server_admins.id
  members = [
    adds_group.windows_admins.id,
    "svc-backup",
  ]
}