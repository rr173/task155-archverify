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

// occurrence 唯一定位一次替换出现：位置 + 原文 + 脱敏结果 + 类目。
// 不能只按原文文本定位——重复出现的相同原文会在集合里合并成一个键，
// 丢掉各次出现的位置，也抹平同一位置上的替换变化。
type occurrence struct {
	start, end       int
	original, masked string
	category         string
}

func occurrenceOf(r detect.Replacement) occurrence {
	return occurrence{
		start:    r.Start,
		end:      r.End,
		original: r.Original,
		masked:   r.Masked,
		category: r.Category,
	}
}

// Compare 比较两个发布版本，按每次出现的（位置 + 替换结果）做 multiset 差异，
// 保留重复原文各次出现的位置与对应替换变化。
func Compare(a, b model.PublishVersion) (Diff, error) {
	var ra, rb []detect.Replacement
	if err := json.Unmarshal([]byte(a.Replacements), &ra); err != nil {
		return Diff{}, err
	}
	if err := json.Unmarshal([]byte(b.Replacements), &rb); err != nil {
		return Diff{}, err
	}
	// 以出现次数（multiset）配平：A、B 各自相同位置与替换结果的命中互相抵消，
	// 剩余的即为各自独有的出现——重复原文不会被折叠成一个。
	countB := map[occurrence]int{}
	for _, r := range rb {
		countB[occurrenceOf(r)]++
	}
	countA := map[occurrence]int{}
	for _, r := range ra {
		countA[occurrenceOf(r)]++
	}
	var d Diff
	for _, r := range ra {
		k := occurrenceOf(r)
		if countB[k] > 0 {
			countB[k]--
			continue
		}
		d.OnlyInA = append(d.OnlyInA, r)
	}
	for _, r := range rb {
		k := occurrenceOf(r)
		if countA[k] > 0 {
			countA[k]--
			continue
		}
		d.OnlyInB = append(d.OnlyInB, r)
	}
	return d, nil
}
