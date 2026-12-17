package zabbix

// MediaTypeEmail is the `type` of an email media type. It is the only
// transport the provider models.
const MediaTypeEmail = 0

// MediaType represents a Zabbix media type.
//
// Only the email transport is modelled, with no SMTP authentication: the
// script, SMS, webhook and push transports, passwords and the OAuth
// properties added in 8.0 are left out. mediatype.update leaves anything it
// is not sent untouched, so those can still be set outside Terraform.
// https://www.zabbix.com/documentation/current/en/manual/api/reference/mediatype/object
type MediaType struct {
	MediaTypeID string `json:"mediatypeid,omitempty"`
	Name        string `json:"name"`
	// Type is always MediaTypeEmail. No omitempty: 0 is a real value.
	Type int `json:"type,string"`
	// Status: 0 enabled, 1 disabled.
	Status int `json:"status,string"`

	SMTPServer string `json:"smtp_server"`
	SMTPPort   int    `json:"smtp_port,string"`
	SMTPHelo   string `json:"smtp_helo"`
	SMTPEmail  string `json:"smtp_email"`
	// SMTPSecurity: 0 none, 1 STARTTLS, 2 SSL/TLS.
	SMTPSecurity int `json:"smtp_security,string"`
}

// MediaTypes is an array of MediaType
type MediaTypes []MediaType

// MediaTypesGet Wrapper for mediatype.get
// https://www.zabbix.com/documentation/current/en/manual/api/reference/mediatype/get
func (api *API) MediaTypesGet(params Params) (res MediaTypes, err error) {
	if _, present := params["output"]; !present {
		params["output"] = "extend"
	}
	err = api.CallWithErrorParse("mediatype.get", params, &res)
	return
}

// MediaTypesCreate Wrapper for mediatype.create
// https://www.zabbix.com/documentation/current/en/manual/api/reference/mediatype/create
func (api *API) MediaTypesCreate(types MediaTypes) (err error) {
	response, err := api.CallWithError("mediatype.create", types)
	if err != nil {
		return
	}

	result := response.Result.(map[string]interface{})
	ids := result["mediatypeids"].([]interface{})
	for i, id := range ids {
		types[i].MediaTypeID = id.(string)
	}
	return
}

// MediaTypesUpdate Wrapper for mediatype.update
// https://www.zabbix.com/documentation/current/en/manual/api/reference/mediatype/update
func (api *API) MediaTypesUpdate(types MediaTypes) (err error) {
	_, err = api.CallWithError("mediatype.update", types)
	return
}

// MediaTypesDeleteByIds Wrapper for mediatype.delete
// https://www.zabbix.com/documentation/current/en/manual/api/reference/mediatype/delete
func (api *API) MediaTypesDeleteByIds(ids []string) (err error) {
	response, err := api.CallWithError("mediatype.delete", ids)
	if err != nil {
		return
	}

	result := response.Result.(map[string]interface{})
	deleted := result["mediatypeids"].([]interface{})
	if len(ids) != len(deleted) {
		err = &ExpectedMore{len(ids), len(deleted)}
	}
	return
}
