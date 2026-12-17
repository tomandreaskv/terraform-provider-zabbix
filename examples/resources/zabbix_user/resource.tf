variable "user_password" {
  type      = string
  sensitive = true
}

resource "zabbix_hostgroup" "app" {
  name = "Innovasjonsdag/App"
}

# Users are notified only for hosts their groups can read.
resource "zabbix_usergroup" "alerts" {
  name = "innovasjonsdag-varsling"

  hostgroup_rights {
    hostgroup_id = zabbix_hostgroup.app.id
    permission   = "read"
  }
}

resource "zabbix_mediatype" "mailpit" {
  name        = "Email (Mailpit)"
  smtp_server = "mailpit"
  smtp_port   = 1025
  smtp_email  = "zabbix@innovasjonsdag.local"
}

resource "zabbix_user" "alerts" {
  username      = "testbruker"
  password      = var.user_password
  roleid        = "1" # "User role" on a default installation
  usergroup_ids = [zabbix_usergroup.alerts.id]

  medias {
    mediatype_id = zabbix_mediatype.mailpit.id
    sendto       = ["test@innovasjonsdag.local"]
  }
}
