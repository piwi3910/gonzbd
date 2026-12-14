package integrations

import (
	"net/http"

	"github.com/piwi3910/gonzbd/internal/notify"
)

// The custom webhook is the original webhook (GONZBD-139): one HTTP request to
// any URL with a JSON body (or a template of your own), headers that may refer
// to stored secrets, an HMAC signature and GET support. Its triggers are the
// events it used to subscribe to; its action is "request".

// ActionRequest is the one action of a custom webhook.
const ActionRequest = "request"

func (i *Integration) validateCustom() *ValidationError {
	if i.Custom == nil {
		return &ValidationError{Field: "custom", Detail: "the request of a custom webhook is required"}
	}
	for _, r := range i.Rules {
		if r.Action != ActionRequest {
			return &ValidationError{Field: "rules", Detail: "a custom webhook has the action request only"}
		}
	}
	w := i.Custom.webhook(i.Name)
	if ve := w.Validate(); ve != nil {
		return &ValidationError{Field: "custom." + ve.Field, Detail: ve.Detail}
	}
	i.Name = w.Name
	c := *i.Custom
	c.URL, c.Method, c.Headers = w.URL, w.Method, w.Headers
	i.Custom = &c
	i.Fields = map[string]string{}
	return nil
}

// webhook is the notify webhook the request is made from.
func (c Custom) webhook(name string) notify.Webhook {
	m := c.Method
	if m == "" {
		m = http.MethodPost
	}
	return notify.Webhook{Name: name, URL: c.URL, Method: m, Headers: c.Headers, PayloadTemplate: c.PayloadTemplate, SigningSecret: c.SigningSecret, Enabled: true}
}
