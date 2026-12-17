package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/tpretz/terraform-provider-zabbix/internal/zabbix"
)

const (
	actionConditionHostGroup = 0
	actionConditionHost      = 1
	actionEscPeriod          = "1h"
)

// resourceAction terraform resource handler
func resourceAction() *schema.Resource {
	idSet := func(desc string, required bool) *schema.Schema {
		return &schema.Schema{
			Type:        schema.TypeSet,
			Optional:    !required,
			Required:    required,
			MinItems:    boolToMin(required),
			Description: desc,
			Elem: &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringIsNotWhiteSpace,
			},
		}
	}

	return &schema.Resource{
		Description: "Manages a Zabbix trigger action that sends a message when a problem opens. " +
			"Only this one shape is modelled: trigger events, filtered on host groups and/or hosts, " +
			"with one \"send message\" operation and, optionally, a recovery message to everyone who was notified. " +
			"Escalation steps, remote commands, update operations and other conditions are not supported. " +
			"Zabbix only notifies a user who can read the host through the host group rights of their user groups, " +
			"and says nothing when it skips someone, so give the user group a hostgroup_rights entry.",
		Create: resourceActionCreate,
		Read:   resourceActionRead,
		Update: resourceActionUpdate,
		Delete: resourceActionDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},

		Schema: map[string]*schema.Schema{
			"name": &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringIsNotWhiteSpace,
				Description:  "Action name, unique across the Zabbix server",
				Required:     true,
			},
			"enabled": &schema.Schema{
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Whether the action is enabled.",
			},
			"hostgroup_ids": idSet("Run for problems on hosts in any of these host groups (condition \"host group equals\"). "+
				"Combined with host_ids, an event has to match both.", false),
			"host_ids": idSet("Run for problems on any of these hosts (condition \"host equals\").", false),
			"usergroup_ids": idSet("User groups that get the message.", true),
			"user_ids":      idSet("Users that get the message in addition to the user groups.", false),
			"mediatype_id": &schema.Schema{
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringIsNotWhiteSpace,
				Description:  "ID of the media type to send with. \"0\" uses every media type the recipient has.",
			},
			"subject": &schema.Schema{
				Type:     schema.TypeString,
				Optional: true,
				Description: "Subject of the problem message. When subject or message is set it replaces the message " +
					"template of the media type, which is how a media type created through the API (without templates) " +
					"gets a text. Leave both empty to use the media type's template.",
			},
			"message": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Body of the problem message. See subject.",
			},
			"notify_recovery": &schema.Schema{
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Send a recovery message to everyone who was notified about the problem.",
			},
		},
	}
}

func boolToMin(required bool) int {
	if required {
		return 1
	}
	return 0
}

func stringSet(d *schema.ResourceData, key string) []string {
	var out []string
	for _, v := range d.Get(key).(*schema.Set).List() {
		out = append(out, v.(string))
	}
	return out
}

// buildAction turns resource data into the API client's action struct.
func buildAction(d *schema.ResourceData) (*zabbix.Action, error) {
	a := zabbix.Action{
		Name:      d.Get("name").(string),
		Status:    boolToInt(!d.Get("enabled").(bool)),
		EscPeriod: actionEscPeriod,
		Filter:    zabbix.ActionFilter{EvalType: 0},
	}

	hostgroups := stringSet(d, "hostgroup_ids")
	hosts := stringSet(d, "host_ids")
	if len(hostgroups)+len(hosts) == 0 {
		return nil, fmt.Errorf("set hostgroup_ids or host_ids: an action without a condition runs for every problem")
	}
	for _, id := range hostgroups {
		a.Filter.Conditions = append(a.Filter.Conditions, zabbix.ActionCondition{ConditionType: actionConditionHostGroup, Operator: 0, Value: id})
	}
	for _, id := range hosts {
		a.Filter.Conditions = append(a.Filter.Conditions, zabbix.ActionCondition{ConditionType: actionConditionHost, Operator: 0, Value: id})
	}

	msg := &zabbix.ActionOpMessage{
		DefaultMsg:  1,
		MediaTypeID: d.Get("mediatype_id").(string),
		Subject:     d.Get("subject").(string),
		Message:     d.Get("message").(string),
	}
	if msg.Subject != "" || msg.Message != "" {
		msg.DefaultMsg = 0
	}
	op := zabbix.ActionOperation{OperationType: zabbix.ActionOpSendMessage, OpMessage: msg}
	for _, id := range stringSet(d, "usergroup_ids") {
		op.OpMessageGrp = append(op.OpMessageGrp, zabbix.ActionOpGroup{UserGroupID: id})
	}
	for _, id := range stringSet(d, "user_ids") {
		op.OpMessageUsr = append(op.OpMessageUsr, zabbix.ActionOpUser{UserID: id})
	}
	a.Operations = []zabbix.ActionOperation{op}

	if d.Get("notify_recovery").(bool) {
		a.RecoveryOperations = []zabbix.ActionOperation{{
			OperationType: zabbix.ActionRecoveryNotifyAll,
			OpMessage:     &zabbix.ActionOpMessage{DefaultMsg: 1, MediaTypeID: "0"},
		}}
	}

	return &a, nil
}

