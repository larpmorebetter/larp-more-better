package rtgi

type DenoiserConfig struct {
	TemporalClamp float64 `json:"temporal_clamp"`
	SuppressBoil  bool    `json:"suppress_boil"`
}

func DefaultConfig() DenoiserConfig {
	return DenoiserConfig{TemporalClamp: 0.85, SuppressBoil: true}
}
