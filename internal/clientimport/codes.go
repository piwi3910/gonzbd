package clientimport

// Message codes a Parser attaches to the items it cannot import. They are the
// shared vocabulary of every client: the web app words each of them (the
// catalogue test keeps the two lists equal), so a parser uses these instead of
// inventing prose. A parser that needs another adds the code here and its
// text to the catalogues.
const (
	// CodeScriptNeverRun is for a script, hook or external program: never
	// read, imported or run.
	CodeScriptNeverRun = "import.script_never_run"
	// CodeQueueNotImported is for the other client's queue.
	CodeQueueNotImported = "import.queue_not_imported"
	// CodeHistoryNotImported is for the other client's history.
	CodeHistoryNotImported = "import.history_not_imported"
	// CodePartialNotImported is for partial downloads.
	CodePartialNotImported = "import.partial_not_imported"
	// CodeTorrentsNotImported is for torrents, with or without resume data.
	CodeTorrentsNotImported = "import.torrents_not_imported"
	// CodeSettingNotSupported is for a setting with no equivalent here;
	// params: name.
	CodeSettingNotSupported = "import.setting_not_supported"
	// CodeNewKeyNeeded is for the other client's web login: its password hash
	// is never imported, so a new API key is needed here; params: user.
	CodeNewKeyNeeded = "import.new_key_needed"
	// CodeSettingDiffers is the conflict of a setting that has another value
	// here; params: setting, current.
	CodeSettingDiffers = "import.setting_differs"
	// CodePortFixed is for a listening port the environment fixes here.
	CodePortFixed = "import.port_fixed"
	// CodeEncryptedNotImported is for accounts and servers a client stores
	// encrypted: never decrypted, so they are typed here by hand.
	CodeEncryptedNotImported = "import.encrypted_not_imported"
	// CodeValueClamped is for a number brought inside the range allowed here;
	// params: name, from, to.
	CodeValueClamped = "import.value_clamped"
)
