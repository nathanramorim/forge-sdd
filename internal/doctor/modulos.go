package doctor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/modulo"
)

// depsModulos são as leituras reais da Constituição. A da árvore é só um filtro barato; quem
// libera é a da branch principal, lida pela leitura única do gate (DUP-01), sem atualizar a
// origem e sem ler base_branch da árvore de trabalho (ADR-0022).
func depsModulos() modulo.DepsDoctor {
	return modulo.DepsDoctor{Deps: modulo.Deps{
		ConstituicaoLocal: func(dir string) (string, error) {
			data, err := os.ReadFile(filepath.Join(dir, "sdd", "memory", "constitution.md"))
			if errors.Is(err, os.ErrNotExist) {
				return "", nil
			}
			return string(data), err
		},
		ConstituicaoBase: func(dir string) (string, error) {
			txt, ok := gate.ArquivoDaPrincipal(dir, "sdd/memory/constitution.md", false)
			if !ok {
				return "", errors.New("constituição da branch principal ilegível")
			}
			return txt, nil
		},
	}}
}

// checaModulos explica por que cada módulo permitido roda ou não e soma as checagens da
// capacidade `doctor` dele. Sem módulo permitido devolve nada, e o relatório fica idêntico (RN-1).
// Problema de módulo é sempre aviso, nunca falha: o código de saída não depende de módulo.
func checaModulos(dir string, d modulo.DepsDoctor) []Checagem {
	diag := modulo.Diagnosticar(dir, d)
	if len(diag.Estados) == 0 {
		return nil
	}
	var linhas []Checagem
	ids := map[string]bool{}
	ativos, problemas := 0, 0
	for _, e := range diag.Estados {
		c := checagemDoEstado(e)
		if ids[c.ID] {
			continue
		}
		ids[c.ID] = true
		if c.Status == StatusOK {
			ativos++
		} else {
			problemas++
		}
		linhas = append(linhas, c)
	}
	resumo := ok("modulos", fmt.Sprintf("%d versão(ões) de módulo conferida(s), %d rodando", len(linhas), ativos))
	if problemas > 0 {
		resumo = aviso("modulos", fmt.Sprintf("%d de %d módulo(s) não rodam como esperado e somem dos comandos em silêncio", problemas, len(linhas)),
			"veja as checagens modulos:<nome>; para rodar, valem as quatro condições: nome na Constituição, binário na pasta do usuário, hash igual ao autorizado e contrato compatível")
	}
	out := append([]Checagem{resumo}, linhas...)
	for _, m := range diag.Checagens {
		out = append(out, checagemDoModulo(m, ids))
	}
	return out
}

func checagemDoEstado(e modulo.Estado) Checagem {
	id := "modulos:" + e.Nome
	nome := e.Nome
	if e.Versao != "" {
		id += "@" + e.Versao
		nome += " " + e.Versao
	}
	hash := ""
	if e.HashCurto != "" {
		hash = ", hash " + e.HashCurto
	}
	aut := "não autorizado"
	if e.Autorizado {
		aut = "autorizado"
	}
	switch {
	case !e.Ativo:
		return aviso(id, fmt.Sprintf("%s%s, %s: %s", nome, hash, aut, e.Problema), e.Sugestao)
	case e.Doctor != "":
		return aviso(id, fmt.Sprintf("%s, contrato %d-%d%s, %s: %s", nome, e.Contrato.Min, e.Contrato.Max, hash, aut, e.Doctor), "confira o módulo; o resto do forge segue funcionando")
	}
	return ok(id, fmt.Sprintf("%s, contrato %d-%d%s, %s", nome, e.Contrato.Min, e.Contrato.Max, hash, aut))
}

// checagemDoModulo enquadra a saída do módulo como dado de terceiro: o texto leva a origem no
// início, e o status nunca passa de aviso (SEG-01). ID repetido ganha sufixo, para o relatório
// continuar válido.
func checagemDoModulo(m modulo.Checagem, usados map[string]bool) Checagem {
	nome := strings.SplitN(strings.TrimPrefix(m.ID, "modulo:"), ":", 2)[0]
	id := m.ID
	for n := 2; usados[id]; n++ {
		id = fmt.Sprintf("%s-%d", m.ID, n)
	}
	usados[id] = true
	detalhe := "saída do módulo " + nome + " (dado não confiável): " + m.Detalhe
	if m.Status == modulo.StatusOK {
		return ok(id, detalhe)
	}
	sug := "consulte a documentação do módulo " + nome
	if m.Sugestao != "" {
		sug = "do módulo " + nome + ": " + m.Sugestao
	}
	return aviso(id, detalhe, sug)
}
