package monitor

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Adaptador da transcrição local do Claude Code (formato sem contrato publicado).
// A transcrição é dado não confiável (SEG-01): o decodificador só tem os campos de contagem,
// o modelo, o instante e os identificadores. Nenhum texto da conversa é lido, guardado ou impresso (SEG-05).

// ErrSemMensagensNovas indica transcrição sem nenhuma mensagem com `usage` depois do cursor.
var ErrSemMensagensNovas = errors.New("sem mensagens novas com usage")

// ErrForaDeClaudeProjects indica caminho de transcrição fora de $HOME/.claude/projects/.
var ErrForaDeClaudeProjects = errors.New("caminho fora de ~/.claude/projects")

const maxLinhaTranscricao = 16 * 1024 * 1024

var slugInvalidoRe = regexp.MustCompile(`[^A-Za-z0-9]`)

type linhaTranscricao struct {
	UUID      string `json:"uuid"`
	Timestamp string `json:"timestamp"`
	Message   *struct {
		ID    string `json:"id"`
		Model string `json:"model"`
		Usage *struct {
			Input         int `json:"input_tokens"`
			Output        int `json:"output_tokens"`
			CacheRead     int `json:"cache_read_input_tokens"`
			CacheCreation int `json:"cache_creation_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

type usoMensagem struct {
	in, out, cacheR, cacheC int
	model                   string
}

// LerUsoDaTranscricao soma o `usage` das mensagens da transcrição posteriores ao registro `desde`
// (uuid do último já contado; vazio ou ausente do arquivo conta tudo). Devolve o uso real, o uuid
// do último registro lido e erro quando o arquivo não pode ser lido ou não traz mensagem nova.
// Linhas que não são JSON, ou sem `usage`, são ignoradas. Mensagens repetidas (mesmo message.id)
// contam uma vez, com o último valor.
func LerUsoDaTranscricao(caminho string, desde string) (JobUsage, string, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return JobUsage{}, "", fmt.Errorf("arquivo ilegível")
	}
	defer f.Close()

	var linhas []linhaTranscricao
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), maxLinhaTranscricao)
	for sc.Scan() {
		raw := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(raw, "{") {
			continue
		}
		var l linhaTranscricao
		if json.Unmarshal([]byte(raw), &l) != nil {
			continue
		}
		linhas = append(linhas, l)
	}
	if err := sc.Err(); err != nil {
		return JobUsage{}, "", fmt.Errorf("arquivo ilegível")
	}

	inicio := 0
	if desde != "" {
		for i, l := range linhas {
			if l.UUID == desde {
				inicio = i + 1
			}
		}
	}

	ultimo := ""
	ordem := []string{}
	porMsg := map[string]usoMensagem{}
	for i, l := range linhas[inicio:] {
		if l.UUID != "" {
			ultimo = l.UUID
		}
		if l.Message == nil || l.Message.Usage == nil {
			continue
		}
		u := l.Message.Usage
		chave := l.Message.ID
		if chave == "" {
			chave = fmt.Sprintf("#%d", i)
		}
		if _, ok := porMsg[chave]; !ok {
			ordem = append(ordem, chave)
		}
		porMsg[chave] = usoMensagem{u.Input, u.Output, u.CacheRead, u.CacheCreation, l.Message.Model}
	}
	if len(ordem) == 0 {
		if len(linhas) == 0 {
			return JobUsage{}, "", fmt.Errorf("formato desconhecido")
		}
		return JobUsage{}, "", ErrSemMensagensNovas
	}

	uso := JobUsage{Medicao: MedicaoReal}
	modelos := map[string]int{}
	for _, k := range ordem {
		m := porMsg[k]
		uso.TokensInput += m.in
		uso.TokensOutput += m.out
		uso.TokensCacheRead += m.cacheR
		uso.TokensCacheCreation += m.cacheC
		uso.Turns++
		if m.model != "" {
			modelos[m.model]++
		}
	}
	uso.Model = modeloMaisFrequente(modelos)
	return uso, ultimo, nil
}

func modeloMaisFrequente(contagem map[string]int) string {
	nomes := make([]string, 0, len(contagem))
	for n := range contagem {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	melhor := ""
	for _, n := range nomes {
		if melhor == "" || contagem[n] > contagem[melhor] {
			melhor = n
		}
	}
	return melhor
}

// SlugProjetoClaude devolve o nome da pasta do projeto em ~/.claude/projects (todo caractere não alfanumérico vira "-").
func SlugProjetoClaude(projeto string) string {
	return slugInvalidoRe.ReplaceAllString(projeto, "-")
}

// LocalizarTranscricao devolve o .jsonl mais recente de $home/.claude/projects/<slug do projeto>/.
func LocalizarTranscricao(home, projeto string) (string, error) {
	abs, err := filepath.Abs(projeto)
	if err != nil {
		return "", fmt.Errorf("projeto inválido")
	}
	if r, err := filepath.EvalSymlinks(abs); err == nil {
		abs = r
	}
	dir := filepath.Join(home, ".claude", "projects", SlugProjetoClaude(abs))
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("pasta de transcrições não encontrada")
	}
	melhor, melhorT := "", int64(-1)
	for _, e := range entradas {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".jsonl") {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		if t := info.ModTime().UnixNano(); t > melhorT {
			melhor, melhorT = filepath.Join(dir, e.Name()), t
		}
	}
	if melhor == "" {
		return "", fmt.Errorf("nenhuma transcrição na pasta do projeto")
	}
	return melhor, nil
}

func dentroDe(base, alvo string) bool {
	rel, err := filepath.Rel(base, alvo)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// ResolverTranscricao valida que o caminho, já com os links simbólicos resolvidos, fica sob
// $home/.claude/projects (SEG-02). Fora disso devolve ErrForaDeClaudeProjects; arquivo inexistente
// devolve erro comum (o chamador estima). O caminho devolvido é o resolvido.
func ResolverTranscricao(home, caminho string) (string, error) {
	baseLexica := filepath.Join(home, ".claude", "projects")
	base := baseLexica
	if r, err := filepath.EvalSymlinks(base); err == nil {
		base = r
	}
	abs, err := filepath.Abs(caminho)
	if err != nil {
		return "", fmt.Errorf("caminho inválido")
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		if !dentroDe(base, abs) && !dentroDe(baseLexica, abs) {
			return "", ErrForaDeClaudeProjects
		}
		return "", fmt.Errorf("arquivo ausente")
	}
	if !dentroDe(base, real) {
		return "", ErrForaDeClaudeProjects
	}
	return real, nil
}

// SubagentesDaTranscricao lista os .jsonl da pasta <sessão>/subagents ao lado da transcrição. O bool é
// falso quando a pasta não existe.
func SubagentesDaTranscricao(transcricao string) ([]string, bool) {
	dir := filepath.Join(strings.TrimSuffix(transcricao, ".jsonl"), "subagents")
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return nil, false
	}
	var out []string
	for _, e := range entradas {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".jsonl") {
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(out)
	return out, true
}
