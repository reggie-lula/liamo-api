package plugins_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/QuantumNous/new-api/relay/channel/task/doubao"
	jsadaptor "github.com/QuantumNous/new-api/relay/channel/task/jsplugin"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Exercise the real decoder and the host's usage validation before inspecting
// the upstream payload. In particular, Ark's -1 must never be a multiplier.
func prepareDoubaoVideo(t *testing.T, path string, payload map[string]any) (*gin.Context, *jsadaptor.TaskAdaptor, *relaycommon.RelayInfo) {
	t.Helper()
	data, err := common.Marshal(payload)
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(data))
	request.Header.Set("Content-Type", "application/json")
	return decodeDoubaoVideo(t, request, payload["model"].(string))
}

func decodeDoubaoVideo(t *testing.T, request *http.Request, model string) (*gin.Context, *jsadaptor.TaskAdaptor, *relaycommon.RelayInfo) {
	t.Helper()
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = request
	path := request.URL.Path
	generation := jsplugin.DefaultRegistry.Generation()
	if binding, ok := generation.LookupDeclaredRoute(http.MethodPost, path); ok {
		c.Set(jsplugin.ContextKeyPinnedRoute, jsplugin.PinnedRoute{Generation: generation, Plugin: binding.Plugin, Route: binding.Route})
		middleware.PrepareTaskPluginRoute()(c)
	} else if path == "/v1/video/generations" {
		// The legacy endpoint selects the adaptor by channel. Let it decode
		// the original HTTP body through ValidateBasicTaskRequest.
		plugin, found := generation.GetByChannelType(constant.ChannelTypeDoubaoVideo)
		require.True(t, found)
		c.Set(jsplugin.ContextKeyPinnedPlugin, jsplugin.PinnedPlugin{Generation: generation, Plugin: plugin})
		c.Set("resolved_task_model", model)
	} else {
		middleware.PinTaskPluginEndpoint()(c)
		middleware.PrepareTaskPluginEndpoint()(c)
	}
	if c.IsAborted() {
		require.Equal(t, http.StatusBadRequest, recorder.Code, recorder.Body.String())
		return c, nil, nil
	}
	pinned, ok := c.MustGet(jsplugin.ContextKeyPinnedPlugin).(jsplugin.PinnedPlugin)
	require.True(t, ok)
	require.Equal(t, "doubao", pinned.Plugin.Meta.Key)
	require.Equal(t, model, c.GetString("resolved_task_model"))
	info := &relaycommon.RelayInfo{
		OriginModelName: model,
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelBaseUrl:    "https://ark.example.com",
			UpstreamModelName: model,
		},
		TaskRelayInfo: &relaycommon.TaskRelayInfo{},
	}
	adaptor := jsadaptor.New(pinned.Plugin)
	adaptor.Init(info)
	return c, adaptor, info
}

