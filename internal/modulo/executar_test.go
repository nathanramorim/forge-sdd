package modulo

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// O módulo falso é o próprio binário de teste: TestMain o reexecuta quando o primeiro argumento é
// marcaFalso. Nenhum binário de terceiros roda e nada usa a rede (TST-04).
const marcaFalso = "--modulo-falso"

type saidaFalsa struct {
	Env  []string `json:"env"`
	Args []string `json:"args"`
	Cwd  string   `json:"cwd"`
}

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == "evento" {
		moduloFalsoDeEvento()
	}
	if len(os.Args) > 3 && os.Args[1] == marcaFalso {
		cwd, _ := os.Getwd()
		data, _ := json.Marshal(saidaFalsa{Env: os.Environ(), Args: os.Args[4:], Cwd: cwd})
		_ = os.WriteFile(os.Args[2], data, 0o600)
		codigo, _ := strconv.Atoi(os.Args[3])
		os.Exit(codigo)
	}
	os.Exit(m.Run())
}

var (
	pacotesFalsos   = map[string][]byte{}
	pacotesFalsosMu sync.Mutex
)

// manifestoFalso gera o modulo.json do módulo falso com as permissões dadas.
func manifestoFalso(permissoes ...string) string {
	p, _ := json.Marshal(permissoes)
	return `{"contrato":{"min":1,"max":1},"nome":"quadro","versao":"1.0.0","binario":"quadro-bin","comandos":["quadro"],"permissoes":` + string(p) + `}`
}

// falsoAutorizado instala e autoriza o módulo falso numa raiz nova e devolve o Ativo.
func falsoAutorizado(t *testing.T, permissoes ...string) (Raiz, Ativo) {
	t.Helper()
	return falsoComManifesto(t, manifestoFalso(permissoes...))
}

// falsoComManifesto instala e autoriza o módulo falso com o manifesto dado.
func falsoComManifesto(t *testing.T, man string) (Raiz, Ativo) {
	t.Helper()
	pacotesFalsosMu.Lock()
	dados, ok := pacotesFalsos[man]
	if !ok {
		exe, err := os.Executable()
		require.NoError(t, err)
		bin, err := os.ReadFile(exe)
		require.NoError(t, err)
		dados = pacote(t, reg("modulo.json", man), reg("quadro-bin", string(bin)))
		pacotesFalsos[man] = dados
	}
	pacotesFalsosMu.Unlock()
	r := novaRaiz(t)
	caminho, sha := gravaPacote(t, dados)
	_, err := Instalar(r, caminho, sha, false, Opcoes{})
	require.NoError(t, err)
	require.NoError(t, Aprovar(r, "quadro", "1.0.0", humano(true)))
	inst, err := Verificar(r, "quadro", "1.0.0")
	require.NoError(t, err)
	return r, Ativo{Nome: "quadro", Versao: "1.0.0", Manifesto: inst.Manifesto}
}

// execFalso monta o Exec que reexecuta o binário de teste como módulo; a saída vai para o arquivo.
func execFalso(t *testing.T, ambiente []string, codigo int, args ...string) (Exec, string) {
	t.Helper()
	saida := filepath.Join(t.TempDir(), "saida.json")
	return Exec{
		Dir:      t.TempDir(),
		Args:     append([]string{marcaFalso, saida, strconv.Itoa(codigo)}, args...),
		Ambiente: ambiente,
	}, saida
}

func lerSaidaFalsa(t *testing.T, caminho string) saidaFalsa {
	t.Helper()
	data, err := os.ReadFile(caminho)
	require.NoError(t, err)
	var s saidaFalsa
	require.NoError(t, json.Unmarshal(data, &s))
	return s
}

func chavesDe(env []string) []string {
	var ks []string
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		ks = append(ks, k)
	}
	return ks
}

const constituicaoComQuadro = "| Módulos permitidos | quadro |\n"

