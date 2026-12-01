package licoes

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- gravação orçada (movida de cmd/forge-sdd/lessons_test.go) ---

func TestLicoes_AppendLessonCriaComCabecalho(t *testing.T) {
	dir := t.TempDir()
	path, err := AppendLesson(dir, "duplicação de lógica entre prompts", "extrair bloco único referenciado", "fix-50")
	require.NoError(t, err)

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	content := string(data)
	assert.Contains(t, content, "Lições Aprendidas")
	assert.Contains(t, content, "duplicação de lógica entre prompts → extrair bloco único referenciado (fix-50)")
}

func TestLicoes_AppendLessonMaisRecentePrimeiro(t *testing.T) {
	dir := t.TempDir()
	_, err := AppendLesson(dir, "padrão A", "fix A", "")
	require.NoError(t, err)
	path, err := AppendLesson(dir, "padrão B", "fix B", "")
	require.NoError(t, err)

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	content := string(data)
	idxB, idxA := strings.Index(content, "padrão B"), strings.Index(content, "padrão A")
	require.NotEqual(t, -1, idxA)
	require.NotEqual(t, -1, idxB)
	assert.Less(t, idxB, idxA, "entrada mais recente deve aparecer primeiro")
}

func TestLicoes_AppendLessonRespeitaOrcamento(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 200; i++ {
		_, err := AppendLesson(dir, "padrão repetido para estourar o orçamento de tamanho do arquivo", "correção aplicada nesta sessão de teste", "ref-teste")
		require.NoError(t, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "sdd", "memory", "lessons.md"))
	require.NoError(t, err)
	assert.LessOrEqual(t, len(data), OrcamentoBytes)
}

func TestLicoes_AppendRuleLessonValidaConstituicao(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", "# Constituição\n- **COD-02:** go vet\n- **DUP-10:** fonte única\n")

	path, err := AppendRuleLesson(dir, "COD-02", "faltou go vet", "rodar go vet ./...", "feat-106-12")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "sdd", "memory", "licoes", "COD-02.md"), path)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "faltou go vet → rodar go vet ./... (feat-106-12)")

	_, err = AppendRuleLesson(dir, "ZZZ-99", "padrão", "fix", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ZZZ-99")
	_, err = AppendRuleLesson(dir, "../COD-02", "padrão", "fix", "")
	require.Error(t, err)
}

func TestLicoes_AppendRuleLessonUXI(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", "# Constituição\n- **UXI-01:** Voltar preserva o contexto\n")

	path, err := AppendRuleLesson(dir, "UXI-01", "voltar caiu em outra tela", "guardar a origem na rota", "feat-124-02")
	require.NoError(t, err)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "voltar caiu em outra tela → guardar a origem na rota (feat-124-02)")

	_, err = AppendRuleLesson(dir, "UXI-99", "padrão", "fix", "")
	require.Error(t, err)
	assert.NoFileExists(t, filepath.Join(dir, "sdd", "memory", "licoes", "UXI-99.md"))
}

// --- assinatura e repetição (fix-106-41a) ---

const regraTeste = "FLX-03"

func achado(padrao, classificacao string) harness.Retorno {
	return harness.Retorno{
		Regra: regraTeste, Padrao: padrao, Classificacao: classificacao, Arquivo: "PR", Linha: 1,
		Evidencia: "corpo sem ## Testes", Explicacao: "O corpo do PR não segue o template. Faltou a seção de testes.",
		Correcao: "preencher o corpo com as seções de .github/pull_request_template.md",
	}
}

// gravarParecer escreve um parecer como o registro grava e devolve o caminho.
func gravarParecer(t *testing.T, dir, iniciativa, nome, feature string, achados ...harness.Retorno) string {
	t.Helper()
	v := harness.Parecer{Veredito: harness.VereditoViolacao, Resumo: "r", Achados: achados, Feature: feature}
	data, err := json.MarshalIndent(v, "", "  ")
	require.NoError(t, err)
	rel := filepath.Join("sdd", "discovery", iniciativa, "verdicts", nome+".json")
	testutil.WriteFile(t, dir, rel, string(data))
	return filepath.Join(dir, rel)
}

func licaoDaRegra(dir string) string {
	return filepath.Join(dir, "sdd", "memory", "licoes", regraTeste+".md")
}

