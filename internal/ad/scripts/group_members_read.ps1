try {
    $group = Get-ManagedGroup ([string]$payload.group)
}
catch [Microsoft.ActiveDirectory.Management.ADIdentityNotFoundException] {
    [pscustomobject]@{ exists = $false } | ConvertTo-Json -Compress
    return
}

$known = @{}
foreach ($identity in @($payload.members | Where-Object { $null -ne $_ })) {
    try {
        $principal = Resolve-ADPrincipal ([string]$identity)
        $known[[string]$principal.distinguishedName] = [string]$identity
    }
    catch [Microsoft.ActiveDirectory.Management.ADIdentityNotFoundException] {
    }
    catch {
        if ($_.Exception.Message -notlike "no directory object found for identity '*" -and
            $_.Exception.Message -notlike "no directory object has SID '*") { throw }
    }
}

$members = @(
    foreach ($dn in @($group.member | Where-Object { $null -ne $_ })) {
        if ($known.ContainsKey([string]$dn)) { $known[[string]$dn] }
        else { [string]$dn }
    }
)
Get-GroupMembersResult $group $members | ConvertTo-Json -Compress