package modulo

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

// Códigos de saída do módulo (ADR-0038 D-1). Qualquer outro valor é tratado como falha externa.
const (
	SaidaOK           = 0
	SaidaFalhaExterna = 5
)

const (
	nomeConfigModulo = "config.json"
	variavelGH       = "GH_TOKEN"
)

// ErrExecucao é o erro-base de uma execução que o forge recusou ou não conseguiu iniciar.
var ErrExecucao = errors.New("execução do módulo recusada")

// Exec descreve uma execução. Os campos de E/S e de processo existem para os testes (TST-04).
type Exec struct {
	Dir      string   // raiz do projeto: diretório de trabalho do módulo e FORGE_DIR
	Args     []string // argumentos repassados sem interpretação, depois do nome do módulo
	Ambiente []string // ambiente do usuário (os.Environ); só as chaves da lista passam
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
	// Sinais recebe SIGINT e SIGTERM enquanto o módulo roda. Nil usa os sinais reais do processo.
	Sinais chan os.Signal

	// Verificar confere o módulo de novo, imediatamente antes do exec. Nil usa modulo.Verificar.
	Verificar func(Raiz, string, string) (Instalado, error)
	// Rodar cria o processo. Nil usa (*exec.Cmd).Run. Sempre recebe o caminho absoluto exato
	// que Verificar devolveu.
	Rodar func(*exec.Cmd) error
}

// Executar roda o módulo ativo com o terminal herdado e sem prazo (é a pessoa quem conduz).
//
// Ordem, sem atalho: confere de novo, no disco, instalação, autorização e hash do manifesto e do
// binário (Verificar); monta o ambiente só por lista (RN-7); cria o processo com o caminho
// absoluto devolvido, por argv explícito, sem shell e sem LookPath (ADR-0038 D-6). Devolve o
// código de saída do módulo (0 a 5; outro valor vira 5).
//
// Limite que não dá para fechar na stdlib: entre a leitura do binário feita por Verificar e o
// execve do sistema há uma janela em que quem já pode escrever na pasta do usuário trocaria o
// arquivo. Fechá-la exige executar por descritor de arquivo já aberto e conferido (fexecve ou
// memfd, só Linux), o que o Go não oferece de forma portável (ARQ-04). Por isso a conferência
// é feita aqui, no último instante, e nunca no registro do comando; quem consegue escrever na
// pasta do usuário já tem o poder do próprio usuário.
func Executar(r Raiz, a Ativo, e Exec) (int, error) {
	verificar := e.Verificar
	if verificar == nil {
		verificar = Verificar
	}
	if e.Dir == "" {
		return SaidaFalhaExterna, fmt.Errorf("%w: diretório do projeto vazio", ErrExecucao)
	}
	dir, err := filepath.Abs(e.Dir)
	if err != nil {
		return SaidaFalhaExterna, fmt.Errorf("%w: diretório do projeto: %v", ErrExecucao, err)
	}
	inst, err := verificar(r, a.Nome, a.Versao)
	if err != nil {
		return SaidaFalhaExterna, fmt.Errorf("%w: %w", ErrExecucao, err)
	}
	if !filepath.IsAbs(inst.Binario) || inst.Manifesto.Nome != a.Nome || inst.Manifesto.Versao != a.Versao {
		return SaidaFalhaExterna, fmt.Errorf("%w: caminho ou identidade do módulo inconsistente", ErrExecucao)
	}
	cfg := filepath.Join(string(r), a.Nome, nomeConfigModulo)
	cmd := &exec.Cmd{
		Path:   inst.Binario,
		Args:   append([]string{inst.Binario}, e.Args...),
		Dir:    dir,
		Env:    ambienteDoModulo(e.Ambiente, inst.Manifesto, dir, inst.Dir, cfg),
		Stdin:  e.Stdin,
		Stdout: e.Stdout,
		Stderr: e.Stderr,
	}
	rodar := e.Rodar
	if rodar == nil {
		rodar = func(c *exec.Cmd) error { return c.Run() }
	}
	parar := ignorarSinais(e.Sinais)
	err = rodar(cmd)
	parar()
	if err == nil {
		return SaidaOK, nil
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		c := ee.ExitCode()
		if c < SaidaOK || c > SaidaFalhaExterna {
			c = SaidaFalhaExterna
		}
		return c, nil
	}
	return SaidaFalhaExterna, fmt.Errorf("%w: iniciar o módulo: %v", ErrExecucao, err)
}

// ambienteDoModulo monta o ambiente só por lista (RN-7, SEG-04): PATH, HOME, LANG e TERM do
// usuário; GH_TOKEN só se o manifesto o declara nas permissões; e as variáveis do próprio forge.
// Nenhuma outra variável do usuário (ANTHROPIC_API_KEY, AWS_*, GH_TOKEN não declarado) passa.
func ambienteDoModulo(usuario []string, m Manifesto, projeto, dirModulo, config string) []string {
	var env []string
	chaves := []string{"PATH", "HOME", "LANG", "TERM"}
	if declaraToken(m) {
		chaves = append(chaves, variavelGH)
	}
	for _, k := range chaves {
		if v, ok := buscarVariavel(usuario, k); ok {
			env = append(env, k+"="+v)
		}
	}
	return append(env,
		"FORGE_CONTRATO="+strconv.Itoa(ContratoAtual),
		"FORGE_DIR="+projeto,
		"FORGE_MODULO_DIR="+dirModulo,
		"FORGE_MODULO_CONFIG="+config,
	)
}

// declaraToken diz se as permissões do manifesto (as que o dono viu ao autorizar) pedem o
// GH_TOKEN, como "GH_TOKEN" ou "env:GH_TOKEN".
func declaraToken(m Manifesto) bool {
	for _, p := range m.Permissoes {
		if strings.TrimPrefix(strings.TrimSpace(p), "env:") == variavelGH {
			return true
		}
	}
	return false
}

// buscarVariavel acha a chave no ambiente; no Windows a caixa não conta ("Path").
func buscarVariavel(env []string, chave string) (string, bool) {
	for _, kv := range env {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if k == chave || (runtime.GOOS == "windows" && strings.EqualFold(k, chave)) {
			return v, true
		}
	}
	return "", false
}

// ignorarSinais faz o forge sobreviver ao Ctrl+C enquanto o módulo roda: o terminal manda o sinal
// ao grupo inteiro, o módulo faz a limpeza dele e o forge espera o filho terminar em vez de
// morrer na hora. Devolve a função que restaura o comportamento normal.
func ignorarSinais(ch chan os.Signal) func() {
	real := ch == nil
	if real {
		ch = make(chan os.Signal, 4)
		signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	}
	fim := make(chan struct{})
	feito := make(chan struct{})
	go func() {
		defer close(feito)
		for {
			select {
			case <-ch:
			case <-fim:
				return
			}
		}
	}()
	return func() {
		if real {
			signal.Stop(ch)
		}
		close(fim)
		<-feito
	}
}
