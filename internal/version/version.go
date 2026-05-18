package version

import "fmt"

var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

func Print() string {
	return fmt.Sprintf("content-i18n %s (commit: %s, built: %s)", Version, Commit, Date)
}
