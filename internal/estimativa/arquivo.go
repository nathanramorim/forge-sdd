package estimativa

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/forge-sdd/cli/internal/atomico"
)

// NomeArquivo é o arquivo da estimativa dentro da pasta da iniciativa.
const NomeArquivo = "estimativa.md"

// MaxBytesArquivo limita o estimativa.md lido ou gravado.
const MaxBytesArquivo = 1 << 20

const (
	abreJSON  = "```json\n"
	fechaJSON = "\n```"
)

// ErrCongelada indica que a estimativa do Gate 1 não pode ser regravada sem --forcar (R5).
var ErrCongelada = errors.New("estimativa.md congelada (gravada depois do Gate 1)")

// ErrIlegivel indica que o estimativa.md existente não pôde ser lido.
var ErrIlegivel = errors.New("estimativa.md existente ilegível")

// Caminho devolve o estimativa.md da iniciativa, validado e dentro dela (SEG-02).
func Caminho(dir, iniciativa string) (string, error) {
	base, err := PastaDaIniciativa(dir, iniciativa)
	if err != nil {
		return "", err
	}
	return filepath.Join(base, NomeArquivo), nil
}

// Gravar grava estimativa.md na pasta da iniciativa de forma atômica. Recusa um arquivo
// congelado (ou ilegível) sem forcar, e nunca escreve através de link simbólico.
func Gravar(dir string, e Estimativa, forcar bool) error {
	alvo, err := Caminho(dir, e.Iniciativa)
	if err != nil {
		return err
	}
	info, err := os.Lstat(alvo)
	switch {
	case err == nil:
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%w: %s não é um arquivo comum", ErrForaDaIniciativa, NomeArquivo)
		}
		if !forcar {
			atual, errLer := Ler(dir, e.Iniciativa)
			if errLer != nil {
				return fmt.Errorf("%w (use --forcar para sobrescrever): %v", ErrIlegivel, errLer)
			}
			if atual.Congelada {
				return fmt.Errorf("%w: regravar apagaria a base da calibração; use --forcar se for isso mesmo", ErrCongelada)
			}
		}
	case !os.IsNotExist(err):
		return err
	}
	dados, err := Renderizar(e)
	if err != nil {
		return err
	}
	return atomico.GravarArquivo(alvo, dados, 0o644)
}

// Ler lê o bloco json do estimativa.md. Textos voltam sanitizados.
func Ler(dir, iniciativa string) (Estimativa, error) {
	var e Estimativa
	alvo, err := Caminho(dir, iniciativa)
	if err != nil {
		return e, err
	}
	return lerArquivo(alvo)
}

// lerArquivo lê um estimativa.md já localizado: recusa o que não é arquivo comum e limita o tamanho.
func lerArquivo(alvo string) (Estimativa, error) {
	var e Estimativa
	info, err := os.Lstat(alvo)
	if err != nil {
		return e, err
	}
	if !info.Mode().IsRegular() {
		return e, fmt.Errorf("%w: %s não é um arquivo comum", ErrForaDaIniciativa, NomeArquivo)
	}
	f, err := os.Open(alvo)
	if err != nil {
		return e, err
	}
	defer f.Close()
	dados, err := io.ReadAll(io.LimitReader(f, MaxBytesArquivo+1))
	if err != nil {
		return e, err
	}
	if len(dados) > MaxBytesArquivo {
		return e, fmt.Errorf("%s maior que %d bytes", NomeArquivo, MaxBytesArquivo)
	}
	texto := string(dados)
	i := strings.Index(texto, abreJSON)
	if i < 0 {
		return e, errors.New("bloco json ausente")
	}
	resto := texto[i+len(abreJSON):]
	j := strings.Index(resto, fechaJSON)
	if j < 0 {
		return e, errors.New("bloco json sem fechamento")
	}
	if err := json.Unmarshal([]byte(resto[:j]), &e); err != nil {
		return e, fmt.Errorf("bloco json inválido: %w", err)
	}
	if e.Versao != VersaoArquivo {
		return e, fmt.Errorf("versão %d não suportada", e.Versao)
	}
	e.Iniciativa = nomeSeguro(e.Iniciativa)
	for i := range e.Features {
		f := &e.Features[i]
		f.Nome, f.Nota = nomeSeguro(f.Nome), SanitizarTexto(f.Nota)
	}
	return e, nil
}

