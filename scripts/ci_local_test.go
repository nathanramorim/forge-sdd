package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// repoDeTeste cria um repositório git mínimo com ci-local.sh copiado e um módulo Go.
func repoDeTeste(t *testing.T, testeOk bool) string {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go ausente")
	}
	raiz := t.TempDir()
	dir, _ := os.Getwd()
	sh, err := os.ReadFile(filepath.Join(dir, "ci-local.sh"))
	if err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Join(raiz, "scripts"), 0o755)
	if err := os.WriteFile(filepath.Join(raiz, "scripts", "ci-local.sh"), sh, 0o755); err != nil {
		t.Fatal(err)
	}
	escreveVersaoDoLint(t, raiz, "GOLANGCI_VERSION="+versaoFixada+"\nLINT_GOTOOLCHAIN="+toolchainDoLint+"\n")
	asserta := "t.Log(1)"
	if !testeOk {
		asserta = "t.Fatal(\"quebrado\")"
	}
	_ = os.WriteFile(filepath.Join(raiz, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	_ = os.WriteFile(filepath.Join(raiz, "a.go"), []byte("package x\n"), 0o644)
	_ = os.WriteFile(filepath.Join(raiz, "a_test.go"), []byte("package x\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { "+asserta+" }\n"), 0o644)
	for _, a := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "x"}} {
		c := exec.Command("git", a...)
		c.Dir = raiz
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", a, err, out)
		}
	}
	return raiz
}

const (
	versaoFixada    = "1.64.8"
	toolchainDoLint = "go1.22.12"
)

