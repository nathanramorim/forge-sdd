// Package doctor diagnostica o harness do pipeline (binário, skills, contratos, worktrees e
// processos). Só lê: nada é corrigido, apagado ou encerrado (RN-7).
package doctor

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/modulo"
	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/forge-sdd/cli/internal/notify"
	"github.com/forge-sdd/cli/internal/pipeline"
)

// Status de uma checagem.
const (
	StatusOK    = "ok"
	StatusAviso = "aviso"
	StatusFalha = "falha"
)

// ExitFalha é o código de saída do comando quando alguma checagem falha.
const ExitFalha = 3

const (
	maxDetalhe  = 160
	maxItens    = 5
	comandoInst = "npm install -g @nathanramorim/forge-sdd"
)

// Checagem é o resultado de uma verificação do harness.
type Checagem struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Detalhe  string `json:"detalhe"`
	Sugestao string `json:"sugestao"`
}

// Relatorio é a saída estável de `forge doctor --harness --json`.
type Relatorio struct {
	Versao    int        `json:"versao"`
	Checagens []Checagem `json:"checagens"`
	Falhas    int        `json:"falhas"`
	Avisos    int        `json:"avisos"`
}

// Deps isola o que toca o sistema (processos e execução de binários), para teste.
type Deps struct {
	Runner monitor.CommandRunner
	Versao string
	// Executavel é o caminho do próprio binário; serve só para contar versões antigas no cache.
	Executavel string
	// Modulos injeta as leituras dos módulos externos (ADR-0038). Vazio, como em Deps{}, é o
	// mesmo que nenhum módulo permitido: nada é lido do disco do usuário nem executado.
	Modulos modulo.DepsDoctor
	// ExecutarModulos liga a capacidade `doctor` dos módulos (executa código de terceiros). O
	// padrão é desligado: só o comando `forge doctor` na linha de comando liga. O MCP e os
	// demais chamadores mostram apenas o estado de cada módulo.
	ExecutarModulos bool
}

// DefaultDeps usa o sistema real e a versão do binário em execução.
func DefaultDeps() Deps {
	exe, _ := os.Executable()
	return Deps{Runner: monitor.DefaultCommandRunner, Versao: config.BinaryVersion(), Executavel: exe, Modulos: depsModulos()}
}

// Diagnose roda todas as checagens sobre o projeto em dir, sem alterá-lo.
func Diagnose(dir string, d Deps) Relatorio {
	entregues := iniciativasEntregues(dir)
	r := Relatorio{Versao: 1, Checagens: []Checagem{
		checaVersao(dir, d.Versao),
		checaConfig(dir),
		checaSkills(dir),
		checaContrato(dir),
		checaPareceres(dir),
		checaWorktrees(dir),
		checaWorkers(dir, d),
		checaFilaSemWorker(dir, d),
		checaArquivadaSemMover(dir),
		checaArquivadaDuplicada(dir),
		checaIniciativaEntregue(entregues),
		checaFixRascunhoEmEntregue(dir, entregues),
	}}
	mods := d.Modulos
	mods.Executar = d.ExecutarModulos
	r.Checagens = append(r.Checagens, checaModulos(dir, mods)...)
	for _, c := range r.Checagens {
		switch c.Status {
		case StatusFalha:
			r.Falhas++
		case StatusAviso:
			r.Avisos++
		}
	}
	return r
}

// ValidateRelatorio é o contrato da saída: ids únicos, status válido, sugestão em aviso/falha e
// contadores coerentes.
func ValidateRelatorio(r Relatorio) error {
	vistos := map[string]bool{}
	var falhas, avisos int
	for _, c := range r.Checagens {
		if strings.TrimSpace(c.ID) == "" || vistos[c.ID] {
			return fmt.Errorf("relatório do doctor: id vazio ou repetido %q", c.ID)
		}
		vistos[c.ID] = true
		switch c.Status {
		case StatusOK:
		case StatusAviso:
			avisos++
		case StatusFalha:
			falhas++
		default:
			return fmt.Errorf("relatório do doctor: checagem %q com status inválido %q", c.ID, c.Status)
		}
		if sanear(c.Detalhe) != c.Detalhe || sanear(c.Sugestao) != c.Sugestao {
			return fmt.Errorf("relatório do doctor: checagem %q com caracteres de controle", c.ID)
		}
		if c.Status != StatusOK && strings.TrimSpace(c.Sugestao) == "" {
			return fmt.Errorf("relatório do doctor: checagem %q (%s) sem sugestão", c.ID, c.Status)
		}
	}
	if falhas != r.Falhas || avisos != r.Avisos {
		return fmt.Errorf("relatório do doctor: contadores incoerentes (falhas %d/%d, avisos %d/%d)", r.Falhas, falhas, r.Avisos, avisos)
	}
	return nil
}