// terraform action create function
func resourceActionCreate(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)

	a, err := buildAction(d)
	if err != nil {
		return err
	}
	source := zabbix.ActionEventSourceTrigger
	a.EventSource = &source

	items := zabbix.Actions{*a}
	if err := api.ActionsCreate(items); err != nil {
		return err
	}

	log.Trace("created action: %+v", items[0])

	d.SetId(items[0].ActionID)

	return resourceActionRead(d, m)
}

// terraform action read function
func resourceActionRead(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)

	log.Debug("Lookup of action with id %s", d.Id())

	actions, err := api.ActionsGet(zabbix.Params{"actionids": d.Id()})
	if err != nil {
		return err
	}

	if len(actions) < 1 {
		d.SetId("")
		return nil
	}
	if len(actions) > 1 {
		return fmt.Errorf("multiple actions found")
	}
	a := actions[0]

	log.Debug("Got action: %+v", a)

	d.SetId(a.ActionID)
	d.Set("name", a.Name)
	d.Set("enabled", a.Status == 0)

	var hostgroups, hosts []string
	for _, c := range a.Filter.Conditions {
		switch c.ConditionType {
		case actionConditionHostGroup:
			hostgroups = append(hostgroups, c.Value)
		case actionConditionHost:
			hosts = append(hosts, c.Value)
		}
	}
	d.Set("hostgroup_ids", hostgroups)
	d.Set("host_ids", hosts)

	var usergroups, users []string
	var mediatype, subject, message string
	for _, op := range a.Operations {
		if op.OperationType != zabbix.ActionOpSendMessage {
			continue
		}
		for _, g := range op.OpMessageGrp {
			usergroups = append(usergroups, g.UserGroupID)
		}
		for _, u := range op.OpMessageUsr {
			users = append(users, u.UserID)
		}
		if op.OpMessage != nil {
			mediatype = op.OpMessage.MediaTypeID
			if op.OpMessage.DefaultMsg == 0 {
				subject, message = op.OpMessage.Subject, op.OpMessage.Message
			}
		}
		break
	}
	d.Set("usergroup_ids", usergroups)
	d.Set("user_ids", users)
	d.Set("mediatype_id", mediatype)
	d.Set("subject", subject)
	d.Set("message", message)

	recovery := false
	for _, op := range a.RecoveryOperations {
		if op.OperationType == zabbix.ActionRecoveryNotifyAll {
			recovery = true
		}
	}
	d.Set("notify_recovery", recovery)

	return nil
}

// terraform action update function
func resourceActionUpdate(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)

	a, err := buildAction(d)
	if err != nil {
		return err
	}
	a.ActionID = d.Id()

	if err := api.ActionsUpdate(zabbix.Actions{*a}); err != nil {
		return err
	}

	return resourceActionRead(d, m)
}

// terraform action delete function
func resourceActionDelete(d *schema.ResourceData, m interface{}) error {
	api := m.(*zabbix.API)
	return api.ActionsDeleteByIds([]string{d.Id()})
}