// Renderizar monta o conteúdo do estimativa.md: tabela legível e bloco json.
// Só entram nomes saneados, números e frases fixas deste pacote.
func Renderizar(e Estimativa) ([]byte, error) {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# Estimativa de tokens: %s\n\n", e.Iniciativa)
	fmt.Fprintf(&b, "**Data:** %s\n", e.Data)
	if e.Congelada {
		b.WriteString("**Carimbo:** congelada (gravada depois do Gate 1; a calibração compara com esta)\n")
	} else {
		b.WriteString("**Carimbo:** rascunho (pode ser regravada)\n")
	}
	fmt.Fprintf(&b, "**Definição de token:** %s.\n", e.DefinicaoToken)
	fmt.Fprintf(&b, "**Método:** %s.\n\n", e.Metodo)
	b.WriteString("| Spec | Tipo | Tamanho | Bytes | Critérios | Medição | n | Rótulo | Mediana | Faixa | Origem e nota |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, f := range e.Features {
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %d | %s | %d | %s | %s | %s | %s |\n",
			f.Nome, f.Tipo, vazioTraco(f.Tamanho), f.Bytes, f.Criterios, vazioTraco(f.Medicao), f.N, f.Rotulo,
			numero(f.Mediana), faixaTexto(f), notaTexto(f))
	}
	b.WriteString("\n")
	for _, t := range e.Totais {
		fmt.Fprintf(&b, "**Total (%s):** mediana %d, faixa %d–%d, de %d feature(s): %s.\n", t.Medicao, t.Mediana, t.Baixo, t.Alto, t.Features, e.FraseSoma)
	}
	if len(e.Totais) == 0 {
		b.WriteString("**Total:** nenhuma feature com estimativa.\n")
	}
	if len(e.Totais) > 1 {
		b.WriteString("Real e estimado ficam em totais separados e nunca são somados.\n")
	}
	if e.SemEstimativa > 0 {
		fmt.Fprintf(&b, "**Fora da soma:** %d feature(s) sem estimativa (%d com spec ilegível).\n", e.SemEstimativa, e.Ilegiveis)
	}
	d := e.Amostra.Descartadas
	fmt.Fprintf(&b, "**Amostra:** %d sessões usadas; descartadas %d (resumo do archive %d, tokens zerados %d, valores inválidos %d, sem papel %d, ilegíveis %d); %d feature(s) com sessões fora da célula por tamanho.\n\n",
		e.Amostra.Usadas, d.Total(), d.Resumo, d.Zeradas, d.Invalidas, d.SemPapel, d.Ilegiveis, e.Amostra.ForaDaCelula)
	b.WriteString(abreJSON)
	js, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return nil, err
	}
	b.Write(js)
	b.WriteString(fechaJSON + "\n")
	if b.Len() > MaxBytesArquivo {
		return nil, fmt.Errorf("%s passaria de %d bytes", NomeArquivo, MaxBytesArquivo)
	}
	return b.Bytes(), nil
}

func vazioTraco(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func numero(v *int64) string {
	if v == nil {
		return "-"
	}
	return strconv.FormatInt(*v, 10)
}

func faixaTexto(f FeatureEstimada) string {
	if f.Baixo == nil || f.Alto == nil {
		return "-"
	}
	return numero(f.Baixo) + "–" + numero(f.Alto) + " (" + f.Faixa + ")"
}

func notaTexto(f FeatureEstimada) string {
	origem := f.Origem
	if origem == OrigemNenhuma {
		origem = "-"
	}
	if f.Nota == "" {
		return origem
	}
	return origem + "; " + f.Nota
}
