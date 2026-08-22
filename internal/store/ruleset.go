package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"task155-archverify/internal/model"
)

// SaveRuleSet 持久化一份规则集（含版本）。
func (s *Store) SaveRuleSet(rs model.RuleSet) error {
	rulesJSON, err := json.Marshal(rs.Rules)
	if err != nil {
		return fmt.Errorf("marshal rules: %w", err)
	}
	_, err = s.db.Exec(
		`INSERT INTO rulesets(id,name,version,rules,created_at) VALUES(?,?,?,?,?)`,
		rs.ID, rs.Name, rs.Version, string(rulesJSON), rs.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("save ruleset: %w", err)
	}
	return nil
}

// GetRuleSet 按 ID 获取规则集。
func (s *Store) GetRuleSet(id string) (model.RuleSet, error) {
	var rs model.RuleSet
	var rulesJSON, created string
	err := s.db.QueryRow(
		`SELECT id,name,version,rules,created_at FROM rulesets WHERE id=?`, id).
		Scan(&rs.ID, &rs.Name, &rs.Version, &rulesJSON, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return model.RuleSet{}, model.ErrNotFound
	}
	if err != nil {
		return model.RuleSet{}, fmt.Errorf("get ruleset: %w", err)
	}
	if err := json.Unmarshal([]byte(rulesJSON), &rs.Rules); err != nil {
		return model.RuleSet{}, fmt.Errorf("unmarshal rules: %w", err)
	}
	rs.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return rs, nil
}

// ListRuleSets 列出全部规则集。
func (s *Store) ListRuleSets() ([]model.RuleSet, error) {
	rows, err := s.db.Query(`SELECT id,name,version,rules,created_at FROM rulesets ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list rulesets: %w", err)
	}
	defer rows.Close()
	var out []model.RuleSet
	for rows.Next() {
		var rs model.RuleSet
		var rulesJSON, created string
		if err := rows.Scan(&rs.ID, &rs.Name, &rs.Version, &rulesJSON, &created); err != nil {
			return nil, fmt.Errorf("scan ruleset: %w", err)
		}
		if err := json.Unmarshal([]byte(rulesJSON), &rs.Rules); err != nil {
			return nil, fmt.Errorf("unmarshal rules: %w", err)
		}
		rs.CreatedAt, _ = time.Parse(time.RFC3339, created)
		out = append(out, rs)
	}
	return out, rows.Err()
}
