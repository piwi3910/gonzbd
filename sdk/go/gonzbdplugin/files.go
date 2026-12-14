package gonzbdplugin

// JobDetail is a job with where it came from (GetJobDetail).
type JobDetail struct {
	Job
	// SourceHost is the host the NZB was fetched from; empty for an upload.
	SourceHost string `json:"source_host,omitempty"`
	// Meta is the NZB's head: its meta tags by lower-case name, without the password.
	Meta map[string][]string `json:"meta,omitempty"`
}

// GetJobDetail reads a job and where it came from (capability "job.read").
func GetJobDetail(id string) (JobDetail, error) {
	var j JobDetail
	err := Call("job.get", map[string]any{"id": id, "detail": true}, &j)
	return j, err
}

// StagedFile is an entry of ListFiles.
type StagedFile struct {
	// Path is relative to the job's output folder, with "/" between folders.
	Path string `json:"path"`
	Size int64  `json:"size"`
	// Kind is "file" or "link": a link is removed itself, never followed.
	Kind string `json:"kind"`
}

// ListFiles lists the files of the job's output folder, the tree that is about to be
// published (capability "files", hook postprocess.before_publish only). Truncated says
// the list was cut at 5000 entries.
func ListFiles() (files []StagedFile, truncated bool, err error) {
	var out struct {
		Files     []StagedFile `json:"files"`
		Truncated bool         `json:"truncated"`
	}
	err = Call("files.list", nil, &out)
	return out.Files, out.Truncated, err
}

// RemoveFiles removes files, links and empty folders of the job's output folder by their
// paths from ListFiles (capability "files"). At most 1000 paths; one that is absolute, has
// "..", goes through a link or is not in its plain form refuses the whole call before
// anything is removed. Removing a file here never touches the job's downloaded files.
// A folder that still holds files is kept.
func RemoveFiles(paths []string) (removed, missing, kept int, err error) {
	var out struct {
		Removed int `json:"removed"`
		Missing int `json:"missing"`
		Kept    int `json:"kept"`
	}
	err = Call("files.remove", map[string]any{"paths": paths}, &out)
	return out.Removed, out.Missing, out.Kept, err
}
