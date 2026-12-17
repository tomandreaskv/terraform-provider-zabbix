package zabbix

// UserGroupRight is one permission entry on a user group: access level to a
// single host group.
// https://www.zabbix.com/documentation/current/en/manual/api/reference/usergroup/object#permission
type UserGroupRight struct {
	// ID is the id of the host group the permission applies to.
	ID string `json:"id"`
	// Permission is 0 (deny), 2 (read) or 3 (read-write).
	Permission int `json:"permission,string"`
}

// UserGroup represents a Zabbix user group.
//
// Only the properties the provider manages are modelled. Membership (`users`),
// template group rights, tag filters, proxies and MFA are deliberately left
// out: usergroup.update leaves anything it is not sent untouched, so
// membership managed elsewhere (the UI, a future zabbix_user) survives.
// https://www.zabbix.com/documentation/current/en/manual/api/reference/usergroup/object
type UserGroup struct {
	UserGroupID string `json:"usrgrpid,omitempty"`
	Name        string `json:"name"`
	// GUIAccess: 0 system default, 1 internal, 2 LDAP, 3 no frontend access.
	// No omitempty: 0 is a real value and has to reach the server on update.
	GUIAccess int `json:"gui_access,string"`
	// UsersStatus: 0 enabled, 1 disabled.
	UsersStatus int `json:"users_status,string"`
	// DebugMode: 0 off, 1 on.
	DebugMode int `json:"debug_mode,string"`
	// HostGroupRights has no omitempty either: an empty array on update is
	// how every permission is removed. UserGroupsCreate/Update turn nil into
	// an empty slice so it marshals as [] rather than null.
	HostGroupRights []UserGroupRight `json:"hostgroup_rights"`
}

// UserGroups is an array of UserGroup
type UserGroups []UserGroup

// UserGroupsGet Wrapper for usergroup.get
//
// selectHostGroupRights is requested by default. A .get silently ignores a
// select it does not know, so a misspelt one would read back as "no rights".
// https://www.zabbix.com/documentation/current/en/manual/api/reference/usergroup/get
func (api *API) UserGroupsGet(params Params) (res UserGroups, err error) {
	if _, present := params["output"]; !present {
		params["output"] = "extend"
	}
	if _, present := params["selectHostGroupRights"]; !present {
		params["selectHostGroupRights"] = "extend"
	}
	err = api.CallWithErrorParse("usergroup.get", params, &res)
	return
}

// UserGroupGetByID Gets a user group by id only if there is exactly 1 match.
func (api *API) UserGroupGetByID(id string) (res *UserGroup, err error) {
	groups, err := api.UserGroupsGet(Params{"usrgrpids": id})
	if err != nil {
		return
	}

	if len(groups) == 1 {
		res = &groups[0]
	} else {
		e := ExpectedOneResult(len(groups))
		err = &e
	}
	return
}

func prepUserGroups(groups UserGroups) {
	for i := range groups {
		if groups[i].HostGroupRights == nil {
			groups[i].HostGroupRights = []UserGroupRight{}
		}
	}
}

// UserGroupsCreate Wrapper for usergroup.create
// https://www.zabbix.com/documentation/current/en/manual/api/reference/usergroup/create
func (api *API) UserGroupsCreate(groups UserGroups) (err error) {
	prepUserGroups(groups)
	response, err := api.CallWithError("usergroup.create", groups)
	if err != nil {
		return
	}

	result := response.Result.(map[string]interface{})
	ids := result["usrgrpids"].([]interface{})
	for i, id := range ids {
		groups[i].UserGroupID = id.(string)
	}
	return
}

// UserGroupsUpdate Wrapper for usergroup.update
// https://www.zabbix.com/documentation/current/en/manual/api/reference/usergroup/update
func (api *API) UserGroupsUpdate(groups UserGroups) (err error) {
	prepUserGroups(groups)
	_, err = api.CallWithError("usergroup.update", groups)
	return
}

// UserGroupsDeleteByIds Wrapper for usergroup.delete
// https://www.zabbix.com/documentation/current/en/manual/api/reference/usergroup/delete
func (api *API) UserGroupsDeleteByIds(ids []string) (err error) {
	response, err := api.CallWithError("usergroup.delete", ids)
	if err != nil {
		return
	}

	result := response.Result.(map[string]interface{})
	deleted := result["usrgrpids"].([]interface{})
	if len(ids) != len(deleted) {
		err = &ExpectedMore{len(ids), len(deleted)}
	}
	return
}
