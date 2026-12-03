package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/ferramentas"
	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/modulo"
	"github.com/forge-sdd/cli/internal/notify"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/survey"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/spf13/cobra"
)

var queueCmd = &cobra.Command{
	Use:   "queue",
	Short: "Gerencia a fila determinística do Builder (queue.json da iniciativa ativa)",
	Long:  `Subcomando para enfileirar, consumir, completar, revisar e exibir o painel executivo da fila de tarefas do Builder.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		interactive, _ := cmd.Flags().GetBool("interactive")
		dir, _ := cmd.Flags().GetString("dir")
		if dir == "" {
			dir = "."
		}
		if interactive {
			return RunInteractiveQueue(dir, cmd.OutOrStdout())
		}
		return cmd.Help()
	},
}

var queueEnqueueCmd = &cobra.Command{
	Use:   "enqueue",
	Short: "Valida a Spec (P-02/P-03) e enfileira uma task na fila do Builder",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		featureID, _ := cmd.Flags().GetString("feature")
		branch, _ := cmd.Flags().GetString("branch")
		taskID, _ := cmd.Flags().GetString("task-id")
		title, _ := cmd.Flags().GetString("title")
		specPath, _ := cmd.Flags().GetString("task")
		if specPath == "" {
			specPath, _ = cmd.Flags().GetString("spec")
		}
		rulesStr, _ := cmd.Flags().GetString("rules")

		if specPath == "" {
			return fmt.Errorf("--task (ou --spec) com o caminho da Spec é obrigatório")
		}

		var rules []string
		for _, r := range strings.Split(rulesStr, ",") {
			r = strings.TrimSpace(r)
			if r != "" {
				rules = append(rules, r)
			}
		}

		base, _ := cmd.Flags().GetString("base")
		if base != "" {
			if err := queue.ValidBranchName(base); err != nil {
				return err
			}
		}
		// Aprovar é o dono mesclar o PR (ADR-0035 D-8): spec ou fix sem a Aprovação da spec na principal não entra na fila.
		if ok, motivo := gate.AprovacaoDaSpecNaPrincipal(dir, specPath); !ok {
			return errors.New(motivo)
		}
		if err := queue.Enqueue(dir, featureID, branch, taskID, title, specPath, rules); err != nil {
			return err
		}
		if base != "" {
			if err := queue.SetBase(dir, base); err != nil {
				return err
			}
		}
		fmt.Printf("✓ Task enfileirada com sucesso (%s)\n", specPath)
		return nil
	},
}

var queueNextCmd = &cobra.Command{
	Use:   "next",
	Short: "Retorna a próxima task pendente na fila e muda seu status para building",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		asJSON, _ := cmd.Flags().GetBool("json")
		batch, _ := cmd.Flags().GetBool("batch")
		if err := pipelineModeGuard(cmd, dir); err != nil {
			return err
		}

		if batch {
			q, err := queue.Load(dir)
			if err != nil {
				return err
			}
			items, err := queue.EligibleTasks(q, 0)
			if err != nil {
				return err
			}
			if asJSON {
				data, err := json.MarshalIndent(items, "", "  ")
				if err != nil {
					return err
				}
				fmt.Println(string(data))
				return nil
			}
			if len(items) == 0 {
				fmt.Println("Nenhuma task elegível no momento.")
				return nil
			}
			for _, it := range items {
				fmt.Printf("Task: %s (%s) [status: %s]\n", it.TaskID, it.Title, it.Status)
			}
			return nil
		}

		em := emissorDoProjeto(dir)
		antes, ini := fotografarFila(em, dir, "")
		item, err := queue.Next(dir)
		if err != nil {
			return err
		}
		// Depois da saída e da gravação; o evento é melhor esforço e não muda o resultado.
		defer emitirMudancas(em, dir, ini, antes)

		if asJSON {
			data, err := json.MarshalIndent(item, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(data))
			return nil
		}

		fmt.Printf("Task: %s (%s)\n", item.TaskID, item.Title)
		fmt.Printf("Spec: %s\n", item.SpecPath)
		fmt.Printf("Status: %s (tentativa #%d)\n", item.Status, item.Attempts)
		if len(item.Rules) > 0 {
			fmt.Printf("Rules: %s\n", strings.Join(item.Rules, ", "))
		}
		return nil
	},
}

var queueOpcoesCmd = &cobra.Command{
	Use:   "opcoes",
	Short: "Lista o que o /implementar pode executar: features inteiras, tasks soltas e as bloqueadas",
	Long: `Só leitura. Mostra as features inteiras executáveis (uma branch e um PR cada), depois as tasks
soltas, e as bloqueadas com o motivo. Não confunda com "queue handoff", depreciado (ADR-0021).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		asJSON, _ := cmd.Flags().GetBool("json")
		q, err := queue.Load(dir)
		if err != nil {
			return err
		}
		h, err := pipeline.OpcoesDeHandoff(q, pipeline.EstadosDaFila(q))
		if err != nil {
			return err
		}
		aviso := avisoAguardamMerge(q)
		out := cmd.OutOrStdout()
		if asJSON {
			data, err := json.MarshalIndent(struct {
				pipeline.Handoff
				AguardamMerge string `json:"aguardam_merge,omitempty"`
			}{h, aviso}, "", "  ")
			if err != nil {
				return err
			}
			fmt.Fprintln(out, string(data))
			return nil
		}
		imprimirOpcoes(out, h)
		if aviso != "" {
			fmt.Fprintln(out, "aviso: "+aviso)
		}
		return nil
	},
}

