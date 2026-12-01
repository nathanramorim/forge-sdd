package queue

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const validSpecContent = `# feat-58-04 — Motor da Fila

## Objetivo
Implementar a fila determinística.

## O que já existe (DUP-02)

| Procurei | Onde | Achei | Decisão | Justificativa |
| --- | --- | --- | --- | --- |
| Fila de tasks | internal/ | Não existe | criar | Novo pacote internal/queue |
`

func writeSpecFile(t *testing.T, dir, relPath, content string) string {
	t.Helper()
	full := filepath.Join(dir, relPath)
	require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
	require.NoError(t, os.WriteFile(full, []byte(content), 0o644))
	return relPath
}

func TestEnqueueAndLifecycle(t *testing.T) {
	dir := t.TempDir()
	specRel := writeSpecFile(t, dir, "sdd/features/feat-58/task-01.md", validSpecContent)

	err := Enqueue(dir, "feat-58", "feat/58-governanca", "task-01", "Motor da Fila", specRel, []string{"ARQ-03", "DUP-02"})
	require.NoError(t, err)

	q, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, "feat-58", q.FeatureID)
	assert.Equal(t, "feat/58-governanca", q.Branch)
	assert.Equal(t, "reviewed", q.SpecStatus)
	require.Len(t, q.Items, 1)
	assert.Equal(t, StatusQueued, q.Items[0].Status)
	assert.Equal(t, 0, q.Items[0].Attempts)

	// Next muda para building e incrementa Attempts
	item, err := Next(dir)
	require.NoError(t, err)
	assert.Equal(t, "task-01", item.TaskID)
	assert.Equal(t, StatusBuilding, item.Status)
	assert.Equal(t, 1, item.Attempts)

	// Complete muda para review_pending
	require.NoError(t, Complete(dir, "task-01"))
	q, err = Load(dir)
	require.NoError(t, err)
	assert.Equal(t, StatusReviewPending, q.Items[0].Status)
}

func TestEnqueueValidationFailures(t *testing.T) {
	dir := t.TempDir()

	// P-02: arquivo inexistente
	err := Enqueue(dir, "feat-58", "feat/58", "task-missing", "Missing", "sdd/features/nope.md", nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "P-02")

	// P-03: sem seção "## O que já existe"
	noSectionSpec := writeSpecFile(t, dir, "sdd/features/no-section.md", "# Spec\n\n## Objetivo\nTeste.\n")
	err = Enqueue(dir, "feat-58", "feat/58", "task-no-sec", "No Section", noSectionSpec, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "P-03")

	// P-03: seção existe mas tabela sem linhas preenchidas
	emptyTableSpec := writeSpecFile(t, dir, "sdd/features/empty-table.md", `# Spec

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
| --- | --- | --- | --- | --- |
`)
	err = Enqueue(dir, "feat-58", "feat/58", "task-empty-table", "Empty Table", emptyTableSpec, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "P-03")
}