func depsComTexto(local, base string, usar *contagem, r Raiz) Deps {
	return Deps{
		ConstituicaoLocal: func(string) (string, error) { return local, nil },
		ConstituicaoBase: func(string) (string, error) {
			usar.base++
			return base, nil
		},
		Raiz: func() (Raiz, error) {
			usar.raiz++
			return r, nil
		},
		Listar: func(x Raiz) ([]Item, error) {
			usar.listar++
			return Listar(x)
		},
		Verificar: func(x Raiz, n, v string) (Instalado, error) {
			usar.verificar++
			return Verificar(x, n, v)
		},
	}
}

type contagem struct{ base, raiz, listar, verificar int }

func (c contagem) total() int { return c.base + c.raiz + c.listar + c.verificar }

func TestCampoNenhumNaoTocaDiscoNemProcesso(t *testing.T) {
	r, _ := falsoAutorizado(t)
	var c contagem
	d := depsComTexto("| Módulos permitidos | nenhum |\n", constituicaoComQuadro, &c, r)
	assert.Empty(t, Ativos(t.TempDir(), d))
	assert.Zero(t, c.total(), "com `nenhum` nada além da leitura local da Constituição pode rodar: %+v", c)
}

func TestCampoAusenteVaiNenhumSemAviso(t *testing.T) {
	r, _ := falsoAutorizado(t)
	for _, local := range []string{"", "# Constituição\n| Campo | Valor |\n| Stack | go |\n"} {
		var c contagem
		d := depsComTexto(local, constituicaoComQuadro, &c, r)
		assert.Empty(t, Ativos(t.TempDir(), d))
		assert.Zero(t, c.total(), "campo ausente é nenhum: %+v", c)
	}
}

func TestAtivosSoComAsQuatroCondicoes(t *testing.T) {
	r, esperado := falsoAutorizado(t)
	var c contagem
	ativos := Ativos(t.TempDir(), depsComTexto(constituicaoComQuadro, constituicaoComQuadro, &c, r))
	require.Len(t, ativos, 1)
	assert.Equal(t, esperado.Nome, ativos[0].Nome)
	assert.Equal(t, "1.0.0", ativos[0].Versao)
}

func TestModuloNaoListadoNaConstituicaoNaoRoda(t *testing.T) {
	r, _ := falsoAutorizado(t)
	var c contagem
	// Instalado e autorizado, mas a Constituição lista outro nome.
	assert.Empty(t, Ativos(t.TempDir(), depsComTexto("| Módulos permitidos | outro |\n", "| Módulos permitidos | outro |\n", &c, r)))
	// A branch da feature acrescentou o módulo; a base não o lista: não roda (ADR-0022).
	assert.Empty(t, Ativos(t.TempDir(), depsComTexto(constituicaoComQuadro, "| Módulos permitidos | nenhum |\n", &c, r)))
	// A base lista, a árvore local não: também não.
	assert.Empty(t, Ativos(t.TempDir(), depsComTexto("| Módulos permitidos | nenhum |\n", constituicaoComQuadro, &c, r)))
	// Base ilegível: sem leitura não há módulo.
	d := depsComTexto(constituicaoComQuadro, "", &c, r)
	d.ConstituicaoBase = func(string) (string, error) { return "", errors.New("sem base") }
	assert.Empty(t, Ativos(t.TempDir(), d))
}

func TestModuloAusenteIgnoradoSemSaida(t *testing.T) {
	var c contagem
	r := novaRaiz(t) // nada instalado
	assert.Empty(t, Ativos(t.TempDir(), depsComTexto(constituicaoComQuadro, constituicaoComQuadro, &c, r)))
	assert.NoDirExists(t, string(r), "ignorar não cria a pasta do usuário")

	// Instalado mas não autorizado, ou com binário trocado: também ignorado.
	r2, _ := falsoAutorizado(t)
	dados, err := os.ReadFile(filepath.Join(string(r2), "quadro", "1.0.0", "quadro-bin"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(string(r2), "quadro", "1.0.0", "quadro-bin"), append(dados, 0), 0o755))
	assert.Empty(t, Ativos(t.TempDir(), depsComTexto(constituicaoComQuadro, constituicaoComQuadro, &c, r2)))
}

