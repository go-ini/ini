package ini

import (
	"sync"
	"testing"
)

type blockingReloadSource struct {
	dataSource
	once    sync.Once
	started chan struct{}
	resume  chan struct{}
}

func (s *blockingReloadSource) read() (string, error) {
	s.once.Do(func() {
		close(s.started)
		<-s.resume
	})
	return s.dataSource.read()
}

func TestFile_ReloadKeepsConcurrentAppend(t *testing.T) {
	f, err := Load([]byte("base = original\n"))
	if err != nil {
		t.Fatal(err)
	}
	source := &blockingReloadSource{
		dataSource: f.dataSources[0],
		started:    make(chan struct{}),
		resume:     make(chan struct{}),
	}
	f.dataSources[0] = source

	reloaded := make(chan error, 1)
	go func() { reloaded <- f.Reload() }()
	<-source.started

	// Reload has captured its source list. Append before letting it continue.
	err = f.Append([]byte("base = updated\nextra = present\n"))
	close(source.resume)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-reloaded; err != nil {
		t.Fatal(err)
	}
	if got := f.Section("").Key("base").String(); got != "updated" {
		t.Errorf("base = %q, want updated", got)
	}
	if got := f.Section("").Key("extra").String(); got != "present" {
		t.Errorf("extra = %q, want present", got)
	}
}
