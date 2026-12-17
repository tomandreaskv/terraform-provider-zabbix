package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/tpretz/terraform-provider-zabbix/internal/zabbix"
)

func TestAccResourceUsergroup(t *testing.T) {
	skip := skipBelow(t, zabbix.V62)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckAllDestroyed,
		Steps: []resource.TestStep{
			{ // S9: built from its minimum, every default observed
				SkipFunc: skip,
				Config: `
resource "zabbix_usergroup" "testusergrp" {
	name = "test-usergroup"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "name", "test-usergroup"),
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "gui_access", "default"),
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "enabled", "true"),
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "debug_mode", "false"),
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "hostgroup_rights.#", "0"),
				),
			},
			{ // U: every scalar changed, plus one right
				SkipFunc: skip,
				Config: `
resource "zabbix_hostgroup" "testugrp" {
	name = "test-usergroup-hostgroup"
}

resource "zabbix_usergroup" "testusergrp" {
	name       = "test-usergroup-renamed"
	gui_access = "internal"
	enabled    = false
	debug_mode = true

	hostgroup_rights {
		hostgroup_id = zabbix_hostgroup.testugrp.id
		permission   = "read"
	}
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "name", "test-usergroup-renamed"),
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "gui_access", "internal"),
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "enabled", "false"),
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "debug_mode", "true"),
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "hostgroup_rights.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("zabbix_usergroup.testusergrp", "hostgroup_rights.*", map[string]string{
						"permission": "read",
					}),
				),
			},
			{ // the hash covers permission: changing it alone must reach the server
				SkipFunc: skip,
				Config: `
resource "zabbix_hostgroup" "testugrp" {
	name = "test-usergroup-hostgroup"
}

resource "zabbix_usergroup" "testusergrp" {
	name       = "test-usergroup-renamed"
	gui_access = "internal"
	enabled    = false
	debug_mode = true

	hostgroup_rights {
		hostgroup_id = zabbix_hostgroup.testugrp.id
		permission   = "read_write"
	}
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "hostgroup_rights.#", "1"),
					resource.TestCheckTypeSetElemNestedAttrs("zabbix_usergroup.testusergrp", "hostgroup_rights.*", map[string]string{
						"permission": "read_write",
					}),
				),
			},
			{ // C: plural, with a deny alongside
				SkipFunc: skip,
				Config: `
resource "zabbix_hostgroup" "testugrp" {
	name = "test-usergroup-hostgroup"
}

resource "zabbix_hostgroup" "testugrp2" {
	name = "test-usergroup-hostgroup2"
}

resource "zabbix_usergroup" "testusergrp" {
	name       = "test-usergroup-renamed"
	gui_access = "internal"
	enabled    = false
	debug_mode = true

	hostgroup_rights {
		hostgroup_id = zabbix_hostgroup.testugrp.id
		permission   = "read_write"
	}

	hostgroup_rights {
		hostgroup_id = zabbix_hostgroup.testugrp2.id
		permission   = "deny"
	}
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "hostgroup_rights.#", "2"),
				),
			},
			{ // import round trip
				SkipFunc:          skip,
				ResourceName:      "zabbix_usergroup.testusergrp",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{ // R: back to the minimum, every line deleted, defaults restored on the server
				SkipFunc: skip,
				Config: `
resource "zabbix_usergroup" "testusergrp" {
	name = "test-usergroup-renamed"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "gui_access", "default"),
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "enabled", "true"),
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "debug_mode", "false"),
					resource.TestCheckResourceAttr("zabbix_usergroup.testusergrp", "hostgroup_rights.#", "0"),
				),
			},
		},
	})
}
