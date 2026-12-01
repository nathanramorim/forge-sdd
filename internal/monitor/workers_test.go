package monitor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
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
	return RegistroWorker{Nome: nome, Papel: papel, PID: pid, Versao: versao, Bin: "/usr/local/bin/forge-sdd", IniciadoEm: time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)}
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
	assert.True(t, strings.HasPrefix(m[103].Comando, "/opt/forge/forge-sdd worker --role builder --dir "), "o comando vai junto, para o usuário fechar à mão")
	assert.LessOrEqual(t, len([]rune(m[103].Comando)), maxComando, "curto")
	assert.Equal(t, "a b", comandoCurto("a\x1b b\x07"), "sem caracteres de controle")
	for pid, w := range m {
		w.Comando = ""
		m[pid] = w
	}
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
	assert.Len(t, m, 2, "o shell 600 só embrulha o worker 601: não conta em dobro")
	n, err := ActiveWorkers(proj, runner)
	require.NoError(t, err)
	assert.Equal(t, len(ativos), n, "a contagem usa o mesmo critério e também não pega o irmão")
}

func TestComandoCitaDiretorio(t *testing.T) {
	for cmd, want := range map[string]bool{
		"forge-sdd worker --dir /x/proj":           true,
		"forge-sdd worker --dir /x/proj/":          true,
		"forge-sdd worker --dir=/x/proj":           true,
		"bash -c cd '/x/proj' && forge-sdd":        true,
		`bash -c cd "/x/proj";forge-sdd`:           true,
		"bash -c cd /x/proj; forge-sdd":            true,
		"forge-sdd worker --dir /x/proj-2 /x/proj": true,
		// Irmãos que o ps achata com espaço, parêntese ou "&" depois do nome (reconferência #368).
		"bash -lc cd '/x/proj 2' && forge-sdd worker --role builder; exec bash": false,
		"forge-sdd worker --dir /x/proj copy":                                   false,
		"bash -lc cd '/x/proj (1)' && forge-sdd worker --role builder":          false,
		"bash -lc cd '/x/proj&co' && forge-sdd worker --role builder":           false,
		"bash -c cd /x/proj&& forge-sdd":                                        false,
		"forge-sdd worker --dir=/x/proj --once":                                 false,
		`bash -c cd '/x/proj" && x`:                                             false,
		"forge-sdd worker --dir /x/proj-2":                                      false,
		"forge-sdd worker --dir /x/projeto":                                     false,
		"forge-sdd worker --dir /y/x/proj":                                      false,
		"forge-sdd worker":                                                      false,
	} {
		assert.Equal(t, want, comandoCitaDiretorio(cmd, "/x/proj"), cmd)
	}
	assert.False(t, comandoCitaDiretorio("qualquer", ""))
}

