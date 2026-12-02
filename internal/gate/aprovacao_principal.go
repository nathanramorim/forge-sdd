package gate

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/vcs"
)

// Leitura da Aprovação da spec só da branch principal (feat-126-05, ADR-0035 D-8 e D-11): aprovar é
// o dono mesclar o PR, então a linha só vale lida da principal. Uma linha na árvore de trabalho, em
// outra branch, na queue.json ou num parecer do Reviewer não libera nada, em qualquer `autonomy`.

// prazoDaAtualizacao limita o `git fetch` que atualiza origin/<base> antes da leitura.
const prazoDaAtualizacao = 20 * time.Second

// prazoDaLeitura limita cada `git` de leitura (rev-parse, show, ls-tree, cat-file).
const prazoDaLeitura = 10 * time.Second

// refPrincipal devolve a ref de onde a aprovação é lida: `origin/<base>` (atualizada) ou, com o VCS
// `nenhum` (merge local, sem PR), a `<base>` local. ok é falso quando a ref não existe.
func refPrincipal(dir string, atualizar bool) (ref string, ok bool) {
	prefixo, remoto := "refs/remotes/origin/", true
	if nome, err := vcs.LeVCS(dir); err == nil && nome == "nenhum" {
		prefixo, remoto = "refs/heads/", false
	}
	if remoto {
		if _, err := gitLeitura(dir, "remote", "get-url", "origin"); err != nil {
			remoto = false // sem origin não há o que atualizar
		}
	}
	existe := func(r string) bool {
		_, err := gitLeitura(dir, "rev-parse", "--verify", "--quiet", r+"^{commit}")
		return err == nil
	}
	ref = prefixo + "main"
	if remoto && atualizar {
		atualizaOrigem(dir, "main")
	}
	if !existe(ref) {
		return ref, false
	}
	// A base vem do forge.json da própria principal, nunca da árvore de trabalho: quem edita a
	// árvore não escolhe qual ref vale como principal.
	if dados, err := gitLeitura(dir, "show", ref+":.forge/config/forge.json"); err == nil {
		var cfg struct {
			BaseBranch string `json:"base_branch"`
		}
		if json.Unmarshal([]byte(dados), &cfg) == nil && cfg.BaseBranch != "" && cfg.BaseBranch != "main" {
			if !config.ValidBaseBranch(cfg.BaseBranch) {
				return ref, false
			}
			if remoto && atualizar {
				atualizaOrigem(dir, cfg.BaseBranch)
			}
			ref = prefixo + cfg.BaseBranch
			return ref, existe(ref)
		}
	}
	return ref, true
}

// NomeDaPrincipal devolve o nome da branch principal (sem prefixo de ref), pela mesma resolução que
// lê a aprovação: a base vem do forge.json da principal, nunca da árvore de trabalho. ok é falso
// quando a ref não existe. Não busca na rede.
func NomeDaPrincipal(dir string) (nome string, ok bool) {
	ref, ok := refPrincipal(dir, false)
	if !ok {
		return "", false
	}
	return strings.TrimPrefix(strings.TrimPrefix(ref, "refs/remotes/origin/"), "refs/heads/"), true
}

// atualizaOrigem traz origin/<base>. Sem rede vale a ref que já existe: a leitura só pode negar
// uma aprovação que ainda não chegou, nunca liberar uma que não existe.
func atualizaOrigem(dir, base string) {
	ctx, cancel := context.WithTimeout(context.Background(), prazoDaAtualizacao)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "fetch", "--quiet", "--no-write-fetch-head", "origin", "+refs/heads/"+base+":refs/remotes/origin/"+base)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	_ = cmd.Run()
}

// gitLeitura roda um comando git de leitura, com argv explícito e sem shell (SEG-03).
func gitLeitura(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), prazoDaLeitura)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return string(out), err
}

// ArquivoDaPrincipal é a leitura única de um arquivo regular da principal (DUP-01): a base vem do
// forge.json da própria principal e nunca da árvore de trabalho, e link simbólico é recusado.
// Com atualizar, origin/<base> é buscada antes (com prazo); sem rede vale a ref que já existe.
func ArquivoDaPrincipal(dir, relativo string, atualizar bool) (string, bool) {
	ref, ok := refPrincipal(dir, atualizar)
	if !ok || strings.HasPrefix(relativo, "-") {
		return "", false
	}
	entrada, err := gitLeitura(dir, "ls-tree", ref, "--", relativo)
	campos := strings.Fields(entrada)
	if err != nil || len(campos) < 3 || (campos[0] != "100644" && campos[0] != "100755") || campos[1] != "blob" {
		return "", false
	}
	conteudo, err := gitLeitura(dir, "cat-file", "blob", campos[2])
	if err != nil {
		return "", false
	}
	if len(conteudo) > maxStatusBytes {
		conteudo = conteudo[:maxStatusBytes]
	}
	return conteudo, true
}

