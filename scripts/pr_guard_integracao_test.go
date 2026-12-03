package scripts

import (
	"strings"
	"testing"
)

// feat-126-08: o guard aceita a junção de um PR de task na integração da própria iniciativa (`--merge`), só
// quando a consulta `forge hook spec-merge` responde `integracao-da-iniciativa`. O `forge` é um dublê no PATH.
func TestPRGuardIntegracao(t *testing.T) {
	raiz := raizNaBranch(t, "feat/x")
	juncao := "gh pr merge 12 --merge --match-head-commit " + headRevisado

	t.Run("a consulta aprova a junção e o guard libera, com o pedido exato", func(t *testing.T) {
		bin, log := forgeFalso(t, "echo integracao-da-iniciativa")
		if out, rc := rodarComPATH(t, bin, raiz, juncao); rc != 0 {
			t.Fatalf("a junção aprovada deveria passar: rc=%d %s", rc, out)
		}
		if got := lerLog(log); !strings.Contains(got, "hook spec-merge --pr 12 --metodo merge --head "+headRevisado) {
			t.Fatalf("a consulta recebeu o pedido errado: %q", got)
		}
	})

	t.Run("o squash nunca vale para a integração, nem se a consulta responder isso", func(t *testing.T) {
		bin, _ := forgeFalso(t, "echo integracao-da-iniciativa")
		for _, c := range []string{
			"gh pr merge 12 --squash --match-head-commit " + headRevisado,
			"gh pr merge 12 --rebase --match-head-commit " + headRevisado,
			"gh pr merge 12 --merge --squash --match-head-commit " + headRevisado,
		} {
			if out, rc := rodarComPATH(t, bin, raiz, c); rc == 0 {
				t.Fatalf("%q deveria ser recusado: %s", c, out)
			}
		}
	})

	t.Run("cada método só aceita a resposta dele", func(t *testing.T) {
		// merge com a resposta da liberação por PR e squash com a da junção ou da spec: recusados.
		casos := []struct{ resposta, comando string }{
			{"liberacao-por-pr", juncao},
			{"integracao-da-iniciativa", "gh pr merge 12 --squash --match-head-commit " + headRevisado},
			{"spec-sem-humano", "gh pr merge 12 --squash --match-head-commit " + headRevisado},
		}
		for _, c := range casos {
			bin, _ := forgeFalso(t, "echo "+c.resposta)
			if out, rc := rodarComPATH(t, bin, raiz, c.comando); rc == 0 {
				t.Fatalf("%q com a resposta %q deveria ser recusado: %s", c.comando, c.resposta, out)
			}
		}
	})

	t.Run("a consulta que nega, falha, responde lixo ou não existe recusa a junção", func(t *testing.T) {
		recusas := map[string]string{
			"nega":              "echo recusado >&2; exit 1",
			"falha":             "exit 127",
			"lixo com exit 0":   "echo integracao",
			"vazia com exit 0":  "true",
			"aprova mas exit 2": "echo integracao-da-iniciativa; exit 2",
		}
		for nome, roteiro := range recusas {
			bin, _ := forgeFalso(t, roteiro)
			if out, rc := rodarComPATH(t, bin, raiz, juncao); rc == 0 {
				t.Fatalf("%s: a junção deveria ser recusada: %s", nome, out)
			}
		}
		if out, rc := rodarComPATH(t, "", raiz, juncao); rc == 0 {
			t.Fatalf("sem o binário forge a junção deveria ser recusada: %s", out)
		}
	})

	t.Run("o pedido furado nem chega à consulta", func(t *testing.T) {
		bin, log := forgeFalso(t, "echo integracao-da-iniciativa")
		for _, c := range []string{
			juncao + " --admin",
			juncao + " --auto",
			"gh pr merge --merge --match-head-commit " + headRevisado,
			"gh pr merge 12 --merge",
			"gh pr merge 12 --merge --match-head-commit nao-e-sha",
			"gh pr edit 12 --base main",
		} {
			if out, rc := rodarComPATH(t, bin, raiz, c); rc == 0 {
				t.Fatalf("%q deveria ser recusado: %s", c, out)
			}
		}
		if got := lerLog(log); got != "" {
			t.Fatalf("o pedido ruim não pode consultar a exceção: %q", got)
		}
	})

	t.Run("a principal continua fechada para push e merge", func(t *testing.T) {
		naMain := raizNaBranch(t, "main")
		for _, c := range []string{"git push origin main", "git merge feat/126-demo-integracao", "git merge --no-ff feat/126-demo-integracao"} {
			if out, rc := rodarComPATH(t, "", naMain, c); rc == 0 {
				t.Fatalf("na principal %q deveria ser recusado: %s", c, out)
			}
		}
	})
}
