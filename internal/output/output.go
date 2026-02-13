package output

import (
	"fmt"
	"io"
	"os"
	"strings"
)

var W io.Writer = os.Stdout

func OK(msg string, args ...any) {
	fmt.Fprintf(W, "  [OK]   %s\n", fmt.Sprintf(msg, args...))
}

func Warn(msg string, args ...any) {
	fmt.Fprintf(W, "  [WARN] %s\n", fmt.Sprintf(msg, args...))
}

func Fail(msg string, args ...any) {
	fmt.Fprintf(W, "  [FAIL] %s\n", fmt.Sprintf(msg, args...))
}

func Header(msg string) {
	fmt.Fprintf(W, "\n%s\n%s\n", msg, strings.Repeat("─", len(msg)))
}

func Bullet(msg string, args ...any) {
	fmt.Fprintf(W, "  • %s\n", fmt.Sprintf(msg, args...))
}

// Table prints rows as aligned columns. First row is the header.
func Table(rows [][]string) {
	if len(rows) == 0 {
		return
	}

	widths := make([]int, len(rows[0]))
	for _, row := range rows {
		for i, col := range row {
			if i < len(widths) && len(col) > widths[i] {
				widths[i] = len(col)
			}
		}
	}

	for i, row := range rows {
		fmt.Fprint(W, "  ")
		for j, col := range row {
			if j < len(widths) {
				fmt.Fprintf(W, "%-*s", widths[j]+2, col)
			}
		}
		fmt.Fprintln(W)
		if i == 0 {
			fmt.Fprint(W, "  ")
			for j, w := range widths {
				fmt.Fprint(W, strings.Repeat("─", w))
				if j < len(widths)-1 {
					fmt.Fprint(W, "  ")
				}
			}
			fmt.Fprintln(W)
		}
	}
}
