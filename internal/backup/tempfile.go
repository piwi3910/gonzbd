package backup

import "os"

type tempArchive struct{ f *os.File }

func tempFile(dir string) (*tempArchive, error) {
	f, err := os.CreateTemp(dir, "gonzbd-backup-*.tar.gz")
	if err != nil {
		return nil, err
	}
	return &tempArchive{f: f}, nil
}

func (t *tempArchive) cleanup() {
	_ = t.f.Close()
	_ = os.Remove(t.f.Name())
}
