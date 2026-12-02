package pipeline

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/atomico"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/notify"
)

// Delegações do orquestrador: o chat grava aqui o que delegou, para sobreviver ao /compact e a
// reabrir o chat (feat-126-02). O arquivo guarda dados, nunca instrução: nenhum campo é executado e
// o relatório bruto do subagente nunca entra (FLX-08, SEG-01).

const (
	delegacoesSchema    = 1
	maxResumoDelegacao  = 300
	maxWorktreeDeleg    = 300
	maxDelegacoes       = 100
	maxBytesDelegacoes  = 1 << 20
	maxTentativasEstado = 10
	leaseDelegacoes     = 30 * time.Second
	esperaTravaDeleg    = 5 * time.Second
)

// Estados de uma delegação, resultados de uma tentativa e fechos.
const (
	DelegacaoAberta  = "aberta"
	DelegacaoFechada = "fechada"

	ResultadoConforme = "conforme"
	ResultadoPendente = "pendencia"
	ResultadoFalha    = "falha"

	FechoEntregue  = "entregue"
	FechoCancelada = "cancelada"
	FechoEscalada  = "escalada"
)

// ErrEscalarAoDono marca o teto de tentativas ou a reentrega sem fato novo: o orquestrador para e
// leva o caso ao dono em menu.
var ErrEscalarAoDono = errors.New("escale ao dono em menu")

// ErrDelegacaoInvalida marca entrada ou estado recusado.
var ErrDelegacaoInvalida = errors.New("delegação inválida")

var (
	idDelegacaoRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	hashDelegacaoRe = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
	segredoRe       = regexp.MustCompile(`(?is)(-----BEGIN [A-Z ]*KEY-----.*?(?:-----END [A-Z ]*KEY-----|$)` +
		`|gh[pousr]_\s*[A-Za-z0-9]{16,}|github_pat_[A-Za-z0-9_]{16,}` +
		`|\bsk[-_][A-Za-z0-9_-]{6,}` +
		`|xox[abprs]-[A-Za-z0-9-]{8,}` +
		`|A[KS]IA[\s_-]*(?:[0-9A-Z][\s_-]*){16}` +
		`|bearer\s+[A-Za-z0-9._~+/=-]{8,}` +
		`|eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]+` +
		`|[a-z0-9_-]*(?:token|secret|password|senha|api[_-]?key|access[_-]?key|private[_-]?key)[a-z0-9_-]*\s*[=:]\s*\S+)`)

	portoesDelegacao    = map[string]bool{"verificar-spec": true, "verificar-entrega": true, "dry-run": true, "nenhum": true}
	resultadosDelegacao = map[string]bool{ResultadoConforme: true, ResultadoPendente: true, ResultadoFalha: true}
	fechosDelegacao     = map[string]bool{FechoEntregue: true, FechoCancelada: true, FechoEscalada: true}

	// agoraDelegacoes é a costura do relógio nos testes.
	agoraDelegacoes = time.Now
)

// Delegacao é uma delegação do orquestrador a um subagente.
type Delegacao struct {
	ID              string    `json:"id"`
	Papel           string    `json:"papel"`
	Rota            string    `json:"rota"`
	Worktree        string    `json:"worktree"`
	Estado          string    `json:"estado"`
	Tentativas      int       `json:"tentativas"`
	UltimoPortao    string    `json:"ultimo_portao,omitempty"`
	UltimoResultado string    `json:"ultimo_resultado,omitempty"`
	Resumo          string    `json:"resumo,omitempty"`
	HashAchado      string    `json:"hash_achado,omitempty"`
	HashDiff        string    `json:"hash_diff,omitempty"`
	Fecho           string    `json:"fecho,omitempty"`
	Aberta          time.Time `json:"aberta_em"`
	Atualizada      time.Time `json:"atualizada_em"`
}

// EstadoDelegacoes é o conteúdo de .forge/runtime/orquestrador/<iniciativa>.json.
type EstadoDelegacoes struct {
	Schema     int         `json:"schema"`
	Iniciativa string      `json:"iniciativa"`
	Delegacoes []Delegacao `json:"delegacoes"`
}

