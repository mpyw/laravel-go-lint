package oracle_test

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com"
	"go.laravel.com/aitest"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/ai/lacking"
	"example.com/app/ai/threaded"
)

// TestAProviderFailsForWhatItCantDo runs each case with fakes that answer for every
// provider. One with a want must fail in its words, and one without must pass.
func TestAProviderFailsForWhatItCantDo(t *testing.T) {
	for _, c := range slices.Concat(lacking.Lacking, lacking.Listed) {
		eachAgent(t, "Lacking", c, func(t *testing.T, client *laraveltest.Client, reported bool) {
			aitest.New(client).RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) { return aitest.Text("hello"), nil })
			aitest.FakeEmbeddings(client)
			aitest.FakeImages(client)
			aitest.FakeAudio(client)
			aitest.FakeTranscriptions(client)
			aitest.FakeClassification(client).RespondFunc(func(aitest.RecordedClassification) (any, error) { return 1.0, nil })
			err := c(client.Context())
			if !reported {
				if err != nil {
					t.Errorf("no analyzer reports the case, but it fails with %v", err)
				}

				return
			}
			file, line := placeOf(c)
			want := wantsWithin(t, file, line)[0]
			if err == nil || want.FindString(strings.TrimPrefix(err.Error(), "ai: ")) != strings.TrimPrefix(err.Error(), "ai: ") {
				t.Errorf("the run ends with %v, not with %s", err, want)
			}
		})
	}
}

// TestAnIDThatOnlyAGUISendsIsLost serves each stream. The answer of one with a want must
// not hold the ID that the stream is given, and that of one without must.
func TestAnIDThatOnlyAGUISendsIsLost(t *testing.T) {
	for _, c := range threaded.Answers {
		file, line := placeOf(c)
		eachAgent(t, "Threaded", c, func(t *testing.T, _ *laraveltest.Client, _ bool) {
			options := agentOptions()
			options.Routes = laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
				route.Post("/", func(r *web.Request) *web.Response { return c(r) })
			}}
			client := laraveltest.New(t, options)
			aitest.New(client).RespondFunc(func(aitest.RecordedRequest) (aitest.Reply, error) { return aitest.Text("hello"), nil })
			res := client.Post("/", nil)
			if res.Status != 200 || !strings.Contains(res.Body, "hello") {
				t.Fatalf("the visitor gets %d %s", res.Status, res.Body)
			}
			reported := len(wantsWithin(t, file, line)) > 0
			if sent := strings.Contains(res.Body, threaded.ID); sent == reported {
				t.Errorf("the answer holds the ID: %t, and an analyzer says that it never does: %t", sent, reported)
			}
		})
	}
}
