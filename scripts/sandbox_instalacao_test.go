package scripts

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// fotografa lista caminho, tamanho e modo de tudo sob dir, para provar que nada mudou ali.
func fotografa(t *testing.T, dir string) map[string]string {
	t.Helper()
	m := map[string]string{}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		info, _ := os.Lstat(p)
		m[p] = fmt.Sprintf("%v %d %d", info.Mode(), info.Size(), info.ModTime().UnixNano())
		return nil
	})
	return m
}

// destrava devolve a permissão das pastas "sem acesso" para o t.TempDir conseguir apagar.
func destrava(dir string) {
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if d != nil && d.IsDir() {
			_ = os.Chmod(p, 0o755)
		}
		return nil
	})
}

// rodaSandbox roda o sandbox-instalacao.sh de scriptDir com TMPDIR e FORGE_DEV dados.
func rodaSandbox(t *testing.T, scriptDir, tmp, forgeDev string, args ...string) (string, error) {
	t.Helper()
	c := exec.Command("bash", append([]string{filepath.Join(scriptDir, "sandbox-instalacao.sh")}, args...)...)
	c.Env = append(os.Environ(), "TMPDIR="+tmp, "FORGE_DEV="+forgeDev)
	out, err := c.CombinedOutput()
	return string(out), err
}

// forgeDevFalso grava em log a pasta e os argumentos de cada chamada.
func forgeDevFalso(t *testing.T, dir string) (bin, log string) {
	t.Helper()
	bin, log = filepath.Join(dir, "forge-dev"), filepath.Join(dir, "chamadas.log")
	sh := "#!/usr/bin/env bash\necho \"$(pwd -P) $*\" >> \"" + log + "\"\n"
	if err := os.WriteFile(bin, []byte(sh), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, log
}

// copiaSandbox põe uma cópia do sandbox-instalacao.sh em repo/scripts, simulando o repositório do forge.
func copiaSandbox(t *testing.T, repo string) {
	t.Helper()
	sh, err := os.ReadFile(filepath.Join(scriptsDir(t), "sandbox-instalacao.sh"))
	if err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Join(repo, "scripts"), 0o755)
	if err := os.WriteFile(filepath.Join(repo, "scripts", "sandbox-instalacao.sh"), sh, 0o755); err != nil {
		t.Fatal(err)
	}
}

