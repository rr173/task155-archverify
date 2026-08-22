package publish

import (
	"encoding/json"

	"task155-archverify/internal/detect"
	"task155-archverify/internal/model"
)

// Diff 对比两个发布版本的替换清单差异。
type Diff struct {
	OnlyInA []detect.Replacement `json:"only_in_a"`
	OnlyInB []detect.Replacement `json:"only_in_b"`
}

// Compare 比较两个发布版本，返回差异。
func Compare(a, b model.PublishVersion) (Diff, error) {
	var ra, rb []detect.Replacement
	if err := json.Unmarshal([]byte(a.Replacements), &ra); err != nil {
		return Diff{}, err
	}
	if err := json.Unmarshal([]byte(b.Replacements), &rb); err != nil {
		return Diff{}, err
	}
	setB := map[string]bool{}
	for _, r := range rb {
		setB[r.Original] = true
	}
	setA := map[string]bool{}
	for _, r := range ra {
		setA[r.Original] = true
	}
	var d Diff
	for _, r := range ra {
		if !setB[r.Original] {
			d.OnlyInA = append(d.OnlyInA, r)
		}
	}
	for _, r := range rb {
		if !setA[r.Original] {
			d.OnlyInB = append(d.OnlyInB, r)
		}
	}
	return d, nil
}