func TestDoubaoSeedanceVideoEdit(t *testing.T) {
	for _, tc := range []struct {
		model, path, resolution string
		price, tokens           float64
	}{
		{"doubao-seedance-2-5-260628", "/s1/video/generations", "4k", 19, 5832000},
		{"doubao-seedance-2-5-flash-261115", "/v1/responses", "720p", 28, 648000},
		{"doubao-seedance-2-6-261215", "/doubao/api/v3/contents/generations/tasks", "1080p", 46, 1458000},
		{"doubao-seedance-2-6-261215", "/v1/video/generations", "720p", 42, 648000},
		{"doubao-seedance-2-6-flash-261215", "/v1/videos", "480p", 19, 288225},
	} {
		t.Run(tc.model+tc.path, func(t *testing.T) {
			video := map[string]any{"type": "video_url", "role": "reference_video", "video_url": map[string]any{"url": "asset://source"}}
			prompt := "把 @video1 中的天空改成晚霞"
			fields := map[string]any{
				"omni_reference_task_type": "edit", "content": []any{video}, "resolution": tc.resolution,
				"output_format": "mov", "generate_audio": false, "seed": 0,
			}
			var payload map[string]any
			switch tc.path {
			case "/v1/video/generations":
				payload = map[string]any{"model": tc.model, "metadata": fields, "prompt": prompt}
			case "/v1/videos":
				payload = map[string]any{"model": tc.model, "metadata": fields, "seconds": "-1", "prompt": prompt}
			case "/v1/responses":
				payload = map[string]any{"model": tc.model, "metadata": fields, "duration": -1, "input": prompt, "images": []string{"asset://sky"}}
			default:
				payload = fields
				payload["model"] = tc.model
				payload["duration"] = -1
				payload["ratio"] = "adaptive"
				payload["content"] = []any{map[string]any{"type": "text", "text": prompt}, video}
			}
			c, adaptor, info := prepareDoubaoVideo(t, tc.path, payload)
			require.False(t, c.IsAborted())
			require.Nil(t, adaptor.ValidateRequestAndSetAction(c, info))
			assert.Equal(t, constant.TaskActionReferenceToVideo, info.Action)
			reader, err := adaptor.BuildRequestBody(c, info)
			require.NoError(t, err)
			var body map[string]any
			require.NoError(t, common.DecodeJson(reader, &body))
			assert.Equal(t, tc.model, body["model"])
			assert.Equal(t, "edit", body["omni_reference_task_type"])
			assert.Equal(t, "adaptive", body["ratio"])
			assert.Equal(t, -1.0, body["duration"])
			assert.Equal(t, "mov", body["output_format"])
			assert.Equal(t, false, body["generate_audio"])
			assert.Equal(t, 0.0, body["seed"])
			expected := []any{video, map[string]any{"type": "text", "text": prompt}}
			if tc.path == "/v1/responses" {
				expected = append(expected, map[string]any{"type": "image_url", "role": "reference_image", "image_url": map[string]any{"url": "asset://sky"}})
			}
			if payload["content"] != nil {
				assert.Equal(t, payload["content"], body["content"])
			} else {
				assert.ElementsMatch(t, expected, body["content"])
			}
			facts, err := adaptor.ExtractUsageFactsValidated(c, info)
			require.NoError(t, err)
			require.Equal(t, map[string]any{"resolution": tc.resolution, "video_input": "video", "tokens": tc.tokens}, facts)
			_, price, ok := doubao.GetSeedanceTierPriceForUsage(tc.model, facts["resolution"].(string), facts["video_input"] == "video", 0, time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC))
			require.True(t, ok)
			assert.Equal(t, tc.price, price)
			result, err := adaptor.ParseTaskResult(nil, nil, []byte(`{"status":"succeeded","usage":{"completion_tokens":145678,"total_tokens":145680}}`))
			require.NoError(t, err)
			assert.Equal(t, 145678.0, result.UsageFacts["tokens"])
		})
	}
}

func TestDoubaoSeedance26TextToVideo(t *testing.T) {
	payload := map[string]any{
		"model":    "doubao-seedance-2-6-261215",
		"content":  []any{map[string]any{"type": "text", "text": "雨后的街道"}},
		"duration": 4,
	}
	c, adaptor, info := prepareDoubaoVideo(t, "/s1/video/generations", payload)
	require.False(t, c.IsAborted())
	require.Nil(t, adaptor.ValidateRequestAndSetAction(c, info))
	assert.Equal(t, constant.TaskActionTextToVideo, info.Action)
	facts, err := adaptor.ExtractUsageFactsValidated(c, info)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"resolution": "720p", "video_input": "none", "tokens": 86400.0}, facts)
}

func TestDoubaoSeedanceMultipartEditDuration(t *testing.T) {
	const model = "doubao-seedance-2-6-flash-261215"
	const metadata = `{"duration":-1,"omni_reference_task_type":"edit","content":[{"type":"video_url","role":"reference_video","video_url":{"url":"asset://source"}}]}`
	for _, seconds := range []string{"-1", "5"} {
		t.Run(seconds, func(t *testing.T) {
			var form bytes.Buffer
			writer := multipart.NewWriter(&form)
			require.NoError(t, writer.WriteField("model", model))
			require.NoError(t, writer.WriteField("prompt", "把 @video1 中的天空改成晚霞"))
			require.NoError(t, writer.WriteField("metadata", metadata))
			require.NoError(t, writer.WriteField("seconds", seconds))
			require.NoError(t, writer.Close())
			request := httptest.NewRequest(http.MethodPost, "/v1/videos", &form)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			c, adaptor, info := decodeDoubaoVideo(t, request, model)
			if seconds == "5" {
				assert.True(t, c.IsAborted(), "fixed seconds conflict with metadata.duration=-1")
				return
			}
			require.False(t, c.IsAborted())
			require.Nil(t, adaptor.ValidateRequestAndSetAction(c, info))
			reader, err := adaptor.BuildRequestBody(c, info)
			require.NoError(t, err)
			var body map[string]any
			require.NoError(t, common.DecodeJson(reader, &body))
			assert.Equal(t, -1.0, body["duration"])
		})
	}
}