// conteudoDe devolve o conteúdo do arquivo, ou "" se ele não existe.
func conteudoDe(t *testing.T, p string) string {
	t.Helper()
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return ""
	}
	require.NoError(t, err)
	return string(data)
}

// semLicaoNova pré-grava uma lição sem marca e devolve uma checagem de que o arquivo não mudou.
func semLicaoNova(t *testing.T, dir string) func() {
	t.Helper()
	_, err := AppendRuleLesson(dir, regraTeste, "lição antiga", "sem marca", "")
	require.NoError(t, err)
	antes := conteudoDe(t, licaoDaRegra(dir))
	return func() {
		t.Helper()
		assert.Equal(t, antes, conteudoDe(t, licaoDaRegra(dir)), "sdd/memory/licoes/%s.md não pode mudar", regraTeste)
	}
}

func TestLicoes_RepeticaoEmOutraFeatureGravaLicao(t *testing.T) {
	dir := t.TempDir()
	gravarParecer(t, dir, "100-x", "fila-entrega-feat-a-aaaa", "feat-a", achado("pr-fora-do-template", harness.VereditoViolacao))
	atual := gravarParecer(t, dir, "100-x", "fila-entrega-feat-b-bbbb", "feat-b", achado("pr-fora-do-template", harness.VereditoDuvida))

	linhas, err := RegistrarRepeticoes(dir, "feat-b", atual, []harness.Retorno{achado("pr-fora-do-template", harness.VereditoDuvida)})
	require.NoError(t, err)
	require.Equal(t, []string{"lição gravada: sdd/memory/licoes/FLX-03.md [FLX-03/pr-fora-do-template]"}, linhas)

	licao := conteudoDe(t, licaoDaRegra(dir))
	assert.Equal(t, 1, strings.Count(licao, "[FLX-03/pr-fora-do-template]"))
	assert.Contains(t, licao, "- O corpo do PR não segue o template → preencher o corpo com as seções de .github/pull_request_template.md (sdd/discovery/100-x/verdicts/fila-entrega-feat-b-bbbb.json) [FLX-03/pr-fora-do-template]")
	assert.Contains(t, conteudoDe(t, filepath.Join(dir, "sdd", "memory", "lessons.md")), "[FLX-03/pr-fora-do-template]")

	occ, err := Ocorrencias(dir)
	require.NoError(t, err)
	o := occ["FLX-03/pr-fora-do-template"]
	assert.Equal(t, []string{"feat-a", "feat-b"}, o.Features)
	assert.True(t, o.Licao)
}

func TestLicoes_MarcaManualContaComoOcorrencia(t *testing.T) {
	dir := t.TempDir()
	_, err := Registrar(dir, "FLX-07", "conflito-no-history", "rebase com conflito no history.md", "mesclar em ordem", "fix-97-02")
	require.NoError(t, err)
	manual := filepath.Join(dir, "sdd", "memory", "licoes", "FLX-07.md")
	antes := conteudoDe(t, manual)
	assert.Contains(t, antes, "[FLX-07/conflito-no-history]")

	occ, err := Ocorrencias(dir)
	require.NoError(t, err)
	require.True(t, occ["FLX-07/conflito-no-history"].Licao, "a marca manual entra na contagem")

	r := achado("conflito-no-history", harness.VereditoViolacao)
	r.Regra = "FLX-07"
	atual := gravarParecer(t, dir, "100-x", "fila-entrega-feat-b-bbbb", "feat-b", r)
	linhas, err := RegistrarRepeticoes(dir, "feat-b", atual, []harness.Retorno{r})
	require.NoError(t, err)
	assert.Empty(t, linhas, "a lição já existe: a marca manual vale como a ocorrência anterior")
	assert.Equal(t, antes, conteudoDe(t, manual))

	occ, err = Ocorrencias(dir)
	require.NoError(t, err)
	o := occ["FLX-07/conflito-no-history"]
	assert.True(t, o.Licao)
	assert.Equal(t, []string{"feat-b"}, o.Features)
}

