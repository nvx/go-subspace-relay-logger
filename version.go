package srlog

import (
	"flag"
	"fmt"
	"os"
	"path"
	"runtime/debug"
	"strings"
	"time"
)

var (
	AppName    = "Unknown"
	Version    = "Dev"
	Revision   = "Unknown"
	LastCommit *time.Time
)

func init() {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}

	if len(bi.Main.Path) != 0 && (bi.Path == bi.Main.Path || strings.HasPrefix(bi.Path+"/", bi.Main.Path)) {
		AppName = path.Base(bi.Path)
		flag.Usage = func() {
			fmt.Fprintf(os.Stderr, "Usage of %s (%s):\n", AppName, Version)
			flag.PrintDefaults()
		}
	}

	var dirty bool
	for _, kv := range bi.Settings {
		switch kv.Key {
		case "vcs.revision":
			Revision = kv.Value
			if len(Revision) > 7 {
				Revision = Revision[:7]
			}
		case "vcs.time":
			t, err := time.Parse(time.RFC3339, kv.Value)
			if err == nil {
				LastCommit = &t
			}
		case "vcs.modified":
			dirty = kv.Value == "true"
		}
	}
	if dirty {
		Revision += "-dirty"
	}
}

func UserAgent() string {
	if Version != "Dev" {
		return AppName + "/" + Version
	}

	return AppName + "/dev-" + Revision
}

func PrintVersion() {
	timeString := "Unknown"
	if LastCommit != nil {
		timeString = LastCommit.Format(time.RFC3339)
	}

	fmt.Printf("%s version %s (git %s %s)\n", AppName, Version, Revision, timeString)
}