// ExitCode devolve 3 quando alguma checagem falhou e 0 caso contrário.
func (r Relatorio) ExitCode() int {
	if r.Falhas > 0 {
		return ExitFalha
	}
	return 0
}

// sanear remove ANSI, controles, NUL e caracteres bidi/invisíveis de tudo que o doctor imprime
// (SEG-01), reusando notify.Sanitize e cobrindo também as categorias de formatação do Unicode.
func sanear(s string) string {
	s = notify.Sanitize(s, len(s), false)
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, s)
}

func cortar(s string) string {
	s = strings.Join(strings.Fields(sanear(s)), " ")
	if len(s) > maxDetalhe {
		return strings.ToValidUTF8(s[:maxDetalhe-3], "") + "..."
	}
	return s
}

func listar(itens []string) string {
	if len(itens) <= maxItens {
		return strings.Join(itens, ", ")
	}
	return fmt.Sprintf("%s e mais %d", strings.Join(itens[:maxItens], ", "), len(itens)-maxItens)
}

func ok(id, detalhe string) Checagem {
	return Checagem{ID: id, Status: StatusOK, Detalhe: cortar(detalhe)}
}

func aviso(id, detalhe, sugestao string) Checagem {
	return Checagem{ID: id, Status: StatusAviso, Detalhe: cortar(detalhe), Sugestao: cortar(sugestao)}
}

func falha(id, detalhe, sugestao string) Checagem {
	return Checagem{ID: id, Status: StatusFalha, Detalhe: cortar(detalhe), Sugestao: cortar(sugestao)}
}

func checaVersao(dir, binario string) Checagem {
	const id = "versao"
	data, err := os.ReadFile(layout.Sddrc(dir))
	if err != nil {
		return falha(id, fmt.Sprintf("não foi possível ler sdd/.sddrc: %v", err), "rode forge update para atualizar o projeto, ou forge init se ele ainda não foi iniciado")
	}
	var rc struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &rc); err != nil || strings.TrimSpace(rc.Version) == "" {
		return falha(id, "sdd/.sddrc sem versão legível", "corrija a chave version em sdd/.sddrc")
	}
	proj := rc.Version
	if v, err := config.ReadProjectVersion(dir); err == nil && v != proj {
		return aviso(id, fmt.Sprintf("sdd/.sddrc indica %s e sdd/.sdd-version indica %s", proj, v), "rode forge update")
	}
	if binario == "dev" {
		return ok(id, "binário de desenvolvimento; projeto em "+proj)
	}
	switch {
	case config.VersaoMenor(binario, proj):
		return falha(id, fmt.Sprintf("binário %s mais antigo que o projeto %s", binario, proj), "atualize o binário: "+comandoInst)
	case config.VersaoMenor(proj, binario):
		return aviso(id, fmt.Sprintf("projeto %s mais antigo que o binário %s", proj, binario), "rode forge update")
	}
	return ok(id, fmt.Sprintf("binário e projeto em %s", proj))
}

func checaConfig(dir string) Checagem {
	const id = "forge-json"
	_, found, err := config.LoadForgeConfig(dir)
	if err != nil {
		return falha(id, err.Error(), "corrija .forge/config/forge.json (inclui modelos e esforços por papel)")
	}
	if !found {
		return ok(id, "sem .forge/config/forge.json: modo sessions, padrões em uso")
	}
	return ok(id, "forge.json válido, com modelos e esforços")
}

func checaSkills(dir string) Checagem {
	const id = "skills-rules"
	estacoes := []string{"sdd-concepcao", "sdd-planejamento", "sdd-build", "sdd-governanca", "sdd-operacao"}
	var faltam []string
	for _, e := range estacoes {
		if _, err := os.Stat(filepath.Join(dir, ".agents", "skills", e, "SKILL.md")); err != nil {
			faltam = append(faltam, e)
		}
	}
	if ents, err := os.ReadDir(filepath.Join(dir, ".agents", "rules")); err != nil || len(ents) == 0 {
		faltam = append(faltam, ".agents/rules")
	}
	if len(faltam) > 0 {
		return aviso(id, "ausentes: "+listar(faltam), "rode forge update para ressincronizar skills e rules")
	}
	return ok(id, "5 skills de estação e rules presentes")
}

func checaContrato(dir string) Checagem {
	const id = "contrato-skill-binario"
	if err := harness.VerificarContratoParecer(dir); err != nil {
		return falha(id, err.Error(), "alinhe sdd-governanca/references/veredito.md ao contrato Parecer do binário (forge update)")
	}
	return ok(id, "skill de Governança e contrato Parecer coincidem")
}

