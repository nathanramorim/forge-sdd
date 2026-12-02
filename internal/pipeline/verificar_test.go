package pipeline

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/forge-sdd/cli/internal/gate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const specVerificar = `# feat-90-01: exemplo

## O que já existe

| a | b |

## Rules e IDs da Constituição Aplicáveis

` + "`ARQ-01`, `SEG-01`" + `. ADR-0004.

## Critérios de Aceitação Executáveis

` + "```bash\ntrue\n```\n"

// gravacao é um executor falso que roda git de verdade e registra toda chamada; gh e az falham.
type gravacao struct {
	mu       sync.Mutex
	chamadas []string
}

func (g *gravacao) run(dir, name string, args ...string) (string, error) {
	g.mu.Lock()
	g.chamadas = append(g.chamadas, name+" "+strings.Join(args, " "))
	g.mu.Unlock()
	if name != "git" {
		return "", assert.AnError
	}
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	return string(out), err
}

func (g *gravacao) chamouCLI() bool {
	for _, c := range g.chamadas {
		if !strings.HasPrefix(c, "git ") {
			return true
		}
	}
	return false
}

func gitV(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.email=t@t", "-c", "user.name=t", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	return strings.TrimSpace(string(out))
}

func escreverV(t *testing.T, dir, rel, conteudo string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
	require.NoError(t, os.WriteFile(p, []byte(conteudo), 0o644))
}

// projetoVerificar cria um repositório com a principal "main" e a feature em feat/90-01-x, com
// um commit à frente (VCS nenhum).
func projetoVerificar(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	gitV(t, dir, "init", "-q", "-b", "main")
	escreverV(t, dir, "sdd/memory/constitution.md", "| VCS / Work Item System | nenhum |\n\n- ARQ-01 a\n- SEG-01 b\n")
	escreverV(t, dir, "sdd/spec/adr/adr-0004-x.md", "# ADR-0004\n\n- **Status:** `aceito`\n")
	escreverV(t, dir, "sdd/discovery/90-x/features/feat-90-01-exemplo.md", specVerificar)
	escreverV(t, dir, "sdd/discovery/90-x/status.md", "# Status\n")
	gitV(t, dir, "add", "-A")
	gitV(t, dir, "commit", "-q", "-m", "base")
	gitV(t, dir, "checkout", "-q", "-b", "feat/90-01-exemplo")
	escreverV(t, dir, "x.txt", "feature\n")
	gitV(t, dir, "add", "-A")
	gitV(t, dir, "commit", "-q", "-m", "feature")
	return dir
}

func gateOk(string, gate.Options) ([]gate.CheckResult, error) {
	return []gate.CheckResult{{ID: "P-01", Rule: "FLX-02", Passed: true}}, nil
}

func paramsV(g *gravacao, ponto, feature string) ParamsVerificar {
	return ParamsVerificar{Ponto: ponto, Feature: feature, Run: g.run, Gate: gateOk}
}

func pendencia(rel Relatorio, nome string) *Checagem {
	for i := range rel.Checagens {
		if rel.Checagens[i].Nome == nome && !rel.Checagens[i].Ok {
			return &rel.Checagens[i]
		}
	}
	return nil
}

func vereditoArq(t *testing.T, campos map[string]any) string {
	t.Helper()
	b, err := json.Marshal(campos)
	require.NoError(t, err)
	p := filepath.Join(t.TempDir(), "veredito.json")
	require.NoError(t, os.WriteFile(p, b, 0o644))
	return p
}

func TestVerificarEntregaConformeNoCaminhoFeliz(t *testing.T) {
	dir := projetoVerificar(t)
	g := &gravacao{}
	head := gitV(t, dir, "rev-parse", "HEAD")
	p := paramsV(g, PontoEntrega, "feat-90-01")
	p.Veredito = vereditoArq(t, map[string]any{"head_sha": head, "ponto": "entrega", "veredito": "conforme", "feature": "feat-90-01"})
	rel, err := Verificar(dir, p)
	require.NoError(t, err)
	assert.True(t, rel.Ok, "%+v", rel.Checagens)
	assert.False(t, g.chamouCLI(), g.chamadas)
}

func TestVerificarSpecSemLLMNemGate(t *testing.T) {
	dir := projetoVerificar(t)
	g := &gravacao{}
	p := paramsV(g, PontoSpec, "feat-90-01")
	p.Gate = func(string, gate.Options) ([]gate.CheckResult, error) {
		t.Fatal("o ponto spec não roda o gate")
		return nil, nil
	}
	rel, err := Verificar(dir, p)
	require.NoError(t, err)
	assert.True(t, rel.Ok, "%+v", rel.Checagens)
}

