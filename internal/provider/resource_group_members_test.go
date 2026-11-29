package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccGroupMembersResource(t *testing.T) {
	suffix := acctest.RandStringFromCharSet(6, acctest.CharSetAlphaNum)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccGroupMembersConfig(suffix, "adds_group.first.distinguished_name"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("adds_group_members.test", "members.#", "1"),
					resource.TestCheckResourceAttrSet("adds_group_members.test", "id"),
					resource.TestCheckResourceAttrSet("adds_group_members.test", "group_dn"),
				),
			},
			{ResourceName: "adds_group_members.test", ImportState: true, ImportStateVerify: true},
			{
				Config: testAccGroupMembersConfig(suffix, "adds_group.second.distinguished_name"),
				Check:  resource.TestCheckResourceAttr("adds_group_members.test", "members.#", "1"),
			},
			{
				Config: testAccGroupMembersConfig(suffix, ""),
				Check:  resource.TestCheckResourceAttr("adds_group_members.test", "members.#", "0"),
			},
		},
	})
}

func testAccGroupMembersConfig(suffix, members string) string {
	return testAccProviderConfig() + fmt.Sprintf(`
resource "adds_organizational_unit" "test" {
  path = "adds-acc-members-%[1]s"
  delete_subtree = true
}
resource "adds_group" "target" {
  name = "target-%[1]s"
  path = adds_organizational_unit.test.path
}
resource "adds_group" "first" {
  name = "first-%[1]s"
  path = adds_organizational_unit.test.path
}
resource "adds_group" "second" {
  name = "second-%[1]s"
  path = adds_organizational_unit.test.path
}
resource "adds_group_members" "test" {
  group = adds_group.target.id
  members = [%[2]s]
}
`, suffix, members)
}
