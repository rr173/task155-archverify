package rule

import "task155-archverify/internal/model"

// BuildDefaultRuleSet 构造内置默认规则集实体。
func BuildDefaultRuleSet(id string) model.RuleSet {
	return model.RuleSet{
		ID:      id,
		Name:    "default-pii",
		Version: 1,
		Rules:   DefaultRules(),
	}
}
