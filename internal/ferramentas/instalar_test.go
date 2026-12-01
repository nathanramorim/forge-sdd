package ferramentas

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// envFalso monta um InstallEnv com só os programas dados no PATH.
func envFalso(goos string, root bool, tools ...string) InstallEnv {
	has := map[string]bool{}
	for _, tool := range tools {
		has[tool] = true
	}
	euid := 1000
	if root {
		euid = 0
	}
	return InstallEnv{
		GOOS: goos,
		LookPath: func(name string) (string, error) {
			if has[name] {
				return "/bin/" + name, nil
			}
			return "", errors.New("not found")
		},
		Geteuid: func() int { return euid },
	}
}

func TestInstallPlanTmuxPorSOePATH(t *testing.T) {
	// macOS com Homebrew (root ou não root nunca usa sudo no brew)
	argv, desc, ok := InstallPlan(envFalso("darwin", false, "brew"), Tmux)
	require.True(t, ok)
	assert.Equal(t, []string{"brew", "install", "tmux"}, argv)
	assert.Equal(t, "macOS", desc)
	argv, _, ok = InstallPlan(envFalso("darwin", true, "brew"), Tmux)
	require.True(t, ok)
	assert.Equal(t, []string{"brew", "install", "tmux"}, argv)
	// macOS sem brew não usa os gerenciadores do Linux
	_, _, ok = InstallPlan(envFalso("darwin", false, "apt-get", "sudo"), Tmux)
	assert.False(t, ok)

	casos := []struct {
		tools []string
		root  bool
		want  []string
		desc  string
	}{
		{[]string{"apt-get", "sudo"}, false, []string{"sudo", "apt-get", "install", "-y", "tmux"}, "Debian/Ubuntu"},
		{[]string{"apt-get"}, true, []string{"apt-get", "install", "-y", "tmux"}, "Debian/Ubuntu"},
		{[]string{"dnf", "sudo"}, false, []string{"sudo", "dnf", "install", "-y", "tmux"}, "Fedora/RHEL"},
		{[]string{"pacman", "sudo"}, false, []string{"sudo", "pacman", "-S", "--noconfirm", "tmux"}, "Arch"},
		{[]string{"apk", "sudo"}, false, []string{"sudo", "apk", "add", "tmux"}, "Alpine"},
		{[]string{"zypper", "sudo"}, false, []string{"sudo", "zypper", "--non-interactive", "install", "tmux"}, "openSUSE"},
		{[]string{"brew"}, false, []string{"brew", "install", "tmux"}, "Homebrew"},
	}
	for _, c := range casos {
		argv, desc, ok := InstallPlan(envFalso("linux", c.root, c.tools...), Tmux)
		require.True(t, ok, c.tools)
		assert.Equal(t, c.want, argv)
		assert.Equal(t, c.desc, desc)
	}

	// Linux sem sudo e não root
	_, desc, ok = InstallPlan(envFalso("linux", false, "apt-get"), Tmux)
	assert.False(t, ok)
	assert.Contains(t, desc, "sudo não está no PATH")
	// sem gerenciador conhecido
	_, desc, ok = InstallPlan(envFalso("linux", false), Tmux)
	assert.False(t, ok)
	assert.Contains(t, desc, "não achei um gerenciador")
}

func TestInstallPlanTmuxSemWindows(t *testing.T) {
	_, desc, ok := InstallPlan(envFalso("windows", false, "winget", "brew", "apt-get"), Tmux)
	assert.False(t, ok)
	assert.Contains(t, desc, "Windows nativo")
}

func TestInstallPlanGhPorSistema(t *testing.T) {
	casos := []struct {
		goos  string
		tools []string
		want  []string
		desc  string
	}{
		{"darwin", []string{"brew"}, []string{"brew", "install", "gh"}, "macOS"},
		{"linux", []string{"apt-get", "sudo"}, []string{"sudo", "apt-get", "install", "-y", "gh"}, "Debian/Ubuntu"},
		{"linux", []string{"dnf", "sudo"}, []string{"sudo", "dnf", "install", "-y", "gh"}, "Fedora/RHEL"},
		{"linux", []string{"pacman", "sudo"}, []string{"sudo", "pacman", "-S", "--noconfirm", "github-cli"}, "Arch"},
		{"linux", []string{"apk", "sudo"}, []string{"sudo", "apk", "add", "github-cli"}, "Alpine"},
		{"linux", []string{"zypper", "sudo"}, []string{"sudo", "zypper", "--non-interactive", "install", "gh"}, "openSUSE"},
		{"windows", []string{"winget"}, []string{"winget", "install", "--id", "GitHub.cli", "-e"}, "Windows"},
	}
	for _, c := range casos {
		argv, desc, ok := InstallPlan(envFalso(c.goos, false, c.tools...), GH)
		require.True(t, ok, c.goos, c.tools)
		assert.Equal(t, c.want, argv)
		assert.Equal(t, c.desc, desc)
	}
	// Windows sem winget: sem plano, com o motivo
	_, desc, ok := InstallPlan(envFalso("windows", false), GH)
	assert.False(t, ok)
	assert.Contains(t, desc, "winget não está no PATH")
}

func TestInstallCommandLine(t *testing.T) {
	assert.Equal(t, "sudo apt-get install -y gh", InstallCommandLine([]string{"sudo", "apt-get", "install", "-y", "gh"}))
}
