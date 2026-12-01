package monitor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// psFalso devolve um CommandRunner com ps falso e sem tmux (TST-04). Cada processo é
// (pid, comando); o --dir do projeto é acrescentado para o processo contar como dele.
func psFalso(dir string, procs map[int]string) CommandRunner {
	out := "PID PPID %CPU RSS ELAPSED COMMAND\n"
	for pid, cmd := range procs {
		out += strconv.Itoa(pid) + " 1 0.0 1000 01:00 " + cmd + " --dir " + dir + "\n"
	}
	return func(name string, _ ...string) ([]byte, error) {
		if name == "ps" {
			return []byte(out), nil
		}
		return nil, syscall.ENOENT
	}
}

func registro(nome, papel string, pid int, versao string) RegistroWorker {
	return RegistroWorker{Nome: nome, Papel: papel, PID: pid, Versao: versao, Bin: "/usr/local/bin/forge-sdd", IniciadoEm: "2026-12-01T10:00:00Z"}
}

func porPID(ativos []WorkerAtivo) map[int]WorkerAtivo {
	m := map[int]WorkerAtivo{}
	for _, w := range ativos {
		m[w.PID] = w
	}
	return m
}

func TestRegistroWorker_GravaEApaga(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, GravarRegistro(dir, registro("forge-builder", "builder", os.Getpid(), "5.3.5-beta")))
	p := filepath.Join(dir, ".forge", "runtime", "workers", "forge-builder.json")
	data, err := os.ReadFile(p)
	require.NoError(t, err)
	var r RegistroWorker
	require.NoError(t, json.Unmarshal(data, &r))
	assert.Equal(t, 1, r.Schema)
	assert.Equal(t, os.Getpid(), r.PID)
	assert.Equal(t, "5.3.5-beta", r.Versao)
	assert.Equal(t, "/usr/local/bin/forge-sdd", r.Bin)
	info, err := os.Stat(p)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o644), info.Mode().Perm())

	require.NoError(t, ApagarRegistro(dir, "forge-builder"))
	_, err = os.Stat(p)
	assert.True(t, os.IsNotExist(err), "o registro some ao sair")
	assert.NoError(t, ApagarRegistro(dir, "forge-builder"), "apagar de novo não é erro")
}

func TestApagarRegistro_SoApagaOProprio(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dirRegistros(dir), "forge-builder.json")
	outro := os.Getpid() + 1
	require.NoError(t, GravarRegistro(dir, registro("forge-builder", "builder", outro, "5.3.5-beta")))
	require.NoError(t, ApagarRegistro(dir, "forge-builder"))
	data, err := os.ReadFile(p)
	require.NoError(t, err, "o registro de outro worker de mesmo nome não pode sumir")
	var r RegistroWorker
	require.NoError(t, json.Unmarshal(data, &r))
	assert.Equal(t, outro, r.PID)

	require.NoError(t, os.WriteFile(p, []byte("{"), 0o644))
	require.NoError(t, ApagarRegistro(dir, "forge-builder"))
	_, err = os.Stat(p)
	assert.NoError(t, err, "registro ilegível não é apagado")

	require.NoError(t, GravarRegistro(dir, registro("forge-builder", "builder", os.Getpid(), "5.3.5-beta")))
	require.NoError(t, ApagarRegistro(dir, "forge-builder"))
	_, err = os.Stat(p)
	assert.True(t, os.IsNotExist(err), "o próprio registro sai")
}

func TestLerRegistros_PapelInvalidoViraVazio(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, GravarRegistro(dir, registro("forge-x", "admin", 301, "5.3.5-beta")))
	require.NoError(t, GravarRegistro(dir, registro("forge-y", "reviewer", 302, "5.3.5-beta")))
	regs := lerRegistros(dir)
	assert.Empty(t, regs[301].Papel, "papel fora de builder/reviewer é tratado como vazio")
	assert.Equal(t, "reviewer", regs[302].Papel)
}

func TestGravarRegistro_NomeInvalidoRecusa(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "projeto")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	for _, nome := range []string{"../fora", "../../fora", "..", ".", "a/b", "", "forge builder"} {
		assert.Error(t, GravarRegistro(dir, registro(nome, "builder", 1, "5.3.5-beta")), "nome %q", nome)
		assert.Error(t, ApagarRegistro(dir, nome), "nome %q", nome)
	}
	for _, r := range []RegistroWorker{
		registro("forge-builder", "builder", 1, "5.3.5\x1b[31m"),
		registro("forge-builder", "builder", 1, ""),
		registro("forge-builder", "builder", 0, "5.3.5-beta"),
		{Nome: "forge-builder", PID: 1, Versao: "5.3.5-beta", Bin: "relativo/forge-sdd"},
	} {
		assert.Error(t, GravarRegistro(dir, r), "registro %+v", r)
	}
	var arquivos []string
	require.NoError(t, filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			arquivos = append(arquivos, p)
		}
		return err
	}))
	assert.Empty(t, arquivos, "nenhum arquivo pode ser criado, dentro ou fora de .forge/runtime/workers")
}

