package zabbix

// UserGroupRef references a user group a user belongs to.
type UserGroupRef struct {
	UserGroupID string `json:"usrgrpid"`
}

// UserMedia is one way of reaching a user: an address on a media type.
// https://www.zabbix.com/documentation/current/en/manual/api/reference/user/object#media
type UserMedia struct {
	MediaTypeID string `json:"mediatypeid"`
	// SendTo is a list from Zabbix 7.0; earlier servers use a single string,
	// which this struct does not model.
	SendTo []string `json:"sendto"`
	// Active: 0 enabled, 1 disabled. No omitempty: 0 is a real value.
	Active int `json:"active,string"`
	// Severity is a bit mask of the trigger severities the media is used for,
	// 63 meaning all six.
	Severity int    `json:"severity,string"`
	Period   string `json:"period"`
}

// User represents a Zabbix user.
//
// Only the properties the provider manages are modelled. The rest (name,
// surname, language, theme, session lifetime ...) is left as the server has
// it: user.update leaves anything it is not sent untouched.
// https://www.zabbix.com/documentation/current/en/manual/api/reference/user/object
type User struct {
	UserID   string `json:"userid,omitempty"`
	Username string `json:"username"`
	// Passwd is write-only: user.get never returns it, and it is sent only
	// when set, so an update that does not change it leaves it alone.
	Passwd string `json:"passwd,omitempty"`
	RoleID string `json:"roleid"`
	// UserGroups and Medias have no omitempty: update replaces both, and an
	// empty Medias array is how every media is removed. UsersCreate and
	// UsersUpdate turn nil into an empty slice so it marshals as [] not null.
	UserGroups []UserGroupRef `json:"usrgrps"`
	Medias     []UserMedia    `json:"medias"`
}

// Users is an array of User
type Users []User

func prepUsers(users Users) {
	for i := range users {
		if users[i].UserGroups == nil {
			users[i].UserGroups = []UserGroupRef{}
		}
		if users[i].Medias == nil {
			users[i].Medias = []UserMedia{}
		}
	}
}

// UsersGet Wrapper for user.get
//
// selectUsrgrps and selectMedias are requested by default. A .get silently
// ignores a select it does not know, so a misspelt one would read back as
// "no groups" or "no media".
// https://www.zabbix.com/documentation/current/en/manual/api/reference/user/get
func (api *API) UsersGet(params Params) (res Users, err error) {
	if _, present := params["output"]; !present {
		params["output"] = []string{"userid", "username", "roleid"}
	}
	if _, present := params["selectUsrgrps"]; !present {
		params["selectUsrgrps"] = []string{"usrgrpid"}
	}
	if _, present := params["selectMedias"]; !present {
		params["selectMedias"] = "extend"
	}
	err = api.CallWithErrorParse("user.get", params, &res)
	return
}

// UsersCreate Wrapper for user.create
// https://www.zabbix.com/documentation/current/en/manual/api/reference/user/create
func (api *API) UsersCreate(users Users) (err error) {
	prepUsers(users)
	response, err := api.CallWithError("user.create", users)
	if err != nil {
		return
	}

	result := response.Result.(map[string]interface{})
	ids := result["userids"].([]interface{})
	for i, id := range ids {
		users[i].UserID = id.(string)
	}
	return
}

// UsersUpdate Wrapper for user.update
// https://www.zabbix.com/documentation/current/en/manual/api/reference/user/update
func (api *API) UsersUpdate(users Users) (err error) {
	prepUsers(users)
	_, err = api.CallWithError("user.update", users)
	return
}

// UsersDeleteByIds Wrapper for user.delete
// https://www.zabbix.com/documentation/current/en/manual/api/reference/user/delete
func (api *API) UsersDeleteByIds(ids []string) (err error) {
	response, err := api.CallWithError("user.delete", ids)
	if err != nil {
		return
	}

	result := response.Result.(map[string]interface{})
	deleted := result["userids"].([]interface{})
	if len(ids) != len(deleted) {
		err = &ExpectedMore{len(ids), len(deleted)}
	}
	return
}
