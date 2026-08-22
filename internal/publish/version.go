package publish

import (
	"encoding/json"

	"task155-archverify/internal/detect"
	"task155-archverify/internal/model"
	"task155-archverify/internal/util"
)

// BuildVersion 构造一个不可变发布版本实体（只新建，不覆盖）。
func BuildVersion(docID string, ver int, contentHash, rulesetID string, ruleVer int, replacements []detect.Replacement, parent int) (model.PublishVersion, error) {
	repJSON, err := json.Marshal(replacements)
	if err != nil {
		return model.PublishVersion{}, err
	}
	return model.PublishVersion{
		ID:            util.NewID("pub"),
		DocID:         docID,
		Version:       ver,
		ContentHash:   contentHash,
		RuleSetID:     rulesetID,
		RuleVersion:   ruleVer,
		Replacements:  string(repJSON),
		Token:         NewToken(),
		Status:        model.PubActive,
		ParentVersion: parent,
	}, nil
}
