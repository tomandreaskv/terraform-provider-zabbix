package provider

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/tpretz/terraform-provider-zabbix/internal/zabbix"
)

// MEDIATYPE_SECURITY_LOOKUP maps the Terraform smtp_security value onto
// Zabbix's smtp_security code.
var MEDIATYPE_SECURITY_LOOKUP = map[string]int{
	"none":     0,
	"starttls": 1,
	"ssl_tls":  2,
}
var MEDIATYPE_SECURITY_LOOKUP_REV = map[int]string{}
var MEDIATYPE_SECURITY_LOOKUP_ARR = []string{}

// generate the reverse map and value list
var _ = func() bool {
	for k, v := range MEDIATYPE_SECURITY_LOOKUP {
		MEDIATYPE_SECURITY_LOOKUP_REV[v] = k
		MEDIATYPE_SECURITY_LOOKUP_ARR = append(MEDIATYPE_SECURITY_LOOKUP_ARR, k)
	}
	// map iteration order is random; sort so that the generated documentation
	// and validation messages are stable between builds
	sort.Strings(MEDIATYPE_SECURITY_LOOKUP_ARR)
	return true
}()

// resourceMediatype terraform resource handler
func resourceMediatype() *schema.Resource {
	return &schema.Resource{
		Description: "Manages an email media type: the transport an action uses to send a message to a user. " +
			"Only the email transport without SMTP authentication is supported. Other transports, SMTP passwords " +
			"and OAuth are not managed here, and properties not listed are left as the server has them.",
		Create: resourceMediatypeCreate,
		Read:   resourceMediatypeRead,
		Update: resourceMediatypeUpdate,
		Delete: resourceMediatypeDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Schema: map[string]*schema.Schema{
			"name": &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringIsNotWhiteSpace,
				Description:  "Media type name, unique across the Zabbix server",
				Required:     true,
			},
			"enabled": &schema.Schema{
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Whether the media type is enabled. A disabled media type sends nothing, and Zabbix does not report an error when an action uses one.",
			},
			"smtp_server": &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringIsNotWhiteSpace,
				Description:  "SMTP server host name or address",
				Required:     true,
			},
			"smtp_port": &schema.Schema{
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      25,
				ValidateFunc: validation.IntBetween(1, 65535),
				Description:  "SMTP server port.",
			},
			"smtp_helo": &schema.Schema{
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "localhost",
				ValidateFunc: validation.StringIsNotWhiteSpace,
				Description:  "Name Zabbix announces itself with in the SMTP HELO command.",
			},
			"smtp_email": &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringIsNotWhiteSpace,
				Description:  "Address the notifications are sent from",
				Required:     true,
			},
			"smtp_security": &schema.Schema{
				Type:         schema.TypeString,
				Optional:     true,
				Default:      MEDIATYPE_SECURITY_LOOKUP_REV[0],
				ValidateFunc: validation.StringInSlice(MEDIATYPE_SECURITY_LOOKUP_ARR, false),
				Description: "Connection security to the SMTP server, one of: " +
					strings.Join(MEDIATYPE_SECURITY_LOOKUP_ARR, ", ") + ".",
			},
		},
	}
}

// buildMediatype turns resource data into the API client's media type struct.
func buildMediatype(d *schema.ResourceData) *zabbix.MediaType {
	return &zabbix.MediaType{
		Name:         d.Get("name").(string),
		Type:         zabbix.MediaTypeEmail,
		Status:       boolToInt(!d.Get("enabled").(bool)),
		SMTPServer:   d.Get("smtp_server").(string),
		SMTPPort:     d.Get("smtp_port").(int),
		SMTPHelo:     d.Get("smtp_helo").(string),
		SMTPEmail:    d.Get("smtp_email").(string),
		SMTPSecurity: MEDIATYPE_SECURITY_LOOKUP[d.Get("smtp_security").(string)],
	}
}

// terraform mediatype create function
func resourceMediatypeCreate(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)

	items := zabbix.MediaTypes{*buildMediatype(d)}
	if err := api.MediaTypesCreate(items); err != nil {
		return err
	}

	log.Trace("created mediatype: %+v", items[0])

	d.SetId(items[0].MediaTypeID)

	return resourceMediatypeRead(d, m)
}

// terraform mediatype read function
func resourceMediatypeRead(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)

	log.Debug("Lookup of mediatype with id %s", d.Id())

	types, err := api.MediaTypesGet(zabbix.Params{"mediatypeids": d.Id()})
	if err != nil {
		return err
	}

	if len(types) < 1 {
		d.SetId("")
		return nil
	}
	if len(types) > 1 {
		return fmt.Errorf("multiple mediatypes found")
	}
	t := types[0]

	log.Debug("Got mediatype: %+v", t)

	if t.Type != zabbix.MediaTypeEmail {
		return fmt.Errorf("mediatype %s is not an email media type (type %d); zabbix_mediatype only manages email", t.MediaTypeID, t.Type)
	}

	d.SetId(t.MediaTypeID)
	d.Set("name", t.Name)
	d.Set("enabled", t.Status == 0)
	d.Set("smtp_server", t.SMTPServer)
	d.Set("smtp_port", t.SMTPPort)
	d.Set("smtp_helo", t.SMTPHelo)
	d.Set("smtp_email", t.SMTPEmail)
	d.Set("smtp_security", MEDIATYPE_SECURITY_LOOKUP_REV[t.SMTPSecurity])

	return nil
}

// terraform mediatype update function
func resourceMediatypeUpdate(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)

	t := buildMediatype(d)
	t.MediaTypeID = d.Id()

	if err := api.MediaTypesUpdate(zabbix.MediaTypes{*t}); err != nil {
		return err
	}

	return resourceMediatypeRead(d, m)
}

// terraform mediatype delete function
func resourceMediatypeDelete(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)
	return api.MediaTypesDeleteByIds([]string{d.Id()})
}
