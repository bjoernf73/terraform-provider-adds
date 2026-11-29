$serverParams = Get-ServerParams
try {
    $group = Get-ManagedGroup ([string]$payload.group)
}
catch [Microsoft.ActiveDirectory.Management.ADIdentityNotFoundException] {
    [pscustomobject]@{ exists = $false } | ConvertTo-Json -Compress
    return
}

foreach ($dn in @($group.member | Where-Object { $null -ne $_ })) {
    Remove-ADGroupMember -Identity $group.distinguishedName -Members $dn -Confirm:$false @serverParams -ErrorAction Stop
}
[pscustomobject]@{ exists = $false } | ConvertTo-Json -Compress