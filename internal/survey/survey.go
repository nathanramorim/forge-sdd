package survey

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/workspace"
	"github.com/mattn/go-isatty"
	"golang.org/x/term"
)

// Opcao é uma escolha de uma página do assistente: o rótulo que a pessoa lê e o valor gravado.
type Opcao struct {
	Rotulo string
	Valor  string
}

// opcoesLinguagem lista só as linguagens com guia no arsenal da 128, mais "Outra linguagem" (130 RN-4).
// Rust e outras seguem aceitas por --stack; só não aparecem aqui.
var opcoesLinguagem = []Opcao{
	{"Node.js / TypeScript", "node"},
	{"Python", "python"},
	{".NET", "dotnet"},
	{"Go", "go"},
	{"Outra linguagem", "other"},
}

var opcoesAssistente = []Opcao{
	{"GitHub Copilot", config.AgentCopilot},
	{"Claude (Anthropic)", config.AgentClaude},
	{"Gemini (Google)", config.AgentGemini},
	{"Codex (OpenAI)", config.AgentOpenAI},
}

// opcoesOrganizacao são as três formas de organizar a pasta (130 RN-5); os valores são os de
// internal/workspace, gravados no .sddrc.
var opcoesOrganizacao = []Opcao{
	{"Um projeto só", string(workspace.UmProjeto)},
	{"Monorepo: vários projetos no mesmo repositório", string(workspace.Monorepo)},
	{"Vários repositórios: cada pasta tem o próprio git", string(workspace.VariosRepositorios)},
}

// rotuloDetectado marca a opção que veio da detecção, para a pessoa só confirmar.
const rotuloDetectado = " (detectado)"

// listaDeProjetos escreve as pastas achadas e a linguagem de cada uma, em linguagem simples.
func listaDeProjetos(projetos []config.Projeto) string {
	var nomes []string
	for _, p := range projetos {
		if p.Pasta == "." {
			continue
		}
		if p.Linguagem != "" {
			nomes = append(nomes, fmt.Sprintf("%s (%s)", p.Pasta, rotulo(opcoesLinguagem, p.Linguagem)))
		} else {
			nomes = append(nomes, p.Pasta)
		}
	}
	return strings.Join(nomes, ", ")
}

// paginaOrganizacao mostra o que a detecção achou e deixa a pessoa confirmar ou trocar.
func paginaOrganizacao(cfg *config.Config) huh.Field {
	detectado := cfg.Organizacao
	if !config.OrganizacaoValida(detectado) {
		detectado = ""
		cfg.Organizacao = string(workspace.UmProjeto)
	}
	opcoes := make([]huh.Option[string], 0, len(opcoesOrganizacao))
	for _, o := range opcoesOrganizacao {
		r := o.Rotulo
		if o.Valor == detectado {
			r += rotuloDetectado
		}
		opcoes = append(opcoes, huh.NewOption(r, o.Valor))
	}
	desc := "Não achei outros projetos dentro desta pasta."
	if lista := listaDeProjetos(cfg.Projetos); lista != "" {
		desc = "Achei nesta pasta: " + lista + "."
	}
	desc += "\nPasta com git próprio (inclusive submódulo) conta como outro repositório." +
		"\nCom vários repositórios, o forge fica só nesta pasta e nunca grava dentro deles." +
		"\nConfira e troque se não for isso."
	return huh.NewSelect[string]().
		Title("Como o projeto está organizado?").
		Description(desc).
		Value(&cfg.Organizacao).
		Options(opcoes...)
}

// pagina é uma tela do assistente: um nome estável (para os testes) e um único campo (130 RN-1).
type pagina struct {
	nome  string
	campo huh.Field
}

// Tela descreve o terminal onde o assistente roda; decide se a logo aparece e como (130 RN-8).
type Tela struct {
	Largura int
	TTY     bool
	JSON    bool
	SemCor  bool
}

const logoCheia = `█████  ████  █████   ████  █████
█     █    █ █    █ █      █
████  █    █ █████  █  ███ ████
█     █    █ █   █  █    █ █
█      ████  █    █  ████  █████`

// larguraMinimaLogo é a largura a partir da qual a logo cheia cabe; abaixo dela sai só "forge".
const larguraMinimaLogo = 60

