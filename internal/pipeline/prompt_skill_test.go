package pipeline

import (
	"testing"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/stretchr/testify/assert"
)

func TestPromptDeJobMandaLerSkillPorCaminho(t *testing.T) {
	const (
		build   = "Leia e siga o arquivo .agents/skills/sdd-build/references/worker-job.md (sem a ferramenta Skill)"
		revisao = "Leia e siga o arquivo .agents/skills/sdd-governanca/references/pr-review.md (sem a ferramenta Skill)"
	)
	casos := []struct {
		role string
		typ  string
		want string
	}{
		{layout.RoleBuilder, bus.TypeFeatureBuild, build},
		{layout.RoleReviewer, bus.TypeSpecReview, revisao},
		{layout.RoleReviewer, bus.TypePRReview, revisao},
	}
	for _, c := range casos {
		p := BuildPrompt(c.role, reviewJob(c.typ), "j.json")
		assert.Contains(t, p, c.want, c.typ)
		assert.NotContains(t, p, "Siga a skill", c.typ)
	}
}
