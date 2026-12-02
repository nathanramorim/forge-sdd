package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"sync/atomic"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/modulo"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scriptEventoFalso guarda cada evento recebido em $FORGE_DIR/ev-<pid>.json e obedece ao modo do
// config do módulo ("erro" sai com 5, "dorme" dorme 60 s). Nenhum binário de terceiros roda.
const scriptEventoFalso = `#!/bin/sh
cat > "$FORGE_DIR/ev-$$.json"
modo=$(cat "$FORGE_MODULO_CONFIG" 2>/dev/null)
case "$modo" in
erro) exit 5;;
dorme) exec sleep 60;;
esac
exit 0
`

const eventosDoQuadro = `"eventos":["feature.estado_mudou","veredito.gravado","pr.aberto","pr.mesclado"]`

// projetoDeEventos cria um repositório com origin cuja principal permite o módulo, com uma fila
// de uma task no estado dado e a iniciativa 104-pipeline como ativa.
func projetoDeEventos(t *testing.T, permitido, status string) string {
	t.Helper()
	dir := repoComOrigem(t, "| Módulos permitidos | "+permitido+" |\n| VCS / Work Item System | github |\n")
	testutil.WriteFile(t, dir, "sdd/discovery/104-pipeline/queue.json",
		`{"spec_status":"reviewed","items":[{"task_id":"104-20a","title":"t","status":"`+status+`","spec_path":"x.md"}]}`)
	layout.SetOverride("")
	gitT(t, dir, "checkout", "-q", "-b", "feat/104-pipeline")
	resetMergedFlags(t)
	return dir
}

func eventosRecebidos(t *testing.T, dir string) []modulo.Envelope {
	t.Helper()
	arqs, err := filepath.Glob(filepath.Join(dir, "ev-*.json"))
	require.NoError(t, err)
	var out []modulo.Envelope
	for _, a := range arqs {
		data, err := os.ReadFile(a)
		require.NoError(t, err)
		var e modulo.Envelope
		require.NoError(t, json.Unmarshal(data, &e))
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Evento < out[j].Evento })
	return out
}

func moduloDeEventos(t *testing.T, modo string) modulo.Raiz {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("o módulo falso é um script sh")
	}
	raiz := moduloAutorizadoCom(t, "quadro", true, eventosDoQuadro, scriptEventoFalso)
	require.NoError(t, os.WriteFile(filepath.Join(string(raiz), "quadro", "config.json"), []byte(modo), 0o600))
	return raiz
}

func TestQueueCompleteEmiteEstadoMudou(t *testing.T) {
	moduloDeEventos(t, "")
	dir := projetoDeEventos(t, "quadro", "building")
	out, err := runRoot(t, "queue", "complete", "104-20a", "--dir", dir)
	require.NoError(t, err)
	assert.NotContains(t, out, "evento")
	evs := eventosRecebidos(t, dir)
	require.Len(t, evs, 1)
	assert.Equal(t, modulo.EventoEstadoMudou, evs[0].Evento)
	assert.Equal(t, "104-20a", evs[0].Dados.Feature)
	assert.Equal(t, "building", evs[0].Dados.De)
	assert.Equal(t, "review_pending", evs[0].Dados.Para)
	assert.Equal(t, "104-pipeline", evs[0].Dados.Iniciativa)
}

func TestQueueNextEmiteEstadoMudou(t *testing.T) {
	moduloDeEventos(t, "")
	dir := projetoDeEventos(t, "quadro", "queued")
	_, err := runRoot(t, "queue", "next", "--dir", dir)
	require.NoError(t, err)
	evs := eventosRecebidos(t, dir)
	require.Len(t, evs, 1)
	assert.Equal(t, "queued", evs[0].Dados.De)
	assert.Equal(t, "building", evs[0].Dados.Para)
}

func TestQueueMergedEmiteMescladoEEstado(t *testing.T) {
	moduloDeEventos(t, "")
	dir := projetoDeEventos(t, "quadro", "approved")
	_, err := runRoot(t, "queue", "merged", "104-20a", "--pr", "350", "--dir", dir)
	require.NoError(t, err)
	resetMergedFlags(t)
	evs := eventosRecebidos(t, dir)
	require.Len(t, evs, 2)
	assert.Equal(t, modulo.EventoEstadoMudou, evs[0].Evento)
	assert.Equal(t, "merged", evs[0].Dados.Para)
	assert.Equal(t, modulo.EventoPRMesclado, evs[1].Evento)
	assert.Equal(t, 350, evs[1].Dados.PR)
}

