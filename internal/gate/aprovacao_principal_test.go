package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// O marcador dos status.md que já estão na main (iniciativas em curso e antigas) continua aceito
// pelo leitor da principal: sem isso o `forge status` e o portão quebrariam para elas.
func TestAprovacaoNaPrincipalAceitaOsMarcadoresReaisDoRepositorio(t *testing.T) {
	raiz, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	iniciativas := []string{
		"126-sessoes-sob-demanda-e-orquestrador",
		"109-modulos-externos",
		"110-estimativa-de-tokens",
		"120-fatiamento-vertical-e-strangler",
		"106-pr-draft-revisao-e-ci",
		"113-criacao-automatica-issue-concepcao",
	}
	visto := 0
	for _, ini := range iniciativas {
		rel := "sdd/discovery/" + ini + "/status.md"
		dados, err := os.ReadFile(filepath.Join(raiz, rel))
		if err != nil {
			continue // iniciativa já arquivada
		}
		visto++
		dir := t.TempDir()
		testutil.ComitaNaPrincipal(t, dir, rel, string(dados), true)
		assert.True(t, AprovacaoNaPrincipal(dir, ini), "o marcador real de %s precisa continuar aprovando", ini)
	}
	assert.Positive(t, visto, "nenhuma iniciativa real encontrada para conferir")
}

func TestAprovacaoNaPrincipalRecusaOQueNaoEMarcadorRegular(t *testing.T) {
	const rel = "sdd/discovery/77-x/status.md"
	dir := t.TempDir()
	testutil.ComitaNaPrincipal(t, dir, rel, "# Status\n\nAprovação da spec: pendente\n", true)
	assert.False(t, AprovacaoNaPrincipal(dir, "77-x"))
	assert.False(t, AprovacaoNaPrincipal(dir, "../77-x"), "id inválido")
	assert.False(t, AprovacaoNaPrincipal(t.TempDir(), "77-x"), "sem repositório")

	// Fix: o caminho precisa estar dentro do projeto e ser .md.
	assert.False(t, AprovacaoDoFixNaPrincipal(dir, "../fora.md"))
	assert.False(t, AprovacaoDoFixNaPrincipal(dir, "/etc/passwd"))
	assert.False(t, AprovacaoDoFixNaPrincipal(dir, "sdd/discovery/77-x/status.txt"))
}

// A base vem do forge.json da principal, não da árvore de trabalho: editar o arquivo na árvore não
// escolhe uma branch com a linha aprovada como "principal" (A1).
func TestAprovacaoNaPrincipalNaoObedeceBaseDaArvoreDeTrabalho(t *testing.T) {
	const rel = "sdd/discovery/77-x/status.md"
	dir := t.TempDir()
	testutil.ComitaNaPrincipal(t, dir, rel, "# Status\n\nAprovação da spec: pendente\n", true)
	testutil.Git(t, dir, "checkout", "-q", "-b", "feat/x")
	testutil.WriteFile(t, dir, rel, "# Status\n\nAprovação da spec: aprovada\n")
	testutil.Git(t, dir, "add", "-f", "--", rel)
	testutil.Git(t, dir, "commit", "-q", "-m", "aprovada na branch")
	testutil.Git(t, dir, "push", "-q", "origin", "feat/x")
	testutil.WriteFile(t, dir, ".forge/config/forge.json", `{"base_branch":"feat/x"}`)
	assert.False(t, AprovacaoNaPrincipal(dir, "77-x"))

	// Base legítima, declarada no forge.json da própria principal, vale.
	outro := t.TempDir()
	testutil.ComitaNaPrincipal(t, outro, ".forge/config/forge.json", `{"base_branch":"develop"}`, true)
	testutil.Git(t, outro, "checkout", "-q", "-b", "develop")
	testutil.WriteFile(t, outro, rel, "# Status\n\nAprovação da spec: aprovada\n")
	testutil.Git(t, outro, "add", "-f", "--", rel)
	testutil.Git(t, outro, "commit", "-q", "-m", "merge na develop")
	testutil.Git(t, outro, "push", "-q", "origin", "develop")
	assert.True(t, AprovacaoNaPrincipal(outro, "77-x"))

	// Base inválida na principal: recusa.
	ruim := t.TempDir()
	testutil.ComitaNaPrincipal(t, ruim, ".forge/config/forge.json", `{"base_branch":"-x/../y"}`, true)
	testutil.ComitaNaPrincipal(t, ruim, rel, "Aprovação da spec: aprovada\n", true)
	assert.False(t, AprovacaoNaPrincipal(ruim, "77-x"))
}

// status.md que é link simbólico na principal não vale: o texto do alvo do link, que o blob guarda,
// é a própria linha aprovada (A2).
func TestAprovacaoNaPrincipalRecusaLinkSimbolicoComitado(t *testing.T) {
	const rel = "sdd/discovery/77-x/status.md"
	dir := t.TempDir()
	testutil.WriteFile(t, dir, "alvo.md", "Aprovação da spec: aprovada\n")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd/discovery/77-x"), 0o755))
	testutil.Git(t, dir, "init", "-q", "-b", "main")
	require.NoError(t, os.Symlink("Aprovação da spec: aprovada", filepath.Join(dir, rel)))
	testutil.Git(t, dir, "add", "-f", "--", rel, "alvo.md")
	testutil.Git(t, dir, "commit", "-q", "-m", "link")
	bare := t.TempDir()
	testutil.Git(t, bare, "init", "-q", "--bare", "-b", "main")
	testutil.Git(t, dir, "remote", "add", "origin", bare)
	testutil.Git(t, dir, "push", "-q", "origin", "main")
	assert.False(t, AprovacaoNaPrincipal(dir, "77-x"))
}

// O --dry-run do condutor é só leitura: a leitura sem rede não roda `git fetch` e não mexe em
// refs/remotes, enquanto a leitura normal busca a aprovação que o dono mesclou na origem.
func TestAprovacaoNaPrincipalSemRedeNaoFazFetch(t *testing.T) {
	const rel = "sdd/discovery/77-x/status.md"
	dir := t.TempDir()
	testutil.ComitaNaPrincipal(t, dir, rel, "# Status\n\nAprovação da spec: pendente\n", true)
	origem := strings.TrimSpace(testutil.Git(t, dir, "remote", "get-url", "origin"))
	outro := filepath.Join(t.TempDir(), "outro")
	testutil.Git(t, filepath.Dir(outro), "clone", "-q", origem, outro)
	testutil.Git(t, outro, "config", "user.email", "t@t")
	testutil.Git(t, outro, "config", "user.name", "t")
	testutil.WriteFile(t, outro, rel, "# Status\n\nAprovação da spec: aprovada\n")
	testutil.Git(t, outro, "add", "-f", "--", rel)
	testutil.Git(t, outro, "commit", "-q", "-m", "o dono mescla")
	testutil.Git(t, outro, "push", "-q", "origin", "main")

	antes := strings.TrimSpace(testutil.Git(t, dir, "rev-parse", "refs/remotes/origin/main"))
	assert.False(t, AprovacaoNaPrincipalSemRede(dir, "77-x"), "a ref local ainda é a velha")
	assert.False(t, AprovacaoDoFixNaPrincipalSemRede(dir, rel))
	assert.Equal(t, antes, strings.TrimSpace(testutil.Git(t, dir, "rev-parse", "refs/remotes/origin/main")), "nada escrito em refs/remotes")
	assert.True(t, AprovacaoNaPrincipal(dir, "77-x"), "a leitura normal busca e enxerga a aprovação")
}
