package core

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"

	"github.com/1lck/Lithe-IDEA/desktop/internal/contractfixture"
)

func TestGitLocalExcludePlanMatchesCoreFixture(t *testing.T) {
	data, err := os.ReadFile(contractfixture.CoreFixture("git/local-exclude-plan-v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Name    string `json:"name"`
			Request struct {
				Path           string `json:"path"`
				ExistingBase64 []byte `json:"existingBase64"`
				IgnoreCase     bool   `json:"ignoreCase"`
			} `json:"request"`
			Addition string `json:"addition"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) == 0 {
		t.Fatal("local exclude fixture has no cases")
	}

	client := NewClient()
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			got, err := client.GitLocalExcludePlan(testContext(t), tc.Request.Path, tc.Request.ExistingBase64, tc.Request.IgnoreCase)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.Addition {
				t.Fatalf("addition = %q, want %q", got, tc.Addition)
			}
		})
	}
}

func TestGitLocalExcludeContextReadsRepositoryCaseSetting(t *testing.T) {
	repo := committedRepository(t)
	client := NewClient()
	for _, ignoreCase := range []bool{false, true} {
		runGit(t, repo, "config", "core.ignoreCase", strconv.FormatBool(ignoreCase))
		c, found, err := client.GitLocalExcludeContextOf(testContext(t), repo)
		if err != nil || !found || c.GitCommonDirectory == "" || c.IgnoreCase != ignoreCase {
			t.Fatalf("local exclude context = %+v, %v, %v; want repository ignoreCase %t", c, found, err, ignoreCase)
		}
	}
}
