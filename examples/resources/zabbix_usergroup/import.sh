# Zabbix objects are imported by their numeric id, which the frontend shows
# in the URL of the object's configuration form.
terraform import zabbix_usergroup.alerts 14

# Group membership is not imported or managed; members stay as they are.
