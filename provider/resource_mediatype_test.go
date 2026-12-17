package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResourceMediatype(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
		},
		ProviderFactories: testAccProviderFactories,
		CheckDestroy:      testAccCheckAllDestroyed,
		Steps: []resource.TestStep{
			{ // S9: built from its minimum, every default observed
				Config: `
resource "zabbix_mediatype" "testmedia" {
	name        = "test-mediatype"
	smtp_server = "mailpit"
	smtp_email  = "zabbix@test.local"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "name", "test-mediatype"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_server", "mailpit"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_email", "zabbix@test.local"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "enabled", "true"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_port", "25"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_helo", "localhost"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_security", "none"),
				),
			},
			{ // U: every attribute changed
				Config: `
resource "zabbix_mediatype" "testmedia" {
	name          = "test-mediatype-renamed"
	enabled       = false
	smtp_server   = "mail.test.local"
	smtp_port     = 1025
	smtp_helo     = "zabbix.test.local"
	smtp_email    = "alerts@test.local"
	smtp_security = "starttls"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "name", "test-mediatype-renamed"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "enabled", "false"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_server", "mail.test.local"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_port", "1025"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_helo", "zabbix.test.local"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_email", "alerts@test.local"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_security", "starttls"),
				),
			},
			{
				ResourceName:      "zabbix_mediatype.testmedia",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{ // R1: the optional lines deleted, defaults must reach the server
				Config: `
resource "zabbix_mediatype" "testmedia" {
	name        = "test-mediatype-renamed"
	smtp_server = "mail.test.local"
	smtp_email  = "alerts@test.local"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "enabled", "true"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_port", "25"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_helo", "localhost"),
					resource.TestCheckResourceAttr("zabbix_mediatype.testmedia", "smtp_security", "none"),
				),
			},
		},
	})
}
