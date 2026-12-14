//go:build windows

package fileutil

import (
	"os"
	"syscall"
	"time"
)

func AccessTime(path string) (time.Time, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return time.Time{}, err
	}
	d := fi.Sys().(*syscall.Win32FileAttributeData)
	return time.Unix(0, d.LastAccessTime.Nanoseconds()), nil
}
