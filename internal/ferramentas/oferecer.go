package ferramentas

import (
	"fmt"
	"io"
	"os"
	"os/exec"
)

// OfertaEnv é o que a oferta de instalação precisa; tudo injetável (TST-04).
type OfertaEnv struct {
	Install InstallEnv
	// Interativo: há terminal para perguntar e a pessoa não pediu --yes.
	Interativo bool
	// DryRun: nada é perguntado nem instalado (ARQ-05).
	DryRun bool
	// Confirmar faz a pergunta sim ou não; só é chamado com Interativo e sem DryRun.
	Confirmar func(pergunta string) (bool, error)
	// Rodar executa o argv do gerenciador, sem shell (SEG-03); só é chamado depois do sim.
	Rodar func(argv []string) error
	Saida io.Writer
	// Prefixo abre cada linha de aviso; vazio vale "aviso: ".
	Prefixo string
}

func (e OfertaEnv) avisa(format string, a ...any) {
	if e.Saida == nil {
		return
	}
	prefixo := e.Prefixo
	if prefixo == "" {
		prefixo = "aviso: "
	}
	_, _ = fmt.Fprintf(e.Saida, prefixo+format+"\n", a...)
}

// podePerguntar diz se a oferta pode perguntar e rodar: há terminal, sem --dry-run e com quem
// pergunte e rode (ADR-0026 D-4, ARQ-05).
func (e OfertaEnv) podePerguntar() bool {
	return e.Interativo && !e.DryRun && e.Confirmar != nil && e.Rodar != nil
}

// Oferecer confere se f está no PATH e devolve se ela está disponível no fim. Faltando, mostra o
// comando que a instala; só pergunta com Interativo e sem DryRun, e só roda o comando depois do sim.
// Depois de rodar, confere o PATH de novo.
func Oferecer(f Ferramenta, env OfertaEnv) bool {
	if env.Install.Tem(f.Nome) {
		return true
	}
	argv, desc, ok := InstallPlan(env.Install, f)
	if !ok {
		env.avisa("o %s não está no PATH e não sei instalá-lo aqui (%s)", f.Nome, desc)
		return false
	}
	linha := InstallCommandLine(argv)
	if !env.podePerguntar() {
		env.avisa("o %s não está no PATH; para instalar (%s): %s", f.Nome, desc, linha)
		return false
	}
	sim, err := env.Confirmar(fmt.Sprintf("Instalar o %s agora com `%s`?", f.Nome, linha))
	if err != nil || !sim {
		env.avisa("o %s não foi instalado; quando quiser: %s", f.Nome, linha)
		return false
	}
	if err := env.Rodar(argv); err != nil {
		env.avisa("a instalação do %s falhou (%v); tente à mão: %s", f.Nome, err, linha)
		return false
	}
	if !env.Install.Tem(f.Nome) {
		env.avisa("o %s ainda não está no PATH depois da instalação; abra um terminal novo ou confira: %s", f.Nome, linha)
		return false
	}
	return true
}

// RodarNoTerminal executa argv ligado ao terminal da pessoa (o sudo pode pedir a senha), sem shell.
func RodarNoTerminal(argv []string) error {
	if len(argv) == 0 {
		return fmt.Errorf("comando vazio")
	}
	// #nosec G204 -- argv vem da tabela fixa de InstallPlan, nunca de entrada da pessoa (SEG-03).
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// Runner roda name com args e devolve a saída; injetável nos testes.
type Runner func(name string, args ...string) (string, error)

// RodarCalado é o Runner real: argv explícito, sem shell, com a saída devolvida e nunca impressa.
func RodarCalado(name string, args ...string) (string, error) {
	// #nosec G204 -- name e args são constantes de quem chama (gh auth status).
	out, err := exec.Command(name, args...).CombinedOutput()
	return string(out), err
}

// Autenticado diz se o gh tem login (`gh auth status` com saída 0). A saída traz a conta e os
// escopos do token e é descartada, nunca impressa (SEG-05).
func Autenticado(run Runner) bool {
	if run == nil {
		return false
	}
	_, err := run("gh", "auth", "status")
	return err == nil
}