func TestVerificarExigePontoEFeature(t *testing.T) {
	dir := projetoVerificar(t)
	g := &gravacao{}
	for nome, p := range map[string]ParamsVerificar{
		"sem ponto":            paramsV(g, "", "feat-90-01"),
		"ponto desconhecido":   paramsV(g, "tudo", "feat-90-01"),
		"entrega sem feature":  paramsV(g, PontoEntrega, ""),
		"feature com traversa": paramsV(g, PontoSpec, "../../etc"),
		"feature com espaço":   paramsV(g, PontoSpec, "feat 90"),
		"veredito com ..":      {Ponto: PontoSpec, Feature: "feat-90-01", Veredito: "../v.json", Run: g.run, Gate: gateOk},
		"veredito inexistente": {Ponto: PontoSpec, Feature: "feat-90-01", Veredito: filepath.Join(dir, "nao-existe.json"), Run: g.run, Gate: gateOk},
		"spec inexistente":     paramsV(g, PontoSpec, "feat-99-99"),
	} {
		_, err := Verificar(dir, p)
		require.Error(t, err, nome)
		assert.ErrorIs(t, err, ErrUsoVerificar, nome)
	}
}

func TestVerificarVereditoMalformadoEhUsoInvalido(t *testing.T) {
	dir := projetoVerificar(t)
	g := &gravacao{}
	for nome, conteudo := range map[string]string{
		"nao json":      "isso não é json",
		"sem head_sha":  `{"ponto":"entrega","veredito":"conforme"}`,
		"sha nao hex":   `{"head_sha":"$(rm -rf /)","ponto":"entrega","veredito":"conforme"}`,
		"sha curto":     `{"head_sha":"abc","ponto":"entrega","veredito":"conforme"}`,
		"raiz de lista": `[1,2]`,
	} {
		p := paramsV(g, PontoEntrega, "feat-90-01")
		p.Veredito = filepath.Join(t.TempDir(), "v.json")
		require.NoError(t, os.WriteFile(p.Veredito, []byte(conteudo), 0o644))
		_, err := Verificar(dir, p)
		assert.ErrorIs(t, err, ErrUsoVerificar, nome)
	}
}

func TestVerificarReprovaEntregaSemCommitOuNaMain(t *testing.T) {
	g := &gravacao{}
	// O conferidor não tem entrada para o relatório do subagente: "pronto" no chat não muda nada.

	t.Run("sem commit", func(t *testing.T) {
		dir := projetoVerificar(t)
		gitV(t, dir, "reset", "-q", "--hard", "main")
		rel, err := Verificar(dir, paramsV(g, PontoEntrega, "feat-90-01"))
		require.NoError(t, err)
		assert.False(t, rel.Ok)
		assert.NotNil(t, pendencia(rel, "commit da entrega"), "%+v", rel.Checagens)
	})
	t.Run("na principal", func(t *testing.T) {
		dir := projetoVerificar(t)
		gitV(t, dir, "checkout", "-q", "main")
		gitV(t, dir, "merge", "-q", "--ff-only", "feat/90-01-exemplo")
		rel, err := Verificar(dir, paramsV(g, PontoEntrega, "feat-90-01"))
		require.NoError(t, err)
		assert.False(t, rel.Ok)
		assert.NotNil(t, pendencia(rel, "branch da feature"), "%+v", rel.Checagens)
	})
	t.Run("veredito de outro head_sha", func(t *testing.T) {
		dir := projetoVerificar(t)
		p := paramsV(g, PontoEntrega, "feat-90-01")
		p.Veredito = vereditoArq(t, map[string]any{"head_sha": "deadbeefdeadbeef", "ponto": "entrega", "veredito": "conforme"})
		rel, err := Verificar(dir, p)
		require.NoError(t, err)
		assert.False(t, rel.Ok)
		c := pendencia(rel, "veredito preso ao head_sha")
		require.NotNil(t, c, "%+v", rel.Checagens)
		assert.Contains(t, c.Evidencia, "head_sha")
	})
	t.Run("veredito de outro ponto ou não conforme", func(t *testing.T) {
		dir := projetoVerificar(t)
		head := gitV(t, dir, "rev-parse", "HEAD")
		for _, campos := range []map[string]any{
			{"head_sha": head, "ponto": "spec", "veredito": "conforme"},
			{"head_sha": head, "ponto": "entrega", "veredito": "violacao"},
			{"head_sha": head, "ponto": "entrega", "veredito": "conforme", "feature": "feat-90-02"},
		} {
			p := paramsV(g, PontoEntrega, "feat-90-01")
			p.Veredito = vereditoArq(t, campos)
			rel, err := Verificar(dir, p)
			require.NoError(t, err)
			assert.False(t, rel.Ok, "%v", campos)
		}
	})
	t.Run("fila com task aberta", func(t *testing.T) {
		dir := projetoVerificar(t)
		escreverV(t, dir, "sdd/discovery/90-x/queue.json", `{"items":[{"task_id":"feat-90-01-exemplo","status":"building"}]}`)
		rel, err := Verificar(dir, paramsV(g, PontoEntrega, "feat-90-01"))
		require.NoError(t, err)
		assert.NotNil(t, pendencia(rel, "fila da feature"), "%+v", rel.Checagens)
	})
	t.Run("gate reprovado", func(t *testing.T) {
		dir := projetoVerificar(t)
		p := paramsV(g, PontoEntrega, "feat-90-01")
		p.Gate = func(string, gate.Options) ([]gate.CheckResult, error) {
			return []gate.CheckResult{{ID: "P-25", Rule: "TST-01", Passed: false}}, nil
		}
		rel, err := Verificar(dir, p)
		require.NoError(t, err)
		assert.NotNil(t, pendencia(rel, "forge gate (Camada A) e critérios"))
	})
}

