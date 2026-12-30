package unified

import (
	"reflect"
	"testing"

	"github.com/sammcj/mcp-devtools/internal/tools/internetsearch/duckduckgo"
	"github.com/sammcj/mcp-devtools/internal/tools/internetsearch/keenable"
)

func TestKeenableRequiresExplicitSelection(t *testing.T) {
	t.Setenv("KEENABLE_API_KEY", "test-key")
	duck := duckduckgo.NewDuckDuckGoProvider()
	k := keenable.NewProvider()
	if k == nil {
		t.Fatal("expected Keenable provider")
	}

	baseline := &InternetSearchTool{providers: map[string]SearchProvider{"duckduckgo": duck}}
	tool := &InternetSearchTool{providers: map[string]SearchProvider{"duckduckgo": duck, "keenable": k}}

	if got, want := tool.getOrderedProviders("web", ""), baseline.getOrderedProviders("web", ""); !reflect.DeepEqual(got, want) {
		t.Errorf("automatic providers = %v, want %v", got, want)
	}
	if got := tool.getOrderedProviders("web", "keenable"); !reflect.DeepEqual(got, []string{"keenable"}) {
		t.Errorf("explicit Keenable = %v", got)
	}
	if got := tool.getOrderedProviders("image", "keenable"); len(got) != 0 {
		t.Errorf("unsupported type returned %v", got)
	}
	if got := baseline.getOrderedProviders("web", "keenable"); len(got) != 0 {
		t.Errorf("unconfigured Keenable returned %v", got)
	}
}
