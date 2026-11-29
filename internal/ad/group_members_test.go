package ad

import (
	"os/exec"
	"strings"
	"testing"
)

func TestGroupMembersScripts(t *testing.T) {
	pwsh, err := exec.LookPath("pwsh")
	if err != nil {
		t.Skip("pwsh is not available")
	}

	fixture := `
$ErrorActionPreference = 'Stop'
Add-Type 'namespace Microsoft.ActiveDirectory.Management { public class ADIdentityNotFoundException : System.Exception {} }'
$script:current = @('CN=Alice,DC=example', 'CN=Old,DC=example')
$script:changes = [System.Collections.Generic.List[string]]::new()
$script:missing = $false
function Get-ServerParams { return @{} }
function Get-ADGroup {
    param($Identity, $Properties)
    if ($script:missing) { throw [Microsoft.ActiveDirectory.Management.ADIdentityNotFoundException]::new() }
    return [pscustomobject]@{ distinguishedName = 'CN=Group,DC=example'; objectGUID = 'group-guid'; member = $script:current }
}
function Resolve-ADPrincipal([string]$Identity) {
    switch ($Identity) {
        'group' { return [pscustomobject]@{ distinguishedName = 'CN=Group,DC=example' } }
        'alice' { return [pscustomobject]@{ distinguishedName = 'CN=Alice,DC=example' } }
        'alice-alias' { return [pscustomobject]@{ distinguishedName = 'CN=Alice,DC=example' } }
        'bob' { return [pscustomobject]@{ distinguishedName = 'CN=Bob,DC=example' } }
        'gone' { throw "no directory object found for identity 'gone'" }
        default { throw 'lookup failed' }
    }
}
function Add-ADGroupMember { param($Identity, $Members) $script:changes.Add("add:$Members") }
function Remove-ADGroupMember { param($Identity, $Members, $Confirm) $script:changes.Add("remove:$Members") }
`

	for _, tc := range []struct {
		name, body, setup, assertions string
	}{
		{"reconcile", "group_members_ensure.ps1", `$payload = @{ group = 'group'; members = @('alice', 'bob') }`, `
if (($script:changes -join ',') -ne 'add:CN=Bob,DC=example,remove:CN=Old,DC=example') { throw "unexpected changes: $script:changes" }
if (@($result.members).Count -ne 2) { throw 'expected two members' }`},
		{"empty", "group_members_ensure.ps1", `$script:current = $null; $payload = @{ group = 'group'; members = @() }`, `
if ($script:changes.Count -ne 0 -or @($result.members).Count -ne 0) { throw 'empty group was not preserved' }`},
		{"drift", "group_members_read.ps1", `$payload = @{ group = 'group-guid'; members = @('alice', 'gone') }`, `
if (@($result.members).Count -ne 2 -or $result.members -notcontains 'alice' -or $result.members -notcontains 'CN=Old,DC=example') { throw "unexpected members: $($result.members)" }`},
		{"read empty", "group_members_read.ps1", `$script:current = $null; $payload = @{ group = 'group-guid'; members = @() }`, `
if ($null -eq $result.members -or @($result.members).Count -ne 0) { throw 'expected an empty members array' }`},
		{"read one", "group_members_read.ps1", `$script:current = @('CN=Alice,DC=example'); $payload = @{ group = 'group-guid'; members = @('alice') }`, `
if ($result.members -isnot [array] -or $result.members.Count -ne 1 -or $result.members[0] -ne 'alice') { throw 'expected a one-element members array' }`},
		{"missing group", "group_members_read.ps1", `$script:missing = $true; $payload = @{ group = 'group-guid'; members = @() }`, `
if ($result.exists) { throw 'missing group exists' }`},
		{"delete", "group_members_delete.ps1", `$payload = @{ group = 'group-guid' }`, `
if ($script:changes.Count -ne 2 -or $result.exists) { throw 'members were not removed' }`},
		{"duplicate aliases", "group_members_ensure.ps1", `$payload = @{ group = 'group'; members = @('alice', 'alice-alias') }`, ""},
		{"lookup failure", "group_members_ensure.ps1", `$payload = @{ group = 'group'; members = @('bob', 'broken') }`, ""},
		{"read lookup failure", "group_members_read.ps1", `$payload = @{ group = 'group-guid'; members = @('broken') }`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := script(tc.body)
			operation := "$result = (& {\n" + body + "\n} | ConvertFrom-Json)\n" + tc.assertions
			if tc.assertions == "" {
				operation = "$failed = $false\ntry { & {\n" + body + "\n} } catch { $failed = $true }\nif (-not $failed -or $script:changes.Count -ne 0) { throw 'expected failure before changes' }"
			}
			command := exec.Command(pwsh, "-NoProfile", "-NonInteractive", "-Command", fixture+"\n"+script("group_members_common.ps1")+"\n"+tc.setup+"\n"+operation)
			output, err := command.CombinedOutput()
			if err != nil {
				t.Fatalf("PowerShell failed: %v\n%s", err, strings.TrimSpace(string(output)))
			}
		})
	}
}
