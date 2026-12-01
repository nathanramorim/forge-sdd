//go:build !windows

package harness

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// tentarGuardaSO pede o guarda do lock sem bloquear: abre (ou cria) o arquivo sem seguir link e
// tenta flock(LOCK_EX|LOCK_NB). Devolve ok=false se outro descritor detém o guarda. Fechar o arquivo
// solta o guarda, e o kernel o solta sozinho se o processo morrer.
func tentarGuardaSO(caminho string) (func(), bool, error) {
	if err := conferirGuarda(caminho); err != nil {
		return nil, false, err
	}
	f, err := os.OpenFile(caminho, os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW, 0o644)
	if err != nil {
		return nil, false, err
	}
	fi, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, false, err
	}
	if !fi.Mode().IsRegular() {
		_ = f.Close()
		return nil, false, fmt.Errorf("%s não é arquivo regular (%s)", caminho, fi.Mode().Type())
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if !errors.Is(err, syscall.EINTR) {
			break
		}
	}
	if err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("flock: %w", err)
	}
	return func() { _ = f.Close() }, true, nil
}
