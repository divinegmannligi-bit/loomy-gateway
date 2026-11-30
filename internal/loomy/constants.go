package loomy

const (
	DefaultModelBase       = "https://loomyad.xunfei.cn/api/v1"
	DefaultAccountBase     = "https://account.xfinfr.com"
	DefaultAccountAppID    = "GM3LOOMY"
	DefaultAccessKeyID     = "2thryby66wxi53sk"
	DefaultAccessKeySecret = "zsak6eadrbawz683wf5r3m2snrwj868r"
	DefaultLoomyVersion    = "0.9.38"
	DefaultModel           = "deepseek-v4-flash-0731"

	SessionExpireSeconds = 14 * 24 * 3600

	DeviceID             = "web"
	WebModelID           = "Web"
	ClientVersion        = "1.0.0"
	ClientUA             = "Loomy|Desktop|Electron|macOS"
	CampusDeviceIDPrefix = "loomy-campus-"
)

type ModelInfo struct {
	ID            string   `json:"id"`
	Object        string   `json:"object"`
	OwnedBy       string   `json:"owned_by"`
	Name          string   `json:"name,omitempty"`
	Multiplier    float64  `json:"multiplier,omitempty"`
	ContextLength int      `json:"context_length,omitempty"`
	Modalities    []string `json:"modalities,omitempty"`
}

func FallbackModels() []map[string]any {
	raw := []ModelInfo{
		{ID: "spark-x", Object: "model", OwnedBy: "loomy", Name: "Spark X2.5 (x0.1)", Multiplier: 0.1, ContextLength: 1048576, Modalities: []string{"text"}},
		{ID: "GLM-5.3-Flash", Object: "model", OwnedBy: "loomy", Name: "GLM 5.3 Flash (x0.8)", Multiplier: 0.8, ContextLength: 1048576, Modalities: []string{"text", "image", "video"}},
		{ID: "qwen3.8-flash", Object: "model", OwnedBy: "loomy", Name: "qwen 3.8 flash (x0.8)", Multiplier: 0.8, ContextLength: 1000000, Modalities: []string{"text", "image", "video"}},
		{ID: "deepseek-v4-flash-0731", Object: "model", OwnedBy: "loomy", Name: "DeepSeek V4 Flash 0731 (x3.0)", Multiplier: 3.0, ContextLength: 1048576, Modalities: []string{"text"}},
		{ID: "mimo-v2.5", Object: "model", OwnedBy: "loomy", Name: "MiMo V2.5 (x3.3)", Multiplier: 3.3, ContextLength: 1048576, Modalities: []string{"text", "image", "audio", "video"}},
		{ID: "MiniMax-M3", Object: "model", OwnedBy: "loomy", Name: "MiniMax M3 (x4.0)", Multiplier: 4.0, ContextLength: 1048576, Modalities: []string{"text", "image", "video"}},
		{ID: "Kimi-k2.6", Object: "model", OwnedBy: "loomy", Name: "Kimi k2.6 (x6.5)", Multiplier: 6.5, ContextLength: 262144, Modalities: []string{"text", "image", "video"}},
		{ID: "qwen-3.8-max", Object: "model", OwnedBy: "loomy", Name: "Qwen 3.8 Max (x12.0)", Multiplier: 12.0, ContextLength: 1000000, Modalities: []string{"text"}},
		{ID: "Hy-Image-3.5-preview", Object: "model", OwnedBy: "loomy", Name: "Hy image 3.5 preview", Multiplier: 0.0, ContextLength: 100000, Modalities: []string{"text", "image"}},
		{ID: "doubao-seedream-5-lite", Object: "model", OwnedBy: "loomy", Name: "Doubao seedream 5 lite", Multiplier: 0.0, ContextLength: 128000, Modalities: []string{"text", "image"}},
		{ID: "qwen-image-3.0-pro", Object: "model", OwnedBy: "loomy", Name: "qwen image 3.0 pro", Multiplier: 0.0, ContextLength: 0, Modalities: []string{"text", "image"}},
	}
	out := make([]map[string]any, 0, len(raw))
	for _, m := range raw {
		out = append(out, map[string]any{
			"id":             m.ID,
			"object":         m.Object,
			"owned_by":       m.OwnedBy,
			"name":           m.Name,
			"multiplier":     m.Multiplier,
			"context_length": m.ContextLength,
			"modalities":     m.Modalities,
		})
	}
	return out
}
