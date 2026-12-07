package change

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/neko233-com/OpenAgentRule/internal/config"
)

func TestConcurrentClaimsHaveExactlyOneWinner(t *testing.T) {
	root := t.TempDir()
	project := &config.Project{Root: root, ConfigDir: filepath.Join(root, "agent-rule"), Profile: "generic", Dirs: config.DefaultDirs("en")}
	if err := config.Save(project.ConfigDir, *project); err != nil {
		t.Fatal(err)
	}
	if err := CreateWithOptions(project, "parallel", Options{Capability: "core"}); err != nil {
		t.Fatal(err)
	}
	const contenders = 12
	var wg sync.WaitGroup
	var mu sync.Mutex
	var winners []string
	errs := make([]error, contenders)
	start := make(chan struct{})
	for i := 0; i < contenders; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			agent := "agent-" + time.Duration(i).String()
			_, err := Claim(project, "parallel", "1.1", agent, 30*time.Minute)
			if err == nil {
				mu.Lock()
				winners = append(winners, agent)
				mu.Unlock()
			}
			errs[i] = err
		}(i)
	}
	close(start)
	wg.Wait()
	if len(winners) != 1 {
		t.Fatalf("expected exactly one winner, got %d: %v (errors: %v)", len(winners), winners, errs)
	}
}
