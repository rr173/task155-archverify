package rule

import "testing"

func TestMatchAll(t *testing.T) {
	rs := BuildDefaultRuleSet("rs-test")
	compiled, err := CompileRules(rs.Rules)
	if err != nil {
		t.Fatal(err)
	}
	text := "联系 13800138000 或 email a@b.com，机密请绝密处理"
	ms := MatchAll(text, rs.Rules, compiled)
	if len(ms) == 0 {
		t.Fatal("expected matches")
	}
	foundPhone, foundSecret := false, false
	for _, m := range ms {
		if m.Category == CatPhone {
			foundPhone = true
		}
		if m.Source == "exception" {
			foundSecret = true
		}
	}
	if !foundPhone {
		t.Fatal("phone not matched")
	}
	if !foundSecret {
		t.Fatal("exception not matched")
	}
}
