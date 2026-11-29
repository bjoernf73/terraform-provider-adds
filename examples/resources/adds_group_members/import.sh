# Use the same identifier as the configured group, for example its objectGUID.
terraform import adds_group_members.server_admins "11111111-2222-3333-4444-555555555555"

# Imported members are represented by distinguished name until reconciled with
# the identifiers in configuration. Review the first plan before applying.