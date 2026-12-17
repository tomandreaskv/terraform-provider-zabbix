package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/tpretz/terraform-provider-zabbix/internal/zabbix"
)

// testAccUserFixture is what every step of TestAccResourceUser shares: the
// groups and the media type a user refers to by id.
const testAccUserFixture = `
resource "zabbix_usergroup" "testuser1" {
	name = "test-user-group1"
}

resource "zabbix_usergroup" "testuser2" {
	name = "test-user-group2"
}

resource "zabbix_mediatype" "testuser" {
	name        = "test-user-mediatype"
	smtp_server = "mailpit"
	smtp_email  = "zabbix@test.local"
}
`

func TestAccResourceUser(t *testing.T) {
	skip := skipBelow(t, zabbix.V70)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckAllDestroyed,
		Steps: []resource.TestStep{
			{ // S9: built from its minimum
				SkipFunc: skip,
				Config: testAccUserFixture + `
resource "zabbix_user" "testuser" {
	username      = "test-user"
	password      = "Xq7!vLm2#pRt9zKd"
	roleid        = "1"
	usergroup_ids = [zabbix_usergroup.testuser1.id]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_user.testuser", "username", "test-user"),
					resource.TestCheckResourceAttr("zabbix_user.testuser", "roleid", "1"),
					resource.TestCheckResourceAttr("zabbix_user.testuser", "usergroup_ids.#", "1"),
					resource.TestCheckResourceAttr("zabbix_user.testuser", "medias.#", "0"),
				),
			},
			{ // U: every attribute changed
				SkipFunc: skip,
				Config: testAccUserFixture + `
resource "zabbix_user" "testuser" {
	username      = "test-user-renamed"
	password      = "Bn4%wQs8&hYe5cTa"
	roleid        = "2"
	usergroup_ids = [zabbix_usergroup.testuser1.id, zabbix_usergroup.testuser2.id]

	medias {
		mediatype_id = zabbix_mediatype.testuser.id
		sendto       = ["one@test.local", "two@test.local"]
		active       = false
		severity     = 48
		period       = "1-5,09:00-17:00"
	}
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_user.testuser", "username", "test-user-renamed"),
					resource.TestCheckResourceAttr("zabbix_user.testuser", "roleid", "2"),
					resource.TestCheckResourceAttr("zabbix_user.testuser", "usergroup_ids.#", "2"),
					resource.TestCheckResourceAttr("zabbix_user.testuser", "medias.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("zabbix_user.testuser", "medias.*", map[string]string{
						"sendto.#": "2",
						"sendto.0": "one@test.local",
						"sendto.1": "two@test.local",
						"active":   "false",
						"severity": "48",
						"period":   "1-5,09:00-17:00",
					}),
				),
			},
			{ // the password is write-only, so it is the one thing import cannot return
				SkipFunc:                skip,
				ResourceName:            "zabbix_user.testuser",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			{ // R1: the media's optional lines deleted, defaults must reach the server
				SkipFunc: skip,
				Config: testAccUserFixture + `
resource "zabbix_user" "testuser" {
	username      = "test-user-renamed"
	password      = "Bn4%wQs8&hYe5cTa"
	roleid        = "2"
	usergroup_ids = [zabbix_usergroup.testuser1.id, zabbix_usergroup.testuser2.id]

	medias {
		mediatype_id = zabbix_mediatype.testuser.id
		sendto       = ["one@test.local"]
	}
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_user.testuser", "medias.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("zabbix_user.testuser", "medias.*", map[string]string{
						"sendto.#": "1",
						"active":   "true",
						"severity": "63",
						"period":   "1-7,00:00-24:00",
					}),
				),
			},
		},
	})
}
