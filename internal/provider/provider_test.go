package provider

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

func TestExpandProviderConfigRetainsPowerShellScripts(t *testing.T) {
	cfg, diags := expandProviderConfig(addsProviderModel{
		Transport:               types.StringValue("local"),
		RetainPowerShellScripts: types.BoolValue(true),
	})
	if diags.HasError() {
		t.Fatalf("expandProviderConfig: %v", diags)
	}
	if !cfg.RetainPowerShellScripts {
		t.Fatal("retain_powershell_scripts was not propagated to config")
	}
}

func TestTerraformConfigurationsCoverResources(t *testing.T) {
	resources := make(map[string]int)
	err := filepath.WalkDir(filepath.Join("..", "..", "test"), func(filename string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if strings.HasPrefix(entry.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(filename) != ".tf" {
			return nil
		}
		content, err := os.ReadFile(filename)
		if err != nil {
			return err
		}
		file, diags := hclsyntax.ParseConfig(content, filename, hcl.InitialPos)
		if diags.HasErrors() {
			return fmt.Errorf("parsing %s: %s", filename, diags.Error())
		}
		body, ok := file.Body.(*hclsyntax.Body)
		if !ok {
			return fmt.Errorf("parsing %s: unexpected body type %T", filename, file.Body)
		}
		for _, block := range body.Blocks {
			if block.Type != "resource" || len(block.Labels) != 2 {
				continue
			}
			name := block.Labels[0]
			resources[name]++
			if name == "adds_access_rule" {
				t.Errorf("%s uses deprecated resource %s", filename, name)
			}
			if name == "adds_kds_root_key" {
				if filepath.Clean(filename) != filepath.Join("..", "..", "test", "showcase", "main.tf") {
					t.Errorf("%s: KDS root key must only be declared in the showcase root", filename)
				}
				if block.Body.Attributes["count"] != nil || block.Body.Attributes["for_each"] != nil {
					t.Errorf("%s: KDS root key must not use count or for_each", filename)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if resources["adds_kds_root_key"] != 1 {
		t.Errorf("expected exactly one KDS root key declaration, got %d", resources["adds_kds_root_key"])
	}
	ctx := context.Background()
	for _, constructor := range New("test")().Resources(ctx) {
		instance := constructor()
		var metadata resource.MetadataResponse
		instance.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "adds"}, &metadata)
		var schema resource.SchemaResponse
		instance.Schema(ctx, resource.SchemaRequest{}, &schema)
		if schema.Diagnostics.HasError() {
			t.Errorf("schema for %s: %v", metadata.TypeName, schema.Diagnostics)
			continue
		}
		if schema.Schema.DeprecationMessage == "" && resources[metadata.TypeName] == 0 {
			t.Errorf("%s is missing from Terraform test configurations", metadata.TypeName)
		}
	}
}

// testAccProtoV6ProviderFactories serves the in-process provider to the acceptance
// test framework under the name "adds".
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"adds": providerserver.NewProtocol6WithError(New("test")()),
}

// testAccPreCheck skips acceptance tests unless a target host is configured. Acceptance
// tests are opt-in via TF_ACC and require a reachable domain controller.
func testAccPreCheck(t *testing.T) {
	t.Helper()

	if os.Getenv("ADDS_HOST") == "" {
		t.Skip("ADDS_HOST is not set; skipping acceptance test")
	}

	transport := strings.ToLower(testAccEnv("ADDS_TRANSPORT", "winrm"))
	if os.Getenv("ADDS_USERNAME") == "" {
		t.Fatal("ADDS_USERNAME must be set for acceptance tests")
	}
	if transport == "winrm" && strings.ToLower(testAccEnv("ADDS_WINRM_AUTH", "basic")) != "kerberos" && os.Getenv("ADDS_PASSWORD") == "" {
		t.Fatal("ADDS_PASSWORD must be set for WinRM basic/NTLM acceptance tests")
	}
}

func testAccEnv(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// testAccProviderConfig renders a provider block from the ADDS_* environment variables so
// acceptance tests target the same host the rest of the tooling uses.
func testAccProviderConfig() string {
	var b strings.Builder
	b.WriteString("provider \"adds\" {\n")
	fmt.Fprintf(&b, "  transport = %q\n", testAccEnv("ADDS_TRANSPORT", "winrm"))
	fmt.Fprintf(&b, "  host      = %q\n", os.Getenv("ADDS_HOST"))
	fmt.Fprintf(&b, "  username  = %q\n", os.Getenv("ADDS_USERNAME"))

	if password := os.Getenv("ADDS_PASSWORD"); password != "" {
		fmt.Fprintf(&b, "  password  = %q\n", password)
	}
	if port := os.Getenv("ADDS_PORT"); port != "" {
		fmt.Fprintf(&b, "  port      = %s\n", port)
	}
	if dc := os.Getenv("ADDS_DOMAIN_CONTROLLER"); dc != "" {
		fmt.Fprintf(&b, "  domain_controller = %q\n", dc)
	}
	if auth := os.Getenv("ADDS_WINRM_AUTH"); auth != "" {
		fmt.Fprintf(&b, "  winrm_auth = %q\n", auth)
	}
	if realm := os.Getenv("ADDS_WINRM_KERBEROS_REALM"); realm != "" {
		fmt.Fprintf(&b, "  winrm_kerberos_realm = %q\n", realm)
	}
	if conf := os.Getenv("ADDS_WINRM_KERBEROS_CONFIG_PATH"); conf != "" {
		fmt.Fprintf(&b, "  winrm_kerberos_config_path = %q\n", conf)
	}
	if spn := os.Getenv("ADDS_WINRM_KERBEROS_SPN"); spn != "" {
		fmt.Fprintf(&b, "  winrm_kerberos_spn = %q\n", spn)
	}
	if ccache := os.Getenv("ADDS_WINRM_KERBEROS_CCACHE_PATH"); ccache != "" {
		fmt.Fprintf(&b, "  winrm_kerberos_ccache_path = %q\n", ccache)
	}
	if testAccEnvBool("ADDS_WINRM_USE_TLS") {
		b.WriteString("  winrm_use_tls = true\n")
	}
	if testAccEnvBool("ADDS_INSECURE") {
		b.WriteString("  insecure = true\n")
	}

	b.WriteString("}\n")
	return b.String()
}

func testAccEnvBool(name string) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(name)))
	return value == "1" || value == "true" || value == "yes"
}
