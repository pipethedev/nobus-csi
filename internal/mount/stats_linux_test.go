//go:build linux

package mount

import (
	"context"
	"os"
	"testing"

	utilexec "k8s.io/utils/exec"
	testingexec "k8s.io/utils/exec/testing"
)

func TestLinuxBlockStatsReadsDeviceCapacity(t *testing.T) {
	target := t.TempDir() + "/block"
	if err := os.WriteFile(target, nil, 0600); err != nil {
		t.Fatal(err)
	}
	executor := &testingexec.FakeExec{ExactOrder: true, CommandScript: []testingexec.FakeCommandAction{
		func(command string, args ...string) utilexec.Cmd {
			if command != "blockdev" || len(args) != 2 || args[0] != "--getsize64" || args[1] != target {
				t.Fatalf("unexpected capacity command: %s %v", command, args)
			}
			return testingexec.InitFakeCmd(&testingexec.FakeCmd{CombinedOutputScript: []testingexec.FakeAction{
				func() ([]byte, []byte, error) { return []byte("2147483648\n"), nil, nil },
			}}, command, args...)
		},
	}}
	mounter := &Linux{exec: executor}
	stats, err := mounter.Stats(context.Background(), target, true)
	if err != nil || stats.TotalBytes != 2<<30 {
		t.Fatalf("block capacity: %+v %v", stats, err)
	}
}