func TestLicoes_LicaoExistenteNaoDuplica(t *testing.T) {
	dir := t.TempDir()
	r := achado("pr-fora-do-template", harness.VereditoViolacao)
	gravarParecer(t, dir, "100-x", "a", "feat-a", r)
	b := gravarParecer(t, dir, "100-x", "b", "feat-b", r)
	linhas, err := RegistrarRepeticoes(dir, "feat-b", b, []harness.Retorno{r, r})
	require.NoError(t, err)
	require.Len(t, linhas, 1, "duas vezes a mesma assinatura no parecer grava uma lição")
	depois := conteudoDe(t, licaoDaRegra(dir))
	agregado := conteudoDe(t, filepath.Join(dir, "sdd", "memory", "lessons.md"))

	c := gravarParecer(t, dir, "101-y", "c", "feat-c", r)
	linhas, err = RegistrarRepeticoes(dir, "feat-c", c, []harness.Retorno{r})
	require.NoError(t, err)
	assert.Empty(t, linhas)
	linhas, err = RegistrarRepeticoes(dir, "feat-b", b, []harness.Retorno{r})
	require.NoError(t, err)
	assert.Empty(t, linhas)
	assert.Equal(t, depois, conteudoDe(t, licaoDaRegra(dir)))
	assert.Equal(t, agregado, conteudoDe(t, filepath.Join(dir, "sdd", "memory", "lessons.md")))
}

func TestLicoes_OrcamentoContinua2KB(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 30; i++ {
		_, err := Registrar(dir, regraTeste, "", "lição antiga que ocupa espaço no arquivo da regra", "correção antiga", "ref")
		require.NoError(t, err)
	}
	r := achado("pr-fora-do-template", harness.VereditoViolacao)
	r.Explicacao = strings.Repeat("explicação muito longa ", 200)
	r.Correcao = strings.Repeat("correção longa ", 100)
	gravarParecer(t, dir, "100-x", "a", "feat-a", r)
	b := gravarParecer(t, dir, "100-x", "b", "feat-b", r)
	linhas, err := RegistrarRepeticoes(dir, "feat-b", b, []harness.Retorno{r})
	require.NoError(t, err)
	require.Len(t, linhas, 1)

	for _, p := range []string{licaoDaRegra(dir), filepath.Join(dir, "sdd", "memory", "lessons.md")} {
		s := conteudoDe(t, p)
		assert.LessOrEqual(t, len(s), OrcamentoBytes, p)
		assert.Contains(t, s, "[FLX-03/pr-fora-do-template]\n", "a marca sobrevive ao corte: %s", p)
	}
	occ, err := Ocorrencias(dir)
	require.NoError(t, err)
	assert.True(t, occ["FLX-03/pr-fora-do-template"].Licao)
}

func TestLicoes_AchadoNovoNaoGravaLicao(t *testing.T) {
	dir := t.TempDir()
	inalterado := semLicaoNova(t, dir)
	r := achado("pr-fora-do-template", harness.VereditoViolacao)
	atual := gravarParecer(t, dir, "100-x", "b", "feat-b", r)
	linhas, err := RegistrarRepeticoes(dir, "feat-b", atual, []harness.Retorno{r})
	require.NoError(t, err)
	assert.Empty(t, linhas)
	inalterado()
}

func TestLicoes_MesmaFeatureNaoContaComoRepeticao(t *testing.T) {
	dir := t.TempDir()
	inalterado := semLicaoNova(t, dir)
	r := achado("pr-fora-do-template", harness.VereditoViolacao)
	gravarParecer(t, dir, "100-x", filepath.Join("historico", "substituido-feat-a-1111"), "feat-a", r)
	gravarParecer(t, dir, "100-x", "fila-entrega-feat-a-2222", "feat-a", r)
	atual := gravarParecer(t, dir, "100-x", "fila-entrega-feat-a-3333", "feat-a", r)
	linhas, err := RegistrarRepeticoes(dir, "feat-a", atual, []harness.Retorno{r})
	require.NoError(t, err)
	assert.Empty(t, linhas)
	inalterado()

	occ, err := Ocorrencias(dir)
	require.NoError(t, err)
	o := occ["FLX-03/pr-fora-do-template"]
	assert.Equal(t, []string{"feat-a"}, o.Features, "três rodadas da mesma feature contam uma vez")
	assert.Len(t, o.Pareceres, 3)
}