func TestVerificarSpecReprovaPendencias(t *testing.T) {
	g := &gravacao{}
	t.Run("seção ausente e rule inexistente", func(t *testing.T) {
		dir := projetoVerificar(t)
		escreverV(t, dir, "sdd/discovery/90-x/features/feat-90-01-exemplo.md", "# x\n\n## Rules e IDs da Constituição Aplicáveis\n\n`ARQ-99`\n")
		rel, err := Verificar(dir, paramsV(g, PontoSpec, "feat-90-01"))
		require.NoError(t, err)
		assert.NotNil(t, pendencia(rel, "seções obrigatórias"))
		assert.NotNil(t, pendencia(rel, "IDs de rule existentes"))
	})
	t.Run("ADR não vigente", func(t *testing.T) {
		dir := projetoVerificar(t)
		escreverV(t, dir, "sdd/spec/adr/adr-0004-x.md", "- **Status:** `substituído`\n")
		rel, err := Verificar(dir, paramsV(g, PontoSpec, "feat-90-01"))
		require.NoError(t, err)
		assert.NotNil(t, pendencia(rel, "ADRs citadas vigentes"))
	})
	t.Run("status.md acima de 1 KB", func(t *testing.T) {
		dir := projetoVerificar(t)
		escreverV(t, dir, "sdd/discovery/90-x/status.md", strings.Repeat("x", 1025))
		rel, err := Verificar(dir, paramsV(g, PontoSpec, "feat-90-01"))
		require.NoError(t, err)
		assert.NotNil(t, pendencia(rel, "status.md até 1 KB"))
	})
	t.Run("imagem ausente e imagem fora do projeto", func(t *testing.T) {
		dir := projetoVerificar(t)
		escreverV(t, dir, "sdd/discovery/90-x/features/feat-90-01-exemplo.md", specVerificar+"\n![d](../diagrama.png)\n![e](../../../../../../etc/passwd)\n![u](https://x.test/a.png)\n")
		rel, err := Verificar(dir, paramsV(g, PontoSpec, "feat-90-01"))
		require.NoError(t, err)
		c := pendencia(rel, "imagens dos diagramas")
		require.NotNil(t, c)
		assert.Contains(t, c.Evidencia, "diagrama.png")
		assert.Contains(t, c.Evidencia, "fora do projeto")
	})
	t.Run("link simbólico para dentro e para fora do projeto", func(t *testing.T) {
		dir := projetoVerificar(t)
		escreverV(t, dir, "sdd/discovery/90-x/real.png", "png")
		fora := filepath.Join(t.TempDir(), "segredo.txt")
		require.NoError(t, os.WriteFile(fora, []byte("x"), 0o644))
		require.NoError(t, os.Symlink(fora, filepath.Join(dir, "sdd/discovery/90-x/fora.png")))
		require.NoError(t, os.Symlink("real.png", filepath.Join(dir, "sdd/discovery/90-x/dentro.png")))
		require.NoError(t, os.Symlink(filepath.Dir(fora), filepath.Join(dir, "sdd/discovery/90-x/dirlink")))
		for _, alvo := range []string{"../fora.png", "../dentro.png", "../dirlink/segredo.txt"} {
			escreverV(t, dir, "sdd/discovery/90-x/features/feat-90-01-exemplo.md", specVerificar+"\n![d]("+alvo+")\n")
			rel, err := Verificar(dir, paramsV(g, PontoSpec, "feat-90-01"))
			require.NoError(t, err)
			c := pendencia(rel, "imagens dos diagramas")
			require.NotNil(t, c, alvo)
			assert.Contains(t, c.Evidencia, "fora do projeto ou link", alvo)
		}
	})
	t.Run("imagem existente passa", func(t *testing.T) {
		dir := projetoVerificar(t)
		escreverV(t, dir, "sdd/discovery/90-x/diagrama.png", "png")
		escreverV(t, dir, "sdd/discovery/90-x/features/feat-90-01-exemplo.md", specVerificar+"\n![d](../diagrama.png)\n")
		rel, err := Verificar(dir, paramsV(g, PontoSpec, "feat-90-01"))
		require.NoError(t, err)
		assert.True(t, rel.Ok, "%+v", rel.Checagens)
	})
}