func TestReviewAndReEnqueueOnChangesRequested(t *testing.T) {
	dir := t.TempDir()
	specRel := writeSpecFile(t, dir, "sdd/features/feat-58/task-01.md", validSpecContent)

	require.NoError(t, Enqueue(dir, "feat-58", "feat/58", "task-01", "Task 01", specRel, []string{"ARQ-03"}))
	_, err := Next(dir)
	require.NoError(t, err)
	require.NoError(t, Complete(dir, "task-01"))

	// 1. Violação sem evidência deve falhar na validação da Camada B
	invalidViolationJSON := []byte(`{
		"veredito": "violacao",
		"achados": [
			{
				"verificacao": "S-01",
				"regra": "ARQ-03",
				"classificacao": "violacao",
				"severidade": "alta",
				"arquivo": "internal/queue/queue.go",
				"linha": 42,
				"evidencia": "",
				"explicacao": "Faltou evidência",
				"correcao": "Incluir trecho"
			}
		],
		"resumo": "Reprovado sem evidência"
	}`)
	_, err = Review(dir, "task-01", invalidViolationJSON)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "evidencia")

	// 2. Violação válida muda status para changes_requested
	validViolationJSON := []byte(`{
		"veredito": "violacao",
		"achados": [
			{
				"verificacao": "S-01",
				"regra": "ARQ-03",
				"classificacao": "violacao",
				"severidade": "alta",
				"arquivo": "internal/queue/queue.go",
				"linha": 42,
				"evidencia": "db.QueryDirect()",
				"explicacao": "Acesso direto fora da camada",
				"correcao": "Usar repositório"
			}
		],
		"resumo": "1 violação encontrada"
	}`)
	item, err := Review(dir, "task-01", validViolationJSON)
	require.NoError(t, err)
	assert.Equal(t, StatusChangesRequested, item.Status)

	// Re-enfileirar task com changes_requested volta para queued
	require.NoError(t, Enqueue(dir, "feat-58", "feat/58", "task-01", "Task 01", specRel, []string{"ARQ-03"}))
	q, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, StatusQueued, q.Items[0].Status)

	// Next novamente incrementa Attempts para 2
	nextItem, err := Next(dir)
	require.NoError(t, err)
	assert.Equal(t, 2, nextItem.Attempts)
	require.NoError(t, Complete(dir, "task-01"))

	// 3. Veredito "duvida" mantém em review_pending
	duvidaJSON := []byte(`{
		"veredito": "duvida",
		"achados": [
			{
				"verificacao": "S-03",
				"regra": "DUP-02",
				"classificacao": "duvida",
				"severidade": "media",
				"arquivo": "internal/queue/queue.go",
				"linha": 10,
				"evidencia": "",
				"explicacao": "Dúvida sobre helper",
				"correcao": "Confirmar com Líder"
			}
		],
		"resumo": "Aguardando decisão do Líder"
	}`)
	item, err = Review(dir, "task-01", duvidaJSON)
	require.NoError(t, err)
	assert.Equal(t, StatusReviewPending, item.Status)

	// 4. Veredito "conforme" com candidate_skill move para approved
	conformeJSON := []byte(`{
		"veredito": "conforme",
		"achados": [],
		"candidate_skill": {
			"name": "go-json-strict-validator",
			"reason": "Repetido em 3 pacotes de validação",
			"proposed_path": ".agents/skills/go-json-strict-validator/SKILL.md"
		},
		"resumo": "Implementação 100% conforme"
	}`)
	item, err = Review(dir, "task-01", conformeJSON)
	require.NoError(t, err)
	assert.Equal(t, StatusApproved, item.Status)
	require.NotNil(t, item.GovernanceVerdict.CandidateSkill)
	assert.Equal(t, "go-json-strict-validator", item.GovernanceVerdict.CandidateSkill.Name)
}

func TestFormatExecutivePanel(t *testing.T) {
	q := &Queue{
		FeatureID: "feat-58",
		Branch:    "feat/58-governanca",
		Items: []QueueItem{
			{
				TaskID: "feat-58-01",
				Title:  "Constituição por IDs",
				Status: StatusApproved,
				GovernanceVerdict: &Verdict{
					Veredito: VerdictConforme,
					Resumo:   "Aprovado sem ressalvas",
					CandidateSkill: &CandidateSkill{
						Name:         "constitution-id-linter",
						Reason:       "Validação recorrente de IDs",
						ProposedPath: ".agents/skills/constitution-id-linter/SKILL.md",
					},
				},
			},
			{
				TaskID:   "feat-58-04",
				Title:    "Motor da Fila",
				Status:   StatusBuilding,
				Attempts: 1,
			},
			{
				TaskID: "feat-58-05",
				Title:  "Camada B e Painel",
				Status: StatusQueued,
			},
		},
	}

	panel := FormatExecutivePanel(q)
	assert.Contains(t, panel, "Concluído e Aprovado pela Governança (approved)")
	assert.Contains(t, panel, "Em Andamento / Em Revisão (building, review_pending, changes_requested)")
	assert.Contains(t, panel, "O que ainda não foi desenvolvido (queued)")
	assert.Contains(t, panel, "Auto-Skills Propostas (candidate_skill)")
	assert.Contains(t, panel, "feat-58-01")
	assert.Contains(t, panel, "feat-58-04")
	assert.Contains(t, panel, "feat-58-05")
	assert.Contains(t, panel, "constitution-id-linter")
}

// Negativo (fix-104-20): approved é parecer conforme com o PR ainda aberto; a dependente segue
// fora da lista de elegíveis.
func TestEligibleTasks_DependenciaApprovedNaoLibera(t *testing.T) {
	q := &Queue{Items: []QueueItem{
		{TaskID: "feat-79-01", Status: StatusApproved, PR: 12},
		{TaskID: "feat-79-02-dep", Status: StatusQueued, DependsOn: []string{"79-01"}},
		{TaskID: "feat-79-03-solta", Status: StatusQueued},
	}}
	eligible, err := EligibleTasks(q, 0)
	require.NoError(t, err)
	require.Len(t, eligible, 1)
	assert.Equal(t, "feat-79-03-solta", eligible[0].TaskID, "approved com PR aberto não é dependência pronta")
}

