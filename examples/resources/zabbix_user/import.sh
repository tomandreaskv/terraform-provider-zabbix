# Zabbix objects are imported by their numeric id, which the frontend shows
# in the URL of the object's configuration form.
terraform import zabbix_user.alerts 4

# The password is write-only in the Zabbix API, so it imports as empty. Keep
# it in the configuration; the next apply sends it again.
