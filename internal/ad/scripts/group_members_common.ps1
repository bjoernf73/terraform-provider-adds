function Get-ManagedGroup([string]$Identity) {
    $serverParams = Get-ServerParams
    return Get-ADGroup -Identity $Identity -Properties member @serverParams -ErrorAction Stop
}

function Get-GroupMembersResult($Group, [string[]]$Members) {
    return [pscustomobject]@{
        exists = $true
        group_dn = [string]$Group.distinguishedName
        group_guid = [string]$Group.objectGUID
        members = @($Members)
    }
}