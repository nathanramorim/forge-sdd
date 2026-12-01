package queue

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/layout"
)

// Registro do parecer em disco (fix-106-40). A barreira de PR lê sdd/discovery/*/verdicts/*.json;
// verdicts/historico/ guarda o que deixou de valer e o guard não lê.
const (
	pastaVereditos = "verdicts"
	pastaHistorico = "historico"
)

var (
	alvoRe     = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{0,79}$`)
	foraDoNome = regexp.MustCompile(`[^a-z0-9-]+`)
	// estadoDoForge são os caminhos que podem ter mudança sem commit na hora do registro. As lições
	// gravadas pelo próprio registro (fix-106-41a) ficam na cópia de trabalho até o release (ADR-0023);
	// o índice de skills recebe a proposta do fim da onda (feat-106-41b).
	estadoDoForge = regexp.MustCompile(`^sdd/(discovery/[^/]+/(queue\.json|state/.+)|\.queue/queue\.json|\.metrics/.+|memory/(lessons\.md|licoes/[^/]+\.md)|skills/index\.md)$`)
)

// OpcoesRevisao são as flags de `queue review`. Head nil é o fluxo sem --head.
type OpcoesRevisao struct {
	Head  *string
	Ponto string
	Modo  string
}

// Registro é o que um registro de parecer provocou.
type Registro struct {
	Item      *QueueItem // task atualizada; nil fora da fila
	Parecer   Verdict    // parecer como foi gravado em verdicts/ (ou na fila, sem --head)
	Arquivo   string     // arquivo de verdicts/; vazio sem --head
	Retirados []string   // conforme do HEAD levados ao histórico por um negativo
	Avisos    []string
	Licoes    []string // "lição gravada: ..." dos achados repetidos em outra feature (fix-106-41a)
	Propostas []string // "skill proposta: ..." do fim da onda (feat-106-41b)
}

// GravarParecerDoJob grava a cópia do parecer de um job do pipeline em
// <iniciativa>/verdicts/<job>.json, substituindo a do mesmo job. É uma única escrita atômica,
// sem leitura antes: não usa a trava, que só poderia fazer uma violação do pipeline se perder.
func GravarParecerDoJob(initiativeDir, jobID string, v Verdict) error {
	return WriteJSONAtomic(filepath.Join(initiativeDir, pastaVereditos, jobID+".json"), v, 0o644)
}

// RegistrarForaDaFila grava o parecer de uma spec ou entrega que não está na fila. Cria só o
// arquivo em verdicts/ (e, num negativo, move os conforme do HEAD): não toca fila, job, status,
// card nem o VCS. Com erro depois da gravação, devolve o Registro junto.
func RegistrarForaDaFila(dir, alvo string, verdictJSON []byte, op OpcoesRevisao) (*Registro, error) {
	if !alvoRe.MatchString(alvo) || strings.Contains(alvo, "..") {
		return nil, fmt.Errorf("alvo %q inválido: use de 1 a 80 caracteres entre a-z, 0-9, ponto e hífen, sem \"..\"", alvo)
	}
	if err := validarPonto(op.Ponto); err != nil {
		return nil, err
	}
	liberar, err := travarFila(dir)
	if err != nil {
		v, _ := harness.DecodeParecerSchema(verdictJSON) // só para dizer o risco de um negativo
		return nil, avisarNegativoNaoGravado(v, err)
	}
	defer liberar()
	id, base, err := iniciativaDoRegistro(dir)
	if err != nil {
		return nil, err
	}
	head, v, err := conferirRevisao(dir, verdictJSON, op.Head)
	if err != nil {
		return nil, err
	}
	if v, err = carimbar(v, head, op.Ponto, op.Modo, alvo); err != nil {
		return nil, err
	}
	nome := fmt.Sprintf("fora-da-fila-%s-%s-%s", v.Ponto, alvo, head[:12])
	if err := conferirDestino(base, nome); err != nil {
		return nil, err
	}
	if err := recusarAlvoNaFila(dir, id, alvo); err != nil {
		return nil, err
	}
	if v.Veredito == VerdictConforme {
		if err := consultarViolacoes(dir, head, nil); err != nil {
			return nil, err
		}
	}
	res := &Registro{}
	preencherCandidato(dir, v.Feature, &v, res)
	arquivo, _, err := publicarParecer(base, nome, v)
	if err != nil {
		return nil, avisarNegativoNaoGravado(v, err)
	}
	res.Parecer, res.Arquivo = v, arquivo
	registrarLicoes(dir, v.Feature, arquivo, v, res)
	if v.Veredito != VerdictConforme {
		res.Retirados, err = retirarConformes(dir, func() (string, error) { return head, nil })
	}
	return res, err
}

// Revisar registra o parecer de uma task da fila. A ordem das escritas faz a falha ser segura:
// histórico do vigente, verdicts/ (com --head), fila ou estado e, num negativo, a retirada dos
// conforme do HEAD. Toda recusa acontece antes da primeira escrita.
func Revisar(dir, taskID string, verdictJSON []byte, op OpcoesRevisao) (*Registro, error) {
	v, err := harness.DecodeParecer(verdictJSON)
	if err != nil {
		return nil, fmt.Errorf("parecer da task %s: %w", taskID, err)
	}
	// Da leitura da fila à retirada dos conforme, nenhum outro escritor entra.
	liberar, err := travarFila(dir)
	if err != nil {
		return nil, avisarNegativoNaoGravado(v, err)
	}
	defer liberar()
	res := &Registro{}
	var head, base, ponto string
	comHead := op.Head != nil
	if comHead {
		if _, base, err = iniciativaDoRegistro(dir); err != nil {
			return nil, err
		}
		if head, v, err = conferirRevisao(dir, verdictJSON, op.Head); err != nil {
			return nil, err
		}
		if ponto = op.Ponto; ponto == "" {
			ponto = harness.PontoEntrega
		}
		if err := validarPonto(ponto); err != nil {
			return nil, err
		}
	} else if v.HeadSHA != "" {
		// Um SHA vindo do JSON trocaria uma violação sem SHA por uma que não barra.
		v.HeadSHA = ""
		res.Avisos = append(res.Avisos, "o head_sha do JSON foi descartado: sem --head o registro não tem commit")
	}

	q, err := Load(dir)
	if err != nil {
		return nil, err
	}
	i := -1
	for n := range q.Items {
		if q.Items[n].TaskID == taskID || strings.HasPrefix(q.Items[n].TaskID, taskID+"-") {
			i = n
			break
		}
	}
	if i < 0 {
		return nil, fmt.Errorf("task %q não encontrada na fila. Para o que não vai à construção (spec ou entrega avulsa), registre com "+
			"forge queue review %s --fora-da-fila --ponto spec|entrega --head <sha> --verdict-file <arquivo>; "+
			"para o que vai à construção, enfileire antes com forge queue enqueue --task <spec>", taskID, taskID)
	}
	item := &q.Items[i]
	anterior, propria, err := vigenteDaTask(dir, item.TaskID, i)
	if err != nil {
		return nil, err
	}
	semSHA := anterior != nil && anterior.parecer.Veredito == VerdictViolacao && anterior.parecer.HeadSHA == ""
	emRevisao := item.Status == StatusReviewPending
	if semSHA && !emRevisao && v.Veredito != VerdictViolacao {
		return nil, fmt.Errorf("task %q tem violacao sem head_sha vigente e não está em %s (status %q): só entra nova violacao. "+
			"Para registrar %s, faça o retrabalho e passe por forge queue next e forge queue complete", item.TaskID, StatusReviewPending, item.Status, v.Veredito)
	}

	apelido := nomeSeguro(item.TaskID)
	var nome string
	if comHead {
		if v, err = carimbar(v, head, ponto, op.Modo, taskID); err != nil {
			return nil, err
		}
		nome = fmt.Sprintf("fila-%s-%s-%s", ponto, apelido, head[:12])
		if err := conferirDestino(base, nome); err != nil {
			return nil, err
		}
		if err := conferirDestinoDaFila(dir, item.TaskID); err != nil {
			return nil, err
		}
		if v.Veredito == VerdictConforme {
			if !emRevisao {
				propria = nil
			}
			if err := consultarViolacoes(dir, head, propria); err != nil {
				return nil, err
			}
		}
	}
	preencherCandidato(dir, featureDoRegistro(v, item.TaskID), &v, res)
	res.Parecer = v
	negativo := v.Veredito != VerdictConforme
	lerHead := func() (string, error) {
		if comHead {
			return head, nil
		}
		return headDoRepo(dir)
	}

	if anterior != nil {
		if err := copiarParaHistorico(dir, apelido, anterior); err != nil {
			return nil, avisarNegativoNaoGravado(v, fmt.Errorf("o parecer vigente não foi substituído: a cópia para o histórico falhou: %w", err))
		}
	}
	criado := false
	if comHead {
		if res.Arquivo, criado, err = publicarParecer(base, nome, v); err != nil {
			return nil, avisarNegativoNaoGravado(v, err)
		}
	}

	gravado := v
	if semSHA && !emRevisao {
		gravado.HeadSHA = "" // trocar de parecer não tira a barreira
	}
	item.GovernanceVerdict = &gravado
	// merged é terminal (fix-104-20): o parecer é gravado, mas o status da task não regride.
	if item.Status != StatusMerged {
		switch v.Veredito {
		case VerdictConforme:
			item.Status = StatusApproved
		case VerdictViolacao:
			item.Status = StatusChangesRequested
		case VerdictDuvida:
			item.Status = StatusReviewPending
		}
	}
	if err := saveItem(dir, q, i); err != nil {
		switch {
		case !negativo && criado:
			if rm := os.Remove(res.Arquivo); rm != nil {
				err = errors.Join(err, fmt.Errorf("o guard ainda pode aceitar %s: apague o arquivo: %w", res.Arquivo, rm))
			}
		case negativo && comHead:
			// O negativo já está em verdicts/: a retirada só aperta a barreira.
			_, retirada := retirarConformes(dir, lerHead)
			err = errors.Join(fmt.Errorf("a fila não foi atualizada (o parecer está em %s): %w", res.Arquivo, err), retirada)
		default:
			err = avisarNegativoNaoGravado(v, err)
		}
		return nil, err
	}
	copia := *item
	res.Item = &copia
	registrarLicoes(dir, featureDoRegistro(v, item.TaskID), res.Arquivo, v, res)
	fimDeOnda(dir, q, res)
	if negativo {
		res.Retirados, err = retirarConformes(dir, lerHead)
		return res, err
	}
	if !comHead {
		res.Avisos = append(res.Avisos, "sem --head, a barreira de PR não vê este registro: para gh pr ready e gh pr merge, registre com --head <sha>")
	}
	return res, nil
}

func avisarNegativoNaoGravado(v Verdict, err error) error {
	if v.Veredito == VerdictConforme {
		return err
	}
	return fmt.Errorf("o parecer negativo não foi registrado e nada foi retirado; o guard ainda pode aceitar um conforme deste HEAD: %w", err)
}

func validarPonto(ponto string) error {
	if ponto != harness.PontoSpec && ponto != harness.PontoEntrega {
		return fmt.Errorf("ponto inválido %q: use --ponto %s ou %s", ponto, harness.PontoSpec, harness.PontoEntrega)
	}
	return nil
}

// iniciativaDoRegistro devolve a iniciativa dona do verdicts/; nunca cria a pasta dela.
func iniciativaDoRegistro(dir string) (id, base string, err error) {
	id, base, err = layout.ResolveInitiative(dir)
	if err != nil {
		return "", "", err
	}
	if id == "" {
		return "", "", errors.New("não há iniciativa dona do verdicts/: use --iniciativa <id> ou a branch da iniciativa " +
			"(para o guard ver o parecer de uma task, ela precisa estar na fila dessa iniciativa)")
	}
	return id, base, refuseSymlink(base)
}

func headDoRepo(dir string) (string, error) {
	out, err := layout.Git(dir, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", fmt.Errorf("não foi possível ler o HEAD de %s (--dir): %w", dir, err)
	}
	return normalizarSHA(out), nil
}

// conferirRevisao aplica as recusas de HEAD, árvore e contrato de quem registra com --head.
func conferirRevisao(dir string, verdictJSON []byte, informado *string) (string, Verdict, error) {
	var nada Verdict
	if informado == nil || normalizarSHA(*informado) == "" {
		return "", nada, errors.New("--head é obrigatório: informe o SHA completo do commit revisado")
	}
	head, err := headDoRepo(dir)
	if err != nil {
		return "", nada, err
	}
	if normalizarSHA(*informado) != head {
		return "", nada, fmt.Errorf("--head %q diferente do HEAD atual %s: informe o SHA completo do commit revisado", *informado, head)
	}
	if err := conferirArvore(dir); err != nil {
		return "", nada, err
	}
	if _, err := harness.LerObjeto(verdictJSON); err != nil {
		return "", nada, fmt.Errorf("parecer fora do contrato: %w", err)
	}
	v, err := harness.DecodeParecer(verdictJSON)
	if err != nil {
		return "", nada, err
	}
	if err := harness.ValidarGravacao(v); err != nil {
		return "", nada, fmt.Errorf("parecer fora do contrato: %w", err)
	}
	if v.HeadSHA != "" && normalizarSHA(v.HeadSHA) != head {
		return "", nada, fmt.Errorf("o head_sha do JSON (%q) não é o HEAD atual %s: parecer de outro commit não é reaproveitado", v.HeadSHA, head)
	}
	return head, v, nil
}

// conferirArvore recusa arquivo rastreado com mudança sem commit, salvo o estado do próprio Forge.
func conferirArvore(dir string) error {
	prefixo, err := layout.Git(dir, "rev-parse", "--show-prefix")
	if err != nil {
		return fmt.Errorf("não foi possível conferir a árvore de %s: %w", dir, err)
	}
	prefixo = strings.TrimRight(prefixo, "\r\n")
	out, err := layout.Git(dir, "--no-optional-locks", "status", "--porcelain=v1", "-z",
		"--untracked-files=no", "--no-renames", "--ignore-submodules=none")
	if err != nil {
		return fmt.Errorf("não foi possível conferir a árvore de %s: %w", dir, err)
	}
	for _, linha := range strings.Split(out, "\x00") {
		if len(linha) < 4 {
			continue
		}
		caminho := linha[3:]
		if rel, dentro := strings.CutPrefix(caminho, prefixo); dentro && estadoDoForge.MatchString(rel) {
			continue
		}
		return fmt.Errorf("há arquivo rastreado com mudança sem commit (%s): faça o commit e revise o commit novo", caminho)
	}
	return nil
}

// carimbar preenche a proveniência; ponto, modo e feature vindos do JSON são descartados.
func carimbar(v Verdict, head, ponto, modo, feature string) (Verdict, error) {
	v.Modo = ""
	return v.ComProveniencia(head, ponto, modo, feature)
}

// conferirDestino recusa link simbólico na iniciativa, em verdicts/, no histórico e nos arquivos
// que o registro poderia criar (SEG-02).
func conferirDestino(base, nome string) error {
	vdir := filepath.Join(base, pastaVereditos)
	for _, p := range []string{base, vdir, filepath.Join(vdir, pastaHistorico)} {
		if err := refuseSymlink(p); err != nil {
			return err
		}
	}
	entradas, err := os.ReadDir(vdir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("falha ao ler %s: %w", vdir, err)
	}
	for _, e := range entradas {
		resto, ok := strings.CutPrefix(e.Name(), nome)
		if ok && (resto == ".json" || strings.HasPrefix(resto, "-")) && e.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("%s é link simbólico: recusado", filepath.Join(vdir, e.Name()))
		}
	}
	return nil
}

// conferirDestinoDaFila recusa link simbólico no queue.json e no estado da task.
func conferirDestinoDaFila(dir, taskID string) error {
	fila := QueueFilePath(dir)
	caminhos := []string{fila}
	if id := initiativeOfQueuePath(dir, fila); id != "" {
		if estado, err := StatePath(dir, id, taskID); err == nil {
			caminhos = append(caminhos, filepath.Dir(estado), estado)
		}
	}
	for _, p := range caminhos {
		if err := refuseSymlink(p); err != nil {
			return err
		}
	}
	return nil
}

// criarPasta cria, um nível por vez, as subpastas de base (que precisa existir), recusando link.
func criarPasta(base string, partes ...string) (string, error) {
	p := base
	if err := refuseSymlink(p); err != nil {
		return "", err
	}
	for _, parte := range partes {
		p = filepath.Join(p, parte)
		if err := refuseSymlink(p); err != nil {
			return "", err
		}
		if err := os.Mkdir(p, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
			return "", fmt.Errorf("falha ao criar %s: %w", p, err)
		}
		if fi, err := os.Lstat(p); err != nil || !fi.IsDir() {
			return "", fmt.Errorf("%s não é uma pasta", p)
		}
	}
	return p, nil
}

// arquivoIdentico devolve o .json regular de pasta com exatamente esse conteúdo, ou vazio.
func arquivoIdentico(pasta string, data []byte) (string, error) {
	arquivos, err := listarJSON(pasta)
	if err != nil {
		return "", err
	}
	for _, p := range arquivos {
		if fi, err := os.Lstat(p); err != nil || !fi.Mode().IsRegular() || fi.Size() != int64(len(data)) {
			continue
		}
		if atual, err := os.ReadFile(p); err == nil && bytes.Equal(atual, data) {
			return p, nil
		}
	}
	return "", nil
}

// publicarEm cria em pasta um arquivo com data, salvo se já houver um idêntico.
func publicarEm(pasta, nome string, data []byte) (caminho string, criado bool, err error) {
	igual, err := arquivoIdentico(pasta, data)
	if err != nil || igual != "" {
		return igual, false, err
	}
	caminho, err = publicarExclusivo(pasta, nome, data)
	return caminho, err == nil, err
}

func publicarParecer(base, nome string, v Verdict) (string, bool, error) {
	data, err := serializar(v)
	if err != nil {
		return "", false, err
	}
	vdir, err := criarPasta(base, pastaVereditos)
	if err != nil {
		return "", false, err
	}
	return publicarEm(vdir, nome, data)
}

// copiarParaHistorico guarda o vigente, como estava gravado, antes de ele ser substituído.
func copiarParaHistorico(dir, apelido string, anterior *vigente) error {
	fila := QueueFilePath(dir)
	base, partes := filepath.Dir(fila), []string{pastaHistorico}
	if initiativeOfQueuePath(dir, fila) != "" {
		partes = []string{pastaVereditos, pastaHistorico}
	}
	pasta, err := criarPasta(base, partes...)
	if err != nil {
		return err
	}
	var b bytes.Buffer
	if err := json.Indent(&b, anterior.bruto, "", "  "); err != nil {
		return err
	}
	b.WriteByte('\n')
	sha := "sem-sha"
	if s := anterior.parecer.HeadSHA; s != "" {
		sha = s[:min(len(s), 12)]
	}
	_, _, err = publicarEm(pasta, fmt.Sprintf("substituido-%s-%s", apelido, sha), b.Bytes())
	return err
}

// nomeSeguro reduz um id de task (dado não confiável) a um pedaço de nome de arquivo (SEG-01).
func nomeSeguro(id string) string {
	s := strings.Trim(foraDoNome.ReplaceAllString(strings.ToLower(id), "-"), "-")
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}

// retirarConformes leva ao histórico os conforme do HEAD que estão em verdicts/ de qualquer
// iniciativa. O HEAD só é lido se houver algum conforme com head_sha válido. Move o que puder e
// termina com erro dizendo o que o guard ainda pode aceitar.
func retirarConformes(dir string, lerHead func() (string, error)) ([]string, error) {
	type candidato struct {
		iniciativa, arquivo string
		parecer             harness.ParecerMinimo
	}
	var candidatos []candidato
	var restam, retirados []string
	iniciativas, err := pastasDeIniciativa(dir)
	if err != nil {
		restam = append(restam, err.Error())
	}
	for _, ini := range iniciativas {
		arquivos, err := listarJSON(filepath.Join(ini, pastaVereditos))
		if err != nil {
			restam = append(restam, err.Error())
		}
		for _, arq := range arquivos {
			p, err := lerParecerGravado(arq)
			if err != nil {
				restam = append(restam, err.Error())
				continue
			}
			if p.Veredito == VerdictConforme && p.HeadSHA != "" {
				candidatos = append(candidatos, candidato{ini, arq, p})
			}
		}
	}
	if len(candidatos) > 0 {
		head, err := lerHead()
		for _, c := range candidatos {
			if err != nil {
				restam = append(restam, fmt.Sprintf("%s (HEAD ilegível: %v)", c.arquivo, err))
				continue
			}
			if !c.parecer.DoCommit(head) {
				continue
			}
			historico, erro := criarPasta(c.iniciativa, pastaVereditos, pastaHistorico)
			if erro == nil {
				erro = moverSemSobrescrever(c.arquivo, historico)
			}
			if erro != nil {
				restam = append(restam, fmt.Sprintf("%s (não foi movido: %v)", c.arquivo, erro))
				continue
			}
			retirados = append(retirados, c.arquivo)
		}
	}
	if len(restam) > 0 {
		return retirados, fmt.Errorf("o parecer negativo ficou registrado, mas o guard ainda pode aceitar um conforme deste HEAD; "+
			"resolva e repita o comando para completar a retirada: %s", strings.Join(restam, "; "))
	}
	return retirados, nil
}