// Logo devolve a logo para a tela: vazia sem TTY ou com --json, cheia com 60 colunas ou mais, só
// "forge" abaixo disso, e sem cor com NO_COLOR.
func Logo(t Tela) string {
	if !t.TTY || t.JSON {
		return ""
	}
	texto := "forge"
	if t.Largura >= larguraMinimaLogo {
		texto = logoCheia
	}
	if t.SemCor {
		return texto
	}
	linhas := strings.Split(texto, "\n")
	for i, l := range linhas {
		linhas[i] = "\x1b[38;5;208m" + l + "\x1b[0m"
	}
	return strings.Join(linhas, "\n")
}

// telaAtual lê o terminal de verdade: a saída é TTY, a largura dela e o NO_COLOR.
func telaAtual() Tela {
	fd := os.Stdout.Fd()
	t := Tela{TTY: isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd), SemCor: os.Getenv("NO_COLOR") != ""}
	if t.TTY {
		if w, _, err := term.GetSize(int(fd)); err == nil {
			t.Largura = w
		}
	}
	return t
}

// paginas monta as telas do assistente, na ordem: boas-vindas, nome, organização, linguagem e
// assistente de IA. A organização já vem marcada com o que a detecção achou (cfg.Organizacao).
// Telemetria, nomenclatura, idioma e banco não têm tela: ficam no padrão e nas flags (130 RN-3 e D1).
func paginas(cfg *config.Config, logo string) []pagina {
	boasVindas := "Vou fazer 4 perguntas rápidas e mostrar um resumo antes de gravar qualquer arquivo.\n\nEnter avança. Shift+Tab volta para a tela anterior."
	if logo != "" {
		boasVindas = logo + "\n\n" + boasVindas
	}
	linguagens := make([]huh.Option[string], 0, len(opcoesLinguagem))
	for _, o := range opcoesLinguagem {
		linguagens = append(linguagens, huh.NewOption(o.Rotulo, o.Valor))
	}
	assistentes := make([]huh.Option[string], 0, len(opcoesAssistente))
	for _, o := range opcoesAssistente {
		assistentes = append(assistentes, huh.NewOption(o.Rotulo, o.Valor))
	}
	return []pagina{
		{"boas-vindas", huh.NewNote().Title("Bem-vindo ao forge").Description(boasVindas)},
		{"nome", huh.NewInput().
			Title("Qual é o nome do projeto?").
			Description("Sugerimos o nome da pasta. Pode trocar se quiser.").
			Value(&cfg.Project).
			Validate(func(s string) error {
				if strings.TrimSpace(s) == "" {
					return fmt.Errorf("digite um nome para o projeto")
				}
				return nil
			})},
		{"organizacao", paginaOrganizacao(cfg)},
		{"linguagem", huh.NewSelect[string]().
			Title("Qual é a linguagem principal do projeto?").
			Description("Se a sua não estiver na lista, escolha Outra linguagem.").
			Value(&cfg.Stack).
			Options(linguagens...)},
		{"assistente", huh.NewMultiSelect[string]().
			Title("Qual assistente de IA você usa?").
			Description("Espaço marca ou desmarca. Pode marcar mais de um. Enter continua.").
			Value(&cfg.Agents).
			Options(assistentes...).
			Validate(func(v []string) error {
				if len(v) == 0 {
					return fmt.Errorf("marque pelo menos um assistente")
				}
				return nil
			})},
	}
}

// Run apresenta o assistente do init em páginas, uma pergunta por tela, e devolve base com as
// respostas. O que não é perguntado (telemetria, nomenclatura, idioma, banco) segue como veio em base.
func Run(base config.Config) (config.Config, error) {
	cfg := base
	var grupos []*huh.Group
	for _, p := range paginas(&cfg, Logo(telaAtual())) {
		grupos = append(grupos, huh.NewGroup(p.campo))
	}
	if err := huh.NewForm(grupos...).Run(); err != nil {
		return config.Config{}, err
	}
	cfg.Project = strings.TrimSpace(cfg.Project)
	return cfg, nil
}

