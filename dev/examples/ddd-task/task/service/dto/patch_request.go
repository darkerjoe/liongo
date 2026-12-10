package dto

// PatchOp PATCH 单个操作
type PatchOp struct {
	Op       string         `json:"op"`
	Params   map[string]any `json:"params"`
	ValueMap map[string]any `json:"value_map"`
}

// PatchRequest PATCH 请求
type PatchRequest struct {
	Patch []PatchOp `json:"patch"`
}

// Parse 解析 PATCH 请求
func (r *PatchRequest) Parse(params map[string]any) error {
	return parseParams(params, r)
}

func (op PatchOp) ParamsMap() map[string]any {
	merged := make(map[string]any, len(op.Params)+len(op.ValueMap))
	for key, value := range op.Params {
		merged[key] = value
	}
	for key, value := range op.ValueMap {
		merged[key] = value
	}
	return merged
}