func TestWorkersAtivos_RegistroCaminhoEAnterior(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, GravarRegistro(dir, registro("forge-builder", "builder", 101, "5.3.5-beta")))
	runner := psFalso(dir, map[int]string{
		101: "/usr/local/bin/forge-sdd worker --role builder",
		102: "/h/.cache/forge-sdd/5.3.1-beta/forge-sdd worker --role reviewer",
		103: "/opt/forge/forge-sdd worker --role builder",
		104: "/usr/local/bin/forge-sdd status",
	})
	ativos, err := WorkersAtivos(dir, runner)
	require.NoError(t, err)
	m := porPID(ativos)
	require.Len(t, m, 3, "o processo que não é worker não entra")
	assert.Equal(t, WorkerAtivo{Nome: "forge-builder", Papel: "builder", Versao: "5.3.5-beta", Bin: "/usr/local/bin/forge-sdd", PID: 101, Origem: OrigemRegistro}, m[101])
	assert.Equal(t, WorkerAtivo{Nome: "forge-reviewer", Papel: "reviewer", Versao: "5.3.1-beta", Bin: "/h/.cache/forge-sdd/5.3.1-beta/forge-sdd", PID: 102, Origem: OrigemCaminho}, m[102])
	assert.Equal(t, WorkerAtivo{Nome: "forge-builder", Papel: "builder", Bin: "/opt/forge/forge-sdd", PID: 103, Origem: OrigemAnterior}, m[103])

	n, err := ActiveWorkersPorPapel(dir, "builder", runner)
	require.NoError(t, err)
	assert.Equal(t, 2, n, "ActiveWorkersPorPapel conta a partir de WorkersAtivos")
}

func TestWorkersAtivos_RegistroDePIDMortoIgnorado(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, GravarRegistro(dir, registro("forge-builder", "builder", 999, "5.3.5-beta")))
	require.NoError(t, os.WriteFile(filepath.Join(dirRegistros(dir), "lixo.json"), []byte("{"), 0o644))
	ativos, err := WorkersAtivos(dir, psFalso(dir, map[int]string{
		201: "/opt/forge/forge-sdd worker --role builder",
	}))
	require.NoError(t, err)
	require.Len(t, ativos, 1)
	assert.Equal(t, 201, ativos[0].PID)
	assert.Equal(t, OrigemAnterior, ativos[0].Origem, "o registro do PID 999 não pode ser atribuído a outro processo")
	for _, w := range ativos {
		assert.NotEqual(t, 999, w.PID, "registro de PID morto não conta")
	}

	vazio, err := WorkersAtivos(dir, psFalso(dir, nil))
	require.NoError(t, err)
	assert.Empty(t, vazio, "sem processo vivo, nenhum registro conta")
}

func TestWorkersDeOutraVersao_MesmaVersaoVazio(t *testing.T) {
	ativos := []WorkerAtivo{
		{Nome: "forge-builder", PID: 1, Versao: "5.3.5-beta", Origem: OrigemRegistro},
		{Nome: "forge-reviewer", PID: 2, Versao: "5.3.5-beta", Origem: OrigemCaminho},
		{Nome: "forge-builder", PID: 3, Versao: "dev", Origem: OrigemRegistro},
	}
	assert.Empty(t, WorkersDeOutraVersao(ativos, "5.3.5-beta"), "mesma versão (ou dev) não é diferente")
	assert.Empty(t, WorkersDeOutraVersao(nil, "5.3.5-beta"))
	assert.Empty(t, WorkersDeOutraVersao(ativos[:2], "dev"), "binário dev não compara")

	com := append(ativos,
		WorkerAtivo{PID: 4, Versao: "5.3.1-beta", Origem: OrigemCaminho},
		WorkerAtivo{PID: 5, Versao: "5.3.6-beta", Origem: OrigemRegistro},
		WorkerAtivo{PID: 6, Origem: OrigemAnterior},
	)
	m := porPID(WorkersDeOutraVersao(com, "5.3.5-beta"))
	assert.Len(t, m, 3)
	for _, pid := range []int{4, 5, 6} {
		assert.Contains(t, m, pid)
	}
	assert.Len(t, WorkersDeOutraVersao(com, "dev"), 1, "com binário dev só o anterior conta")
}

