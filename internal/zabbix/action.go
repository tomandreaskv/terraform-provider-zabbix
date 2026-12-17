package zabbix

import "encoding/json"

// ActionEventSourceTrigger is the eventsource of an action that handles
// events created by a trigger, the only source the provider models.
const ActionEventSourceTrigger = 0

// Operation types the provider models.
const (
	// ActionOpSendMessage is operationtype "send message".
	ActionOpSendMessage = 0
	// ActionRecoveryNotifyAll is the recovery operationtype "notify all
	// involved".
	ActionRecoveryNotifyAll = 11
)

// ActionCondition is one condition of an action filter.
// https://www.zabbix.com/documentation/current/en/manual/api/reference/action/object#action-filter-condition
type ActionCondition struct {
	// ConditionType: 0 host group, 1 host, 3 trigger name, 4 trigger
	// severity, 25 event tag.
	ConditionType int `json:"conditiontype,string"`
	// Operator: 0 equals, 1 does not equal, 2 contains, 3 does not contain,
	// 5 is greater than or equal, 6 is less than or equal.
	Operator int    `json:"operator,string"`
	Value    string `json:"value"`
}

// ActionFilter is the filter of an action. A custom expression
// (evaltype 3) is not modelled.
type ActionFilter struct {
	// EvalType: 0 and/or, 1 and, 2 or.
	EvalType   int               `json:"evaltype,string"`
	Conditions []ActionCondition `json:"conditions"`
}

// ActionOpMessage is the message of a "send message" operation.
type ActionOpMessage struct {
	// DefaultMsg: 1 uses the message templates of the media type, 0 the
	// Subject and Message given here.
	DefaultMsg int `json:"default_msg,string"`
	// MediaTypeID is "0" for every media type the recipients have. Only the
	// "send message" operation takes it; recovery "notify all involved"
	// rejects it.
	MediaTypeID string `json:"mediatypeid,omitempty"`
	Subject     string `json:"subject,omitempty"`
	Message     string `json:"message,omitempty"`
}

// UnmarshalJSON tolerates an empty PHP array where the server has no message
// to report: PHP encodes an empty associative array as [] rather than {}.
func (m *ActionOpMessage) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '[' {
		return nil
	}
	type plain ActionOpMessage
	return json.Unmarshal(b, (*plain)(m))
}

// ActionOpGroup is a user group an operation messages.
type ActionOpGroup struct {
	UserGroupID string `json:"usrgrpid"`
}

// ActionOpUser is a user an operation messages.
type ActionOpUser struct {
	UserID string `json:"userid"`
}

// ActionOperation is an operation, recovery operation or update operation.
// Only "send message" (and, for recovery, "notify all involved") are
// modelled.
// https://www.zabbix.com/documentation/current/en/manual/api/reference/action/object#action-operation
type ActionOperation struct {
	OperationType int              `json:"operationtype,string"`
	OpMessage     *ActionOpMessage `json:"opmessage,omitempty"`
	OpMessageGrp  []ActionOpGroup  `json:"opmessage_grp,omitempty"`
	OpMessageUsr  []ActionOpUser   `json:"opmessage_usr,omitempty"`
}

// MarshalJSON sends the recipient lists of a "send message" operation even
// when empty: action.update keeps whatever it is not sent, so an omitted list
// would never be removed. Other operation types reject the lists.
func (o ActionOperation) MarshalJSON() ([]byte, error) {
	type plain ActionOperation
	if o.OperationType != ActionOpSendMessage {
		return json.Marshal(plain(o))
	}
	if o.OpMessageGrp == nil {
		o.OpMessageGrp = []ActionOpGroup{}
	}
	if o.OpMessageUsr == nil {
		o.OpMessageUsr = []ActionOpUser{}
	}
	return json.Marshal(struct {
		OperationType int              `json:"operationtype,string"`
		OpMessage     *ActionOpMessage `json:"opmessage,omitempty"`
		OpMessageGrp  []ActionOpGroup  `json:"opmessage_grp"`
		OpMessageUsr  []ActionOpUser   `json:"opmessage_usr"`
	}{o.OperationType, o.OpMessage, o.OpMessageGrp, o.OpMessageUsr})
}

