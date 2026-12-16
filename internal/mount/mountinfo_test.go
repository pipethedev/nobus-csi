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

func TestParseMountSource(t *testing.T) {
	tests := []struct {
		name       string
		output     string
		wantDevice string
		wantFSType string
	}{
		{name: "staging mount", output: "/dev/vds ext4\n", wantDevice: "/dev/vds", wantFSType: "ext4"},
		{name: "bind of a subdirectory", output: "/dev/vds[/data] ext4\n", wantDevice: "/dev/vds", wantFSType: "ext4"},
		{name: "xfs", output: "/dev/vdc xfs", wantDevice: "/dev/vdc", wantFSType: "xfs"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device, fsType, err := parseMountSource(test.output)
			if err != nil {
				t.Fatalf("parse %q: %v", test.output, err)
			}
			if device != test.wantDevice || fsType != test.wantFSType {
				t.Fatalf("expected %s %s, got %s %s", test.wantDevice, test.wantFSType, device, fsType)
			}
		})
	}
}

func TestParseMountSource_EmptyOutputFails(t *testing.T) {
	if _, _, err := parseMountSource("  \n"); err == nil {
		t.Fatalf("expected an error for empty findmnt output")
	}
}
