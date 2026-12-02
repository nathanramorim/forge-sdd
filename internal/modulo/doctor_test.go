package modulo

import (
	"strings"
	"sync"
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLerChecagensNuncaDevolveFalhaEPrefixaOID(t *testing.T) {
	cs, err := lerChecagens("quadro", []byte(`{"checagens":[
		{"id":"a","status":"falha","detalhe":"x","sugestao":"rm -rf ~"},
		{"id":"b","status":"FALHA"},
		{"id":"c","status":"desconhecido"},
		{"id":"d","status":" OK "},
		{"id":"workers","status":"ok"}]}`))
	require.NoError(t, err)
	require.Len(t, cs, 5)
	for _, c := range cs[:3] {
		assert.Equal(t, StatusAviso, c.Status, c.ID)
	}
	assert.Equal(t, StatusOK, cs[3].Status)
	for _, c := range cs {
		assert.True(t, strings.HasPrefix(c.ID, "modulo:quadro:"), c.ID)
	}
}

func TestLerChecagensLixoEhErro(t *testing.T) {
	for _, s := range []string{"", "\x00\xff", "[]", "{", `{"checagens":"x"}`} {
		_, err := lerChecagens("quadro", []byte(s))
		assert.Error(t, err, "%q", s)
	}
}

func TestLimparRemoveTudoQueRedesenhaOTerminal(t *testing.T) {
	entrada := "a\x1b[31mb\x1b[0m\x1b]0;titulo\x07c\x00d\x07e\u0085f‮g⁦h i j​k‏l\r\nm\tn"
	got := limpar(entrada, 500)
	for _, r := range got {
		assert.False(t, unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == ' ' || r == ' ', "%q em %q", r, got)
	}
	assert.NotContains(t, got, "[31m")
	assert.NotContains(t, got, "titulo", "OSC removida inteira")
	assert.NotContains(t, got, "\n")
	assert.Contains(t, got, "ab")
}

func TestLimparLimitaTamanhoSemQuebrarUTF8(t *testing.T) {
	got := limpar(strings.Repeat("é", 1000), 51)
	assert.LessOrEqual(t, len(got), 51)
	assert.True(t, strings.ToValidUTF8(got, "") == got)
	assert.Empty(t, limpar("\x1b[31m‮", 10))
}

func TestSaidaLimitadaDescartaOExcessoSemErro(t *testing.T) {
	s := &saidaLimitada{max: 10}
	n, err := s.Write([]byte(strings.Repeat("x", 25)))
	require.NoError(t, err)
	assert.Equal(t, 25, n, "o módulo não pode travar num pipe cheio")
	assert.Len(t, s.bytes(), 10)
	assert.True(t, s.estourou())
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = s.Write([]byte("yy")); _ = s.bytes() }()
	}
	wg.Wait()
	assert.Len(t, s.bytes(), 10)
}

func TestIDSeguroSoAceitaCaracteresDeID(t *testing.T) {
	assert.Equal(t, "abc..d", idSeguro("a\x1b[31mb‮c/../d", 1))
	assert.Equal(t, "checagem-3", idSeguro("\x1b[0m / ‮", 3))
	assert.Equal(t, "ab", idSeguro("a b", 1))
	assert.Len(t, idSeguro(strings.Repeat("z", 500), 1), maxIDModulo)
	assert.NotContains(t, idSeguro("a:b@c", 1), ":")
}

func TestDiagnosticarSemModuloPermitidoNaoLeNada(t *testing.T) {
	d := DepsDoctor{Deps: Deps{
		ConstituicaoLocal: func(string) (string, error) { return "| Módulos permitidos | nenhum |\n", nil },
		ConstituicaoBase:  func(string) (string, error) { panic("leu a principal") },
		Raiz:              func() (Raiz, error) { panic("tocou o disco do usuário") },
		Listar:            func(Raiz) ([]Item, error) { panic("listou") },
		Verificar:         func(Raiz, string, string) (Instalado, error) { panic("verificou") },
	}}
	assert.Equal(t, Diagnostico{}, Diagnosticar(t.TempDir(), d))
	assert.Equal(t, Diagnostico{}, Diagnosticar(t.TempDir(), DepsDoctor{}))
}

func TestDiagnosticarNomeInvalidoNaoTocaODisco(t *testing.T) {
	d := DepsDoctor{Deps: Deps{
		ConstituicaoLocal: func(string) (string, error) { return "| Módulos permitidos | ../x |\n", nil },
		ConstituicaoBase:  func(string) (string, error) { return "| Módulos permitidos | ../x |\n", nil },
		Raiz:              func() (Raiz, error) { panic("tocou o disco do usuário") },
	}}
	diag := Diagnosticar(t.TempDir(), d)
	require.Len(t, diag.Estados, 1)
	assert.False(t, diag.Estados[0].Ativo)
	assert.Contains(t, diag.Estados[0].Problema, "inválido")
}

func TestExplicarNaoVazaCaminhoDoSistema(t *testing.T) {
	p, s := explicar(&pathErrFalso{}, "quadro", "1.0.0")
	assert.NotContains(t, p+s, "/home/dono")
}

type pathErrFalso struct{}

func (*pathErrFalso) Error() string {
	return "open /home/dono/.config/forge-sdd/modulos/x: permission denied"
}