func TestEligibleTasks_DependenciaMergedLibera(t *testing.T) {
	q := &Queue{Items: []QueueItem{
		{TaskID: "feat-79-01", Status: StatusMerged, PR: 12, MergedAt: "2026-12-01T10:00:00Z"},
		{TaskID: "feat-79-02-dep", Status: StatusQueued, DependsOn: []string{"79-01"}},
	}}
	eligible, err := EligibleTasks(q, 0)
	require.NoError(t, err)
	require.Len(t, eligible, 1)
	assert.Equal(t, "feat-79-02-dep", eligible[0].TaskID)
}

func TestQueueDAGParallelEligibility(t *testing.T) {
	// 1. Duas tasks com DependsOn: [] são retornadas simultaneamente como elegíveis
	q := &Queue{
		Items: []QueueItem{
			{TaskID: "79-01", Status: StatusQueued, DependsOn: []string{}},
			{TaskID: "79-02", Status: StatusQueued, DependsOn: []string{}},
			{TaskID: "79-03", Status: StatusQueued, DependsOn: []string{"79-01"}},
		},
	}

	eligible, err := EligibleTasks(q, 0)
	require.NoError(t, err)
	require.Len(t, eligible, 2)
	assert.Equal(t, "79-01", eligible[0].TaskID)
	assert.Equal(t, "79-02", eligible[1].TaskID)

	// Respeita max
	limited, err := EligibleTasks(q, 1)
	require.NoError(t, err)
	require.Len(t, limited, 1)
	assert.Equal(t, "79-01", limited[0].TaskID)

	// 2. Task 79-03 com DependsOn: ["79-01"] só se torna elegível após o merge da 79-01
	q.Items[0].Status = StatusMerged
	eligibleAfterApproval, err := EligibleTasks(q, 0)
	require.NoError(t, err)
	require.Len(t, eligibleAfterApproval, 2)
	assert.Equal(t, "79-02", eligibleAfterApproval[0].TaskID)
	assert.Equal(t, "79-03", eligibleAfterApproval[1].TaskID)

	// 3. Detecção de ciclo retorna erro imediato sem travar em loop infinito
	qCyclic := &Queue{
		Items: []QueueItem{
			{TaskID: "A", Status: StatusQueued, DependsOn: []string{"B"}},
			{TaskID: "B", Status: StatusQueued, DependsOn: []string{"A"}},
		},
	}
	_, err = EligibleTasks(qCyclic, 0)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ciclo de dependência")

	// 4. Teste de extração automática na spec via Enqueue
	dir := t.TempDir()
	specContent := `# feat-79-05 — DAG
**Depende de:** 79-01, 79-02

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Fila | internal/queue | Queue | estender | DAG |
`
	specRel := writeSpecFile(t, dir, "sdd/features/79-05.md", specContent)
	require.NoError(t, Enqueue(dir, "79", "feat/79", "79-05", "DAG", specRel, nil))
	loaded, err := Load(dir)
	require.NoError(t, err)
	require.Len(t, loaded.Items, 1)
	assert.Equal(t, []string{"79-01", "79-02"}, loaded.Items[0].DependsOn)
}

func TestDependeDe(t *testing.T) {
	cases := map[string]struct {
		in   string
		want []string
	}{
		"nenhuma com texto":   {"**Depende de:** nenhuma (usa `queue.Foo` e feat-89-01)", nil},
		"travessão":           {"**Depende de:** —", nil},
		"duas referências":    {"**Depende de:** feat-89-01 e 88-02", []string{"feat-89-01", "88-02"}},
		"fix aceito":          {"**Depende de:** fix-88-01", []string{"fix-88-01"}},
		"crase e vírgula":     {"**Depende de:** `feat-90-02`, `feat-90-03`", []string{"feat-90-02", "feat-90-03"}},
		"sem cabeçalho":       {"# só um título", nil},
		"repetida só uma vez": {"**Depende de:** 90-01, feat-90-01, 90-01", []string{"90-01", "feat-90-01"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, c.want, ParseDependsOn("# t\n\n"+c.in+"\n"))
		})
	}
}

func TestDependeDe_FilaAntigaComLixoLiberaATask(t *testing.T) {
	q := &Queue{Items: []QueueItem{
		{TaskID: "89-01", Status: StatusQueued, DependsOn: []string{"nenhuma", "(usa", "—"}},
	}}

	got, err := EligibleTasks(q, 0)

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"nenhuma", "(usa", "—"}, q.Items[0].DependsOn, "a leitura não edita a fila")
}

func TestLoadForInitiative_NaoExiste(t *testing.T) {
	dir := t.TempDir()

	q, err := LoadForInitiative(dir, "97-teste")

	require.NoError(t, err)
	require.NotNil(t, q)
	assert.Empty(t, q.Items)
}
