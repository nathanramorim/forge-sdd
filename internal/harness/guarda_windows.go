//go:build windows

package harness

import (
	"errors"
	"fmt"
	"syscall"
)

// errCompartilhamento é ERROR_SHARING_VIOLATION: outro handle tem o arquivo aberto sem compartilhar.
const errCompartilhamento syscall.Errno = 32

// tentarGuardaSO pede o guarda do lock sem bloquear: CreateFile com compartilhamento 0 (ninguém mais
// abre o arquivo enquanto o handle existir) e FILE_FLAG_OPEN_REPARSE_POINT (não segue link).
// Devolve ok=false se outro handle detém o guarda. Fechar o handle solta o guarda, e o sistema o
// solta sozinho se o processo morrer.
func tentarGuardaSO(caminho string) (func(), bool, error) {
	if err := conferirGuarda(caminho); err != nil {
		return nil, false, err
	}
	nome, err := syscall.UTF16PtrFromString(caminho)
	if err != nil {
		return nil, false, err
	}
	h, err := syscall.CreateFile(nome, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil,
		syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL|syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		if errors.Is(err, errCompartilhamento) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("CreateFile: %w", err)
	}
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(h, &info); err != nil {
		_ = syscall.CloseHandle(h)
		return nil, false, fmt.Errorf("GetFileInformationByHandle: %w", err)
	}
	if info.FileAttributes&(syscall.FILE_ATTRIBUTE_DIRECTORY|syscall.FILE_ATTRIBUTE_REPARSE_POINT) != 0 {
		_ = syscall.CloseHandle(h)
		return nil, false, fmt.Errorf("%s não é arquivo regular", caminho)
	}
	return func() { _ = syscall.CloseHandle(h) }, true, nil
}