// TestWorkersAtivos_VeWorkerDoPainelTmux: no tmux do forge up, o PID do painel é o próprio worker
// (o shell faz exec) e o ps dá a ele o título do painel como papel, sem "despachante".
func TestWorkersAtivos_VeWorkerDoPainelTmux(t *testing.T) {
	base := t.TempDir()
	proj, outro := filepath.Join(base, "proj"), filepath.Join(base, "proj-2")
	sessao, sessaoOutra := layout.TmuxSessionName(proj), layout.TmuxSessionName(outro)
	ps := "PID PPID %CPU RSS ELAPSED COMMAND\n" +
		"700 1 0.0 1000 01:00 tmux new-session -d -s " + sessao + "\n" +
		"710 700 0.0 1000 01:00 claude -n forge-discovery\n" +
		"720 700 0.0 1000 01:00 /opt/forge 5/bin/forge-sdd worker --role builder --name forge-builder --cli claude --deliver =" + sessao + ":forge:proj.1\n" +
		"730 700 0.0 1000 01:00 bash -c cd '" + proj + "' && /usr/local/bin/forge-sdd worker --role reviewer\n" +
		"731 730 0.0 1000 01:00 /usr/local/bin/forge-sdd worker --role reviewer --name forge-reviewer\n" +
		// Painel de outro projeto, com o mesmo título.
		"820 700 0.0 1000 01:00 /usr/local/bin/forge-sdd worker --role builder --name forge-builder\n"
	panes := sessao + "|710|forge-discovery|forge:proj\n" +
		sessao + "|720|forge-builder-ctl|forge-ctl\n" +
		sessao + "|730|forge-reviewer-ctl|forge-ctl\n" +
		sessaoOutra + "|820|forge-builder-ctl|forge-ctl\n"
	runner := func(name string, args ...string) ([]byte, error) {
		switch {
		case name == "ps":
			return []byte(ps), nil
		case name == "tmux" && len(args) > 0 && args[0] == "list-panes":
			return []byte(panes), nil
		}
		return nil, syscall.ENOENT
	}
	r720 := registro("forge-builder", "builder", 720, "5.3.1-beta")
	r720.Bin = "/opt/forge 5/bin/forge-sdd"
	require.NoError(t, GravarRegistro(proj, r720))

	ativos, err := WorkersAtivos(proj, runner)
	require.NoError(t, err)
	m := porPID(ativos)
	require.Contains(t, m, 720, "o painel forge-builder-ctl do projeto é o worker")
	assert.Equal(t, "builder", m[720].Papel)
	assert.Equal(t, "5.3.1-beta", m[720].Versao)
	assert.Equal(t, OrigemRegistro, m[720].Origem)
	require.Contains(t, m, 731, "o worker filho do shell do painel conta")
	assert.Equal(t, "reviewer", m[731].Papel)
	assert.Equal(t, "/usr/local/bin/forge-sdd", m[731].Bin)
	assert.NotContains(t, m, 730, "o shell do painel não conta em dobro")
	assert.NotContains(t, m, 710, "o agente da Discovery não é worker")
	assert.NotContains(t, m, 820, "o painel de outro projeto não conta")
	assert.Len(t, m, 2)
	assert.Len(t, WorkersDeOutraVersao(ativos, "5.3.5-beta"), 2, "o 720 é de outra versão e o 731 é anterior")

	n, err := ActiveWorkersPorPapel(proj, layout.RoleBuilder, runner)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
}

func TestWorkerDoComando(t *testing.T) {
	for cmd, papel := range map[string]string{
		"/usr/local/bin/forge-sdd worker --role builder":            "builder",
		"forge worker --role=reviewer --once":                       "reviewer",
		"/opt/forge 5/bin/forge-sdd worker --name x --role builder": "builder",
		"bash -c cd /p && forge-sdd worker --role builder":          "",
		"node /npm/bin/run.js worker --role builder":                "",
		"/usr/local/bin/forge-sdd worker --role lider":              "",
		"/usr/local/bin/forge-sdd queue next":                       "",
		"worker --role builder":                                     "",
		"/usr/local/bin/forge-sdd worker":                           "",
	} {
		p, _, ok := workerDoComando(cmd)
		assert.Equal(t, papel, p, cmd)
		assert.Equal(t, papel != "", ok, cmd)
	}
}

// O registro vale sem o casamento por texto: o worker que só fez cd no projeto (sem --dir) entra
// pelo registro, desde que o PID esteja vivo e o comando ainda seja de worker.
func TestWorkersAtivos_RegistroNaoDependeDoTexto(t *testing.T) {
	dir := t.TempDir()
	ps := "PID PPID %CPU RSS ELAPSED COMMAND\n" +
		"900 1 0.0 1000 01:00 /usr/local/bin/forge-sdd worker --role builder --name forge-builder\n" +
		"901 1 0.0 1000 01:00 /usr/bin/vim notas.txt\n"
	runner := func(name string, _ ...string) ([]byte, error) {
		if name == "ps" {
			return []byte(ps), nil
		}
		return nil, syscall.ENOENT
	}
	require.NoError(t, GravarRegistro(dir, registro("forge-builder", "builder", 900, "5.3.5-beta")))
	require.NoError(t, GravarRegistro(dir, registro("forge-reviewer", "reviewer", 901, "5.3.5-beta")))
	ativos, err := WorkersAtivos(dir, runner)
	require.NoError(t, err)
	require.Len(t, ativos, 1, "o PID 901 virou outro programa: o registro dele não conta")
	assert.Equal(t, 900, ativos[0].PID)
	assert.Equal(t, OrigemRegistro, ativos[0].Origem)
}