func TestVerificarTratamentoDeTextoNaoConfiavel(t *testing.T) {
	dir := projetoVerificar(t)
	g := &gravacao{}
	// ADR e veredito com controles e bidi: a evidência sai limpa e nada é executado.
	escreverV(t, dir, "sdd/spec/adr/adr-0004-x.md", "- **Status:** `x\x1b[31m‮$(touch /tmp/pwned)`\n")
	p := paramsV(g, PontoSpec, "feat-90-01")
	p.Veredito = vereditoArq(t, map[string]any{"head_sha": "abcdef1234", "ponto": "\x1b[2Jentrega‮", "veredito": "conforme"})
	rel, err := Verificar(dir, p)
	require.NoError(t, err)
	assert.False(t, rel.Ok)
	for _, c := range rel.Checagens {
		for _, r := range c.Evidencia {
			assert.False(t, r < 0x20 || r == 0x7f || r == 0x202e, "controle %U em %q", r, c.Evidencia)
		}
	}
	assert.False(t, g.chamouCLI())
}

func TestVerificarLimpaMarcasDirecionaisESeparadores(t *testing.T) {
	for _, r := range []rune{0x200e, 0x200f, 0x061c, 0x2028, 0x2029, 0x202e, 0x2066} {
		assert.Equal(t, "ab", limpoVerificar("a"+string(r)+"b"), "U+%04X", r)
	}
}

func TestVerificarSemVCSNaoChamaCLI(t *testing.T) {
	dir := projetoVerificar(t)
	g := &gravacao{}
	rel, err := Verificar(dir, paramsV(g, PontoEntrega, "feat-90-01"))
	require.NoError(t, err)
	assert.False(t, g.chamouCLI(), "chamadas: %v", g.chamadas)
	for _, c := range g.chamadas {
		assert.NotContains(t, c, "gh ")
		assert.NotContains(t, c, "az ")
	}
	var pr *Checagem
	for i := range rel.Checagens {
		if rel.Checagens[i].Nome == "PR da feature" {
			pr = &rel.Checagens[i]
		}
	}
	require.NotNil(t, pr)
	assert.Contains(t, pr.Evidencia, "n/a, sem VCS")
}

func TestVerificarComGitHubLePRPeloAdaptador(t *testing.T) {
	dir := projetoVerificar(t)
	escreverV(t, dir, "sdd/memory/constitution.md", "| VCS / Work Item System | github |\n\n- ARQ-01 a\n- SEG-01 b\n")
	var chamadas []string
	p := ParamsVerificar{Ponto: PontoEntrega, Feature: "feat-90-01", Gate: gateOk}
	real := (&gravacao{}).run
	p.Run = func(d, name string, args ...string) (string, error) {
		chamadas = append(chamadas, name)
		if name == "gh" {
			return `[{"number":7,"url":"https://x/7","baseRefName":"main"}]`, nil
		}
		return real(d, name, args...)
	}
	rel, err := Verificar(dir, p)
	require.NoError(t, err)
	assert.Contains(t, chamadas, "gh")
	assert.NotContains(t, chamadas, "az")
	assert.True(t, rel.Ok, "%+v", rel.Checagens)
	for _, c := range rel.Checagens {
		if c.Nome == "PR da feature" {
			assert.Contains(t, c.Evidencia, "PR #7")
			assert.NotContains(t, c.Evidencia, "n/a")
		}
	}
}

func TestVerificarComGitHubSemPRDizSemPRAberto(t *testing.T) {
	dir := projetoVerificar(t)
	escreverV(t, dir, "sdd/memory/constitution.md", "| VCS / Work Item System | github |\n\n- ARQ-01 a\n- SEG-01 b\n")
	real := (&gravacao{}).run
	for nome, resp := range map[string]struct {
		out string
		err error
	}{"vazio": {"[]", nil}, "erro": {"", assert.AnError}} {
		p := ParamsVerificar{Ponto: PontoEntrega, Feature: "feat-90-01", Gate: gateOk}
		p.Run = func(d, name string, args ...string) (string, error) {
			if name == "gh" {
				return resp.out, resp.err
			}
			return real(d, name, args...)
		}
		rel, err := Verificar(dir, p)
		require.NoError(t, err, nome)
		var ev string
		for _, c := range rel.Checagens {
			if c.Nome == "PR da feature" {
				ev = c.Evidencia
			}
		}
		assert.Contains(t, ev, "PR aberto", nome)
		assert.NotContains(t, ev, "n/a", nome)
	}
}