func scriptsDir(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestSandboxCriaCenarios(t *testing.T) {
	raiz, _ := filepath.EvalSymlinks(t.TempDir())
	tmp := filepath.Join(raiz, "tmp")
	_ = os.MkdirAll(tmp, 0o755)
	t.Cleanup(func() { destrava(raiz) })
	bin, log := forgeDevFalso(t, raiz)
	out, err := rodaSandbox(t, scriptsDir(t), tmp, bin, "todos", "--sem-interacao")
	if err != nil {
		t.Fatalf("todos --sem-interacao deveria sair 0: %v %s", err, out)
	}
	base := filepath.Join(tmp, "forge-sandbox")
	for _, p := range []string{
		"um-projeto/.git", "um-projeto/go.mod",
		"monorepo/.git", "monorepo/apps/web/package.json", "monorepo/apps/api/go.mod",
		"varios-repositorios/web/.git", "varios-repositorios/api/.git",
		"referencias/projeto/.git", "referencias/refs/padroes-go/.git", "referencias/refs/design-node/.git",
	} {
		if _, err := os.Stat(filepath.Join(base, p)); err != nil {
			t.Errorf("cenário sem %s: %v", p, err)
		}
	}
	if info, err := os.Stat(filepath.Join(base, "referencias/refs/sem-acesso")); err != nil || info.Mode().Perm() != 0 {
		t.Errorf("a referência sem acesso deveria ter permissão 000: %v %v", info, err)
	}
	for _, want := range []string{"pasta: " + filepath.Join(base, "um-projeto"), "comando: cd", "init .", "sem acesso"} {
		if !strings.Contains(out, want) {
			t.Errorf("saída sem %q: %s", want, out)
		}
	}
	chamadas, _ := os.ReadFile(log)
	for _, dir := range []string{"um-projeto", "monorepo", "varios-repositorios", "referencias/projeto"} {
		if !strings.Contains(string(chamadas), filepath.Join(base, dir)+" init . --yes\n") {
			t.Errorf("forge-dev init . --yes não rodou em %s: %s", dir, chamadas)
		}
	}
	if out, err := rodaSandbox(t, scriptsDir(t), tmp, bin, "monorepo", "--limpar"); err != nil {
		t.Fatalf("--limpar de um cenário deveria sair 0: %v %s", err, out)
	}
	if _, err := os.Stat(filepath.Join(base, "monorepo")); err == nil {
		t.Error("monorepo --limpar deveria apagar o cenário")
	}
	if _, err := os.Stat(filepath.Join(base, "um-projeto")); err != nil {
		t.Error("monorepo --limpar não deveria apagar outro cenário")
	}
}

func TestSandboxRecusaArgumentoDesconhecido(t *testing.T) {
	raiz := t.TempDir()
	for _, args := range [][]string{{}, {"outro"}, {"um-projeto", "--forca"}} {
		out, err := rodaSandbox(t, scriptsDir(t), raiz, "", args...)
		if err == nil || !strings.Contains(out, "uso:") {
			t.Errorf("%v deveria recusar com o uso: %v %s", args, err, out)
		}
	}
	if _, err := os.Stat(filepath.Join(raiz, "forge-sandbox")); err == nil {
		t.Error("argumento inválido não deveria criar o sandbox")
	}
}

func TestSandboxSemInteracaoExigeBinario(t *testing.T) {
	raiz := t.TempDir()
	out, err := rodaSandbox(t, scriptsDir(t), raiz, filepath.Join(raiz, "nao-existe"), "um-projeto", "--sem-interacao")
	if err == nil || !strings.Contains(out, "scripts/forge-dev.sh") {
		t.Fatalf("sem binário deveria recusar com a dica do forge-dev.sh: %v %s", err, out)
	}
}

func TestSandboxNaoEscreveForaDoTmp(t *testing.T) {
	raiz, _ := filepath.EvalSymlinks(t.TempDir())
	tmp, fora := filepath.Join(raiz, "tmp"), filepath.Join(raiz, "fora")
	_ = os.MkdirAll(tmp, 0o755)
	_ = os.MkdirAll(fora, 0o755)
	_ = os.WriteFile(filepath.Join(fora, "sentinela"), []byte("intacto"), 0o644)
	t.Cleanup(func() { destrava(raiz) })
	bin, log := forgeDevFalso(t, fora)
	_ = os.WriteFile(log, nil, 0o644)

	t.Run("cenarios e limpar ficam no TMPDIR", func(t *testing.T) {
		antes := fotografa(t, fora)
		if out, err := rodaSandbox(t, scriptsDir(t), tmp, bin, "todos"); err != nil {
			t.Fatalf("todos: %v %s", err, out)
		}
		if out, err := rodaSandbox(t, scriptsDir(t), tmp, bin, "--limpar"); err != nil {
			t.Fatalf("--limpar: %v %s", err, out)
		}
		if !reflect.DeepEqual(antes, fotografa(t, fora)) {
			t.Error("o sandbox mexeu fora de $TMPDIR/forge-sandbox/")
		}
		if ents, _ := os.ReadDir(tmp); len(ents) != 0 {
			t.Errorf("--limpar deveria deixar o TMPDIR vazio: %v", ents)
		}
	})

	t.Run("recusa forge-sandbox como link simbolico", func(t *testing.T) {
		link := filepath.Join(tmp, "forge-sandbox")
		if err := os.Symlink(fora, link); err != nil {
			t.Fatal(err)
		}
		defer os.Remove(link)
		antes := fotografa(t, fora)
		for _, args := range [][]string{{"um-projeto"}, {"--limpar"}} {
			out, err := rodaSandbox(t, scriptsDir(t), tmp, bin, args...)
			if err == nil || !strings.Contains(out, "recusado") {
				t.Errorf("%v deveria recusar o link: %v %s", args, err, out)
			}
		}
		if !reflect.DeepEqual(antes, fotografa(t, fora)) {
			t.Error("o sandbox seguiu o link e mexeu fora do TMPDIR")
		}
	})

	t.Run("recusa cenario como link simbolico", func(t *testing.T) {
		base := filepath.Join(tmp, "forge-sandbox")
		_ = os.MkdirAll(base, 0o755)
		defer os.RemoveAll(base)
		if err := os.Symlink(fora, filepath.Join(base, "um-projeto")); err != nil {
			t.Fatal(err)
		}
		antes := fotografa(t, fora)
		for _, args := range [][]string{{"um-projeto"}, {"um-projeto", "--limpar"}} {
			out, err := rodaSandbox(t, scriptsDir(t), tmp, bin, args...)
			if err == nil || !strings.Contains(out, "recusado") {
				t.Errorf("%v deveria recusar o link: %v %s", args, err, out)
			}
		}
		if !reflect.DeepEqual(antes, fotografa(t, fora)) {
			t.Error("o sandbox seguiu o link do cenário e mexeu fora do TMPDIR")
		}
	})

	t.Run("recusa TMPDIR dentro do repositorio do forge", func(t *testing.T) {
		repo := filepath.Join(raiz, "repo")
		copiaSandbox(t, repo)
		out, err := rodaSandbox(t, filepath.Join(repo, "scripts"), repo, bin, "um-projeto")
		if err == nil || !strings.Contains(out, "dentro do repositório") {
			t.Errorf("TMPDIR no repositório deveria recusar: %v %s", err, out)
		}
		if _, err := os.Stat(filepath.Join(repo, "forge-sandbox")); err == nil {
			t.Error("o sandbox gravou dentro do repositório do forge")
		}
	})

	t.Run("recusa repositorio dentro do sandbox", func(t *testing.T) {
		base := filepath.Join(tmp, "forge-sandbox")
		repo := filepath.Join(base, "repo")
		copiaSandbox(t, repo)
		defer os.RemoveAll(base)
		for _, args := range [][]string{{"--limpar"}, {"um-projeto"}} {
			out, err := rodaSandbox(t, filepath.Join(repo, "scripts"), tmp, bin, args...)
			if err == nil || !strings.Contains(out, "recusado:") {
				t.Errorf("%v com o repositório dentro do sandbox deveria recusar: %v %s", args, err, out)
			}
		}
		if _, err := os.Stat(filepath.Join(repo, "scripts", "sandbox-instalacao.sh")); err != nil {
			t.Error("o --limpar apagou o repositório do forge")
		}
	})

	t.Run("recusa log do init como link simbolico", func(t *testing.T) {
		base := filepath.Join(tmp, "forge-sandbox")
		_ = os.MkdirAll(base, 0o755)
		defer os.RemoveAll(base)
		alvo := filepath.Join(fora, "sentinela")
		if err := os.Symlink(alvo, filepath.Join(base, "um-projeto.init.log")); err != nil {
			t.Fatal(err)
		}
		out, err := rodaSandbox(t, scriptsDir(t), tmp, bin, "um-projeto", "--sem-interacao")
		if err == nil || !strings.Contains(out, "recusado:") {
			t.Errorf("log como link deveria recusar: %v %s", err, out)
		}
		if b, _ := os.ReadFile(alvo); string(b) != "intacto" {
			t.Errorf("o log seguiu o link e sobrescreveu um arquivo de fora: %q", b)
		}
	})

	t.Run("recusa sandbox de outro dono", func(t *testing.T) {
		if os.Geteuid() != 0 {
			t.Skip("simular outro dono exige root (chown)")
		}
		base := filepath.Join(tmp, "forge-sandbox")
		_ = os.MkdirAll(base, 0o755)
		defer os.RemoveAll(base)
		if err := os.Chown(base, 65534, 65534); err != nil {
			t.Skip("chown indisponível:", err)
		}
		out, err := rodaSandbox(t, scriptsDir(t), tmp, bin, "um-projeto")
		if err == nil || !strings.Contains(out, "não pertence") {
			t.Errorf("sandbox de outro dono deveria recusar: %v %s", err, out)
		}
	})

	if b, _ := os.ReadFile(log); len(b) != 0 {
		t.Errorf("sem --sem-interacao o forge-dev não deveria rodar: %s", b)
	}
}

func TestForgeDevNaoSubstituiForge(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go ausente")
	}
	raiz := t.TempDir()
	repo, path, npm := filepath.Join(raiz, "repo"), filepath.Join(raiz, "bin"), filepath.Join(raiz, "npm")
	sh, err := os.ReadFile(filepath.Join(scriptsDir(t), "forge-dev.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{filepath.Join(repo, "scripts"), filepath.Join(repo, "cmd", "forge-sdd"), path, filepath.Join(npm, "bin")} {
		_ = os.MkdirAll(d, 0o755)
	}
	_ = os.WriteFile(filepath.Join(repo, "scripts", "forge-dev.sh"), sh, 0o755)
	_ = os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	_ = os.WriteFile(filepath.Join(repo, "cmd", "forge-sdd", "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644)
	_ = os.WriteFile(filepath.Join(path, "forge"), []byte("#!/bin/sh\necho npm\n"), 0o755)
	_ = os.WriteFile(filepath.Join(npm, "bin", "forge"), []byte("#!/bin/sh\necho npm\n"), 0o755)

	antesRepo, antesPath, antesNpm := fotografa(t, repo), fotografa(t, path), fotografa(t, npm)
	c := exec.Command("bash", filepath.Join(repo, "scripts", "forge-dev.sh"))
	c.Dir = raiz
	c.Env = append(os.Environ(), "PATH="+path+string(os.PathListSeparator)+os.Getenv("PATH"),
		"NPM_CONFIG_PREFIX="+npm, "GOWORK=off", "GOFLAGS=")
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("forge-dev.sh deveria sair 0: %v %s", err, out)
	}
	if primeira, _, _ := strings.Cut(string(out), "\n"); !strings.Contains(primeira, "binário de teste") {
		t.Errorf("a primeira linha deveria avisar binário de teste: %q", primeira)
	}
	if info, err := os.Stat(filepath.Join(repo, ".forge-dev", "bin", "forge-dev")); err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("binário de teste ausente ou sem execução: %v", err)
	}
	if !reflect.DeepEqual(antesPath, fotografa(t, path)) || !reflect.DeepEqual(antesNpm, fotografa(t, npm)) {
		t.Error("forge-dev.sh mexeu no PATH ou no prefixo do npm")
	}
	depois := fotografa(t, repo)
	for p := range depois {
		if !strings.HasPrefix(p, filepath.Join(repo, ".forge-dev")) {
			if _, ok := antesRepo[p]; !ok {
				t.Errorf("forge-dev.sh gravou fora de .forge-dev/: %s", p)
			}
		}
	}
	if ents, _ := os.ReadDir(raiz); len(ents) != 3 {
		t.Errorf("forge-dev.sh gravou fora do repositório: %v", ents)
	}
}