func TestLicoes_SemPadraoNaoConta(t *testing.T) {
	dir := t.TempDir()
	inalterado := semLicaoNova(t, dir)
	sem := achado("", harness.VereditoViolacao)
	gravarParecer(t, dir, "100-x", "a", "feat-a", sem)
	atual := gravarParecer(t, dir, "100-x", "b", "feat-b", sem)
	linhas, err := RegistrarRepeticoes(dir, "feat-b", atual, []harness.Retorno{sem})
	require.NoError(t, err)
	assert.Empty(t, linhas)

	// a anterior com padrao e a atual sem: também não conta
	gravarParecer(t, dir, "100-x", "c", "feat-c", achado("pr-fora-do-template", harness.VereditoViolacao))
	linhas, err = RegistrarRepeticoes(dir, "feat-b", atual, []harness.Retorno{sem})
	require.NoError(t, err)
	assert.Empty(t, linhas)
	inalterado()

	occ, err := Ocorrencias(dir)
	require.NoError(t, err)
	assert.Len(t, occ, 1, "só o achado com padrao vira assinatura")
}

func TestLicoes_PadraoInvalidoOuSemFeatureNaoConta(t *testing.T) {
	dir := t.TempDir()
	inalterado := semLicaoNova(t, dir)
	gravarParecer(t, dir, "100-x", "a", "", achado("pr-fora-do-template", harness.VereditoViolacao))
	gravarParecer(t, dir, "100-x", "c", "feat-c", achado("Pr/../x", harness.VereditoViolacao))
	testutil.WriteFile(t, dir, "sdd/discovery/100-x/verdicts/quebrado.json", "{")
	r := achado("pr-fora-do-template", harness.VereditoViolacao)
	atual := gravarParecer(t, dir, "100-x", "b", "feat-b", r)
	linhas, err := RegistrarRepeticoes(dir, "feat-b", atual, []harness.Retorno{r})
	require.NoError(t, err)
	assert.Empty(t, linhas)
	inalterado()
}

// TestLicoes_FeatureVaziaNaoConta (TST-03): sem feature, a repetição não é avaliada e nada é gravado,
// mesmo com a assinatura já vista em outra feature.
func TestLicoes_FeatureVaziaNaoConta(t *testing.T) {
	dir := t.TempDir()
	inalterado := semLicaoNova(t, dir)
	r := achado("pr-fora-do-template", harness.VereditoViolacao)
	gravarParecer(t, dir, "100-x", "a", "feat-a", r)
	atual := gravarParecer(t, dir, "100-x", "b", "feat-b", r)
	for _, f := range []string{"", "   "} {
		linhas, err := RegistrarRepeticoes(dir, f, atual, []harness.Retorno{r})
		require.NoError(t, err)
		assert.Empty(t, linhas)
	}
	inalterado()
	assert.NoFileExists(t, filepath.Join(dir, "sdd", "memory", "lessons.md"))
}

// feat-106-41d: a leitura por regra devolve as entradas da mais recente para a mais antiga; sem
// arquivo, nada; ID fora do formato é recusado antes de virar caminho.
func TestLicoes_LicoesDaRegraLeMaisRecentePrimeiro(t *testing.T) {
	dir := t.TempDir()
	entradas, err := LicoesDaRegra(dir, "ARQ-01")
	require.NoError(t, err)
	assert.Empty(t, entradas)

	_, err = AppendRuleLesson(dir, "ARQ-01", "antiga", "f1", "")
	require.NoError(t, err)
	_, err = AppendRuleLesson(dir, "ARQ-01", "nova", "f2", "")
	require.NoError(t, err)
	entradas, err = LicoesDaRegra(dir, "ARQ-01")
	require.NoError(t, err)
	assert.Equal(t, []string{"- nova → f2", "- antiga → f1"}, entradas)

	for _, id := range []string{"../ARQ-01", "arq-01", "ARQ-1"} {
		_, err := LicoesDaRegra(dir, id)
		require.Error(t, err, id)
	}
}

func TestLicoes_RegistrarRecusaPadraoInvalido(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"a/b", "..", "Maiuscula"} {
		_, err := Registrar(dir, regraTeste, p, "x", "y", "")
		require.Error(t, err, p)
	}
	assert.NoFileExists(t, licaoDaRegra(dir))
}
