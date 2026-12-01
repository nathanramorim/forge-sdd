// Package atomico é a gravação atômica de arquivos (temporário no mesmo diretório e rename),
// sem dependência de outro pacote interno. Fica numa folha para que config e queue a usem sem
// ciclo de import (feat-106-41b: queue passou a depender de skills, que depende de config).
package atomico

import (
	"fmt"
	"os"
	"path/filepath"
)

// GravarArquivo grava data num temporário do mesmo diretório e substitui o destino com
// os.Rename: em falha, o destino fica como estava.
func GravarArquivo(targetPath string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("falha ao criar diretorio %s: %w", dir, err)
	}

	tmpPath, err := EscreverTemporario(dir, data, perm)
	if err != nil {
		return err
	}
	// Garante remoção em caso de erro antes do rename
	defer func() {
		if tmpPath != "" {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := os.Rename(tmpPath, targetPath); err != nil {
		return fmt.Errorf("falha ao renomear %s -> %s: %w", tmpPath, targetPath, err)
	}

	tmpPath = "" // rename bem-sucedido, cancela defer remove
	return nil
}

// EscreverTemporario grava data em um temporário de dir (nome .tmp-*, que nenhum leitor de *.json
// enxerga), já sincronizado e com a permissão pedida. Em erro nada sobra.
func EscreverTemporario(dir string, data []byte, perm os.FileMode) (caminho string, err error) {
	tmpFile, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return "", fmt.Errorf("falha ao criar arquivo temporario em %s: %w", dir, err)
	}
	tmpPath := tmpFile.Name()
	defer func() {
		if err != nil {
			_ = tmpFile.Close()
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmpFile.Write(data); err != nil {
		return "", fmt.Errorf("falha ao escrever em %s: %w", tmpPath, err)
	}
	if err := tmpFile.Sync(); err != nil {
		return "", fmt.Errorf("falha ao sincronizar %s: %w", tmpPath, err)
	}
	if err := tmpFile.Close(); err != nil {
		return "", fmt.Errorf("falha ao fechar %s: %w", tmpPath, err)
	}
	if err := os.Chmod(tmpPath, perm); err != nil {
		return "", fmt.Errorf("falha ao definir permissoes em %s: %w", tmpPath, err)
	}
	return tmpPath, nil
}
