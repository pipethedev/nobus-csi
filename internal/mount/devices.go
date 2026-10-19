package mount

import (
	"path/filepath"
	"strings"
)

const virtioSerialLength = 20

const deviceByIDDir = "/dev/disk/by-id"

func deviceCandidates(volumeID string) []string {
	candidates := []string{filepath.Join(deviceByIDDir, "virtio-"+volumeID)}
	if len(volumeID) > virtioSerialLength {
		candidates = append(candidates, filepath.Join(deviceByIDDir, "virtio-"+volumeID[:virtioSerialLength]))
	}
	return append(candidates, filepath.Join(deviceByIDDir, "scsi-0QEMU_QEMU_HARDDISK_"+volumeID))
}

func serialMatchesVolume(serial string, volumeID string) bool {
	serial = strings.TrimSpace(serial)
	return serial == "" || strings.HasPrefix(volumeID, serial)
}
