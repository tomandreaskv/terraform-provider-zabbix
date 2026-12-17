resource "zabbix_hostgroup" "app" {
  name = "Innovasjonsdag/App"
}

resource "zabbix_usergroup" "alerts" {
  name       = "innovasjonsdag-varsling"
  gui_access = "internal"

  hostgroup_rights {
    hostgroup_id = zabbix_hostgroup.app.id
    permission   = "read"
  }
}
