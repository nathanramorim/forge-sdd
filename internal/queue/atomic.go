package queue

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/forge-sdd/cli/internal/atomico"
)

// WriteFileAtomic grava dados em um arquivo temporário no mesmo diretório
// e em seguida realiza a substituição atômica via os.Rename (atomico.GravarArquivo).
func WriteFileAtomic(targetPath string, data []byte, perm os.FileMode) error {
	return atomico.GravarArquivo(targetPath, data, perm)
}

// escreverTemporario grava data em um temporário de dir (atomico.EscreverTemporario).
func escreverTemporario(dir string, data []byte, perm os.FileMode) (string, error) {
	return atomico.EscreverTemporario(dir, data, perm)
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