func TestVersoesAntigasNoCache_SoLeNomes(t *testing.T) {
	cache := filepath.Join(t.TempDir(), "forge-sdd")
	for _, v := range []string{"5.3.5-beta", "5.3.1-beta", "5.0.0", "5.3.6-beta", "lixo"} {
		require.NoError(t, os.MkdirAll(filepath.Join(cache, v), 0o755))
	}
	exe := filepath.Join(cache, "5.3.5-beta", "forge-sdd")
	assert.Equal(t, 2, VersoesAntigasNoCache(exe, "5.3.5-beta"))
	assert.Zero(t, VersoesAntigasNoCache("/usr/local/bin/forge-sdd", "5.3.5-beta"), "fora do cache")
	assert.Zero(t, VersoesAntigasNoCache(exe, "dev"))
	assert.Zero(t, VersoesAntigasNoCache("/nao/existe/forge-sdd/5.3.5-beta/forge-sdd", "5.3.5-beta"), "falha de leitura é silenciosa")
}

func TestWorkersAtivos_ProjetoIrmaoComPrefixoNaoConta(t *testing.T) {
	base := t.TempDir()
	proj, irmao := filepath.Join(base, "proj"), filepath.Join(base, "proj-2")
	ps := "PID PPID %CPU RSS ELAPSED COMMAND\n" +
		// Projeto irmão: o shell do painel e o worker filho, sem citar /proj por inteiro.
		"500 1 0.0 1000 01:00 bash -c cd " + irmao + " && forge-sdd worker --role builder\n" +
		"501 500 0.0 1000 01:00 forge-sdd worker --role builder --name forge-builder\n" +
		"510 1 0.0 1000 01:00 /usr/local/bin/forge-sdd worker --role reviewer --dir " + irmao + "/sub\n" +
		"520 1 0.0 1000 01:00 /usr/local/bin/forge-sdd worker --role reviewer --dir /outro" + proj + "\n" +
		// Projeto certo, citado com aspas e com "=".
		"600 1 0.0 1000 01:00 bash -c cd '" + proj + "' && forge-sdd worker --role builder\n" +
		"601 600 0.0 1000 01:00 forge-sdd worker --role builder --name forge-builder\n" +
		"610 1 0.0 1000 01:00 /usr/local/bin/forge-sdd worker --role reviewer --dir=" + proj + "\n"
	runner := func(name string, _ ...string) ([]byte, error) {
		if name == "ps" {
			return []byte(ps), nil
		}
		return nil, syscall.ENOENT
	}
	ativos, err := WorkersAtivos(proj, runner)
	require.NoError(t, err)
	m := porPID(ativos)
	for _, pid := range []int{500, 501, 510, 520} {
		assert.NotContains(t, m, pid, "pid %d é do projeto irmão (prefixo do caminho)", pid)
	}
	for _, pid := range []int{601, 610} {
		assert.Contains(t, m, pid, "pid %d é do projeto", pid)
	}
	for pid := range m {
		assert.Contains(t, []int{600, 601, 610}, pid, "só processos do projeto")
	}
	n, err := ActiveWorkers(proj, runner)
	require.NoError(t, err)
	assert.Equal(t, len(ativos), n, "a contagem usa o mesmo critério e também não pega o irmão")
}

func TestComandoCitaDiretorio(t *testing.T) {
	for cmd, want := range map[string]bool{
		"forge-sdd worker --dir /x/proj":           true,
		"forge-sdd worker --dir /x/proj/":          true,
		"forge-sdd worker --dir=/x/proj --once":    true,
		"bash -c cd '/x/proj' && forge-sdd":        true,
		`bash -c cd "/x/proj";forge-sdd`:           true,
		"bash -c cd /x/proj&& forge-sdd":           true,
		"forge-sdd worker --dir /x/proj-2":         false,
		"forge-sdd worker --dir /x/projeto":        false,
		"forge-sdd worker --dir /y/x/proj":         false,
		"forge-sdd worker --dir /x/proj-2 /x/proj": true,
		"forge-sdd worker":                         false,
	} {
		assert.Equal(t, want, comandoCitaDiretorio(cmd, "/x/proj"), cmd)
	}
	assert.False(t, comandoCitaDiretorio("qualquer", ""))
}
