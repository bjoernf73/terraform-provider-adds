package ad

import (
	"os/exec"
	"strings"
	"testing"
)

func TestRawGPLinksDistinguishesEmptyAndMissing(t *testing.T) {
	pwsh, err := exec.LookPath("pwsh")
	if err != nil {
		t.Skip("pwsh is not available")
	}
	fixture := `
$ErrorActionPreference = 'Stop'
$script:present = $true
$script:link = ''
function Get-ADDSEntry { param($DistinguishedName, $Attributes) if ($script:present) { return [pscustomobject]@{} } }
function Get-ADDSString { param($Entry, $Name) return $script:link }
` + script("gpo_link_ldap_common.ps1") + `
$empty = Get-ADDSRawGPLinks -TargetDN 'OU=Empty,DC=example'
if ($null -eq $empty -or @($empty).Count -ne 0) { throw 'existing target with no links must return an empty array' }
$script:link = '[LDAP://CN={11111111-1111-1111-1111-111111111111},DC=example;0][LDAP://CN={22222222-2222-2222-2222-222222222222},DC=example;2]'
$links = Get-ADDSRawGPLinks -TargetDN 'OU=Linked,DC=example'
if (@($links).Count -ne 2 -or $links[0].Flags -ne 2 -or $links[1].Flags -ne 0) { throw 'links must be returned in precedence order' }
$script:present = $false
if ($null -ne (Get-ADDSRawGPLinks -TargetDN 'OU=Missing,DC=example')) { throw 'missing target must return null' }
$script:present = $true
$script:link = ''
function Get-DomainDN { return 'DC=example' }
function Convert-PathToDN { param($Path, $DomainDN) return $Path }
function Resolve-ADDSGPOLink { param($Identity, $DomainDN) return [pscustomobject]@{ Guid = '11111111-1111-1111-1111-111111111111'; DN = 'CN={11111111-1111-1111-1111-111111111111},DC=example' } }
function Set-ADDSAttribute { param($DistinguishedName, $Name, $Values) $script:link = $Values[0] }
function Get-ADDSGPOLinks { param($TargetDN, $DomainDN) return [pscustomobject]@{ links = @([pscustomobject]@{ gpo_guid = '11111111-1111-1111-1111-111111111111'; gpo_name = 'Test GPO'; order = 1 }) } }
$payload = @{ target = 'OU=Empty,DC=example'; gpo = 'test'; enabled = $true; enforced = $false; monitor_order = $false; order = $null }
$result = (& {
` + script("gpo_single_link_ensure.ps1") + `
} | ConvertFrom-Json)
if (-not $result.exists -or $result.current_order -ne 1 -or $script:link -notmatch 'LDAP://') { throw 'creating a first link failed' }
`
	command := exec.Command(pwsh, "-NoProfile", "-NonInteractive", "-Command", fixture)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("PowerShell failed: %v\n%s", err, strings.TrimSpace(string(output)))
	}
}