// Resumo é o que o assistente mostra antes de gravar: as respostas e o plano do --dry-run (130 RN-2).
type Resumo struct {
	Projeto     string
	Pasta       string
	Linguagem   string
	Assistentes []string
	Organizacao string
	Projetos    []config.Projeto
	// GitInit diz que a pasta de cima vai virar repositório git, com os filhos no .gitignore.
	GitInit   bool
	Criar     int
	Atualizar int
	Manter    int
}

func rotulo(opcoes []Opcao, valor string) string {
	for _, o := range opcoes {
		if o.Valor == valor {
			return o.Rotulo
		}
	}
	return valor
}

// Texto escreve o resumo em linguagem simples, sem gravar nada.
func (r Resumo) Texto() string {
	nomes := make([]string, 0, len(r.Assistentes))
	for _, a := range r.Assistentes {
		nomes = append(nomes, rotulo(opcoesAssistente, a))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Projeto: %s\nPasta: %s\n", r.Projeto, r.Pasta)
	if r.Organizacao != "" {
		fmt.Fprintf(&b, "Organização: %s\n", rotulo(opcoesOrganizacao, r.Organizacao))
		if lista := listaDeProjetos(r.Projetos); lista != "" && r.Organizacao != string(workspace.UmProjeto) {
			fmt.Fprintf(&b, "Projetos achados: %s\n", lista)
		}
	}
	fmt.Fprintf(&b, "Linguagem: %s\nAssistente de IA: %s\n\n", rotulo(opcoesLinguagem, r.Linguagem), strings.Join(nomes, ", "))
	if r.Organizacao == string(workspace.VariosRepositorios) {
		b.WriteString("Vou gravar só nesta pasta. Nada muda dentro dos repositórios.\n")
	}
	if r.GitInit {
		b.WriteString("Vou rodar git init nesta pasta e pôr cada repositório no .gitignore.\n")
	}
	fmt.Fprintf(&b, "Vou criar %d arquivo(s).", r.Criar)
	if r.Atualizar > 0 {
		fmt.Fprintf(&b, "\nVou atualizar %d arquivo(s) que já existem.", r.Atualizar)
	}
	if r.Manter > 0 {
		fmt.Fprintf(&b, "\nVou manter %d arquivo(s) como estão.", r.Manter)
	}
	b.WriteString("\n\nNada foi gravado ainda.")
	return b.String()
}

// RunGitInit oferece o git init na pasta de cima de vários repositórios que ainda não é repositório.
func RunGitInit() (bool, error) {
	return confirmar("Esta pasta ainda não tem git",
		"O forge fica nesta pasta de cima. Quer que eu rode git init aqui e ponha cada repositório no .gitignore? Nada muda dentro deles.",
		"Sim, rodar git init", "Não, seguir sem git", true)
}

// RunResumo mostra o resumo e pergunta "Instalar" ou "Cancelar"; só "Instalar" devolve true.
func RunResumo(r Resumo) (bool, error) {
	return confirmar("Tudo certo? Confira antes de instalar", r.Texto(), "Instalar", "Cancelar", true)
}

// UpdateChoice contém as escolhas do usuário no formulário de update.
type UpdateChoice struct {
	AgentsToAdd   []string
	TargetVersion string // vazio = não atualizar versão
}

// RunUpdate apresenta formulário interativo para atualizar agentes e/ou versão.
// existing: agentes já configurados.
// currentVersion: versão registrada no projeto (sdd/.sdd-version).
// binaryVersion: versão do binário instalado (a mais recente disponível).
func RunUpdate(existing []string, currentVersion, binaryVersion string) (UpdateChoice, error) {
	existingSet := make(map[string]bool, len(existing))
	for _, a := range existing {
		existingSet[a] = true
	}

	type agentOption struct{ id, label string }
	allAgents := []agentOption{
		{config.AgentCopilot, "GitHub Copilot"},
		{config.AgentClaude, "Claude (Anthropic)"},
		{config.AgentGemini, "Gemini (Google)"},
		{config.AgentOpenAI, "OpenAI (GPT-4/Codex)"},
	}

	var options []huh.Option[string]
	var toAdd []string

	for _, a := range allAgents {
		label := a.label
		if existingSet[a.id] {
			label = fmt.Sprintf("%s (Já instalado)", a.label)
		}
		opt := huh.NewOption(label, a.id)
		options = append(options, opt)
	}

	versionOutdated := config.CompareVersions(currentVersion, binaryVersion) < 0
	var groups []*huh.Group

	// Campo de versão (apenas se desatualizado)
	targetVersion := ""
	if versionOutdated {
		targetVersion = binaryVersion
		groups = append(groups, huh.NewGroup(
			huh.NewInput().
				Title(fmt.Sprintf("Atualizar estrutura Forge-SDD (atual: v%s → disponível: v%s)", currentVersion, binaryVersion)).
				Description("Confirme a versão alvo ou deixe vazio para não atualizar").
				Placeholder(binaryVersion).
				Value(&targetVersion),
		))
	}

	// Campo de agentes
	desc := "Selecione novos agentes para instalar ou marque os já existentes para reinstalar/atualizar seus prompts."
	groups = append(groups, huh.NewGroup(
		huh.NewMultiSelect[string]().
			Title("Configurar/Atualizar agentes de IA").
			Description(desc).
			Options(options...).
			Value(&toAdd),
	))

	if err := huh.NewForm(groups...).Run(); err != nil {
		return UpdateChoice{}, err
	}

	return UpdateChoice{
		AgentsToAdd:   toAdd,
		TargetVersion: strings.TrimSpace(targetVersion),
	}, nil
}

// RunSmartUpgradePrompt pergunta de forma interativa para qual versão o usuário quer atualizar se um projeto existente for detectado.
// preselectUpgrade pré-seleciona a opção de upgrade mais recente disponível (beta, senão latest) em vez de
// "manter versão atual" — usado para honrar a intenção de flags como --upgrade mesmo fora do modo --yes.
func RunSmartUpgradePrompt(currentVersion, latestVersion, betaVersion string, preselectUpgrade bool) (string, error) {
	targetOption := "keep"
	if preselectUpgrade {
		switch {
		case betaVersion != "":
			targetOption = "beta"
		case latestVersion != "":
			targetOption = "latest"
		}
	}

	options := []huh.Option[string]{
		huh.NewOption(fmt.Sprintf("Não atualizar (manter na v%s)", currentVersion), "keep"),
	}

	if latestVersion != "" {
		options = append(options, huh.NewOption(fmt.Sprintf("Versão Oficial Estável: v%s (latest)", latestVersion), "latest"))
	}
	if betaVersion != "" {
		options = append(options, huh.NewOption(fmt.Sprintf("Versão de Teste Beta: v%s (beta)", betaVersion), "beta"))
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Projeto existente detectado!").
				Description(fmt.Sprintf("Deseja atualizar a estrutura do Forge-SDD de v%s para uma versão mais recente?", currentVersion)).
				Options(options...).
				Value(&targetOption),
		),
	)

	if err := form.Run(); err != nil {
		return "", err
	}

	switch targetOption {
	case "latest":
		return latestVersion, nil
	case "beta":
		return betaVersion, nil
	default:
		return "", nil // keep/não atualizar
	}
}

