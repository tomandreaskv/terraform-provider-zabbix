# Zabbix objects are imported by their numeric id, which the frontend shows
# in the URL of the object's configuration form.
terraform import zabbix_mediatype.mailpit 1

# Only email media types can be imported; one of another transport fails the
# read. SMTP passwords are not managed, so imported media types with
# authentication keep what the server has.
