package main

import (
	"log/slog"
	"sort"
	"strings"
)

// oldEnvPrefix is the prefix of the environment variables from before the
// product was renamed to Gonzo. They are ignored; this file only reports them.
const oldEnvPrefix = "GONZBD_"

// oldEnvVars returns the names (never the values, which may be secrets) of
// the variables in environ that carry the old prefix, sorted.
func oldEnvVars(environ []string) []string {
	var names []string
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, oldEnvPrefix) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// reportOldEnv logs one error per old-prefix variable that is set, naming the
// variable that replaces it. The old variable is not read: this is a report,
// not an alias.
func reportOldEnv(environ []string, logger *slog.Logger) {
	for _, name := range oldEnvVars(environ) {
		logger.Error("environment variable ignored: renamed with the product, set the new name instead",
			"variable", name, "use", "GONZO_"+strings.TrimPrefix(name, oldEnvPrefix))
	}
}