func TestQueueReviewEmiteVeredito(t *testing.T) {
	moduloDeEventos(t, "")
	dir := projetoDeEventos(t, "quadro", "review_pending")
	veredito := `{"veredito":"conforme","achados":[],"resumo":"ok"}`
	_, err := runRoot(t, "queue", "review", "104-20a", "--dir", dir, "--verdict-json", veredito, "--no-pr")
	require.NoError(t, err)
	var nomes []string
	for _, e := range eventosRecebidos(t, dir) {
		nomes = append(nomes, e.Evento)
		assert.NotContains(t, e.Dados.Feature, "ok", "o resumo do parecer nunca sai")
	}
	assert.Contains(t, nomes, modulo.EventoVereditoGravado)
}

func TestModuloComErroOuLentoNaoMudaOComando(t *testing.T) {
	// Referência: o mesmo comando sem nenhum módulo.
	moduloDeEventos(t, "")
	ref := projetoDeEventos(t, "nenhum", "building")
	refOut, refErr := runRoot(t, "queue", "complete", "104-20a", "--dir", ref)
	require.NoError(t, refErr)
	refFila := semInstante(lerArquivo(t, filepath.Join(ref, "sdd", "discovery", "104-pipeline", "queue.json")))

	for _, modo := range []string{"erro", "dorme"} {
		moduloDeEventos(t, modo)
		dir := projetoDeEventos(t, "quadro", "building")
		ini := time.Now()
		out, err := runRoot(t, "queue", "complete", "104-20a", "--dir", dir)
		require.NoError(t, err, modo)
		assert.Equal(t, refOut, out, modo)
		assert.Less(t, time.Since(ini), 12*time.Second, "módulo %s não pode segurar a fila", modo)
		fila := lerArquivo(t, filepath.Join(dir, "sdd", "discovery", "104-pipeline", "queue.json"))
		assert.Equal(t, refFila, semInstante(fila), modo)
		assert.Len(t, eventosRecebidos(t, dir), 1, "o módulo chegou a receber o evento (%s)", modo)
	}
}

var instanteRe = regexp.MustCompile(`"updated_at": "[^"]*"`)

// semInstante tira o único campo da fila que depende do relógio.
func semInstante(fila string) string { return instanteRe.ReplaceAllString(fila, `"updated_at": ""`) }

func TestSemModuloPermitidoEmissaoNaoCustaNada(t *testing.T) {
	moduloDeEventos(t, "")
	var raizes atomic.Int32
	velha := moduloRaiz
	t.Cleanup(func() { moduloRaiz = velha })
	moduloRaiz = func() (modulo.Raiz, error) { raizes.Add(1); return velha() }

	dir := projetoDeEventos(t, "nenhum", "building")
	_, err := runRoot(t, "queue", "complete", "104-20a", "--dir", dir)
	require.NoError(t, err)
	assert.Zero(t, raizes.Load(), "a pasta do usuário não é tocada")
	assert.Empty(t, eventosRecebidos(t, dir))

	// Permitido só na árvore de trabalho, não na principal: também nada.
	dir = projetoDeEventos(t, "nenhum", "queued")
	escreveConst(t, dir, constQuadro+"| VCS / Work Item System | github |\n")
	_, err = runRoot(t, "queue", "next", "--dir", dir)
	require.NoError(t, err)
	assert.Zero(t, raizes.Load())
	assert.Empty(t, eventosRecebidos(t, dir))
}

func TestEventoPRMescladoNaReconciliacaoSoSemSimulacao(t *testing.T) {
	moduloDeEventos(t, "")
	dir := projetoDeEventos(t, "quadro", "approved")
	rel := queue.Relatorio{Promovidas: []queue.Promocao{{Iniciativa: "104-pipeline", TaskID: "104-20a", De: "approved", PR: 356, MergedAt: "2026-12-02T10:00:00Z"}}}

	simulada := rel
	simulada.DryRun = true
	emitirPromovidas(emissorDoProjeto(dir), simulada)
	pulada := rel
	pulada.Pulada = true
	emitirPromovidas(emissorDoProjeto(dir), pulada)
	assert.Empty(t, eventosRecebidos(t, dir), "simulação e reconciliação pulada não emitem")

	emitirPromovidas(emissorDoProjeto(dir), rel)
	evs := eventosRecebidos(t, dir)
	require.Len(t, evs, 2)
	assert.Equal(t, modulo.EventoEstadoMudou, evs[0].Evento)
	assert.Equal(t, modulo.EventoPRMesclado, evs[1].Evento)
	assert.Equal(t, 356, evs[1].Dados.PR)
}