// Registro deste projeto cujo PID foi reaproveitado por um worker forge de outro projeto: o
// comando é de worker, mas o início não bate com iniciado_em. Não conta como worker deste projeto.
func TestWorkersAtivos_PIDReaproveitadoPorWorkerDeOutroProjetoNaoConta(t *testing.T) {
	base := t.TempDir()
	proj, outro := filepath.Join(base, "proj"), filepath.Join(base, "outro")
	ps := "PID PPID %CPU RSS ELAPSED COMMAND\n" +
		"900 1 0.0 1000 01:00 /usr/local/bin/forge-sdd worker --role builder --dir " + outro + "\n" +
		"901 1 0.0 1000 01:00 /opt/outro/forge-sdd worker --role reviewer --dir " + outro + "\n"
	runner := func(name string, _ ...string) ([]byte, error) {
		if name == "ps" {
			return []byte(ps), nil
		}
		return nil, syscall.ENOENT
	}
	velho := registro("forge-builder", "builder", 900, "5.3.5-beta")
	velho.IniciadoEm = time.Now().Add(-3 * time.Hour).UTC().Format(time.RFC3339) // o worker antigo deste projeto
	require.NoError(t, GravarRegistro(proj, velho))
	outroBin := registro("forge-reviewer", "reviewer", 901, "5.3.5-beta") // início bate, binário não
	require.NoError(t, GravarRegistro(proj, outroBin))

	ativos, err := WorkersAtivos(proj, runner)
	require.NoError(t, err)
	assert.Empty(t, ativos, "PID reaproveitado (início ou binário diferentes) não é worker deste projeto")
	n, err := ActiveWorkers(proj, runner)
	require.NoError(t, err)
	assert.Zero(t, n, "nem entra na contagem do dispatch e do doctor")
}

func TestMesmoProcesso(t *testing.T) {
	orig := agora
	agora = func() time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { agora = orig })
	r := RegistroWorker{IniciadoEm: "2026-12-01T11:00:00Z", Bin: "/usr/local/bin/forge-sdd"}
	p := rawProc{Elapsed: "01:00:03"}
	assert.True(t, mesmoProcesso(r, p, "/usr/local/bin/forge-sdd"), "3 s de diferença")
	assert.True(t, mesmoProcesso(r, p, "forge-sdd"), "binário relativo no ps: não compara o caminho")
	assert.False(t, mesmoProcesso(r, p, "/opt/outro/forge-sdd"), "binário diferente")
	assert.False(t, mesmoProcesso(r, rawProc{Elapsed: "59:00"}, "/usr/local/bin/forge-sdd"), "começou 1 min depois do registro")
	assert.False(t, mesmoProcesso(r, rawProc{Elapsed: "1-00:00:00"}, "/usr/local/bin/forge-sdd"), "começou um dia antes")
	assert.False(t, mesmoProcesso(r, rawProc{Elapsed: "lixo"}, "/usr/local/bin/forge-sdd"), "sem etime não prova")
	assert.False(t, mesmoProcesso(RegistroWorker{}, p, "/usr/local/bin/forge-sdd"), "sem iniciado_em não prova")
}

func TestParseEtime(t *testing.T) {
	for in, want := range map[string]time.Duration{
		"01:00":      time.Minute,
		"2:15:00":    2*time.Hour + 15*time.Minute,
		"1-02:03:04": 26*time.Hour + 3*time.Minute + 4*time.Second,
		"  00:05  ":  5 * time.Second,
	} {
		got, ok := parseEtime(in)
		assert.True(t, ok, in)
		assert.Equal(t, want, got, in)
	}
	for _, in := range []string{"", "5", "a:b", "1:2:3:4", "x-01:00", "-1:00"} {
		_, ok := parseEtime(in)
		assert.False(t, ok, in)
	}
}

func TestWorkerDoComando_SoOBinarioDoForge(t *testing.T) {
	for _, cmd := range []string{
		`claude "rode forge worker --role builder"`,
		"claude rode forge worker --role builder",
		"/usr/bin/python3 worker --role builder",
		"sh -c /usr/local/bin/forge-sdd worker --role builder",
	} {
		_, _, ok := workerDoComando(cmd)
		assert.False(t, ok, cmd)
	}
	for _, cmd := range []string{
		"forge worker --role builder",
		"/h/.cache/forge-sdd/5.3.5-beta/forge-sdd worker --role reviewer",
		"C:/forge/forge-sdd.exe worker --role builder",
	} {
		_, _, ok := workerDoComando(cmd)
		assert.True(t, ok, cmd)
	}
}