// ParamsAbrirDelegacao descreve a abertura. O papel vem da tabela de rotas, nunca do chamador.
type ParamsAbrirDelegacao struct {
	Iniciativa string
	ID         string
	Rota       string // intenção da tabela de roteamento
	Worktree   string
	Resumo     string
	DryRun     bool
}

// ParamsTentativa descreve uma tentativa registrada.
type ParamsTentativa struct {
	Iniciativa string
	ID         string
	Portao     string
	Resultado  string
	Achado     string // texto do achado: só o hash é guardado
	Diff       string // hash do diff entregue (head_sha)
	Resumo     string
	DryRun     bool
}

// LimparTextoDelegacao saneia texto de usuário ou de agente antes de gravar ou imprimir: sem ANSI,
// controles C0/C1, bidi, U+061C, U+2028/2029 e zero-width, sem credencial reconhecível (remoção
// best-effort: não promete pegar toda credencial) e com no máximo max caracteres (runas), sem espaço
// nas pontas. É idempotente: Limpar(Limpar(x)) == Limpar(x).
func LimparTextoDelegacao(s string, max int) string {
	for i := 0; i < 4; i++ {
		t := limparUmaVez(s, max)
		if t == s {
			return t
		}
		s = t
	}
	return s
}

func limparUmaVez(s string, max int) string {
	s = notify.Sanitize(s, len(s), false)
	s = segredoRe.ReplaceAllString(s, "[segredo removido]")
	s = strings.Map(func(r rune) rune {
		switch r {
		case 0x061c, 0x2028, 0x2029, 0x200b, 0x200c, 0x200d, 0xfeff:
			return ' '
		}
		return r
	}, s)
	if r := []rune(s); len(r) > max {
		s = string(r[:max])
	}
	return strings.TrimSpace(strings.ToValidUTF8(s, ""))
}

// dirOrquestrador devolve a pasta do estado; nenhum componente existente do caminho pode ser link (SEG-02).
func dirOrquestrador(dir string) (string, error) {
	caminho := dir
	for _, parte := range []string{".forge", "runtime", "orquestrador", "locks"} {
		caminho = filepath.Join(caminho, parte)
		fi, err := os.Lstat(caminho)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", fmt.Errorf("delegações: %w", err)
		}
		if fi.Mode()&os.ModeSymlink != 0 || !fi.IsDir() {
			return "", fmt.Errorf("%w: %s não é diretório comum", ErrDelegacaoInvalida, caminho)
		}
	}
	return filepath.Join(layout.ForgeRuntime(dir), "orquestrador"), nil
}

func arquivoDelegacoes(dir, iniciativa string) (string, error) {
	if !layout.ValidInitiative(iniciativa) || len(iniciativa) > 100 {
		return "", fmt.Errorf("%w: iniciativa %q", ErrDelegacaoInvalida, iniciativa)
	}
	base, err := dirOrquestrador(dir)
	if err != nil {
		return "", err
	}
	return filepath.Join(base, iniciativa+".json"), nil
}

func validarIDDelegacao(id string) error {
	if !idDelegacaoRe.MatchString(id) {
		return fmt.Errorf("%w: id %q (use minúsculas, dígitos e hífen, até 64 caracteres)", ErrDelegacaoInvalida, id)
	}
	return nil
}

func validarWorktree(w string) error {
	// Recusa só o componente "..": nomes como "a..b" são legítimos.
	for _, c := range strings.FieldsFunc(w, func(r rune) bool { return r == '/' || r == '\\' }) {
		if c == ".." {
			return fmt.Errorf("%w: worktree com componente \"..\"", ErrDelegacaoInvalida)
		}
	}
	if w == "" || len(w) > maxWorktreeDeleg || LimparTextoDelegacao(w, maxWorktreeDeleg+1) != w {
		return fmt.Errorf("%w: worktree vazia, grande demais ou com caractere de controle", ErrDelegacaoInvalida)
	}
	return nil
}

