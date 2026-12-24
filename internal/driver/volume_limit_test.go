package driver

import (
	"context"
	"testing"

	"github.com/brimble/nobus-csi/internal/cloud"
	"github.com/brimble/nobus-csi/internal/mount"
	"github.com/container-storage-interface/spec/lib/go/csi"
)

func TestNodeGetInfo_ReportsSmallestKnownVolumeLimit(t *testing.T) {
	for _, test := range []struct{ configured, provider, want int64 }{
		{0, 0, 0}, {0, 4, 4}, {7, 0, 7}, {7, 4, 4}, {3, 4, 3},
	} {
		config := testConfig()
		config.MaxVolumesPerNode = test.configured
		provider := cloud.NewFake(cloud.InstanceMetadata{InstanceID: "server-1", MaxVolumesPerNode: test.provider})
		resp, err := New(config, provider, mount.NewFake()).NodeGetInfo(context.Background(), &csi.NodeGetInfoRequest{})
		if err != nil || resp.GetMaxVolumesPerNode() != test.want {
			t.Fatalf("configured %d, provider %d: got %v, %v", test.configured, test.provider, resp, err)
		}
	}
}

func TestConfigFromEnv_VolumeLimit(t *testing.T) {
	for _, test := range []struct {
		raw   string
		want  int64
		valid bool
	}{
		{"", 0, true}, {"8", 8, true}, {"0", -1, false}, {"-3", -1, false}, {"eight", -1, false},
	} {
		t.Setenv("NOBUS_MAX_VOLUMES_PER_NODE", test.raw)
		config := ConfigFromEnv()
		if config.MaxVolumesPerNode != test.want {
			t.Fatalf("%q: got %d", test.raw, config.MaxVolumesPerNode)
		}
		if err := config.Validate(); (err == nil) != test.valid {
			t.Fatalf("%q: validate returned %v", test.raw, err)
		}
	}
}
