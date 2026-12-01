package queue

// Guarda de versão da fila (fix-104-21, feat-104-21b): um binário mais antigo regrava o
// queue.json e o state/ só com os campos que conhece e apaga o que a versão nova acrescentou.
// Todo ponto que grava esses arquivos carimba a versão que gravou (escrito_por) e recusa gravar
// sobre arquivo carimbado por versão mais nova. A guarda não cria trava: quem já grava sob
// travarFila continua sob ela.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/layout"
)

// ErrFilaDeVersaoMaisNova indica que a fila (ou o estado) foi gravada por versão mais nova do
// forge; nada foi gravado.
var ErrFilaDeVersaoMaisNova = errors.New("fila gravada por versão mais nova do forge")

// versaoPropria é a versão deste binário, injetada pelo main (DefinirVersao).
var versaoPropria atomic.Value

// DefinirVersao registra a versão do binário que carimba e confere a fila. Vazia ou "dev" não
// bloqueia nem carimba.
func DefinirVersao(v string) {
	versaoPropria.Store(strings.TrimSpace(v))
}

func versaoAtual() string {
	v, _ := versaoPropria.Load().(string)
	return v
}

// carimbo é o que basta ler de um arquivo da fila para a guarda.
type carimbo struct {
	EscritoPor string `json:"escrito_por"`
}

// lerCarimbo devolve o escrito_por do arquivo em disco; arquivo inexistente, ilegível como JSON
// ou sem o campo devolve vazio (grava como antes).
func lerCarimbo(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("falha ao ler %s: %w", path, err)
	}
	return carimboDe(data), nil
}

func carimboDe(data []byte) string {
	var c carimbo
	if json.Unmarshal(data, &c) != nil {
		return ""
	}
	return strings.TrimSpace(c.EscritoPor)
}

// decidirCarimbo aplica a regra com o carimbo já lido: recusa se o disco for de versão mais nova;
// senão devolve o carimbo a gravar (a versão própria, ou o do disco quando este binário não é
// comparável, para não apagar a marca de quem gravou).
func decidirCarimbo(path, emDisco string) (string, error) {
	propria := versaoAtual()
	if !config.VersaoComparavel(propria) {
		return emDisco, nil
	}
	if config.VersaoComparavel(emDisco) && config.VersaoMenor(propria, emDisco) {
		return "", fmt.Errorf("%w (%s): a fila foi gravada pela %s e este binário é a %s; atualize o forge e reabra as janelas com forge up --reiniciar",
			ErrFilaDeVersaoMaisNova, path, emDisco, propria)
	}
	return propria, nil
}

// guardaDeVersao lê o escrito_por de path e devolve o carimbo a gravar, ou
// ErrFilaDeVersaoMaisNova sem tocar o arquivo.
func guardaDeVersao(path string) (string, error) {
	emDisco, err := lerCarimbo(path)
	if err != nil {
		return "", err
	}
	return decidirCarimbo(path, emDisco)
}

// VersoesGravadas devolve, por iniciativa, a versão mais nova que gravou o queue.json ou algum
// arquivo de state/. Iniciativa sem carimbo não entra. Só lê.
func VersoesGravadas(dir string) (map[string]string, error) {
	res := map[string]string{}
	ents, err := os.ReadDir(layout.Discovery(dir))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return res, nil
		}
		return nil, err
	}
	for _, e := range ents {
		if !e.IsDir() || !layout.ValidInitiative(e.Name()) {
			continue
		}
		base := filepath.Join(layout.Discovery(dir), e.Name())
		arquivos := []string{filepath.Join(base, layout.QueueFileName)}
		if sts, err := os.ReadDir(filepath.Join(base, StateDirName)); err == nil {
			for _, s := range sts {
				if s.Type().IsRegular() && strings.HasSuffix(s.Name(), ".json") {
					arquivos = append(arquivos, filepath.Join(base, StateDirName, s.Name()))
				}
			}
		}
		maior := ""
		for _, p := range arquivos {
			v, err := lerCarimbo(p)
			if err != nil || !config.VersaoComparavel(v) {
				continue
			}
			if maior == "" || config.VersaoMenor(maior, v) {
				maior = v
			}
		}
		if maior != "" {
			res[e.Name()] = maior
		}
	}
	return res, nil
}
