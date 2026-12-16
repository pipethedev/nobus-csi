package mount

import (
	"testing"

	kmount "k8s.io/mount-utils"
)

func TestDeviceMountStatus(t *testing.T) {
	staging := "/csi/staging/ns/vol/rw-file-system-single-node-writer"
	tests := []struct {
		name  string
		infos []kmount.MountInfo
		want  MountStatus
	}{
		{
			name:  "nothing mounted at target",
			infos: []kmount.MountInfo{{MountPoint: "/other", Major: 252, Minor: 32}},
			want:  NotMounted,
		},
		{
			name:  "target holds the device",
			infos: []kmount.MountInfo{{MountPoint: staging, Major: 252, Minor: 32}},
			want:  MountedFromDevice,
		},
		{
			name:  "target holds a removed disk",
			infos: []kmount.MountInfo{{MountPoint: staging, Major: 252, Minor: 80}},
			want:  MountedFromOtherDevice,
		},
		{
			name: "topmost of stacked mounts decides",
			infos: []kmount.MountInfo{
				{MountPoint: staging, Major: 252, Minor: 80},
				{MountPoint: staging, Major: 252, Minor: 32},
			},
			want: MountedFromDevice,
		},
		{
			name:  "paths are compared after cleaning",
			infos: []kmount.MountInfo{{MountPoint: staging + "/", Major: 252, Minor: 32}},
			want:  MountedFromDevice,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := deviceMountStatus(test.infos, staging, 252, 32); got != test.want {
				t.Fatalf("expected %d, got %d", test.want, got)
			}
		})
	}
}
