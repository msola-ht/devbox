package systeminfo

import (
	"encoding/json"
	"runtime"

	"devbox/internal/configfile"
)

const snapshotVersion = 2
const snapshotFile = "system-info.json"

type storedSnapshot struct {
	Version int `json:"version"`
	SystemSnapshot
}

func loadSnapshot() (*SystemSnapshot, error) {
	data, found, err := configfile.Read(snapshotFile)
	if err != nil || !found {
		return nil, err
	}
	var saved storedSnapshot
	if err := json.Unmarshal(data, &saved); err != nil {
		return nil, err
	}
	if saved.Version != snapshotVersion || saved.CollectedAt.IsZero() || saved.Info.OS != runtime.GOOS || saved.Info.Arch != runtime.GOARCH {
		return nil, nil
	}
	if saved.Info.GPUs == nil {
		saved.Info.GPUs = []GPUInfo{}
	}
	return &saved.SystemSnapshot, nil
}

func saveSnapshot(snapshot SystemSnapshot) error {
	return configfile.Write(snapshotFile, storedSnapshot{Version: snapshotVersion, SystemSnapshot: snapshot})
}
