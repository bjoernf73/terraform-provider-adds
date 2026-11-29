# Known Issues

## Orphaned SIDs in GPO security filters

`adds_gpo_security_filter` can fail to reconcile a GPO when an existing `GpoApply`
trustee has been deleted from Active Directory. The provider attempts to resolve the
trustee's SID to an account before removing its permission, and reports an error when
the account no longer exists.

Until this is fixed, remove the orphaned permission from the affected GPO manually,
after verifying that the SID belongs to a deleted principal, then apply again.

A future fix should remove orphaned permissions by SID without requiring account
resolution, while preserving unrelated and inherited permissions and keeping the GPO's
Active Directory and SYSVOL permissions consistent. This requires live-domain tests.

## Network and wireless network GPO containers

`adds_json_gpo` and the `adds_json_gpo_export` data source do not currently manage or
export network and wireless network containers. These settings are Active Directory
objects beneath the GPO's `groupPolicyContainer`, and are disregarded by both resources.
Consequently, a JSON export and import does not reproduce those settings.

A future release should export and reconcile these child objects as part of the GPO.