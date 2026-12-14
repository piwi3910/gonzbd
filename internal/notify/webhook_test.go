package notify

import (
	"encoding/json"
	"testing"
	"time"
)

func TestWebhookValidateAndRender(t *testing.T) {
	ok := func() Webhook {
		return Webhook{Name: "A", URL: "http://192.168.1.5:8123/hook", Events: []string{"job.added"}, Headers: map[string]string{"X-A": "1"}}
	}
	if w := ok(); w.Validate() != nil || w.Method != "POST" {
		t.Fatalf("a LAN URL must be valid: %+v", w)
	}
	for name, mut := range map[string]func(*Webhook){
		"url":              func(w *Webhook) { w.URL = "ftp://x/y" },
		"method":           func(w *Webhook) { w.Method = "DELETE" },
		"events":           func(w *Webhook) { w.Events = []string{"nope"} },
		"headers":          func(w *Webhook) { w.Headers = map[string]string{"Host": "x"} },
		"payload_template": func(w *Webhook) { w.PayloadTemplate = `{"x":"{{job.secret}}"}` },
		"name":             func(w *Webhook) { w.Name = " " },
	} {
		w := ok()
		mut(&w)
		if ve := w.Validate(); ve == nil || ve.Field != name {
			t.Errorf("%s: %v", name, ve)
		}
	}
	w := ok()
	w.Headers = map[string]string{"X-A": "line\r\nInjected: 1"}
	if w.Validate() == nil {
		t.Error("a header value with a line break must be refused")
	}

	w = ok()
	w.PayloadTemplate = `{"text":"{{title}}","n":{{job.bytes}},"cat":"{{ job.category }}"}`
	m, job := SampleMessage(EventJobCompleted, time.Now())
	m.Title = `He said "hi"` + "\n"
	got := RenderPayload(w, m, job)
	var parsed map[string]any
	if err := json.Unmarshal(got, &parsed); err != nil || parsed["text"] != m.Title || parsed["n"] != float64(job.Bytes) || parsed["cat"] != "movies" {
		t.Errorf("template output %s: %v", got, err)
	}
	def := RenderPayload(ok(), m, job)
	var dp struct {
		Event, Title string
		Job          *JobInfo
	}
	if json.Unmarshal(def, &dp) != nil || dp.Event != "job.completed" || dp.Job == nil || dp.Job.Name != job.Name {
		t.Errorf("default payload = %s", def)
	}
}