func TestQueueReconcileRealEmiteSoQuandoPromove(t *testing.T) {
	moduloDeEventos(t, "")
	dir := projetoDeEventos(t, "quadro", "approved")
	testutil.WriteFile(t, dir, "sdd/discovery/104-pipeline/queue.json",
		`{"spec_status":"reviewed","items":[{"task_id":"104-20a","title":"t","status":"approved","spec_path":"features/feat-104-20a-x.md"}]}`)
	trocarRunnerDoReconcile(t, func(_, _ string, _ ...string) (string, error) { return listaMescladaDoReconcile, nil })

	resetReconcileFlags(t)
	_, err := runRoot(t, "queue", "reconcile", "--dry-run", "--dir", dir)
	require.NoError(t, err)
	assert.Empty(t, eventosRecebidos(t, dir), "simulação não emite")

	// gh que estoura o prazo: a reconciliação é pulada e nada é emitido.
	trocarRunnerDoReconcile(t, func(_, _ string, _ ...string) (string, error) { return "", errors.New("prazo estourado") })
	resetReconcileFlags(t)
	_, err = runRoot(t, "queue", "reconcile", "--dir", dir)
	require.NoError(t, err)
	assert.Empty(t, eventosRecebidos(t, dir), "reconciliação pulada não emite")

	trocarRunnerDoReconcile(t, func(_, _ string, _ ...string) (string, error) { return listaMescladaDoReconcile, nil })
	resetReconcileFlags(t)
	_, err = runRoot(t, "queue", "reconcile", "--dir", dir)
	require.NoError(t, err)
	resetReconcileFlags(t)
	evs := eventosRecebidos(t, dir)
	require.Len(t, evs, 2)
	assert.Equal(t, modulo.EventoEstadoMudou, evs[0].Evento)
	assert.Equal(t, "merged", evs[0].Dados.Para)
	assert.Equal(t, modulo.EventoPRMesclado, evs[1].Evento)
	assert.Equal(t, 352, evs[1].Dados.PR)
}

func TestVereditoComErroNaoEmite(t *testing.T) {
	moduloDeEventos(t, "")
	dir := projetoDeEventos(t, "quadro", "review_pending")
	em := emissorDoProjeto(dir)
	res := &queue.Registro{Parecer: queue.Verdict{Veredito: queue.VerdictConforme}}
	// Revisar pode devolver o registro junto com o erro: nada é avisado.
	emitirVereditoSeGravou(em, dir, "104-pipeline", fotoEstados{}, "104-20a", res, errors.New("falha ao retirar conformes"))
	emitirVereditoSeGravou(em, dir, "104-pipeline", fotoEstados{}, "104-20a", nil, nil)
	assert.Empty(t, eventosRecebidos(t, dir))
	emitirVereditoSeGravou(em, dir, "104-pipeline", fotoEstados{}, "104-20a", res, nil)
	assert.Len(t, eventosRecebidos(t, dir), 1)
}

func TestEventoPRAbertoDoWorker(t *testing.T) {
	moduloDeEventos(t, "")
	dir := projetoDeEventos(t, "quadro", "building")
	em := emissorDoProjeto(dir)
	antes, _ := fotografarFila(em, dir, "104-pipeline")
	_, err := queue.SetTaskStatuses(dir, "104-pipeline", []string{"104-20a"}, queue.StatusReviewPending)
	require.NoError(t, err)
	emitirPRAberto(em, dir, "104-pipeline", []string{"104-20a"}, 77, antes)
	evs := eventosRecebidos(t, dir)
	require.Len(t, evs, 2)
	assert.Equal(t, modulo.EventoEstadoMudou, evs[0].Evento)
	assert.Equal(t, modulo.EventoPRAberto, evs[1].Evento)
	assert.Equal(t, 77, evs[1].Dados.PR)

	emitirPRAberto(em, dir, "104-pipeline", []string{"104-20a"}, 0, antes)
	assert.Len(t, eventosRecebidos(t, dir), 2, "PR inválido não emite")
}

func TestModuloContextoEJson(t *testing.T) {
	dir := projetoDeEventos(t, "nenhum", "building")
	_, err := runRoot(t, "modulo", "contexto", "--dir", dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--json")

	out, err := runRoot(t, "modulo", "contexto", "--json", "--dir", dir)
	require.NoError(t, err)
	var foto modulo.Instantaneo
	require.NoError(t, json.Unmarshal([]byte(out), &foto))
	assert.Equal(t, 1, foto.Contrato)
	require.Len(t, foto.Iniciativas, 1)
	assert.Equal(t, "104-pipeline", foto.Iniciativas[0].ID)
	assert.Equal(t, []modulo.FeatureCtx{{Feature: "104-20a", Estado: "building"}}, foto.Iniciativas[0].Features)
	assert.NotContains(t, out, dir)
	_ = moduloContextoCmd.Flags().Set("json", "false")
}
