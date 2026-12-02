//go:build windows

package pipeline

import "os"

// pidVivo: no Windows o FindProcess falha quando o processo não existe.
func pidVivo(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	_ = p.Release()
	return true
}
