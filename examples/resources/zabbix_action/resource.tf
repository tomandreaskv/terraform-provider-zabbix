resource "zabbix_hostgroup" "prod" {
  name = "Production"
}

resource "zabbix_usergroup" "ops" {
  name = "ops"

  # Without read access to the host group the group is never notified,
  # and Zabbix does not say why.
  hostgroup_rights {
    hostgroup_id = zabbix_hostgroup.prod.id
    permission   = "read"
  }
}

resource "zabbix_mediatype" "mail" {
  name        = "Mail"
  smtp_server = "smtp.example.com"
  smtp_email  = "zabbix@example.com"
}

resource "zabbix_action" "notify" {
  name          = "Notify ops on problems in Production"
  hostgroup_ids = [zabbix_hostgroup.prod.id]
  usergroup_ids = [zabbix_usergroup.ops.id]
  mediatype_id  = zabbix_mediatype.mail.id

  subject = "Problem: {EVENT.NAME}"
  message = "{TRIGGER.NAME} on {HOST.NAME}, severity {EVENT.SEVERITY}"
}
