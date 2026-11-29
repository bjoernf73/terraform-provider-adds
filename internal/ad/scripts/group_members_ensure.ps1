$serverParams = Get-ServerParams
$groupPrincipal = Resolve-ADPrincipal ([string]$payload.group)
$group = Get-ManagedGroup ([string]$groupPrincipal.distinguishedName)
$desired = @{}
foreach ($identity in @($payload.members | Where-Object { $null -ne $_ })) {
    $principal = Resolve-ADPrincipal ([string]$identity)
    $dn = [string]$principal.distinguishedName
    if ($desired.ContainsKey($dn)) {
        throw "multiple member identities resolve to '$dn'"
    }
    $desired[$dn] = [string]$identity
}

foreach ($dn in $desired.Keys) {
    if (@($group.member) -notcontains $dn) {
        Add-ADGroupMember -Identity $group.distinguishedName -Members $dn @serverParams -ErrorAction Stop
    }
}
foreach ($dn in @($group.member | Where-Object { $null -ne $_ })) {
    if (-not $desired.ContainsKey([string]$dn)) {
        Remove-ADGroupMember -Identity $group.distinguishedName -Members $dn -Confirm:$false @serverParams -ErrorAction Stop
    }
}

Get-GroupMembersResult $group @($payload.members | Where-Object { $null -ne $_ }) | ConvertTo-Json -Compress