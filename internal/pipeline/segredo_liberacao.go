package pipeline

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// A liberação do dono carrega uma prova (HMAC-SHA256) que o agente não gera sem o segredo. O segredo
// fica fora da árvore do projeto, na pasta de configuração do usuário (`forge-sdd/segredo`, 0600), e é
// criado por `forge liberar-merge` na primeira vez. Os hooks recusam Read, Edit, Write e MultiEdit nele.
// Limite honesto: um processo do mesmo usuário que leia o arquivo por outro caminho (script, python)
// ainda o lê; a garantia forte continua sendo conta separada para agentes e proteção de branch.

const (
	nomeDaPastaDoSegredo = "forge-sdd"
	nomeDoSegredo        = "segredo"
	tamanhoDoSegredo     = 32
)

// pastaDoSegredo é a costura dos testes; a real é a pasta de configuração do usuário.
var pastaDoSegredo = func() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("pasta de configuração do usuário: %w", err)
	}
	return filepath.Join(base, nomeDaPastaDoSegredo), nil
}

func caminhoDoSegredo() (string, error) {
	pasta, err := pastaDoSegredo()
	if err != nil {
		return "", err
	}
	return filepath.Join(pasta, nomeDoSegredo), nil
}

// leSegredo lê o segredo existente. Ausente, link simbólico, curto demais ou legível por outros
// (fora do Windows) é erro: a liberação não vale sem um segredo íntegro.
func leSegredo() ([]byte, error) {
	caminho, err := caminhoDoSegredo()
	if err != nil {
		return nil, err
	}
	fi, err := os.Lstat(caminho)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, errors.New("o segredo da liberação não é um arquivo regular")
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("o segredo da liberação tem permissão aberta demais (use 0600)")
	}
	b, err := os.ReadFile(caminho)
	if err != nil {
		return nil, err
	}
	seg, err := hex.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(seg) < tamanhoDoSegredo {
		return nil, errors.New("o segredo da liberação está corrompido")
	}
	return seg, nil
}

// segredoOuCria devolve o segredo, criando-o (0600, sem sobrescrever) na primeira vez.
func segredoOuCria() ([]byte, error) {
	if seg, err := leSegredo(); err == nil {
		return seg, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	caminho, err := caminhoDoSegredo()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(caminho), 0o700); err != nil {
		return nil, fmt.Errorf("criar a pasta do segredo: %w", err)
	}
	seg := make([]byte, tamanhoDoSegredo)
	if _, err := rand.Read(seg); err != nil {
		return nil, fmt.Errorf("gerar o segredo: %w", err)
	}
	f, err := os.OpenFile(caminho, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, fmt.Errorf("criar o segredo: %w", err)
	}
	_, werr := f.WriteString(hex.EncodeToString(seg) + "\n")
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		_ = os.Remove(caminho)
		return nil, fmt.Errorf("gravar o segredo: %w", werr)
	}
	return seg, nil
}

// macDaLiberacao assina PR, HEAD e hora; mudar qualquer um invalida a prova.
func macDaLiberacao(seg []byte, pr int, head, em string) string {
	h := hmac.New(sha256.New, seg)
	fmt.Fprintf(h, "forge-liberacao-v1|%d|%s|%s", pr, head, em)
	return hex.EncodeToString(h.Sum(nil))
}

// macConfere compara em tempo constante.
func macConfere(seg []byte, l LiberacaoDeMerge) bool {
	esperado, err := hex.DecodeString(macDaLiberacao(seg, l.PR, l.HeadSHA, l.Em))
	if err != nil {
		return false
	}
	recebido, err := hex.DecodeString(l.MAC)
	return err == nil && hmac.Equal(esperado, recebido)
}