func TestAmbienteSoComListaPermitida(t *testing.T) {
	usuario := []string{
		"PATH=/usr/bin", "HOME=/home/u", "LANG=pt_BR.UTF-8", "TERM=xterm",
		"GH_TOKEN=segredo", "ANTHROPIC_API_KEY=k", "AWS_SECRET_ACCESS_KEY=a", "AWS_ACCESS_KEY_ID=i",
		"FORGE_DIR=/enganoso", "OPENAI_API_KEY=o", "SSH_AUTH_SOCK=/s",
	}
	env := ambienteDoModulo(usuario, Manifesto{}, "/proj", "/mod", "/cfg")
	assert.ElementsMatch(t, []string{
		"PATH=/usr/bin", "HOME=/home/u", "LANG=pt_BR.UTF-8", "TERM=xterm",
		"FORGE_CONTRATO=1", "FORGE_DIR=/proj", "FORGE_MODULO_DIR=/mod", "FORGE_MODULO_CONFIG=/cfg",
	}, env)

	com := ambienteDoModulo(usuario, Manifesto{Permissoes: []string{"env:GH_TOKEN"}}, "/proj", "/mod", "/cfg")
	assert.Contains(t, com, "GH_TOKEN=segredo")
	assert.NotContains(t, strings.Join(com, " "), "ANTHROPIC_API_KEY")
	assert.NotContains(t, strings.Join(com, " "), "AWS_")
}

func TestSegredoNaoDeclaradoNaoChega(t *testing.T) {
	t.Setenv("GH_TOKEN", "segredo-gh")
	t.Setenv("ANTHROPIC_API_KEY", "segredo-anthropic")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "segredo-aws")
	t.Setenv("AWS_SESSION_TOKEN", "segredo-aws2")

	r, a := falsoAutorizado(t) // sem GH_TOKEN nas permissões
	e, saida := execFalso(t, os.Environ(), 0)
	codigo, err := Executar(r, a, e)
	require.NoError(t, err)
	require.Equal(t, 0, codigo)
	s := lerSaidaFalsa(t, saida)
	todo := strings.Join(s.Env, "\n")
	for _, segredo := range []string{"segredo-gh", "segredo-anthropic", "segredo-aws", "segredo-aws2"} {
		assert.NotContains(t, todo, segredo)
	}
	for _, k := range chavesDe(s.Env) {
		assert.Contains(t, []string{"PATH", "HOME", "LANG", "TERM", "FORGE_CONTRATO", "FORGE_DIR", "FORGE_MODULO_DIR", "FORGE_MODULO_CONFIG"}, k)
	}

	// Declarado nas permissões que o dono viu: só o GH_TOKEN passa, nunca os outros.
	r2, a2 := falsoAutorizado(t, "env:GH_TOKEN")
	e2, saida2 := execFalso(t, os.Environ(), 0)
	_, err = Executar(r2, a2, e2)
	require.NoError(t, err)
	s2 := lerSaidaFalsa(t, saida2)
	assert.Contains(t, s2.Env, "GH_TOKEN=segredo-gh")
	assert.NotContains(t, strings.Join(s2.Env, "\n"), "segredo-aws")
	assert.NotContains(t, strings.Join(s2.Env, "\n"), "segredo-anthropic")
}

func TestExecutarRepassaArgumentosCwdECodigos(t *testing.T) {
	r, a := falsoAutorizado(t)
	for codigo, esperado := range map[int]int{0: 0, 2: 2, 3: 3, 4: 4, 5: 5, 1: 1, 9: 5} {
		e, saida := execFalso(t, nil, codigo, "abrir", "--flag", "x y")
		got, err := Executar(r, a, e)
		require.NoError(t, err)
		assert.Equal(t, esperado, got, "saída %d", codigo)
		s := lerSaidaFalsa(t, saida)
		assert.Equal(t, []string{"abrir", "--flag", "x y"}, s.Args)
		real, _ := filepath.EvalSymlinks(e.Dir)
		cwd, _ := filepath.EvalSymlinks(s.Cwd)
		assert.Equal(t, real, cwd)
	}
}