// RunConfirm apresenta um prompt de confirmação simples de Sim/Não.
func RunConfirm(title, description string, defaultVal bool) (bool, error) {
	return confirmar(title, description, "Yes", "No", defaultVal)
}

// confirmar é a confirmação única de RunConfirm e RunResumo, com os rótulos dos dois botões.
func confirmar(title, description, sim, nao string, defaultVal bool) (bool, error) {
	result := defaultVal
	err := huh.NewConfirm().
		Title(title).
		Description(description).
		Affirmative(sim).
		Negative(nao).
		Value(&result).
		Run()
	return result, err
}

// MultiSelectOption representa uma opção apresentada em uma seleção múltipla.
type MultiSelectOption struct {
	Label string
	Value string
}

// RunMultiSelect apresenta opções e retorna os valores selecionados.
func RunMultiSelect(title, description string, options []MultiSelectOption) ([]string, error) {
	choices := make([]huh.Option[string], 0, len(options))
	for _, option := range options {
		choices = append(choices, huh.NewOption(option.Label, option.Value))
	}
	var selected []string
	err := huh.NewForm(huh.NewGroup(
		huh.NewMultiSelect[string]().
			Title(title).
			Description(description).
			Options(choices...).
			Value(&selected),
	)).Run()
	return selected, err
}
