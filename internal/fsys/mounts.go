package fsys

import (
	"os"
	"strings"
)

const (
	mountPointField = 4
	sourceField     = 1
)

var unescapeMount = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)

func virtualMounts() map[string]bool {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil
	}
	return parseMounts(string(data))
}

func parseMounts(mountinfo string) map[string]bool {
	virtual := make(map[string]bool)
	for line := range strings.Lines(mountinfo) {
		mount, filesystem, _ := strings.Cut(line, " - ")
		mountFields := strings.Fields(mount)
		filesystemFields := strings.Fields(filesystem)
		if len(mountFields) <= mountPointField || len(filesystemFields) <= sourceField {
			continue
		}
		point := unescapeMount.Replace(mountFields[mountPointField])
		virtual[point] = !strings.HasPrefix(filesystemFields[sourceField], "/dev/")
	}
	return virtual
}