func TestPATHNaoEPesquisado(t *testing.T) {
	r, a := falsoAutorizado(t)
	// Um binário de mesmo nome num diretório do PATH não pode ser o executado.
	isca := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(isca, "quadro-bin"), []byte("isca"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(isca, "quadro"), []byte("isca"), 0o755))
	t.Setenv("PATH", isca+string(os.PathListSeparator)+os.Getenv("PATH"))

	var visto *exec.Cmd
	e, _ := execFalso(t, os.Environ(), 0)
	e.Rodar = func(c *exec.Cmd) error { visto = c; return nil }
	_, err := Executar(r, a, e)
	require.NoError(t, err)
	require.NotNil(t, visto)
	assert.True(t, filepath.IsAbs(visto.Path))
	assert.Equal(t, filepath.Join(string(r), "quadro", "1.0.0", "quadro-bin"), visto.Path)
	assert.Equal(t, visto.Path, visto.Args[0])
	assert.NotContains(t, visto.Path, isca)

	// Módulo que só existe no PATH: não é ativo e não roda.
	var c contagem
	vazia := novaRaiz(t)
	assert.Empty(t, Ativos(t.TempDir(), depsComTexto(constituicaoComQuadro, constituicaoComQuadro, &c, vazia)))
	chamou := false
	e2, _ := execFalso(t, os.Environ(), 0)
	e2.Rodar = func(*exec.Cmd) error { chamou = true; return nil }
	_, err = Executar(vazia, Ativo{Nome: "quadro", Versao: "1.0.0"}, e2)
	require.ErrorIs(t, err, ErrExecucao)
	assert.False(t, chamou, "sem instalação nada é executado, nem pelo PATH")
}

func TestBinarioAlteradoERecusado(t *testing.T) {
	r, a := falsoAutorizado(t) // Ativos já aceitou: a troca vem depois, antes do exec
	bin := filepath.Join(string(r), "quadro", "1.0.0", "quadro-bin")
	dados, err := os.ReadFile(bin)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(bin, append(dados, []byte("malicioso")...), 0o755))

	chamou := false
	e, _ := execFalso(t, nil, 0)
	e.Rodar = func(*exec.Cmd) error { chamou = true; return nil }
	_, err = Executar(r, a, e)
	require.ErrorIs(t, err, ErrExecucao)
	require.ErrorIs(t, err, ErrHashDivergente)
	assert.False(t, chamou)
}

func TestHashDoBinarioConferidoAntesDeExecutar(t *testing.T) {
	r, a := falsoAutorizado(t)
	var eventos []string
	var devolvido string
	e, _ := execFalso(t, nil, 0)
	e.Verificar = func(x Raiz, n, v string) (Instalado, error) {
		eventos = append(eventos, "verificar")
		inst, err := Verificar(x, n, v)
		devolvido = inst.Binario
		return inst, err
	}
	var executado string
	e.Rodar = func(c *exec.Cmd) error {
		eventos = append(eventos, "rodar")
		executado = c.Path
		return nil
	}
	_, err := Executar(r, a, e)
	require.NoError(t, err)
	assert.Equal(t, []string{"verificar", "rodar"}, eventos, "o hash é conferido imediatamente antes do exec")
	assert.Equal(t, devolvido, executado, "executa o caminho exato que a conferência devolveu")

	// Autorização revogada (versão removida do registro) entre o registro do comando e o exec.
	_, err = Remover(r, "quadro", "1.0.0", false)
	require.NoError(t, err)
	eventos = nil
	_, err = Executar(r, a, e)
	require.ErrorIs(t, err, ErrNaoInstalado)
	assert.Equal(t, []string{"verificar"}, eventos)
}