// lerDelegacoes lê e valida o estado; arquivo ausente é estado vazio. Estado corrompido é erro e
// nunca é recriado em silêncio, para não perder o que estava salvo.
func lerDelegacoes(caminho, iniciativa string) (*EstadoDelegacoes, error) {
	fi, err := os.Lstat(caminho)
	if errors.Is(err, os.ErrNotExist) {
		return &EstadoDelegacoes{Schema: delegacoesSchema, Iniciativa: iniciativa}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("delegações: %w", err)
	}
	if !fi.Mode().IsRegular() || fi.Size() > maxBytesDelegacoes {
		return nil, fmt.Errorf("%w: estado %s não é arquivo regular ou passa de %d bytes", ErrDelegacaoInvalida, caminho, maxBytesDelegacoes)
	}
	data, err := os.ReadFile(caminho)
	if err != nil {
		return nil, fmt.Errorf("delegações: ler %s: %w", caminho, err)
	}
	var st EstadoDelegacoes
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&st); err != nil {
		return nil, fmt.Errorf("%w: estado %s ilegível (JSON inválido ou campo desconhecido): %v", ErrDelegacaoInvalida, caminho, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%w: estado %s ilegível (conteúdo depois do primeiro JSON)", ErrDelegacaoInvalida, caminho)
	}
	if st.Schema != delegacoesSchema || st.Iniciativa != iniciativa {
		return nil, fmt.Errorf("%w: estado %s incompatível (schema %d, iniciativa %q)", ErrDelegacaoInvalida, caminho, st.Schema, st.Iniciativa)
	}
	if len(st.Delegacoes) > maxDelegacoes {
		return nil, fmt.Errorf("%w: estado %s com %d delegações (máximo %d)", ErrDelegacaoInvalida, caminho, len(st.Delegacoes), maxDelegacoes)
	}
	vistos := map[string]bool{}
	for i := range st.Delegacoes {
		d := &st.Delegacoes[i]
		if err := validarDelegacaoGravada(d); err != nil {
			return nil, fmt.Errorf("%w: estado %s, delegação %d: %v", ErrDelegacaoInvalida, caminho, i, err)
		}
		if vistos[d.ID] {
			return nil, fmt.Errorf("%w: estado %s repete o id %q", ErrDelegacaoInvalida, caminho, d.ID)
		}
		vistos[d.ID] = true
	}
	return &st, nil
}

func validarDelegacaoGravada(d *Delegacao) error {
	if err := validarIDDelegacao(d.ID); err != nil {
		return err
	}
	if r, ok := rotaPorIntencao(d.Rota); !ok || r.Papel != d.Papel {
		return fmt.Errorf("rota ou papel fora da tabela")
	}
	if err := validarWorktree(d.Worktree); err != nil {
		return err
	}
	if d.Estado != DelegacaoAberta && d.Estado != DelegacaoFechada {
		return fmt.Errorf("estado %q desconhecido", d.Estado)
	}
	if d.Tentativas < 0 || d.Tentativas > maxTentativasEstado {
		return fmt.Errorf("tentativas %d fora de 0..%d", d.Tentativas, maxTentativasEstado)
	}
	if d.UltimoPortao != "" && !portoesDelegacao[d.UltimoPortao] {
		return fmt.Errorf("portão %q desconhecido", d.UltimoPortao)
	}
	if d.UltimoResultado != "" && !resultadosDelegacao[d.UltimoResultado] {
		return fmt.Errorf("resultado %q desconhecido", d.UltimoResultado)
	}
	if d.Fecho != "" && !fechosDelegacao[d.Fecho] {
		return fmt.Errorf("fecho %q desconhecido", d.Fecho)
	}
	if (d.Estado == DelegacaoFechada) != (d.Fecho != "") {
		return fmt.Errorf("estado e fecho incoerentes")
	}
	// Estado gravado por versão anterior pode ter espaço na ponta do resumo: limpa e segue.
	t := strings.TrimSpace(d.Resumo)
	if LimparTextoDelegacao(t, maxResumoDelegacao) != t {
		return fmt.Errorf("resumo sem saneamento ou acima de %d caracteres", maxResumoDelegacao)
	}
	d.Resumo = t
	for _, h := range []string{d.HashAchado, d.HashDiff} {
		if h != "" && !hashDelegacaoRe.MatchString(h) {
			return fmt.Errorf("hash %q inválido", h)
		}
	}
	return nil
}

