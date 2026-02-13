package claudeenv

import (
	"fmt"
	"sort"
	"strings"
)

type ShellFormat string

const (
	FormatBash       ShellFormat = "bash"
	FormatPowershell ShellFormat = "powershell"
	FormatDotenv     ShellFormat = "dotenv"
)

// Export formats env vars for the given shell format.
func Export(vars EnvVars, format ShellFormat) string {
	m := vars.AsMap()

	// Sort keys for stable output
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, k := range keys {
		v := m[k]
		switch format {
		case FormatPowershell:
			fmt.Fprintf(&b, "$env:%s = \"%s\"\n", k, v)
		case FormatDotenv:
			fmt.Fprintf(&b, "%s=%s\n", k, v)
		default: // bash/zsh
			fmt.Fprintf(&b, "export %s=\"%s\"\n", k, v)
		}
	}
	return b.String()
}
