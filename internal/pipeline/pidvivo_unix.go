//go:build !windows

package pipeline

import (
	"os"
	"syscall"
)

// pidVivo diz se o processo existe (sinal 0 não entrega nada). EPERM também é vivo.
func pidVivo(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = p.Signal(syscall.Signal(0))
	return err == nil || err == syscall.EPERM
}