func rotaPorIntencao(i string) (Rota, bool) {
	for _, r := range Rotas {
		if r.Intencao == i {
			return r, true
		}
	}
	return Rota{}, false
}

// comEstadoDelegacoes lê, altera e grava o estado sob o lock da iniciativa, esperando um pouco por
// outra sessão: duas sessões gravando juntas não se sobrescrevem. Com dryRun nada é gravado.
func comEstadoDelegacoes(dir, iniciativa string, dryRun bool, mutar func(*EstadoDelegacoes) error) error {
	caminho, err := arquivoDelegacoes(dir, iniciativa)
	if err != nil {
		return err
	}
	if !dryRun {
		if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
			return fmt.Errorf("delegações: criar diretório do estado: %w", err)
		}
		if _, err := dirOrquestrador(dir); err != nil {
			return err
		}
		lock, err := adquirirComEspera(filepath.Join(filepath.Dir(caminho), "locks"), iniciativa)
		if err != nil {
			return err
		}
		defer func() { _ = lock.Liberar() }()
	}
	st, err := lerDelegacoes(caminho, iniciativa)
	if err != nil {
		return err
	}
	if err := mutar(st); err != nil {
		return err
	}
	if dryRun {
		return nil
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("delegações: serializar: %w", err)
	}
	return atomico.GravarArquivo(caminho, append(data, '\n'), 0o600)
}