func TestDoubaoSeedanceDurationAndDefaultResolution(t *testing.T) {
	for _, tc := range []struct {
		taskType             string
		duration             any
		ratio                string
		wantDuration, tokens float64
	}{
		{"edit", nil, "adaptive", -1, 648000},
		{"extend", 8, "adaptive", 8, 172800},
		{"reference", 30, "16:9", 30, 648000},
		{"auto", -1, "adaptive", -1, 648000},
	} {
		t.Run(tc.taskType, func(t *testing.T) {
			payload := map[string]any{
				"model": "doubao-seedance-2-6-flash-261215",
				"content": []any{
					map[string]any{"type": "text", "text": "雨后的街道"},
					map[string]any{"type": "video_url", "role": "reference_video", "video_url": map[string]any{"url": "asset://source"}},
				},
				"omni_reference_task_type": tc.taskType,
			}
			if tc.duration != nil {
				payload["duration"] = tc.duration
			}
			if tc.taskType == "reference" || tc.taskType == "auto" {
				payload["ratio"] = tc.ratio
			}
			c, adaptor, info := prepareDoubaoVideo(t, "/s1/video/generations", payload)
			require.False(t, c.IsAborted())
			require.Nil(t, adaptor.ValidateRequestAndSetAction(c, info))
			reader, err := adaptor.BuildRequestBody(c, info)
			require.NoError(t, err)
			var body map[string]any
			require.NoError(t, common.DecodeJson(reader, &body))
			assert.Equal(t, tc.taskType, body["omni_reference_task_type"])
			assert.Equal(t, tc.wantDuration, body["duration"])
			assert.Equal(t, tc.ratio, body["ratio"])
			facts, err := adaptor.ExtractUsageFactsValidated(c, info)
			require.NoError(t, err)
			assert.Equal(t, map[string]any{"resolution": "720p", "video_input": "video", "tokens": tc.tokens}, facts)
		})
	}
}

func TestDoubaoSeedanceOmniConstraints(t *testing.T) {
	video := map[string]any{"type": "video_url", "role": "reference_video", "video_url": map[string]any{"url": "https://cdn.example/video.mp4"}}
	for _, tc := range []struct {
		name   string
		fields map[string]any
	}{
		{"missing video", map[string]any{"content": []any{map[string]any{"type": "text", "text": "edit"}}}},
		{"wrong role", map[string]any{"content": []any{map[string]any{"type": "video_url", "role": "first_frame", "video_url": video["video_url"]}}}},
		{"missing url", map[string]any{"content": []any{map[string]any{"type": "video_url", "role": "reference_video"}}}},
		{"invalid input discount", map[string]any{"omni_reference_task_type": "auto", "content": []any{map[string]any{"type": "text", "text": "hello", "video_url": video["video_url"]}}}},
		{"too many flash videos", map[string]any{"model": "doubao-seedance-2-6-flash-261215", "content": []any{video, video, video, video, video, video}}},
		{"fixed ratio", map[string]any{"ratio": "16:9"}},
		{"fixed edit duration", map[string]any{"duration": 5}},
		{"invalid task type", map[string]any{"omni_reference_task_type": "editing"}},
		{"invalid negative", map[string]any{"duration": -2}},
		{"over 30 seconds", map[string]any{"omni_reference_task_type": "extend", "duration": 31}},
		{"unsupported standard resolution", map[string]any{"resolution": "480p"}},
		{"unsupported Flash resolution", map[string]any{"model": "doubao-seedance-2-6-flash-261215", "resolution": "4K"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload := map[string]any{"model": "doubao-seedance-2-6-261215", "omni_reference_task_type": "edit", "content": []any{video}}
			for key, value := range tc.fields {
				payload[key] = value
			}
			c, adaptor, info := prepareDoubaoVideo(t, "/s1/video/generations", payload)
			if c.IsAborted() {
				return
			}
			taskErr := adaptor.ValidateRequestAndSetAction(c, info)
			require.NotNil(t, taskErr)
			assert.Equal(t, http.StatusBadRequest, taskErr.StatusCode)
		})
	}
}