func escreveVersaoDoLint(t *testing.T, raiz, conteudo string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(raiz, "scripts", "lint-versao.env"), []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

// linterFalso grava em dir um golangci-lint que informa a versão pedida e, no `run`, registra
// o GOTOOLCHAIN recebido em dir/lint-rodou.
func linterFalso(t *testing.T, dir, versao string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	corpo := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--version\" ]; then echo \"golangci-lint has version " + versao + " built with go\"; exit 0; fi\n" +
		"echo \"$GOTOOLCHAIN\" > \"$(dirname \"$0\")/lint-rodou\"\n"
	if err := os.WriteFile(filepath.Join(dir, "golangci-lint"), []byte(corpo), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// pathSemLinter monta um PATH só com o que o script usa, porque o go e o golangci-lint reais
// podem estar na mesma pasta.
func pathSemLinter(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("PATH por link simbólico exige privilégio no Windows; o CI roda em Linux")
	}
	dir := t.TempDir()
	for _, nome := range []string{"bash", "date", "dirname", "git", "go", "mkdir", "rm", "sed", "tr"} {
		real, err := exec.LookPath(nome)
		if err != nil {
			t.Skip(nome + " ausente")
		}
		if err := os.Symlink(real, filepath.Join(dir, nome)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func rodarCILocalCom(raiz, path string, args ...string) (string, error) {
	c := exec.Command("bash", append([]string{"scripts/ci-local.sh"}, args...)...)
	c.Dir = raiz
	c.Env = append(os.Environ(), "PATH="+path, "GOTOOLCHAIN=local")
	out, err := c.CombinedOutput()
	return string(out), err
}

// rodarCILocal roda o modo completo com o linter falso na versão fixada à frente do PATH.
func rodarCILocal(t *testing.T, raiz string) (string, error) {
	t.Helper()
	bin := linterFalso(t, t.TempDir(), versaoFixada)
	return rodarCILocalCom(raiz, bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func temSelo(raiz string) bool {
	_, err := os.Stat(filepath.Join(raiz, ".forge", "runtime", "ci-local.json"))
	return err == nil
}

// exigeRecusa confere que o script falhou, não deixou selo e disse o motivo.
func exigeRecusa(t *testing.T, raiz, out string, err error, trecho string) {
	t.Helper()
	if err == nil {
		t.Fatalf("deveria falhar: %s", out)
	}
	if temSelo(raiz) {
		t.Fatalf("falha não pode gravar selo: %s", out)
	}
	if !strings.Contains(out, trecho) {
		t.Fatalf("mensagem sem %q: %s", trecho, out)
	}
}

func TestCILocalFalhaComTesteQuebradoESemSelo(t *testing.T) {
	raiz := repoDeTeste(t, false)
	out, err := rodarCILocal(t, raiz)
	exigeRecusa(t, raiz, out, err, "quebrado")
}

func TestCILocalPassaEGravaSeloComHEAD(t *testing.T) {
	raiz := repoDeTeste(t, true)
	out, err := rodarCILocal(t, raiz)
	if err != nil {
		t.Fatalf("deveria passar: %v %s", err, out)
	}
	head, _ := exec.Command("git", "-C", raiz, "rev-parse", "HEAD").Output()
	selo, e := os.ReadFile(filepath.Join(raiz, ".forge", "runtime", "ci-local.json"))
	if e != nil || !strings.Contains(string(selo), strings.TrimSpace(string(head))) {
		t.Fatalf("selo ausente ou sem o HEAD: %v %s", e, selo)
	}
}

// gateFalso grava em raiz um cmd/forge-sdd que registra os argumentos em raiz/gate-args e sai com 1
// quando raiz/reprovar existe; no forge-sdd real, o ci-local.sh roda o gate a partir desse pacote.
func gateFalso(t *testing.T, raiz string) {
	t.Helper()
	dir := filepath.Join(raiz, "cmd", "forge-sdd")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := "package main\n\nimport (\n\t\"os\"\n\t\"strings\"\n)\n\nfunc main() {\n" +
		"\t_ = os.WriteFile(\"gate-args\", []byte(strings.Join(os.Args[1:], \" \")), 0o644)\n" +
		"\tif _, err := os.Stat(\"reprovar\"); err == nil {\n\t\tos.Exit(1)\n\t}\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCILocalRodaOGateComBaseAntesDoSelo(t *testing.T) {
	raiz := repoDeTeste(t, true)
	gateFalso(t, raiz)
	out, err := rodarCILocal(t, raiz)
	if err != nil || !temSelo(raiz) {
		t.Fatalf("gate aprovado deveria gravar o selo: %v %s", err, out)
	}
	args, _ := os.ReadFile(filepath.Join(raiz, "gate-args"))
	if string(args) != "gate --base origin/main --mode bloqueio" {
		t.Fatalf("argumentos do gate: %q", args)
	}
	// Negativo: gate reprovado não grava selo.
	_ = os.WriteFile(filepath.Join(raiz, "reprovar"), nil, 0o644)
	out, err = rodarCILocal(t, raiz)
	if err == nil || temSelo(raiz) {
		t.Fatalf("gate reprovado não pode gravar selo: %v %s", err, out)
	}
}

func TestCILocalSeloNaoVersionado(t *testing.T) {
	dir, _ := os.Getwd()
	gi, err := os.ReadFile(filepath.Join(dir, "..", ".gitignore"))
	if err != nil || !strings.Contains(string(gi), ".forge/") {
		t.Fatalf(".forge/ deve estar no .gitignore: %v", err)
	}
}

func TestCILocalAceitaLintFixadoEGravaSelo(t *testing.T) {
	raiz := repoDeTeste(t, true)
	bin := linterFalso(t, t.TempDir(), "v"+versaoFixada)
	out, err := rodarCILocalCom(raiz, bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err != nil || !temSelo(raiz) {
		t.Fatalf("deveria passar e gravar o selo: %v %s", err, out)
	}
	if _, e := os.Stat(filepath.Join(bin, "lint-rodou")); e != nil {
		t.Fatalf("o lint não rodou: %v %s", e, out)
	}
}

func TestCILocalFalhaQuandoOLintRunFalhaESemSelo(t *testing.T) {
	raiz := repoDeTeste(t, true)
	bin := t.TempDir()
	corpo := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--version\" ]; then echo \"golangci-lint has version " + versaoFixada + " built with go\"; exit 0; fi\n" +
		"echo \"achado do lint\"\nexit 1\n"
	if err := os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte(corpo), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := rodarCILocalCom(raiz, bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	exigeRecusa(t, raiz, out, err, "achado do lint")
}

func TestCILocalModoTestDispensaLint(t *testing.T) {
	raiz := repoDeTeste(t, true)
	if err := os.Remove(filepath.Join(raiz, "scripts", "lint-versao.env")); err != nil {
		t.Fatal(err)
	}
	out, err := rodarCILocalCom(raiz, pathSemLinter(t), "test")
	if err != nil {
		t.Fatalf("modo test não exige lint: %v %s", err, out)
	}
	if temSelo(raiz) {
		t.Fatalf("modo test não grava selo")
	}
}

func TestCILocalPrefereLintDoForgeBin(t *testing.T) {
	raiz := repoDeTeste(t, true)
	local := linterFalso(t, filepath.Join(raiz, ".forge", "bin"), versaoFixada)
	outro := linterFalso(t, t.TempDir(), "2.15.0")
	out, err := rodarCILocalCom(raiz, outro+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err != nil {
		t.Fatalf("deveria usar o de .forge/bin: %v %s", err, out)
	}
	if _, e := os.Stat(filepath.Join(local, "lint-rodou")); e != nil {
		t.Fatalf("o de .forge/bin não rodou: %v", e)
	}
}

// Num worktree sem .forge/bin, o linter vem da raiz principal (pai do git-common-dir); com o
// próprio .forge/bin, o do worktree vence.
func TestCILocalAchaLintPeloDiretorioComum(t *testing.T) {
	raiz := repoDeTeste(t, true)
	principal := linterFalso(t, filepath.Join(raiz, ".forge", "bin"), versaoFixada)
	wt := filepath.Join(t.TempDir(), "wt")
	if out, err := exec.Command("git", "-C", raiz, "worktree", "add", "-q", "--detach", wt).CombinedOutput(); err != nil {
		t.Fatalf("worktree add: %v %s", err, out)
	}
	outro := linterFalso(t, t.TempDir(), "2.15.0")
	path := outro + string(os.PathListSeparator) + os.Getenv("PATH")
	out, err := rodarCILocalCom(wt, path)
	if err != nil || !temSelo(wt) {
		t.Fatalf("deveria usar o linter da raiz principal e gravar o selo: %v %s", err, out)
	}
	if _, e := os.Stat(filepath.Join(principal, "lint-rodou")); e != nil {
		t.Fatalf("o linter da raiz principal não rodou: %v %s", e, out)
	}
	_ = os.Remove(filepath.Join(principal, "lint-rodou"))
	proprio := linterFalso(t, filepath.Join(wt, ".forge", "bin"), versaoFixada)
	if out, err := rodarCILocalCom(wt, path); err != nil {
		t.Fatalf("deveria usar o linter do worktree: %v %s", err, out)
	}
	if _, e := os.Stat(filepath.Join(proprio, "lint-rodou")); e != nil {
		t.Fatalf("o linter do worktree não rodou: %v", e)
	}
	if _, e := os.Stat(filepath.Join(principal, "lint-rodou")); e == nil {
		t.Fatalf("com linter no worktree, o da raiz principal não pode rodar")
	}
}

func TestCILocalGotoolchainSoNoLint(t *testing.T) {
	raiz := repoDeTeste(t, true)
	goReal, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go ausente")
	}
	bin := linterFalso(t, t.TempDir(), versaoFixada)
	espiao := "#!/bin/sh\necho \"$GOTOOLCHAIN\" >> \"$(dirname \"$0\")/go-recebeu\"\nexec '" + goReal + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(espiao), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := rodarCILocalCom(raiz, bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err != nil {
		t.Fatalf("deveria passar: %v %s", err, out)
	}
	lint, _ := os.ReadFile(filepath.Join(bin, "lint-rodou"))
	if strings.TrimSpace(string(lint)) != toolchainDoLint {
		t.Fatalf("lint recebeu GOTOOLCHAIN %q", lint)
	}
	vistos, _ := os.ReadFile(filepath.Join(bin, "go-recebeu"))
	if len(vistos) == 0 || strings.Contains(string(vistos), toolchainDoLint) {
		t.Fatalf("build, vet e testes devem usar o Go local: %q", vistos)
	}
}

func TestCILocalRecusaSemLintESemSelo(t *testing.T) {
	raiz := repoDeTeste(t, true)
	out, err := rodarCILocalCom(raiz, pathSemLinter(t))
	exigeRecusa(t, raiz, out, err, ".forge/bin/golangci-lint")
}

func TestCILocalRecusaOutraVersaoESemSelo(t *testing.T) {
	for _, versao := range []string{"2.15.0", "1.64.80", "1.64.8-rc1"} {
		raiz := repoDeTeste(t, true)
		bin := linterFalso(t, t.TempDir(), versao)
		out, err := rodarCILocalCom(raiz, bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		exigeRecusa(t, raiz, out, err, versaoFixada)
		if _, e := os.Stat(filepath.Join(bin, "lint-rodou")); e == nil {
			t.Fatalf("versão %s não pode rodar", versao)
		}
	}
}

func TestCILocalRecusaValorInvalido(t *testing.T) {
	ok := "GOLANGCI_VERSION=" + versaoFixada + "\n"
	okTool := "LINT_GOTOOLCHAIN=" + toolchainDoLint + "\n"
	casos := []struct{ chave, conteudo string }{
		{"GOLANGCI_VERSION", "GOLANGCI_VERSION=$(touch invadido)\n" + okTool},
		// trechos válidos cercados de lixo: só passam se a regex perder o ^ ou o $
		{"GOLANGCI_VERSION", "GOLANGCI_VERSION=" + versaoFixada + "; touch invadido\n" + okTool},
		{"GOLANGCI_VERSION", "GOLANGCI_VERSION=v" + versaoFixada + "\n" + okTool},
		{"GOLANGCI_VERSION", ok + ok + okTool},
		{"LINT_GOTOOLCHAIN", ok + "LINT_GOTOOLCHAIN=local; touch invadido\n"},
		{"LINT_GOTOOLCHAIN", ok + "LINT_GOTOOLCHAIN=" + toolchainDoLint + "x\n"},
		{"LINT_GOTOOLCHAIN", ok + "LINT_GOTOOLCHAIN=x" + toolchainDoLint + "\n"},
	}
	for _, c := range casos {
		raiz := repoDeTeste(t, true)
		escreveVersaoDoLint(t, raiz, c.conteudo)
		out, err := rodarCILocal(t, raiz)
		exigeRecusa(t, raiz, out, err, c.chave)
		if _, e := os.Stat(filepath.Join(raiz, "invadido")); e == nil {
			t.Fatalf("o arquivo de versão foi executado")
		}
	}
}

func TestCILocalRecusaLintQueNaoRespondeVersao(t *testing.T) {
	raiz := repoDeTeste(t, true)
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte("#!/bin/sh\nexit 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := rodarCILocalCom(raiz, bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	exigeRecusa(t, raiz, out, err, ".forge/bin/golangci-lint")
}

func TestCILocalAceitaArquivoDeVersaoComCRLF(t *testing.T) {
	raiz := repoDeTeste(t, true)
	escreveVersaoDoLint(t, raiz, "GOLANGCI_VERSION="+versaoFixada+"\r\nLINT_GOTOOLCHAIN="+toolchainDoLint+"\r\n")
	out, err := rodarCILocal(t, raiz)
	if err != nil || !temSelo(raiz) {
		t.Fatalf("CRLF não invalida o arquivo: %v %s", err, out)
	}
}

func TestCILocalRecusaArquivoAusente(t *testing.T) {
	raiz := repoDeTeste(t, true)
	if err := os.Remove(filepath.Join(raiz, "scripts", "lint-versao.env")); err != nil {
		t.Fatal(err)
	}
	out, err := rodarCILocal(t, raiz)
	exigeRecusa(t, raiz, out, err, "lint-versao.env")
}

// passoDoWorkflow devolve o script `run: |` do passo com o id informado.
func passoDoWorkflow(t *testing.T, yml, id string) string {
	t.Helper()
	_, resto, ok := strings.Cut(yml, "        id: "+id+"\n        run: |\n")
	if !ok {
		t.Fatalf("passo %q com run ausente no ci.yml", id)
	}
	var linhas []string
	for _, l := range strings.Split(resto, "\n") {
		if !strings.HasPrefix(l, "          ") {
			break
		}
		linhas = append(linhas, strings.TrimPrefix(l, "          "))
	}
	return strings.Join(linhas, "\n")
}

func TestCIWorkflowLeVersaoDoArquivo(t *testing.T) {
	dir, _ := os.Getwd()
	yml, err := os.ReadFile(filepath.Join(dir, "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(yml), "version: ${{ steps.lint-versao.outputs.versao }}") {
		t.Fatalf("a action deve receber a versão lida do arquivo")
	}
	script := passoDoWorkflow(t, string(yml), "lint-versao")
	roda := func(conteudo string) (string, error) {
		raiz := t.TempDir()
		_ = os.MkdirAll(filepath.Join(raiz, "scripts"), 0o755)
		escreveVersaoDoLint(t, raiz, conteudo)
		saida := filepath.Join(raiz, "saida")
		c := exec.Command("bash", "-c", script)
		c.Dir = raiz
		c.Env = append(os.Environ(), "GITHUB_OUTPUT="+saida)
		out, err := c.CombinedOutput()
		b, _ := os.ReadFile(saida)
		if err != nil {
			t.Log(string(out))
		}
		return string(b), err
	}
	atual, err := os.ReadFile(filepath.Join(dir, "lint-versao.env"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := roda(string(atual)); err != nil || got != "versao=v"+versaoFixada+"\n" {
		t.Fatalf("saída do passo: %q (%v)", got, err)
	}
	if got, err := roda("GOLANGCI_VERSION=" + versaoFixada + "\r\n"); err != nil || got != "versao=v"+versaoFixada+"\n" {
		t.Fatalf("CRLF no arquivo: %q (%v)", got, err)
	}
	for _, ruim := range []string{"latest", versaoFixada + "; x", "v" + versaoFixada} {
		if got, err := roda("GOLANGCI_VERSION=" + ruim + "\n"); err == nil || got != "" {
			t.Fatalf("valor %q deve falhar sem saída: %q (%v)", ruim, got, err)
		}
	}
}
