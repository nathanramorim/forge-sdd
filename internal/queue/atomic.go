package queue

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// WriteFileAtomic grava dados em um arquivo temporário no mesmo diretório
// e em seguida realiza a substituição atômica via os.Rename.
func WriteFileAtomic(targetPath string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("falha ao criar diretorio %s: %w", dir, err)
	}

	tmpPath, err := escreverTemporario(dir, data, perm)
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

// escreverTemporario grava data em um temporário de dir (nome .tmp-*, que nenhum leitor de *.json
// enxerga), já sincronizado e com a permissão pedida. Em erro nada sobra.
func escreverTemporario(dir string, data []byte, perm os.FileMode) (caminho string, err error) {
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

// linkArquivo publica sem substituir o destino; injetável nos testes (TST-04).
var linkArquivo = os.Link

// maxSufixos limita a procura de um nome livre.
const maxSufixos = 10000

// ligarComSufixo cria em dir um hard link para origem com o primeiro nome livre entre
// <base>.json, <base>-1.json, ... Nunca substitui; destino que seja link simbólico é recusado.
// Sem suporte a hard link, é erro de escrita.
func ligarComSufixo(origem, dir, base string) (string, error) {
	for n := 0; n < maxSufixos; n++ {
		nome := base + ".json"
		if n > 0 {
			nome = fmt.Sprintf("%s-%d.json", base, n)
		}
		destino := filepath.Join(dir, nome)
		if err := refuseSymlink(destino); err != nil {
			return "", err
		}
		err := linkArquivo(origem, destino)
		if err == nil {
			return destino, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return "", fmt.Errorf("falha ao publicar %s: %w", destino, err)
		}
	}
	return "", fmt.Errorf("sem nome livre para %s em %s", base, dir)
}

// publicarExclusivo grava data em um arquivo novo de dir, de forma atômica e por criação
// exclusiva: temporário na mesma pasta publicado por hard link.
func publicarExclusivo(dir, base string, data []byte) (string, error) {
	tmp, err := escreverTemporario(dir, data, 0o644)
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(tmp) }()
	return ligarComSufixo(tmp, dir, base)
}

// moverSemSobrescrever leva o arquivo regular origem para a pasta destino sem substituir nada.
func moverSemSobrescrever(origem, destino string) error {
	fi, err := os.Lstat(origem)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%s não é arquivo regular (link simbólico não é movido)", origem)
	}
	base := filepath.Base(origem)
	if _, err := ligarComSufixo(origem, destino, base[:len(base)-len(filepath.Ext(base))]); err != nil {
		return err
	}
	return os.Remove(origem)
}

// serializar é o formato dos JSON gravados pelo Forge: indentado e com quebra final.
func serializar(v any) ([]byte, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// WriteJSONAtomic serializa e grava uma estrutura em JSON de forma indentada e atômica.
func WriteJSONAtomic(targetPath string, v any, perm os.FileMode) error {
	data, err := serializar(v)
	if err != nil {
		return fmt.Errorf("falha ao serializar JSON para %s: %w", targetPath, err)
	}
	return WriteFileAtomic(targetPath, data, perm)
}