func adquirirComEspera(locks, iniciativa string) (*harness.Lock, error) {
	limite := time.Now().Add(esperaTravaDeleg)
	for {
		lock, err := harness.AdquirirLock(locks, iniciativa, "orquestrador", leaseDelegacoes, time.Now())
		if err == nil {
			return lock, nil
		}
		if !errors.Is(err, harness.ErrLockOcupado) || time.Now().After(limite) {
			return nil, fmt.Errorf("delegações: outra sessão está gravando: %w", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func acharDelegacao(st *EstadoDelegacoes, id string) (*Delegacao, error) {
	for i := range st.Delegacoes {
		if st.Delegacoes[i].ID == id {
			return &st.Delegacoes[i], nil
		}
	}
	return nil, fmt.Errorf("%w: delegação %q não existe", ErrDelegacaoInvalida, id)
}

// AbrirDelegacao grava uma delegação aberta. Papel e isolamento vêm da tabela de rotas.
func AbrirDelegacao(dir string, p ParamsAbrirDelegacao) (Delegacao, error) {
	var out Delegacao
	if err := validarIDDelegacao(p.ID); err != nil {
		return out, err
	}
	rota, ok := rotaPorIntencao(p.Rota)
	if !ok {
		return out, fmt.Errorf("%w: %q", ErrIntencaoDesconhecida, p.Rota)
	}
	if err := validarWorktree(p.Worktree); err != nil {
		return out, err
	}
	err := comEstadoDelegacoes(dir, p.Iniciativa, p.DryRun, func(st *EstadoDelegacoes) error {
		if _, err := acharDelegacao(st, p.ID); err == nil {
			return fmt.Errorf("%w: delegação %q já existe", ErrDelegacaoInvalida, p.ID)
		}
		if len(st.Delegacoes) >= maxDelegacoes {
			// Só as fechadas saem para abrir espaço; as abertas nunca se perdem.
			abertas := st.Delegacoes[:0]
			for _, d := range st.Delegacoes {
				if d.Estado == DelegacaoAberta {
					abertas = append(abertas, d)
				}
			}
			st.Delegacoes = abertas
			if len(st.Delegacoes) >= maxDelegacoes {
				return fmt.Errorf("%w: já são %d delegações abertas", ErrDelegacaoInvalida, maxDelegacoes)
			}
		}
		agora := agoraDelegacoes().UTC()
		out = Delegacao{ID: p.ID, Papel: rota.Papel, Rota: rota.Intencao, Worktree: p.Worktree, Estado: DelegacaoAberta,
			Resumo: LimparTextoDelegacao(p.Resumo, maxResumoDelegacao), Aberta: agora, Atualizada: agora}
		st.Delegacoes = append(st.Delegacoes, out)
		return nil
	})
	return out, err
}

func hashTexto(s string) string {
	if s == "" {
		return ""
	}
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])[:16]
}

// RegistrarTentativa conta uma volta da delegação. Devolve ErrEscalarAoDono, sem gravar a tentativa,
// quando o teto de reentregas (reviewer.max_rework_attempts) já foi usado ou quando a reentrega
// repete o mesmo achado e o mesmo diff da anterior.
func RegistrarTentativa(dir string, p ParamsTentativa) (Delegacao, error) {
	var out Delegacao
	if err := validarIDDelegacao(p.ID); err != nil {
		return out, err
	}
	if !portoesDelegacao[p.Portao] || !resultadosDelegacao[p.Resultado] {
		return out, fmt.Errorf("%w: portão %q ou resultado %q fora da lista", ErrDelegacaoInvalida, p.Portao, p.Resultado)
	}
	if p.Diff != "" && !hashDelegacaoRe.MatchString(p.Diff) {
		return out, fmt.Errorf("%w: diff %q não é um hash", ErrDelegacaoInvalida, p.Diff)
	}
	teto, err := LimiteDeVoltas(dir)
	if err != nil {
		return out, err
	}
	err = comEstadoDelegacoes(dir, p.Iniciativa, p.DryRun, func(st *EstadoDelegacoes) error {
		d, err := acharDelegacao(st, p.ID)
		if err != nil {
			return err
		}
		if d.Estado != DelegacaoAberta {
			return fmt.Errorf("%w: delegação %q já está fechada", ErrDelegacaoInvalida, p.ID)
		}
		if d.Tentativas >= teto {
			return fmt.Errorf("%w: %d de %d tentativas usadas", ErrEscalarAoDono, d.Tentativas, teto)
		}
		achado, diff := hashTexto(LimparTextoDelegacao(p.Achado, 1500)), p.Diff
		if d.Tentativas > 0 && achado == d.HashAchado && diff == d.HashDiff {
			return fmt.Errorf("%w: reentrega sem fato novo (mesmo achado e mesmo diff)", ErrEscalarAoDono)
		}
		d.Tentativas++
		d.UltimoPortao, d.UltimoResultado = p.Portao, p.Resultado
		d.HashAchado, d.HashDiff = achado, diff
		if p.Resumo != "" {
			d.Resumo = LimparTextoDelegacao(p.Resumo, maxResumoDelegacao)
		}
		d.Atualizada = agoraDelegacoes().UTC()
		out = *d
		return nil
	})
	return out, err
}

// FecharDelegacao encerra a delegação com um dos fechos da lista. Não mescla, não aprova e não
// marca nada como pronto: só registra que o orquestrador não espera mais por ela.
func FecharDelegacao(dir, iniciativa, id, fecho string, dryRun bool) (Delegacao, error) {
	var out Delegacao
	if err := validarIDDelegacao(id); err != nil {
		return out, err
	}
	if !fechosDelegacao[fecho] {
		return out, fmt.Errorf("%w: fecho %q (use entregue, cancelada ou escalada)", ErrDelegacaoInvalida, fecho)
	}
	err := comEstadoDelegacoes(dir, iniciativa, dryRun, func(st *EstadoDelegacoes) error {
		d, err := acharDelegacao(st, id)
		if err != nil {
			return err
		}
		if d.Estado != DelegacaoAberta {
			return fmt.Errorf("%w: delegação %q já está fechada", ErrDelegacaoInvalida, id)
		}
		d.Estado, d.Fecho = DelegacaoFechada, fecho
		d.Atualizada = agoraDelegacoes().UTC()
		out = *d
		return nil
	})
	return out, err
}

// DelegacoesAbertas devolve as delegações ainda abertas da iniciativa (vazio se não há estado). É a
// leitura da retomada depois do /compact.
func DelegacoesAbertas(dir, iniciativa string) ([]Delegacao, error) {
	caminho, err := arquivoDelegacoes(dir, iniciativa)
	if err != nil {
		return nil, err
	}
	st, err := lerDelegacoes(caminho, iniciativa)
	if err != nil {
		return nil, err
	}
	abertas := []Delegacao{}
	for _, d := range st.Delegacoes {
		if d.Estado == DelegacaoAberta {
			abertas = append(abertas, d)
		}
	}
	return abertas, nil
}
