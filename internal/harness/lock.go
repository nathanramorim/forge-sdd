package harness

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// ErrLockOcupado indica que outro coordenador já detém o lock da iniciativa.
var ErrLockOcupado = errors.New("iniciativa já tem um coordenador ativo")

// ErrLockPerdido indica que o lock não pertence mais a quem tenta renová-lo ou liberá-lo.
var ErrLockPerdido = errors.New("o lock da iniciativa não pertence mais a este coordenador")

// ErrGuardaOcupada indica que o guarda do lock não foi obtido dentro de prazoGuarda. Em AdquirirLock
// o erro também satisfaz ErrLockOcupado; em Renovar e Liberar não satisfaz ErrLockPerdido, porque a
// posse não foi perdida.
var ErrGuardaOcupada = errors.New("guarda do lock ocupado")

// errLockInvalido marca um lock que existe mas não é arquivo regular ou não é JSON legível: é tratado
// como órfão. Qualquer outro erro de leitura é de E/S e nunca autoriza remover o arquivo.
var errLockInvalido = errors.New("lock inválido")

// Costuras não exportadas: os testes trocam o guarda, param entre a leitura e a mutação e encurtam o prazo.
var (
	tentarGuarda = tentarGuardaSO
	ganchoLock   = func(ponto string) {}
	prazoGuarda  = 10 * time.Second
)

const (
	esperaGuardaMin = 100 * time.Microsecond
	esperaGuardaMax = 2 * time.Millisecond
)

// InfoLock é o conteúdo do arquivo de lock: quem o detém, qual aquisição (Posse) e até quando vale a lease.
type InfoLock struct {
	Dono   string    `json:"dono"`
	PID    int       `json:"pid"`
	Posse  string    `json:"posse"`
	Inicio time.Time `json:"inicio"`
	Expira time.Time `json:"expira"`
}

// Lock é a posse do lock de uma iniciativa (ADR-0016, ADR-0037). Toda leitura seguida de mutação do
// arquivo `<ini>.lock` acontece sob o guarda do sistema operacional `<ini>.lock.guarda` (flock no
// Unix, CreateFile exclusivo no Windows), que dura milissegundos e é solto pelo sistema se o processo
// morrer. A lease em arquivo continua: um lock órfão só é tomado depois que ela vence, e um
// coordenador lento, mas vivo, que renova a tempo (Renovar) nunca perde a posse.
type Lock struct {
	path  string
	dono  string
	posse string
	lease time.Duration
}

// Caminho devolve o arquivo do lock.
func (l *Lock) Caminho() string { return l.path }

// AdquirirLock tenta obter o lock de iniciativa em dirLocks. Devolve ErrLockOcupado se outro dono
// tem uma lease ainda válida em now. Um lock com lease vencida, ilegível ou que não é arquivo
// regular é removido e recriado; um erro de E/S na leitura é devolvido sem remover nada.
func AdquirirLock(dirLocks, iniciativa, dono string, lease time.Duration, now time.Time) (*Lock, error) {
	if lease <= 0 {
		return nil, fmt.Errorf("lock: lease positiva é obrigatória")
	}
	if err := validarIniciativaLock(iniciativa); err != nil {
		return nil, err
	}
	if err := validarDonoLock(dono); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dirLocks, 0o755); err != nil {
		return nil, fmt.Errorf("lock: criar %s: %w", dirLocks, err)
	}
	l := &Lock{path: filepath.Join(dirLocks, iniciativa+".lock"), dono: dono, posse: sufixoUnico(), lease: lease}
	if rel, err := filepath.Rel(dirLocks, l.path); err != nil || strings.HasPrefix(rel, "..") || strings.ContainsRune(rel, filepath.Separator) {
		return nil, fmt.Errorf("lock: caminho %q sai de %s", l.path, dirLocks)
	}
	err := l.comGuarda(func() error {
		atual, err := lerLock(l.path)
		switch {
		case err == nil && now.Before(atual.Expira):
			return fmt.Errorf("%w %q (dono %s, pid %d, lease até %s)", ErrLockOcupado, iniciativa, atual.Dono, atual.PID, atual.Expira.Format(time.RFC3339))
		case err != nil && !errors.Is(err, os.ErrNotExist) && !errors.Is(err, errLockInvalido):
			return fmt.Errorf("lock: ler %s: %w", l.path, err)
		}
		ganchoLock("adquirir:leu")
		if err == nil || errors.Is(err, errLockInvalido) {
			if rerr := os.Remove(l.path); rerr != nil && !errors.Is(rerr, os.ErrNotExist) {
				return fmt.Errorf("lock: remover lock órfão %s: %w", l.path, rerr)
			}
		}
		ok, cerr := l.criar(now)
		if cerr != nil {
			return cerr
		}
		if !ok {
			return fmt.Errorf("%w %q: o lock reapareceu fora do guarda", ErrLockOcupado, iniciativa)
		}
		return nil
	})
	if errors.Is(err, ErrGuardaOcupada) {
		return nil, fmt.Errorf("%w %q: %w", ErrLockOcupado, iniciativa, err)
	}
	if err != nil {
		return nil, err
	}
	return l, nil
}

