resource "zabbix_mediatype" "mailpit" {
  name        = "Email (Mailpit)"
  smtp_server = "mailpit"
  smtp_port   = 1025
  smtp_email  = "zabbix@innovasjonsdag.local"
}
