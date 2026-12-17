package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/tpretz/terraform-provider-zabbix/internal/zabbix"
)

// userMediaHash covers every attribute of a medias element; see "A set's hash
// must cover every user-settable attribute" in CLAUDE.md. sendto is a list,
// which prints deterministically.
func userMediaHash(i interface{}) int {
	return hashElementExcept(i)
}

// resourceUser terraform resource handler
func resourceUser() *schema.Resource {
	return &schema.Resource{
		Description: "Manages a Zabbix user and the media (addresses on a media type) alerts are sent to. " +
			"Requires Zabbix 7.0 or later. An action only notifies a user who can read the host a problem is on, " +
			"so the user's groups need a `hostgroup_rights` entry for that host's group; Zabbix reports no error when they do not.",
		Create: resourceUserCreate,
		Read:   resourceUserRead,
		Update: resourceUserUpdate,
		Delete: resourceUserDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Schema: map[string]*schema.Schema{
			"username": &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringIsNotWhiteSpace,
				Description:  "Login name, unique across the Zabbix server",
				Required:     true,
			},
			"password": &schema.Schema{
				Type:      schema.TypeString,
				Optional:  true,
				Sensitive: true,
				Description: "Password. Write-only in the Zabbix API: it is never read back, so a change made outside " +
					"Terraform is not detected, and it is kept in the Terraform state. Pass it from a variable, never in code. " +
					"May be omitted when every group of the user uses LDAP or has frontend access disabled.",
			},
			"roleid": &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringIsNotWhiteSpace,
				Description:  "ID of the user's role. The ids are the server's, 1 is \"User role\" on a default installation.",
				Required:     true,
			},
			"usergroup_ids": &schema.Schema{
				Type:     schema.TypeSet,
				Required: true,
				MinItems: 1,
				Elem:     &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.StringIsNotWhiteSpace},
				Description: "IDs of the user groups the user belongs to. A user is in at least one group. " +
					"Membership set here replaces what the server has.",
			},
			"medias": &schema.Schema{
				Type:        schema.TypeSet,
				Optional:    true,
				Set:         userMediaHash,
				Description: "Addresses alerts are sent to (unordered). Zabbix replaces the whole set on update, so omitting a block removes that media.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"mediatype_id": &schema.Schema{
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringIsNotWhiteSpace,
							Description:  "ID of the media type used to reach the user.",
						},
						"sendto": &schema.Schema{
							Type:        schema.TypeList,
							Required:    true,
							MinItems:    1,
							Elem:        &schema.Schema{Type: schema.TypeString, ValidateFunc: validation.StringIsNotWhiteSpace},
							Description: "Addresses to send to, for an email media type the email addresses.",
						},
						"active": &schema.Schema{
							Type:        schema.TypeBool,
							Optional:    true,
							Default:     true,
							Description: "Whether the media is enabled.",
						},
						"severity": &schema.Schema{
							Type:         schema.TypeInt,
							Optional:     true,
							Default:      63,
							ValidateFunc: validation.IntBetween(0, 63),
							Description: "Bit mask of the trigger severities the media is used for: 1 not classified, 2 information, " +
								"4 warning, 8 average, 16 high, 32 disaster. The default 63 is all of them.",
						},
						"period": &schema.Schema{
							Type:         schema.TypeString,
							Optional:     true,
							Default:      "1-7,00:00-24:00",
							ValidateFunc: validation.StringIsNotWhiteSpace,
							Description:  "When the media is used, in Zabbix time period syntax. The default is always.",
						},
					},
				},
			},
		},
	}
}

// buildUser turns resource data into the API client's user struct.
func buildUser(d *schema.ResourceData, api *zabbix.API) (*zabbix.User, error) {
	u := zabbix.User{
		Username: d.Get("username").(string),
		RoleID:   d.Get("roleid").(string),
	}

	for _, g := range d.Get("usergroup_ids").(*schema.Set).List() {
		u.UserGroups = append(u.UserGroups, zabbix.UserGroupRef{UserGroupID: g.(string)})
	}

	medias := d.Get("medias").(*schema.Set).List()
	if len(medias) > 0 && api.Config.Version < zabbix.V70 {
		return nil, fmt.Errorf("medias needs Zabbix 7.0 or later, this server is %d", api.Config.Version)
	}
	for _, e := range medias {
		m := e.(map[string]interface{})
		media := zabbix.UserMedia{
			MediaTypeID: m["mediatype_id"].(string),
			Active:      boolToInt(!m["active"].(bool)),
			Severity:    m["severity"].(int),
			Period:      m["period"].(string),
		}
		for _, s := range m["sendto"].([]interface{}) {
			media.SendTo = append(media.SendTo, s.(string))
		}
		u.Medias = append(u.Medias, media)
	}

	return &u, nil
}

// terraform user create function
func resourceUserCreate(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)

	u, err := buildUser(d, api)
	if err != nil {
		return err
	}
	u.Passwd = d.Get("password").(string)

	items := zabbix.Users{*u}
	if err := api.UsersCreate(items); err != nil {
		return err
	}

	log.Trace("created user: %s", items[0].UserID)

	d.SetId(items[0].UserID)

	return resourceUserRead(d, m)
}

// terraform user read function
func resourceUserRead(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)

	log.Debug("Lookup of user with id %s", d.Id())

	users, err := api.UsersGet(zabbix.Params{"userids": d.Id()})
	if err != nil {
		return err
	}

	if len(users) < 1 {
		d.SetId("")
		return nil
	}
	if len(users) > 1 {
		return fmt.Errorf("multiple users found")
	}
	u := users[0]

	d.SetId(u.UserID)
	d.Set("username", u.Username)
	d.Set("roleid", u.RoleID)

	groups := make([]interface{}, len(u.UserGroups))
	for i, g := range u.UserGroups {
		groups[i] = g.UserGroupID
	}
	d.Set("usergroup_ids", schema.NewSet(schema.HashString, groups))

	medias := schema.NewSet(userMediaHash, []interface{}{})
	for _, e := range u.Medias {
		sendto := make([]interface{}, len(e.SendTo))
		for i, s := range e.SendTo {
			sendto[i] = s
		}
		medias.Add(map[string]interface{}{
			"mediatype_id": e.MediaTypeID,
			"sendto":       sendto,
			"active":       e.Active == 0,
			"severity":     e.Severity,
			"period":       e.Period,
		})
	}
	d.Set("medias", medias)

	// password is write-only in the API and deliberately not set here: there
	// is no value to read, and writing an empty string would destroy what the
	// configuration put in state.

	return nil
}

// terraform user update function
func resourceUserUpdate(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)

	u, err := buildUser(d, api)
	if err != nil {
		return err
	}
	u.UserID = d.Id()
	if d.HasChange("password") {
		u.Passwd = d.Get("password").(string)
	}

	if err := api.UsersUpdate(zabbix.Users{*u}); err != nil {
		return err
	}

	return resourceUserRead(d, m)
}

// terraform user delete function
func resourceUserDelete(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)
	return api.UsersDeleteByIds([]string{d.Id()})
}
