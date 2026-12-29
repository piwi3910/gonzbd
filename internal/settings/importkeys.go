package settings

// TargetLimitKey is the settings key that holds the normal speed limit of a target. The settings
// import writes it in its own transaction, next to TargetSourceKey.
func TargetLimitKey(target string) string { return keyTarget(target) }

// AltLimitKey is the settings key that holds the alternative speed limit of a target.
func AltLimitKey(target string) string { return keyAlt(target) }

// TargetSourceKey is the settings key that says who set the limit of a target that is not the
// global one (LimitManual or LimitRule).
func TargetSourceKey(target string) string { return keySource(target) }
