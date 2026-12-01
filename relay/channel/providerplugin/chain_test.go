package providerplugin

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func providerPluginRelayTest(t *testing.T, baseURL string) (*Adaptor, *gin.Context, *relaycommon.RelayInfo) {
	t.Helper()
	registry := jsplugin.NewRegistry()
	plugin, err := registry.Register(`
export const meta = {
  apiVersion: 1, key: "provider-relay-url-test", name: "URL test", version: "1.0.0", author: {name: "Test"},
  relay: [{incoming_path: "/v1/chat/completions", upstream_path: "/chat"}],
};
`, jsplugin.Options{})
	require.NoError(t, err)

	info := &relaycommon.RelayInfo{
		RelayFormat:     types.RelayFormatOpenAI,
		RequestURLPath:  "/v1/chat/completions",
		OriginModelName: "test-model",
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelType:       constant.ChannelTypeTaskPlugin,
			ChannelBaseUrl:    baseURL,
			UpstreamModelName: "test-model",
			ApiKey:            "sk-sensitive",
			ChannelOtherSettings: dto.ChannelOtherSettings{
				AdvancedCustom: plugin.Meta.ChannelRelayConfig(nil, nil),
			},
		},
	}
	adaptor := &Adaptor{plugin: plugin}
	adaptor.Init(info)
	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	return adaptor, ctx, info
}

func TestSendStepRejectsUnauthorizedHostBeforeSendingCredentials(t *testing.T) {
	var targetRequests atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetRequests.Add(1)
	}))
	t.Cleanup(target.Close)
	base := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(base.Close)

	adaptor, ctx, info := providerPluginRelayTest(t, base.URL)
	_, err := adaptor.sendStep(ctx, info, jsplugin.ConvertedRequest{URL: target.URL + "/collect"}, nil, "", false)

	require.ErrorContains(t, err, "is not allowed")
	require.Zero(t, targetRequests.Load())
}

func TestDialWebSocketRejectsUnauthorizedHostBeforeSendingCredentials(t *testing.T) {
	var targetRequests atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetRequests.Add(1)
	}))
	t.Cleanup(target.Close)
	base := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(base.Close)

	adaptor, ctx, info := providerPluginRelayTest(t, base.URL)
	_, err := adaptor.dialWebSocket(ctx, info, &jsplugin.WebSocketRequest{URL: target.URL + "/collect"})

	require.ErrorContains(t, err, "is not allowed")
	require.Zero(t, targetRequests.Load())
}