// Action represents a Zabbix action.
//
// Only trigger actions with "send message" operations are modelled. Update
// operations, escalation settings, remote commands and host operations are
// left out; action.update replaces Operations and RecoveryOperations as sent
// and leaves update operations and settings it is not sent untouched.
// https://www.zabbix.com/documentation/current/en/manual/api/reference/action/object
type Action struct {
	ActionID string `json:"actionid,omitempty"`
	Name     string `json:"name"`
	// EventSource is constant after create, so it is a pointer that is nil on
	// update: sending it again is rejected.
	EventSource *int `json:"eventsource,omitempty,string"`
	// Status: 0 enabled, 1 disabled. No omitempty: 0 is a real value.
	Status int `json:"status,string"`
	// EscPeriod is required for trigger actions. The provider sends a fixed
	// value and does not read it back.
	EscPeriod string       `json:"esc_period"`
	Filter    ActionFilter `json:"filter"`
	// Operations and RecoveryOperations have no omitempty: an empty array on
	// update is how every operation is removed. ActionsCreate/Update turn nil
	// into an empty slice so it marshals as [] rather than null.
	Operations         []ActionOperation `json:"operations"`
	RecoveryOperations []ActionOperation `json:"recovery_operations"`
}

// Actions is an array of Action
type Actions []Action

// ActionGetByID Gets an action by id only if there is exactly 1 match.
func (api *API) ActionGetByID(id string) (res *Action, err error) {
	actions, err := api.ActionsGet(Params{"actionids": id})
	if err != nil {
		return
	}

	if len(actions) == 1 {
		res = &actions[0]
	} else {
		e := ExpectedOneResult(len(actions))
		err = &e
	}
	return
}

func prepActions(actions Actions) {
	for i := range actions {
		if actions[i].Filter.Conditions == nil {
			actions[i].Filter.Conditions = []ActionCondition{}
		}
		if actions[i].Operations == nil {
			actions[i].Operations = []ActionOperation{}
		}
		if actions[i].RecoveryOperations == nil {
			actions[i].RecoveryOperations = []ActionOperation{}
		}
	}
}

// ActionsGet Wrapper for action.get
//
// The selects are requested by default. A .get silently ignores a select it
// does not know, so a misspelt one would read back as "no operations".
// https://www.zabbix.com/documentation/current/en/manual/api/reference/action/get
func (api *API) ActionsGet(params Params) (res Actions, err error) {
	if _, present := params["output"]; !present {
		params["output"] = []string{"actionid", "name", "eventsource", "status"}
	}
	if _, present := params["selectFilter"]; !present {
		params["selectFilter"] = "extend"
	}
	if _, present := params["selectOperations"]; !present {
		params["selectOperations"] = "extend"
	}
	if _, present := params["selectRecoveryOperations"]; !present {
		params["selectRecoveryOperations"] = "extend"
	}
	err = api.CallWithErrorParse("action.get", params, &res)
	return
}

// ActionsCreate Wrapper for action.create
// https://www.zabbix.com/documentation/current/en/manual/api/reference/action/create
func (api *API) ActionsCreate(actions Actions) (err error) {
	prepActions(actions)
	response, err := api.CallWithError("action.create", actions)
	if err != nil {
		return
	}

	result := response.Result.(map[string]interface{})
	ids := result["actionids"].([]interface{})
	for i, id := range ids {
		actions[i].ActionID = id.(string)
	}
	return
}

// ActionsUpdate Wrapper for action.update
// https://www.zabbix.com/documentation/current/en/manual/api/reference/action/update
func (api *API) ActionsUpdate(actions Actions) (err error) {
	prepActions(actions)
	_, err = api.CallWithError("action.update", actions)
	return
}

// ActionsDeleteByIds Wrapper for action.delete
// https://www.zabbix.com/documentation/current/en/manual/api/reference/action/delete
func (api *API) ActionsDeleteByIds(ids []string) (err error) {
	response, err := api.CallWithError("action.delete", ids)
	if err != nil {
		return
	}

	result := response.Result.(map[string]interface{})
	deleted := result["actionids"].([]interface{})
	if len(ids) != len(deleted) {
		err = &ExpectedMore{len(ids), len(deleted)}
	}
	return
}