func checaPareceres(dir string) Checagem {
	const id = "pareceres-gravados"
	arqs, _ := filepath.Glob(filepath.Join(layout.Discovery(dir), "*", "verdicts", "*.json"))
	var ruins []string
	for _, a := range arqs {
		data, err := os.ReadFile(a)
		if err == nil {
			_, err = harness.DecodeParecer(data)
		}
		if err != nil {
			ruins = append(ruins, filepath.Base(a))
		}
	}
	if len(ruins) > 0 {
		return aviso(id, fmt.Sprintf("%d de %d pareceres que o leitor atual não decodifica: %s", len(ruins), len(arqs), listar(ruins)), "são registros antigos: não regrave e arquive a iniciativa antiga se não forem mais úteis")
	}
	return ok(id, fmt.Sprintf("%d pareceres gravados decodificam", len(arqs)))
}

func checaWorktrees(dir string) Checagem {
	const id = "worktrees"
	var orfaos []string
	stale, err := pipeline.ListStaleWorktrees(dir)
	if err != nil {
		return aviso(id, fmt.Sprintf("não foi possível listar worktrees do pipeline: %v", err), "confira .forge/runtime/worktrees")
	}
	for _, s := range stale {
		if s.Safe {
			orfaos = append(orfaos, filepath.ToSlash(filepath.Join(".forge/runtime/worktrees", s.JobID, s.TaskID)))
		}
	}
	if ents, err := os.ReadDir(filepath.Join(dir, ".claude", "worktrees")); err == nil {
		for _, e := range ents {
			if e.IsDir() {
				orfaos = append(orfaos, ".claude/worktrees/"+e.Name())
			}
		}
	}
	if len(orfaos) > 0 {
		return aviso(id, fmt.Sprintf("%d worktree(s) para revisar: %s", len(orfaos), listar(orfaos)), "o doctor não remove nada: confira com git worktree list e remova à mão")
	}
	return ok(id, "nenhum worktree órfão")
}

// limpa sanea e limita o tamanho do que veio do ps antes de imprimir.
func limpa(s string) string {
	s = strings.Join(strings.Fields(sanear(s)), "_")
	if len(s) > 60 {
		s = strings.ToValidUTF8(s[:57], "") + "..."
	}
	return s
}

// descreveWorker monta "forge-builder pid 123 5.3.5-beta (registro)", saneado (SEG-01).
func descreveWorker(w monitor.WorkerAtivo) string {
	nome, versao := limpa(w.Nome), limpa(w.Versao)
	if nome == "" {
		nome = "worker"
	}
	if w.Origem == monitor.OrigemAnterior {
		versao = "anterior à 5.3.5"
	}
	return fmt.Sprintf("%s pid %d %s (%s)", nome, w.PID, versao, limpa(w.Origem))
}

// infoCache acrescenta ao ok a contagem de versões antigas no cache do npm, só como informação
// (fix-104-21, item 7): nada é apagado.
func infoCache(detalhe string, d Deps) string {
	if n := monitor.VersoesAntigasNoCache(d.Executavel, d.Versao); n > 0 {
		return fmt.Sprintf("%s; %d versão(ões) antiga(s) no cache do npm (%s)", detalhe, n, limpa(filepath.Dir(filepath.Dir(d.Executavel))))
	}
	return detalhe
}

// checaWorkers lista a versão de cada worker do projeto (monitor.WorkersAtivos) e avisa quando
// algum difere da versão do binário ou é anterior à 5.3.5 (sem registro). Só lê o ps e os
// registros: nada é executado nem encerrado (RN-7).
func checaWorkers(dir string, d Deps) Checagem {
	const id = "workers"
	if d.Runner == nil {
		return ok(id, "listagem de processos indisponível")
	}
	ativos, err := monitor.WorkersAtivos(dir, d.Runner)
	if err != nil {
		return aviso(id, fmt.Sprintf("não foi possível listar processos: %v", err), "rode forge ps")
	}
	if len(ativos) == 0 {
		return ok(id, infoCache("nenhum worker ativo", d))
	}
	if outros := monitor.WorkersDeOutraVersao(ativos, d.Versao); len(outros) > 0 {
		itens := make([]string, 0, len(outros))
		for _, w := range outros {
			itens = append(itens, descreveWorker(w))
		}
		return aviso(id, fmt.Sprintf("worker(s) de versão diferente de %s: %s", limpa(d.Versao), listar(itens)), "rode forge up --reiniciar; o doctor não encerra processos nem executa binários")
	}
	itens := make([]string, 0, len(ativos))
	for _, w := range ativos {
		itens = append(itens, descreveWorker(w))
	}
	return ok(id, infoCache(listar(itens), d))
}
