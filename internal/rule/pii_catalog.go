package rule

import "task155-archverify/internal/model"

// 内置 PII 类别。
const (
	CatPhone    = "phone"
	CatEmail    = "email"
	CatIDCard   = "idcard"
	CatBankCard = "bankcard"
	CatName     = "name"
	CatAddress  = "address"
	CatSalary   = "salary"
	CatSecret   = "secret"
)

// DefaultRules 返回内置默认脱敏规则集内容。
func DefaultRules() []model.Rule {
	return []model.Rule{
		{ID: "r-phone", Type: "pii", Category: CatPhone, Pattern: `(?:\+?86)?1[3-9]\d{9}`, Action: "mask", Priority: 10, Description: "中国大陆手机号"},
		{ID: "r-email", Type: "pii", Category: CatEmail, Pattern: `[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`, Action: "mask", Priority: 10, Description: "电子邮箱"},
		{ID: "r-idcard", Type: "pii", Category: CatIDCard, Pattern: `\d{17}[\dXx]`, Action: "redact", Priority: 20, Description: "身份证号"},
		{ID: "r-bank", Type: "pii", Category: CatBankCard, Pattern: `(?:62\d{14,17})|(?:\d{4}[ -]?\d{4}[ -]?\d{4}[ -]?\d{4})`, Action: "mask", Priority: 10, Description: "银行卡号"},
		{ID: "r-salary", Type: "pii", Category: CatSalary, Pattern: `(?:月薪|年薪|工资|薪资)[：: ]*\d[\d,]*\.?\d*元?`, Action: "mask", Priority: 5, Description: "薪酬信息"},
		{ID: "r-exception", Type: "exception", Category: CatSecret, Pattern: `(内部机密|绝密|confidential)`, Action: "review", Priority: 100, Description: "禁止外泄标记"},
	}
}
