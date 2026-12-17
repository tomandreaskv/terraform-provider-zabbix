package provider

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/tpretz/terraform-provider-zabbix/internal/zabbix"
)

// USERGROUP_GUI_LOOKUP maps the Terraform gui_access value onto Zabbix's
// gui_access code.
var USERGROUP_GUI_LOOKUP = map[string]int{
	"default":  0,
	"internal": 1,
	"ldap":     2,
	"disabled": 3,
}
var USERGROUP_GUI_LOOKUP_REV = map[int]string{}
var USERGROUP_GUI_LOOKUP_ARR = []string{}

// USERGROUP_PERMISSION_LOOKUP maps the Terraform permission value onto
// Zabbix's permission code. Code 1 does not exist in the API.
var USERGROUP_PERMISSION_LOOKUP = map[string]int{
	"deny":       0,
	"read":       2,
	"read_write": 3,
}
var USERGROUP_PERMISSION_LOOKUP_REV = map[int]string{}
var USERGROUP_PERMISSION_LOOKUP_ARR = []string{}

// generate the reverse maps and value lists
var _ = func() bool {
	for k, v := range USERGROUP_GUI_LOOKUP {
		USERGROUP_GUI_LOOKUP_REV[v] = k
		USERGROUP_GUI_LOOKUP_ARR = append(USERGROUP_GUI_LOOKUP_ARR, k)
	}
	for k, v := range USERGROUP_PERMISSION_LOOKUP {
		USERGROUP_PERMISSION_LOOKUP_REV[v] = k
		USERGROUP_PERMISSION_LOOKUP_ARR = append(USERGROUP_PERMISSION_LOOKUP_ARR, k)
	}
	// map iteration order is random; sort so that the generated documentation
	// and validation messages are stable between builds
	sort.Strings(USERGROUP_GUI_LOOKUP_ARR)
	sort.Strings(USERGROUP_PERMISSION_LOOKUP_ARR)
	return true
}()

// usergroupRightHash covers every attribute of a hostgroup_rights element;
// see "A set's hash must cover every user-settable attribute" in CLAUDE.md.
func usergroupRightHash(i interface{}) int {
	return hashElementExcept(i)
}

// resourceUsergroup terraform resource handler
func resourceUsergroup() *schema.Resource {
	return &schema.Resource{
		Description: "Manages a Zabbix user group: the unit permissions and alert recipients are attached to. " +
			"Membership is not managed here. Users are added to the group from the user side, and a member added " +
			"outside Terraform is left alone. Requires Zabbix 6.2 or later.",
		Create: resourceUsergroupCreate,
		Read:   resourceUsergroupRead,
		Update: resourceUsergroupUpdate,
		Delete: resourceUsergroupDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Schema: map[string]*schema.Schema{
			"name": &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringIsNotWhiteSpace,
				Description:  "User group name, unique across the Zabbix server",
				Required:     true,
			},
			"gui_access": &schema.Schema{
				Type:         schema.TypeString,
				Optional:     true,
				Default:      USERGROUP_GUI_LOOKUP_REV[0],
				ValidateFunc: validation.StringInSlice(USERGROUP_GUI_LOOKUP_ARR, false),
				Description: "Frontend authentication method of the users in the group, one of: " +
					strings.Join(USERGROUP_GUI_LOOKUP_ARR, ", ") +
					". \"default\" uses the system-wide method and \"disabled\" blocks frontend access (API access is unaffected).",
			},
			"enabled": &schema.Schema{
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Whether the group is enabled. Members of a disabled group lose the access the group gives them.",
			},
			"debug_mode": &schema.Schema{
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Whether debug mode is enabled for the members of the group.",
			},
			"hostgroup_rights": &schema.Schema{
				Type:     schema.TypeSet,
				Optional: true,
				Set:      usergroupRightHash,
				Description: "Access the group has to host groups (unordered). Zabbix replaces the whole set on update, " +
					"so omitting a block removes that permission.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"hostgroup_id": &schema.Schema{
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringIsNotWhiteSpace,
							Description:  "ID of the host group the permission applies to.",
						},
						"permission": &schema.Schema{
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice(USERGROUP_PERMISSION_LOOKUP_ARR, false),
							Description: "Access level, one of: " + strings.Join(USERGROUP_PERMISSION_LOOKUP_ARR, ", ") +
								".",
						},
					},
				},
			},
		},
	}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// buildUsergroup turns resource data into the API client's user group struct.
func buildUsergroup(d *schema.ResourceData, api *zabbix.API) (*zabbix.UserGroup, error) {
	g := zabbix.UserGroup{
		Name:        d.Get("name").(string),
		GUIAccess:   USERGROUP_GUI_LOOKUP[d.Get("gui_access").(string)],
		UsersStatus: boolToInt(!d.Get("enabled").(bool)),
		DebugMode:   boolToInt(d.Get("debug_mode").(bool)),
	}

	rights := d.Get("hostgroup_rights").(*schema.Set).List()
	if len(rights) > 0 && api.Config.Version < zabbix.V62 {
		return nil, fmt.Errorf("hostgroup_rights needs Zabbix 6.2 or later, this server is %d", api.Config.Version)
	}
	g.HostGroupRights = make([]zabbix.UserGroupRight, len(rights))
	for i, r := range rights {
		m := r.(map[string]interface{})
		g.HostGroupRights[i] = zabbix.UserGroupRight{
			ID:         m["hostgroup_id"].(string),
			Permission: USERGROUP_PERMISSION_LOOKUP[m["permission"].(string)],
		}
	}

	return &g, nil
}

// terraform usergroup create function
func resourceUsergroupCreate(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)

	g, err := buildUsergroup(d, api)
	if err != nil {
		return err
	}

	items := zabbix.UserGroups{*g}
	if err := api.UserGroupsCreate(items); err != nil {
		return err
	}

	log.Trace("created usergroup: %+v", items[0])

	d.SetId(items[0].UserGroupID)

	return resourceUsergroupRead(d, m)
}

// terraform usergroup read function
func resourceUsergroupRead(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)

	log.Debug("Lookup of usergroup with id %s", d.Id())

	groups, err := api.UserGroupsGet(zabbix.Params{"usrgrpids": d.Id()})
	if err != nil {
		return err
	}

	if len(groups) < 1 {
		d.SetId("")
		return nil
	}
	if len(groups) > 1 {
		return fmt.Errorf("multiple usergroups found")
	}
	g := groups[0]

	log.Debug("Got usergroup: %+v", g)

	d.SetId(g.UserGroupID)
	d.Set("name", g.Name)
	d.Set("gui_access", USERGROUP_GUI_LOOKUP_REV[g.GUIAccess])
	d.Set("enabled", g.UsersStatus == 0)
	d.Set("debug_mode", g.DebugMode == 1)

	rights := schema.NewSet(usergroupRightHash, []interface{}{})
	for _, r := range g.HostGroupRights {
		rights.Add(map[string]interface{}{
			"hostgroup_id": r.ID,
			"permission":   USERGROUP_PERMISSION_LOOKUP_REV[r.Permission],
		})
	}
	d.Set("hostgroup_rights", rights)

	return nil
}

// terraform usergroup update function
func resourceUsergroupUpdate(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)

	g, err := buildUsergroup(d, api)
	if err != nil {
		return err
	}
	g.UserGroupID = d.Id()

	if err := api.UserGroupsUpdate(zabbix.UserGroups{*g}); err != nil {
		return err
	}

	return resourceUsergroupRead(d, m)
}

// terraform usergroup delete function
func resourceUsergroupDelete(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)
	return api.UserGroupsDeleteByIds([]string{d.Id()})
}
