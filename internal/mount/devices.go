package mount

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/brimble/nobus-csi/internal/cloud"
)

const virtioSerialLength = 20

const deviceByIDDir = "/dev/disk/by-id"

func deviceCandidates(volumeID string) []string {
	candidates := []string{path.Join(deviceByIDDir, "virtio-"+volumeID)}
	if len(volumeID) > virtioSerialLength {
		candidates = append(candidates, path.Join(deviceByIDDir, "virtio-"+volumeID[:virtioSerialLength]))
	}
	return append(candidates, path.Join(deviceByIDDir, "scsi-0QEMU_QEMU_HARDDISK_"+volumeID))
}

func serialMatchesVolume(serial string, volumeID string) bool {
	serial = strings.TrimSpace(serial)
	return serial != "" && (serial == volumeID || len(serial) == virtioSerialLength && len(volumeID) > virtioSerialLength && volumeID[:virtioSerialLength] == serial)
}

func verifyDeviceSerial(volumeID string, paths []string, readFile func(string) ([]byte, error)) error {
	var failures []error
	for _, serialPath := range paths {
		serial, err := readFile(serialPath)
		if err != nil {
			failures = append(failures, fmt.Errorf("read serial %s: %w", serialPath, err))
			continue
		}
		if serialMatchesVolume(string(serial), volumeID) {
			return nil
		}
		failures = append(failures, fmt.Errorf("disk serial does not identify volume %s: %w", volumeID, cloud.ErrConflict))
	}
	return errors.Join(failures...)
}
