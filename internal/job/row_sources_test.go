package job

import "testing"

// TestSourceHost fails if the host of a remote source's row fact is not the lower-case host without port or
// path, from its host or for S3 its endpoint, or if a source that names none answers a host.
func TestSourceHost(t *testing.T) {
	for config, want := range map[string]string{
		`{"host":"Seedbox.Example.net","port":2222}`:      "seedbox.example.net",
		`{"endpoint":"https://s3.example.org:9000/base"}`: "s3.example.org",
		`{"endpoint":"minio.example.org:9000"}`:           "minio.example.org",
		`{"endpoint":"","bucket":"b"}`:                    "",
		`{}`:                                              "",
		`not json`:                                        "",
		`{"host":"","endpoint":"https://fallback.example.org/x"}`: "fallback.example.org",
	} {
		if got := sourceHost(config); got != want {
			t.Errorf("sourceHost(%s) = %q, want %q", config, got, want)
		}
	}
}