// AprovacaoNaPrincipal diz se o status.md da iniciativa, lido da principal, traz a Aprovação da
// spec. É a leitura única de `Dispatch`, `ApplySpecVerdict`, `EnqueueGoalSteps` e `queue enqueue`.
// Sem a ref, sem o arquivo ou com id inválido, vale "não aprovado".
func AprovacaoNaPrincipal(dir, iniciativa string) bool {
	return aprovacaoNaPrincipal(dir, iniciativa, true)
}

// AprovacaoNaPrincipalSemRede é a mesma leitura sem `git fetch`: vale a ref que já existe
// localmente e nada é escrito em refs/remotes (o --dry-run do condutor é só leitura).
func AprovacaoNaPrincipalSemRede(dir, iniciativa string) bool {
	return aprovacaoNaPrincipal(dir, iniciativa, false)
}

func aprovacaoNaPrincipal(dir, iniciativa string, atualizar bool) bool {
	if !layout.ValidInitiative(iniciativa) {
		return false
	}
	conteudo, ok := ArquivoDaPrincipal(dir, "sdd/discovery/"+iniciativa+"/"+layout.StatusFileName, atualizar)
	return ok && LeGate1DoStatus(conteudo).Aprovado()
}

// AprovacaoDoFixNaPrincipal diz se o arquivo do fix (caminho relativo ao projeto), lido da
// principal, traz a própria Aprovação da spec.
func AprovacaoDoFixNaPrincipal(dir, fixRel string) bool {
	return aprovacaoDoFixNaPrincipal(dir, fixRel, true)
}

// AprovacaoDoFixNaPrincipalSemRede é a AprovacaoDoFixNaPrincipal sem `git fetch`.
func AprovacaoDoFixNaPrincipalSemRede(dir, fixRel string) bool {
	return aprovacaoDoFixNaPrincipal(dir, fixRel, false)
}

func aprovacaoDoFixNaPrincipal(dir, fixRel string, atualizar bool) bool {
	fixRel = filepath.ToSlash(filepath.Clean(fixRel))
	if filepath.IsAbs(fixRel) || fixRel == ".." || strings.HasPrefix(fixRel, "../") || !strings.HasSuffix(fixRel, ".md") {
		return false
	}
	conteudo, ok := ArquivoDaPrincipal(dir, fixRel, atualizar)
	return ok && LeGate1DoStatus(conteudo).Aprovado()
}

var specDaIniciativaRe = regexp.MustCompile(`^sdd/discovery/([^/]+)/(features|fixes)/[^/]+\.md$`)

// AprovacaoDaSpecNaPrincipal decide se a spec em specPath (relativa ao projeto, ou absoluta dentro
// dele) pode ir para a fila: a feature do split vale pela aprovação da iniciativa; o fix, pela
// linha do próprio arquivo. Spec fora de sdd/discovery/<id>/{features,fixes} não tem iniciativa
// para consultar e fica fora desta regra. motivo diz o que falta quando recusa.
func AprovacaoDaSpecNaPrincipal(dir, specPath string) (ok bool, motivo string) {
	rel := filepath.ToSlash(filepath.Clean(specPath))
	if filepath.IsAbs(specPath) {
		r, err := filepath.Rel(dir, specPath)
		if err != nil {
			return true, ""
		}
		rel = filepath.ToSlash(r)
	}
	m := specDaIniciativaRe.FindStringSubmatch(rel)
	if m == nil {
		return true, ""
	}
	if m[2] == "fixes" {
		if AprovacaoDoFixNaPrincipal(dir, rel) {
			return true, ""
		}
		return false, fmt.Sprintf("o fix %s não tem a Aprovação da spec na branch principal: o dono mescla o PR do fix e a fila só aceita depois (FLX-01)", rel)
	}
	if AprovacaoNaPrincipal(dir, m[1]) {
		return true, ""
	}
	return false, fmt.Sprintf("a iniciativa %s não tem a Aprovação da spec na branch principal: o dono mescla o PR da spec e a fila só aceita depois (FLX-01)", m[1])
}
