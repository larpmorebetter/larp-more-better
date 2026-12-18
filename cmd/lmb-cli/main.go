package main

import (
	"encoding/json"
	"fmt"

	"git.gtahub.st/larp-more-better/lmb-cli/internal/cache"
	"git.gtahub.st/larp-more-better/lmb-cli/internal/rtgi"
	"git.gtahub.st/larp-more-better/lmb-cli/internal/shader"
)

func main() {
	out, _ := json.MarshalIndent(map[string]any{
		"release":       "v0.7.0-hotfix2",
		"native_dxil":   shader.NativeTranslationActive(false),
		"cache_files":   cache.RequiredPackfiles(),
		"rtgi_denoiser": rtgi.DefaultConfig(),
	}, "", "  ")
	fmt.Println(string(out))
}