// avisoAguardamMerge conta as tasks approved (parecer conforme, PR ainda não mesclado na fila) e
// devolve o aviso de `queue opcoes`, ou "" quando não há. Só lê a fila, sem rede (ADR-0021).
func avisoAguardamMerge(q *queue.Queue) string {
	n := 0
	if q != nil {
		for _, it := range q.Items {
			if it.Status == queue.StatusApproved {
				n++
			}
		}
	}
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("%d task(s) aprovadas aguardam merge; depois do merge rode forge queue merged ou forge queue reconcile", n)
}

var queueReconcileCmd = &cobra.Command{
	Use:   "reconcile",
	Short: "Promove a merged as tasks cujo PR foi mesclado (consulta o gh uma vez, com prazo)",
	Long: `A fila é cache; o estado do PR é a verdade. Lista os PRs mesclados pelo gh (uma chamada e no
máximo 20 consultas avulsas, 10 s por chamada e 30 s no total) e promove a merged as tasks
das iniciativas ativas (ou só de --iniciativa) com PR mesclado. Task sem PR registrado casa
pela branch do mesmo tipo (fix/ só com fix-) ou pelo prefixo do título com o tipo e o número
exatos (feat(104-21b): ...), fora da branch da spec; casos ambíguos não mudam. As tasks concluídas sem PR candidato saem numa linha só; --verbose lista uma a uma. Status defasado (queued,
review_pending...) com PR mesclado também é promovido, com aviso. Sem gh, sem rede ou com o
prazo estourado, a fila fica intacta e só sai um aviso. --dry-run lista e não grava.
Sempre consulta (ignora o cache do forge status) e, sem --iniciativa nem --dry-run, renova o cache.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		dry, _ := cmd.Flags().GetBool("dry-run")
		verbose, _ := cmd.Flags().GetBool("verbose")
		ini, _ := cmd.Flags().GetString("iniciativa")
		out := cmd.OutOrStdout()
		ad, err := vcs.DaConstituicao(dir, queueReconcileRunner)
		if err != nil {
			return err
		}
		rel, err := queue.Reconciliar(dir, queue.OpcoesReconciliar{Iniciativa: ini, DryRun: dry, Verbose: verbose, Adaptador: ad})
		if err != nil {
			return errors.New(saneado(err.Error()))
		}
		imprimirReconciliacao(out, rel)
		defer func() {
			if !rel.DryRun && !rel.Pulada && len(rel.Promovidas) > 0 {
				emitirPromovidas(emissorDoProjeto(dir), rel)
			}
		}()
		if !dry && strings.TrimSpace(ini) == "" {
			// Ignora o cache do status e o renova (feat-119-01b); falha só avisa.
			if err := pipeline.RenovarCacheReconciliacao(dir, rel, time.Now()); err != nil {
				fmt.Fprintln(out, "aviso: cache da reconciliação não gravado: "+saneado(err.Error()))
			}
		}
		return nil
	},
}

// queueReconcileRunner é o executor do gh na reconciliação: ferramentas.RodarSemTerminal (sem
// TTY, sem prompt, 10 s por chamada). Injetável nos testes (TST-04).
var queueReconcileRunner vcs.Runner = func(dir, name string, args ...string) (string, error) {
	out, err := ferramentas.RodarSemTerminal(dir, ferramentas.AmbienteNaoInterativo, name, args...)
	if err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args[:min(2, len(args))], " "), err, strings.TrimSpace(out))
	}
	return out, nil
}

// imprimirReconciliacao mostra as promoções (ou o que mudaria, no dry-run) e os avisos.
func imprimirReconciliacao(out io.Writer, rel queue.Relatorio) {
	verbo := "promovida"
	if rel.DryRun {
		verbo = "promoveria"
	}
	for _, p := range rel.Promovidas {
		fmt.Fprintf(out, "%s: %s (%s) %s → merged pelo PR #%d\n", verbo, saneado(p.TaskID), saneado(p.Iniciativa), saneado(p.De), p.PR)
	}
	for _, a := range rel.Avisos {
		fmt.Fprintln(out, "aviso: "+saneado(a))
	}
	if rel.Pulada {
		return
	}
	if rel.DryRun {
		fmt.Fprintf(out, "%d task(s) seriam promovidas a merged (--dry-run: nada gravado)\n", len(rel.Promovidas))
		return
	}
	fmt.Fprintf(out, "✓ %d task(s) promovida(s) a merged\n", len(rel.Promovidas))
}

// imprimirOpcoes é a saída legível de `queue opcoes`, na mesma ordem da pergunta do /implementar.
func imprimirOpcoes(out io.Writer, h pipeline.Handoff) {
	if len(h.Features)+len(h.Tasks)+len(h.Bloqueadas) == 0 {
		fmt.Fprintln(out, "Nenhuma task na fila para executar.")
		return
	}
	for _, f := range h.Features {
		fmt.Fprintf(out, "Feature inteira: %s (%s) [%s]\n", f.ID, f.Titulo, strings.Join(f.Tasks, ", "))
	}
	for _, t := range h.Tasks {
		fmt.Fprintf(out, "Task solta: %s (%s)\n", t.ID, t.Titulo)
	}
	for _, b := range h.Bloqueadas {
		fmt.Fprintf(out, "Bloqueada: %s (%s)\n", b.ID, b.Motivo)
	}
}

var queueCompleteCmd = &cobra.Command{
	Use:   "complete <task-id>",
	Short: "Marca uma task em building como review_pending",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		taskID := args[0]
		if err := pipelineModeGuard(cmd, dir); err != nil {
			return err
		}

		em := emissorDoProjeto(dir)
		antes, ini := fotografarFila(em, dir, "")
		decl := queue.Declaracao{}
		decl.PrecisaDoDono, _ = cmd.Flags().GetBool("precisa-do-dono")
		if tipo, _ := cmd.Flags().GetString("ampliacao-tipo"); tipo != "" {
			evid, _ := cmd.Flags().GetString("ampliacao-evidencia")
			decl.Ampliacao = &harness.Ampliacao{Tipo: tipo, Evidencia: evid}
		}
		if err := queue.CompleteDeclarando(dir, taskID, decl); err != nil {
			return err
		}
		fmt.Printf("✓ Task %s movida para %s\n", taskID, queue.StatusReviewPending)
		defer emitirMudancas(em, dir, ini, antes)
		return nil
	},
}

var queueReviewCmd = &cobra.Command{
	Use:   "review <task-id>",
	Short: "Registra e valida o parecer semântico da Camada B (Analista de Governança)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		verdictFile, _ := cmd.Flags().GetString("verdict-file")
		verdictJSONStr, _ := cmd.Flags().GetString("verdict-json")
		taskID := args[0]

		var raw []byte
		var err error
		switch {
		case verdictJSONStr != "":
			raw = []byte(verdictJSONStr)
		case verdictFile != "":
			raw, err = os.ReadFile(verdictFile)
			if err != nil {
				return errors.New(saneado(fmt.Sprintf("falha ao ler --verdict-file %q: %v", verdictFile, err)))
			}
		default:
			return fmt.Errorf("informe --verdict-file ou --verdict-json")
		}

		fora, _ := cmd.Flags().GetBool("fora-da-fila")
		op := queue.OpcoesRevisao{Modo: config.ModoDaSessao(dir)}
		op.Ponto, _ = cmd.Flags().GetString("ponto")
		// --head informado, mesmo vazio, nunca cai no fluxo sem commit.
		if cmd.Flags().Changed("head") {
			head, _ := cmd.Flags().GetString("head")
			op.Head = &head
		}
		pontoInformado := cmd.Flags().Changed("ponto")
		switch {
		case fora && !pontoInformado:
			return fmt.Errorf("--fora-da-fila exige --ponto spec|entrega")
		case fora && op.Head == nil:
			return fmt.Errorf("--fora-da-fila exige --head com o SHA completo do commit revisado")
		case pontoInformado && op.Head == nil:
			return fmt.Errorf("--ponto só vale junto com --head")
		}

		registrar := queue.Revisar
		if fora {
			registrar = queue.RegistrarForaDaFila
		}
		em := emissorDoProjeto(dir)
		antes, ini := fotografarFila(em, dir, "")
		res, err := registrar(dir, taskID, raw, op)
		defer func() { emitirVereditoSeGravou(em, dir, ini, antes, taskID, res, err) }()
		if res != nil {
			printRegistro(cmd.OutOrStdout(), taskID, res)
		}
		if err != nil {
			return errors.New(saneado(err.Error()))
		}

		if pr, _ := cmd.Flags().GetInt("pr"); pr > 0 && res.Item != nil {
			// O parecer já foi registrado: falhar aqui só avisa, não desfaz o registro.
			if err := gravarPRDaTask(dir, res.Item.TaskID, pr); err != nil {
				fmt.Fprintf(os.Stderr, "aviso: PR #%d não gravado na task: %s\n", pr, saneado(err.Error()))
			}
		}

		noPR, _ := cmd.Flags().GetBool("no-pr")
		if res.Item != nil && res.Parecer.Veredito == queue.VerdictConforme && !noPR {
			q, loadErr := queue.Load(dir)
			if loadErr == nil {
				if prErr := queue.OpenPR(dir, q, res.Item, os.Stdout); prErr != nil {
					fmt.Fprintf(os.Stderr, "aviso: PR não criado: %s\n", saneado(prErr.Error()))
				}
			}
		}
		return nil
	},
}

var queueMergedCmd = &cobra.Command{
	Use:   "merged <task-id>...",
	Short: "Marca como merged as tasks cujo PR foi mesclado (roda na raiz principal)",
	Long: `Grava o status merged, o número do PR e o instante do merge nas tasks informadas.
Roda na raiz principal, logo depois do merge; várias tasks de um PR no mesmo comando.
Não chama gh nem a rede: confia no número (a reconciliação confirma depois).
approved vira merged; queued, review_pending, completed e done também, com um aviso de estado
local defasado por task. building, running e blocked recusam o lote inteiro sem gravar nada.
merged é terminal. --pr é obrigatório com VCS github e proibido
com VCS nenhum (merge local). Sem --iniciativa, a iniciativa vem do prefixo do task ID.`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		pr, _ := cmd.Flags().GetInt("pr")
		nomeVCS, err := vcs.LeVCS(dir)
		if err != nil {
			return err
		}
		switch {
		case nomeVCS == "nenhum" && cmd.Flags().Changed("pr"):
			return fmt.Errorf("--pr não vale com VCS nenhum: o merge é local, sem PR")
		case nomeVCS != "nenhum" && pr <= 0:
			return fmt.Errorf("--pr <n> é obrigatório com VCS %s: informe o número do PR mesclado", nomeVCS)
		}
		ini, _ := cmd.Flags().GetString("iniciativa")
		if ini == "" {
			if ini, err = queue.IniciativaDaTask(dir, args[0]); err != nil {
				return err
			}
		}
		em := emissorDoProjeto(dir)
		antes, _ := fotografarFila(em, dir, ini)
		n, avisos, err := queue.MarcarMesclada(dir, ini, args, pr, time.Now())
		if err != nil {
			return errors.New(saneado(err.Error()))
		}
		defer func() {
			for _, id := range emitirMudancas(em, dir, ini, antes) {
				if pr > 0 {
					em.Emitir(modulo.EventoPRMesclado, modulo.Dados{Iniciativa: ini, Feature: id, PR: pr})
				}
			}
		}()
		for _, a := range avisos {
			fmt.Fprintf(cmd.ErrOrStderr(), "aviso: %s\n", saneado(a))
		}
		fmt.Fprintf(cmd.OutOrStdout(), "✓ %d task(s) marcada(s) como %s na iniciativa %s\n", n, queue.StatusMerged, ini)
		return nil
	},
}

// gravarPRDaTask grava o número do PR na task, na iniciativa resolvida pelo prefixo do ID.
func gravarPRDaTask(dir, taskID string, pr int) error {
	ini, err := queue.IniciativaDaTask(dir, taskID)
	if err != nil {
		return err
	}
	_, err = queue.GravarPR(dir, ini, []string{taskID}, pr)
	return err
}

// saneado tira controles de terminal de texto que mistura dados de arquivo e de argumento (SEG-01).
func saneado(s string) string { return notify.Sanitize(s, 16<<10, false) }

// printRegistro mostra o que foi gravado: caminho, SHA e veredito.
func printRegistro(out io.Writer, alvo string, res *queue.Registro) {
	if res.Item != nil {
		fmt.Fprintf(out, "✓ Parecer registrado para %s: veredito=%s → status=%s\n",
			saneado(res.Item.TaskID), saneado(res.Parecer.Veredito), saneado(res.Item.Status))
	} else {
		fmt.Fprintf(out, "✓ Parecer registrado fora da fila para %s: veredito=%s\n", saneado(alvo), saneado(res.Parecer.Veredito))
	}
	if res.Arquivo != "" {
		fmt.Fprintf(out, "  sha: %s\n  arquivo: %s\n", saneado(res.Parecer.HeadSHA), saneado(res.Arquivo))
	}
	for _, retirado := range res.Retirados {
		fmt.Fprintf(out, "  conforme do HEAD movido para o histórico: %s\n", saneado(retirado))
	}
	for _, licao := range res.Licoes {
		fmt.Fprintf(out, "  %s\n", saneado(licao))
	}
	for _, proposta := range res.Propostas {
		fmt.Fprintf(out, "  %s\n", saneado(proposta))
	}
	for _, aviso := range res.Avisos {
		fmt.Fprintf(out, "aviso: %s\n", saneado(aviso))
	}
}

var queueListCmd = &cobra.Command{
	Use:   "list",
	Short: "Lista todas as tasks da fila e seus estados atuais",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		asJSON, _ := cmd.Flags().GetBool("json")

		q, err := queue.Load(dir)
		if err != nil {
			return err
		}

		if asJSON {
			data, err := json.MarshalIndent(q, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(data))
			return nil
		}

		if len(q.Items) == 0 {
			fmt.Println("Fila vazia.")
			return nil
		}
		fmt.Printf("Feature: %s | Branch: %s | Spec: %s\n", q.FeatureID, q.Branch, q.SpecStatus)
		for _, it := range q.Items {
			fmt.Printf("  - [%s] %s: %s (tentativas: %d, spec: %s)\n", it.Status, it.TaskID, it.Title, it.Attempts, it.SpecPath)
			if it.Status == queue.StatusBlocked && it.BlockedReason != "" {
				fmt.Printf("      bloqueada: %s\n", it.BlockedReason)
			}
		}
		return nil
	},
}

var queuePanelCmd = &cobra.Command{
	Use:   "panel",
	Short: "Exibe o Painel Executivo do Líder (Camada C)",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		if dir == "" {
			dir = "."
		}
		interactive, _ := cmd.Flags().GetBool("interactive")
		if interactive {
			return RunInteractiveQueue(dir, cmd.OutOrStdout())
		}
		q, err := queue.Load(dir)
		if err != nil {
			return err
		}
		fmt.Print(queue.FormatExecutivePanel(q))
		return nil
	},
}

// RunInteractiveQueue abre a visualização navegável interativa da fila em Alternate Screen Buffer.
func RunInteractiveQueue(dir string, out io.Writer) error {
	if out == nil {
		out = os.Stdout
	}
	q, err := queue.Load(dir)
	if err != nil {
		return err
	}
	if len(q.Items) == 0 {
		fmt.Fprintln(out, "Nenhuma tarefa na fila ativa.")
		return nil
	}

	// Ativa Alternate Screen Buffer para retorno limpo sem poluir o terminal
	fmt.Fprint(out, "\033[?1049h\033[H")
	defer fmt.Fprint(out, "\033[?1049l")

	tui := survey.NewQueueDrilldownTUI(dir, q)
	for {
		taskID, err := tui.SelectTask()
		if err != nil {
			if errors.Is(err, survey.ErrBack) {
				return nil
			}
			return err
		}
		detail, err := tui.InspectTaskDetails(taskID)
		if err != nil {
			return err
		}
		if err := survey.ShowTaskDetail(detail); err != nil {
			if errors.Is(err, survey.ErrBack) {
				continue
			}
			if errors.Is(err, survey.ErrExit) {
				return nil
			}
			return err
		}
	}
}

var queueHandoffCmd = &cobra.Command{
	Use:    "handoff",
	Short:  "[depreciado] Transfere um artefato de forma idempotente entre duas estações",
	PreRun: avisoDepreciado(),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		from, _ := cmd.Flags().GetString("from")
		to, _ := cmd.Flags().GetString("to")
		id, _ := cmd.Flags().GetString("id")
		title, _ := cmd.Flags().GetString("title")
		artifact, _ := cmd.Flags().GetString("artifact")
		input, _ := cmd.Flags().GetString("input")
		output, _ := cmd.Flags().GetString("output")
		idempotencyKey, _ := cmd.Flags().GetString("idempotency-key")

		if from == "" || to == "" || id == "" {
			return fmt.Errorf("flags --from, --to e --id são obrigatórias")
		}

		item, hit, err := queue.Handoff(dir, from, to, id, title, artifact, input, output, idempotencyKey)
		if err != nil {
			return err
		}

		hitMsg := ""
		if hit {
			hitMsg = " (hit idempotente detectado)"
		}
		fmt.Printf("✓ Handoff concluído (%s -> %s): %s [%s]%s\n", from, to, item.ID, item.IdempotencyKey, hitMsg)
		return nil
	},
}

var queueStationsCmd = &cobra.Command{
	Use:    "stations",
	Short:  "[depreciado] Lista o estado e versão das 5 filas de estações",
	PreRun: avisoDepreciado(),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		stations := queue.CanonicalStations()

		fmt.Println("Filas Dedicadas por Estação:")
		for _, st := range stations {
			sq, err := queue.LoadStationQueue(dir, st)
			if err != nil {
				fmt.Printf("  - %s: erro ao carregar (%v)\n", st, err)
				continue
			}
			activeCount := 0
			for _, it := range sq.Items {
				if !queue.Concluida(it.Status) {
					activeCount++
				}
			}
			fmt.Printf("  - [%s] versão: %d | total itens: %d (ativos: %d) | chaves: %d\n",
				st, sq.Version, len(sq.Items), activeCount, len(sq.ProcessedKeys))
		}
		return nil
	},
}

var queueActivityCmd = &cobra.Command{
	Use:     "activity",
	Aliases: []string{"log"},
	Short:   "Registra ou higieniza o histórico de atividades e telemetria",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		sanitize, _ := cmd.Flags().GetBool("sanitize")
		if sanitize {
			count, err := queue.SanitizeOrphanActivities(dir)
			if err != nil {
				return err
			}
			fmt.Printf("✓ %d atividades órfãs reconciliadas para 'success'\n", count)
			return nil
		}

		station, _ := cmd.Flags().GetString("station")
		tool, _ := cmd.Flags().GetString("tool")
		action, _ := cmd.Flags().GetString("action")
		details, _ := cmd.Flags().GetString("details")
		status, _ := cmd.Flags().GetString("status")
		command, _ := cmd.Flags().GetString("command")
		filePath, _ := cmd.Flags().GetString("file-path")
		output, _ := cmd.Flags().GetString("output")
		errMsg, _ := cmd.Flags().GetString("error")
		durationMs, _ := cmd.Flags().GetInt64("duration")

		if station == "" {
			station = queue.StationLider
		}
		if status == "" {
			status = "success"
		}
		if tool == "" {
			return fmt.Errorf("--tool é obrigatório (ex: run_command, read_file, edit_file, gate, git)")
		}

		if command != "" || filePath != "" || output != "" || errMsg != "" || durationMs > 0 {
			item := queue.ActivityItem{
				Station:    station,
				Tool:       tool,
				Action:     action,
				Details:    details,
				Status:     status,
				Command:    command,
				FilePath:   filePath,
				Output:     output,
				Error:      errMsg,
				DurationMs: durationMs,
			}
			if err := queue.RecordActivityDetailed(dir, item); err != nil {
				return err
			}
		} else {
			if err := queue.RecordActivity(dir, station, tool, action, details, status); err != nil {
				return err
			}
		}
		fmt.Printf("✓ Atividade registrada para estação '%s': tool=%s\n", station, tool)
		return nil
	},
}

func init() {
	queueHandoffCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	queueHandoffCmd.Flags().String("from", "", "Estação de origem (ex: lider, pm-architect, planner, builder, governance)")
	queueHandoffCmd.Flags().String("to", "", "Estação de destino (ex: lider, pm-architect, planner, builder, governance)")
	queueHandoffCmd.Flags().String("id", "", "ID do item ou artefato em transição")
	queueHandoffCmd.Flags().String("title", "", "Título descritivo do artefato")
	queueHandoffCmd.Flags().String("artifact", "", "Caminho do arquivo de artefato gerado")
	queueHandoffCmd.Flags().String("input", "", "Descrição do contrato de entrada")
	queueHandoffCmd.Flags().String("output", "", "Descrição do contrato de saída")
	queueHandoffCmd.Flags().String("idempotency-key", "", "Chave de idempotência (opcional; gerada via SHA-256 se omitida)")

	queueStationsCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")

	queueEnqueueCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	queueEnqueueCmd.Flags().String("feature", "", "ID da feature (ex: feat-58)")
	queueEnqueueCmd.Flags().String("base", "", "Branch base do PR da iniciativa (grava base_branch na fila)")
	queueEnqueueCmd.Flags().String("branch", "", "Branch da feature (ex: feat/58-nome)")
	queueEnqueueCmd.Flags().String("task-id", "", "ID da task (opcional; inferido do nome do arquivo se omitido)")
	queueEnqueueCmd.Flags().String("title", "", "Título da task (opcional; inferido do cabeçalho da Spec se omitido)")
	queueEnqueueCmd.Flags().String("task", "", "Caminho para o arquivo de Spec da task")
	queueEnqueueCmd.Flags().String("spec", "", "Alias para --task (caminho da Spec)")
	queueEnqueueCmd.Flags().String("rules", "", "Lista de rules/IDs separados por vírgula")

	queueNextCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	queueNextCmd.Flags().Bool("json", false, "Exibir saída em formato JSON")
	queueNextCmd.Flags().Bool("batch", false, "Retorna a lista de tasks prontas para paralelizar (DAG)")
	queueNextCmd.Flags().Bool("local", false, "Em modo pipeline, constrói nesta sessão (por sua conta); o padrão é deixar o Builder construir")

	queueOpcoesCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	queueOpcoesCmd.Flags().Bool("json", false, "Exibir saída em formato JSON")

	queueCompleteCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	queueCompleteCmd.Flags().String("ampliacao-tipo", "", "Declara ampliação de escopo (ex.: comando_novo); a esteira para e chama o dono")
	queueCompleteCmd.Flags().String("ampliacao-evidencia", "", "Evidência da ampliação declarada (até 300 bytes)")
	queueCompleteCmd.Flags().Bool("precisa-do-dono", false, "Declara que a task precisa do dono; a esteira para")
	queueCompleteCmd.Flags().Bool("local", false, "Em modo pipeline, conclui nesta sessão (por sua conta)")

	queueReviewCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	queueReviewCmd.Flags().String("verdict-file", "", "Caminho para arquivo JSON com o parecer da Camada B")
	queueReviewCmd.Flags().String("verdict-json", "", "String JSON com o parecer da Camada B")
	queueReviewCmd.Flags().Bool("fora-da-fila", false, "Registra o parecer de spec ou entrega que não está na fila (exige --ponto e --head)")
	queueReviewCmd.Flags().String("ponto", "", "Ponto revisado: spec ou entrega (com --head; na fila o padrão é entrega)")
	queueReviewCmd.Flags().String("head", "", "SHA completo do commit revisado (o HEAD de --dir); grava o parecer em verdicts/")
	queueReviewCmd.Flags().Bool("no-pr", false, "Pular criação automática de PR após veredito conforme")
	queueReviewCmd.Flags().Int("pr", 0, "Número do PR da task (opcional); gravado no item da fila")

	queueReconcileCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD (a raiz principal)")
	queueReconcileCmd.Flags().Bool("dry-run", false, "Lista o que seria promovido a merged sem gravar a fila")
	queueReconcileCmd.Flags().Bool("verbose", false, "Lista uma a uma as tasks concluídas sem PR candidato")

	queueMergedCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD (a raiz principal)")
	queueMergedCmd.Flags().Int("pr", 0, "Número do PR mesclado (obrigatório com VCS github; proibido com nenhum)")

	queueListCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	queueListCmd.Flags().Bool("json", false, "Exibir saída em formato JSON")

	queuePanelCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	queuePanelCmd.Flags().BoolP("interactive", "i", false, "Abre a visualização rolável interativa com drill-down de detalhes")

	queueCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	queueCmd.Flags().BoolP("interactive", "i", false, "Abre a visualização rolável interativa com drill-down de detalhes")

	queueActivityCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	queueActivityCmd.Flags().String("station", "lider", "Estação responsável (lider, pm-architect, planner, builder, governance)")
	queueActivityCmd.Flags().String("tool", "", "Nome da ferramenta executada (run_command, read_file, edit_file, gate, git, etc)")
	queueActivityCmd.Flags().String("action", "", "Argumento, comando ou arquivo operado")
	queueActivityCmd.Flags().String("details", "", "Descrição resumida da intenção da operação")
	queueActivityCmd.Flags().String("status", "success", "Status da execução: running, success, error")
	queueActivityCmd.Flags().Bool("sanitize", false, "Reconcilia e encerra atividades órfãs pendentes em 'running'")
	queueActivityCmd.Flags().String("command", "", "Comando completo executado")
	queueActivityCmd.Flags().String("file-path", "", "Caminho do arquivo afetado")
	queueActivityCmd.Flags().String("output", "", "Saída de texto capturada")
	queueActivityCmd.Flags().String("error", "", "Mensagem de erro capturada")
	queueActivityCmd.Flags().Int64("duration", 0, "Duração da execução em milissegundos")

	queueCmd.AddCommand(queueEnqueueCmd)
	queueCmd.AddCommand(queueNextCmd)
	queueCmd.AddCommand(queueOpcoesCmd)
	queueCmd.AddCommand(queueCompleteCmd)
	queueCmd.AddCommand(queueReviewCmd)
	queueCmd.AddCommand(queueMergedCmd)
	queueCmd.AddCommand(queueReconcileCmd)
	queueCmd.AddCommand(queueListCmd)
	queueCmd.AddCommand(queuePanelCmd)
	queueCmd.AddCommand(queueHandoffCmd)
	queueCmd.AddCommand(queueStationsCmd)
	queueCmd.AddCommand(queueActivityCmd)
}

// pipelineModeGuard impede que a sessão Discovery construa: com .forge/config/forge.json (modo
// pipeline), `queue next` e `queue complete` só valem sob um worker (FORGE_WORKER, definido pelo
// runner) ou com --local, o uso consciente de quem quer construir na própria sessão.
func pipelineModeGuard(cmd *cobra.Command, dir string) error {
	if local, _ := cmd.Flags().GetBool("local"); local {
		return nil
	}
	if os.Getenv("FORGE_WORKER") != "" {
		return nil
	}
	// Com forge.json (válido ou não) o projeto está em modo pipeline: um arquivo quebrado por edição
	// do agente não pode destravar a guarda. Só o arquivo ausente deixa tudo como na 4.0.
	_, found, err := config.LoadForgeConfig(dir)
	if !found && err == nil {
		return nil
	}
	hint := ""
	if err != nil {
		hint = " (atenção: .forge/config/forge.json está inválido: " + firstLineOf(err.Error()) + ")"
	}
	return fmt.Errorf("modo pipeline: o Builder constrói nas outras sessões; use forge dispatch <iniciativa> (ou --local para construir nesta sessão por sua conta)%s", hint)
}

func firstLineOf(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// queueCardRunner permite injetar o Runner nos testes (TST-04); nil usa o gh real.
var queueCardRunner vcs.Runner

var queueCardCmd = &cobra.Command{
	Use:   "card",
	Short: "Vincula a spec a um card: cria/reaproveita a issue (GitHub) ou registra o retorno do MCP",
	Long: `Vincula a spec da feature ao card do gestor, gravando card-evidence.json na iniciativa.
Sem --provider/--id/--url, resolve o gestor: desligado não faz nada, em silêncio; github cria ou
reaproveita a issue. Com os três, registra o card criado por um MCP (https obrigatório).
Falha externa vira aviso e sai com código 0. --dry-run não chama o gh nem grava.
Para renovar a evidência, apague o card-evidence.json da iniciativa e rode de novo.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		if dir == "" {
			dir = "."
		}
		o := pipeline.OpcoesConcepcao{Dir: dir, Run: queueCardRunner}
		o.Feature, _ = cmd.Flags().GetString("feature")
		o.Provider, _ = cmd.Flags().GetString("provider")
		o.ID, _ = cmd.Flags().GetString("id")
		o.URL, _ = cmd.Flags().GetString("url")
		o.DryRun, _ = cmd.Flags().GetBool("dry-run")
		res, err := pipeline.Concepcao(o)
		if err != nil {
			return fmt.Errorf("%s", pipeline.Higieniza(err.Error()))
		}
		out := cmd.OutOrStdout()
		if res.Aviso != "" {
			fmt.Fprintf(out, "aviso: %s\n", pipeline.Higieniza(res.Aviso))
		}
		switch {
		case res.Modo == "" || res.Modo == config.GestorDesligado:
		case res.Evidencia.ID != "":
			fmt.Fprintf(out, "card %s: %s (%s)\n", pipeline.Higieniza(res.Evidencia.ID), pipeline.Higieniza(res.Evidencia.URL), pipeline.Higieniza(res.Evidencia.Feature))
		case res.Motivo != "":
			fmt.Fprintln(out, pipeline.Higieniza(res.Motivo))
		}
		return nil
	},
}

func init() {
	queueCardCmd.Flags().String("feature", "", "ID da feature (nome do arquivo da spec sem .md)")
	queueCardCmd.Flags().String("provider", "", "Provider do MCP (de pm_mcp.supported)")
	queueCardCmd.Flags().String("id", "", "ID do card criado pelo MCP")
	queueCardCmd.Flags().String("url", "", "URL https do card criado pelo MCP")
	queueCardCmd.Flags().Bool("dry-run", false, "Mostra o que faria, sem chamar o gh nem gravar")
	queueCmd.AddCommand(queueCardCmd)
}
