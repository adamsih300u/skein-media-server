package backup

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Versions are the major versions of the database and of pg_dump (ADR 0061).
// pg_dump refuses a server newer than itself.
type Versions struct{ Server, Client int }

// Warning says why backups fail, or returns "" when they work.
func (v Versions) Warning() string {
	switch {
	case v.Client == 0:
		return fmt.Sprintf("pg_dump is missing, so backups fail. Install the PostgreSQL %d client tools.", v.Server)
	case v.Client < v.Server:
		return fmt.Sprintf("pg_dump is version %d and the database is version %d, so backups fail. Rebuild the image with PG_MAJOR=%d.", v.Client, v.Server, v.Server)
	}
	return ""
}

// ParseMajor reads the major version from text such as
// "pg_dump (PostgreSQL) 18.7" or "19beta1". It returns 0 when none is found.
func ParseMajor(s string) int {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0
	}
	word := f[len(f)-1]
	end := 0
	for end < len(word) && word[end] >= '0' && word[end] <= '9' {
		end++
	}
	n, err := strconv.Atoi(word[:end])
	if err != nil {
		return 0
	}
	return n
}

// ClientMajor runs pg_dump --version. It returns 0 when the program is missing.
func ClientMajor(ctx context.Context) int {
	out, err := exec.CommandContext(ctx, "pg_dump", "--version").Output()
	if err != nil {
		return 0
	}
	return ParseMajor(string(out))
}
