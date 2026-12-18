package dscp

import (
	"encoding/json"
	"fmt"
)

// stored is the JSON of the setting: the value of each class as text ("CS1",
// "46"), empty for a class that is not marked.
type stored struct {
	Enabled bool              `json:"enabled"`
	Classes map[string]string `json:"classes"`
}

// Marshal returns the text the setting is stored as.
func Marshal(c Config) string {
	st := stored{Enabled: c.Enabled, Classes: map[string]string{}}
	for _, k := range Classes {
		v, ok := c.Value[k]
		if !ok {
			v = Unset
		}
		st.Classes[string(k)] = Name(v)
	}
	b, _ := json.Marshal(st)
	return string(b)
}

// Unmarshal reads a stored setting. Empty text gives Default; a class that
// is missing or cannot be read stays unmarked.
func Unmarshal(raw string) (Config, error) {
	if raw == "" {
		return Default(), nil
	}
	var st stored
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return Default(), fmt.Errorf("dscp: %w", err)
	}
	c := Config{Enabled: st.Enabled, Value: map[Class]int{}}
	for _, k := range Classes {
		v, err := Parse(st.Classes[string(k)])
		if err != nil {
			v = Unset
		}
		c.Value[k] = v
	}
	return c, nil
}