// comGuarda executa fn com o guarda do lock. O guarda é pedido sem bloquear no kernel, em novas
// tentativas curtas, até prazoGuarda; estourado o prazo, devolve ErrGuardaOcupada. O arquivo do
// guarda nunca é removido: apagar um arquivo travado deixaria outro processo travar uma cópia nova.
func (l *Lock) comGuarda(fn func() error) error {
	caminho := l.path + ".guarda"
	limite := time.Now().Add(prazoGuarda)
	espera := esperaGuardaMin
	for {
		soltar, ok, err := tentarGuarda(caminho)
		if err != nil {
			return fmt.Errorf("lock: guarda %s: %w", caminho, err)
		}
		if ok {
			defer soltar()
			return fn()
		}
		if !time.Now().Before(limite) {
			return fmt.Errorf("%w (%s, prazo de %s)", ErrGuardaOcupada, caminho, prazoGuarda)
		}
		time.Sleep(espera)
		if espera *= 2; espera > esperaGuardaMax {
			espera = esperaGuardaMax
		}
	}
}

// conferirGuarda recusa um guarda que existe e não é arquivo regular (link, diretório), sem segui-lo.
func conferirGuarda(caminho string) error {
	fi, err := os.Lstat(caminho)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%s não é arquivo regular (%s)", caminho, fi.Mode().Type())
	}
	return nil
}

// criar publica o lock; devolve false se ele já existe.
func (l *Lock) criar(now time.Time) (bool, error) {
	data, err := json.Marshal(InfoLock{Dono: l.dono, PID: os.Getpid(), Posse: l.posse, Inicio: now, Expira: now.Add(l.lease)})
	if err != nil {
		return false, fmt.Errorf("lock: serializar: %w", err)
	}
	// O conteúdo é gravado num temporário (O_EXCL, nome único) e publicado com Link, que é atômico e não sobrescreve:
	// quem lê o lock nunca vê um arquivo pela metade e só um criador vence.
	tmp := l.path + ".novo." + sufixoUnico()
	if err := gravarNovo(tmp, data); err != nil {
		return false, fmt.Errorf("lock: gravar %s: %w", tmp, err)
	}
	defer func() { _ = os.Remove(tmp) }()
	if err := os.Link(tmp, l.path); err != nil {
		if errors.Is(err, os.ErrExist) {
			return false, nil
		}
		return false, fmt.Errorf("lock: publicar %s: %w", l.path, err)
	}
	return true, nil
}

// lerLock lê o lock. Devolve os.ErrNotExist se não há lock, errLockInvalido se ele não é arquivo
// regular ou não é JSON legível, e qualquer outro erro como está (E/S).
func lerLock(path string) (InfoLock, error) {
	var info InfoLock
	fi, err := os.Lstat(path)
	if err != nil {
		return info, err
	}
	if !fi.Mode().IsRegular() {
		return info, fmt.Errorf("%w: %s não é arquivo regular (%s)", errLockInvalido, path, fi.Mode().Type())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return info, err
	}
	if err := json.Unmarshal(data, &info); err != nil {
		return info, fmt.Errorf("%w: %s ilegível: %w", errLockInvalido, path, err)
	}
	return info, nil
}

