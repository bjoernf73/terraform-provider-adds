package ad

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSysvolFilesPayloadPreviousPaths(t *testing.T) {
	for _, paths := range [][]string{nil, {}, {"old.txt", "nested/old.txt"}} {
		input := SysvolFilesInput{PreviousPaths: paths}
		encoded, err := json.Marshal(input.payload())
		if err != nil {
			t.Fatal(err)
		}
		var decoded struct {
			PreviousPaths []string `json:"previous_paths"`
		}
		if err := json.Unmarshal(encoded, &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded.PreviousPaths == nil || !reflect.DeepEqual(decoded.PreviousPaths, append([]string{}, paths...)) {
			t.Fatalf("previous_paths for %v: %s", paths, encoded)
		}
	}
}

func TestSysvolFilesScriptLifecycle(t *testing.T) {
	pwsh, err := exec.LookPath("pwsh")
	if err != nil {
		t.Skip("pwsh is not available")
	}
	root := t.TempDir()
	content := []byte("SYSVOL fixture")
	hash := sha256.Sum256(content)
	file := SysvolFile{Path: "smoke.txt", Content: base64.StdEncoding.EncodeToString(content), SHA256: hex.EncodeToString(hash[:])}

	run := func(body string, input SysvolFilesInput) SysvolFilesResult {
		t.Helper()
		payload, err := json.Marshal(input.payload())
		if err != nil {
			t.Fatal(err)
		}
		fixture := `$ErrorActionPreference = 'Stop'
` + script(sysvolFilesCommon) + `
function Get-SysvolManagedRoot { return $env:ADDS_SYSVOL_TEST_ROOT }
$payload = [Text.Encoding]::UTF8.GetString([Convert]::FromBase64String('` + base64.StdEncoding.EncodeToString(payload) + `')) | ConvertFrom-Json
` + script(body)
		command := exec.Command(pwsh, "-NoProfile", "-NonInteractive", "-Command", fixture)
		command.Env = append(os.Environ(), "ADDS_SYSVOL_TEST_ROOT="+root)
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("%s failed: %v\n%s", body, err, strings.TrimSpace(string(output)))
		}
		var result SysvolFilesResult
		if err := json.Unmarshal(output, &result); err != nil {
			t.Fatalf("%s returned invalid JSON: %v\n%s", body, err, output)
		}
		return result
	}

	input := SysvolFilesInput{Kind: SysvolTreeNetlogon, Files: []SysvolFile{file}}
	if result := run(sysvolFilesEnsure, input); !result.Exists || !result.Matches {
		t.Fatalf("create result: %+v", result)
	}
	if actual, err := os.ReadFile(filepath.Join(root, file.Path)); err != nil || string(actual) != string(content) {
		t.Fatalf("created file: %q, error: %v", actual, err)
	}
	if result := run(sysvolFilesRead, input); !result.Exists || !result.Matches {
		t.Fatalf("read result: %+v", result)
	}
	input.Files = nil
	input.PreviousPaths = []string{file.Path}
	if result := run(sysvolFilesEnsure, input); !result.Exists || !result.Matches {
		t.Fatalf("update result: %+v", result)
	}
	if _, err := os.Stat(filepath.Join(root, file.Path)); !os.IsNotExist(err) {
		t.Fatalf("previous file was not removed: %v", err)
	}
	input.PreviousPaths = nil
	if result := run(sysvolFilesDelete, input); result.Exists {
		t.Fatalf("delete result: %+v", result)
	}
	input.Files = []SysvolFile{file}
	if result := run(sysvolFilesEnsure, input); !result.Exists || !result.Matches {
		t.Fatalf("recreate result: %+v", result)
	}
	input.PreviousPaths = []string{file.Path}
	if result := run(sysvolFilesDelete, input); result.Exists {
		t.Fatalf("delete populated result: %+v", result)
	}
	if _, err := os.Stat(filepath.Join(root, file.Path)); !os.IsNotExist(err) {
		t.Fatalf("deleted file still exists: %v", err)
	}
}
