package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/tpretz/terraform-provider-zabbix/internal/zabbix"
)

// testAccActionFixture is what every step of TestAccResourceAction shares:
// the objects an action refers to by id.
const testAccActionFixture = `
resource "zabbix_hostgroup" "testaction1" {
	name = "test-action-group1"
}

resource "zabbix_hostgroup" "testaction2" {
	name = "test-action-group2"
}

resource "zabbix_host" "testaction" {
	host   = "test-action-host"
	groups = [zabbix_hostgroup.testaction1.id]
	interface {
		type = "agent"
		ip   = "127.0.0.1"
	}
}

resource "zabbix_usergroup" "testaction1" {
	name = "test-action-ugroup1"
}

resource "zabbix_usergroup" "testaction2" {
	name = "test-action-ugroup2"
}

resource "zabbix_mediatype" "testaction" {
	name        = "test-action-mediatype"
	smtp_server = "mailpit"
	smtp_email  = "zabbix@test.local"
}
`

func TestAccResourceAction(t *testing.T) {
	skip := skipBelow(t, zabbix.V62)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckAllDestroyed,
		Steps: []resource.TestStep{
			{ // S9: built from its minimum
				SkipFunc: skip,
				Config: testAccActionFixture + `
resource "zabbix_action" "testaction" {
	name          = "test-action"
	hostgroup_ids = [zabbix_hostgroup.testaction1.id]
	usergroup_ids = [zabbix_usergroup.testaction1.id]
	mediatype_id  = zabbix_mediatype.testaction.id
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_action.testaction", "name", "test-action"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "enabled", "true"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "hostgroup_ids.#", "1"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "host_ids.#", "0"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "usergroup_ids.#", "1"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "user_ids.#", "0"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "subject", ""),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "notify_recovery", "true"),
				),
			},
			{ // U: every attribute changed
				SkipFunc: skip,
				Config: testAccActionFixture + `
resource "zabbix_action" "testaction" {
	name            = "test-action-renamed"
	enabled         = false
	hostgroup_ids   = [zabbix_hostgroup.testaction1.id, zabbix_hostgroup.testaction2.id]
	host_ids        = [zabbix_host.testaction.id]
	usergroup_ids   = [zabbix_usergroup.testaction2.id]
	user_ids        = ["1"]
	mediatype_id    = "0"
	subject         = "Problem: {EVENT.NAME}"
	message         = "{TRIGGER.NAME} on {HOST.NAME}"
	notify_recovery = false
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_action.testaction", "name", "test-action-renamed"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "enabled", "false"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "hostgroup_ids.#", "2"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "host_ids.#", "1"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "usergroup_ids.#", "1"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "user_ids.#", "1"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "mediatype_id", "0"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "subject", "Problem: {EVENT.NAME}"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "message", "{TRIGGER.NAME} on {HOST.NAME}"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "notify_recovery", "false"),
				),
			},
			{
				SkipFunc:          skip,
				ResourceName:      "zabbix_action.testaction",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{ // R1: the optional lines deleted, defaults must reach the server
				SkipFunc: skip,
				Config: testAccActionFixture + `
resource "zabbix_action" "testaction" {
	name          = "test-action-renamed"
	hostgroup_ids = [zabbix_hostgroup.testaction1.id]
	usergroup_ids = [zabbix_usergroup.testaction2.id]
	mediatype_id  = zabbix_mediatype.testaction.id
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_action.testaction", "enabled", "true"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "host_ids.#", "0"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "user_ids.#", "0"),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "subject", ""),
					resource.TestCheckResourceAttr("zabbix_action.testaction", "notify_recovery", "true"),
				),
			},
		},
	})
}