// gravarNovo cria path com O_EXCL (nunca segue nem sobrescreve um link já posto no lugar).
func gravarNovo(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, werr := f.Write(data)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	return werr
}

// lerProprio lê o lock e confere dono, PID e posse. Lock ausente, inválido ou de outra aquisição
// devolve ErrLockPerdido; erro de E/S volta como está.
func (l *Lock) lerProprio() (InfoLock, error) {
	atual, err := lerLock(l.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) && !errors.Is(err, errLockInvalido) {
		return atual, fmt.Errorf("lock: ler %s: %w", l.path, err)
	}
	if err != nil || atual.Dono != l.dono || atual.PID != os.Getpid() || atual.Posse != l.posse {
		return atual, fmt.Errorf("%w (%s)", ErrLockPerdido, l.path)
	}
	return atual, nil
}

// Renovar estende a lease a partir de now. Falha com ErrLockPerdido se o arquivo mudou de dono ou
// de aquisição, ou se a lease já venceu.
func (l *Lock) Renovar(now time.Time) error {
	return l.comGuarda(func() error {
		atual, err := l.lerProprio()
		if err != nil {
			return err
		}
		if !now.Before(atual.Expira) {
			return fmt.Errorf("%w (%s: lease vencida)", ErrLockPerdido, l.path)
		}
		ganchoLock("renovar:leu")
		atual.Expira = now.Add(l.lease)
		data, err := json.Marshal(atual)
		if err != nil {
			return fmt.Errorf("lock: serializar: %w", err)
		}
		tmp := l.path + ".tmp." + sufixoUnico()
		if err := gravarNovo(tmp, data); err != nil {
			return fmt.Errorf("lock: gravar renovação: %w", err)
		}
		if err := os.Rename(tmp, l.path); err != nil {
			_ = os.Remove(tmp)
			return fmt.Errorf("lock: renovar %s: %w", l.path, err)
		}
		return nil
	})
}

// Liberar remove o lock se ainda for desta aquisição; liberar duas vezes não é erro.
func (l *Lock) Liberar() error {
	return l.comGuarda(func() error {
		if _, err := os.Lstat(l.path); errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if _, err := l.lerProprio(); err != nil {
			return err
		}
		ganchoLock("liberar:leu")
		if err := os.Remove(l.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("lock: liberar %s: %w", l.path, err)
		}
		return nil
	})
}

var seqTmp atomic.Uint64

// sufixoUnico distingue arquivos temporários de goroutines e processos (o relógio sozinho repete).
func sufixoUnico() string {
	return strconv.Itoa(os.Getpid()) + "." + strconv.FormatUint(seqTmp.Add(1), 36) + "." + strconv.FormatInt(time.Now().UnixNano(), 36)
}

// slugIniciativaLock repete a regra de layout.ValidInitiative (harness não importa o projeto,
// para evitar ciclos); um teste no pacote pipeline mantém as duas iguais.
var slugIniciativaLock = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)+$`)

const (
	maxIniciativaLock = 100
	maxDonoLock       = 64
)

func validarIniciativaLock(id string) error {
	if len(id) > maxIniciativaLock || !slugIniciativaLock.MatchString(id) {
		return fmt.Errorf("lock: iniciativa %q inválida (use <id>-<nome>, minúsculas, dígitos e hífen, até %d caracteres)", id, maxIniciativaLock)
	}
	return nil
}

func validarDonoLock(dono string) error {
	if strings.TrimSpace(dono) == "" || len(dono) > maxDonoLock {
		return fmt.Errorf("lock: dono vazio ou com mais de %d caracteres", maxDonoLock)
	}
	for _, r := range dono {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("lock: dono com caractere de controle")
		}
	}
	return nil
}
