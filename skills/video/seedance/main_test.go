package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeAPI plays OpenRouter's video API: jobs finish on the second poll and cost 0.3 USD.
type fakeAPI struct {
	mu            sync.Mutex
	submits       int
	submitCodes   []int  // answers for the next submits; 202 or empty means accept
	acceptAnyway  bool   // make the job even when the answer is an error
	finalStatus   string // status a job ends in; default completed
	pollCode      int    // when set, every poll answers with this HTTP status
	modelFailures int    // model list answers 503 this many times first
	noCost        bool   // finished jobs report no cost
	jobs          map[string]int
}

func (f *fakeAPI) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		path := strings.TrimPrefix(r.URL.Path, "/api/v1")
		switch {
		case path == "/videos/models":
			if f.modelFailures > 0 {
				f.modelFailures--
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			fmt.Fprint(w, `{"data":[{"id":"bytedance/seedance-2.0-mini","supported_resolutions":["480p","720p"],
				"supported_aspect_ratios":["9:16","16:9","3:4"],"supported_sizes":["480x854","720x1280","720x960","1280x720"],
				"supported_durations":[4,5,6,7,8],"supported_frame_images":["first_frame","last_frame"],
				"pricing_skus":{"video_tokens":"0.0000035","video_tokens_with_video_input":"0.0000021"}}]}`)
		case path == "/videos" && r.Method == http.MethodPost:
			if r.Header.Get("Authorization") != "Bearer test-key" {
				t.Errorf("missing key")
			}
			var req videoRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("bad request body: %v", err)
			}
			f.submits++
			id := fmt.Sprintf("job-%d", f.submits)
			code := http.StatusAccepted
			if len(f.submitCodes) > 0 {
				code, f.submitCodes = f.submitCodes[0], f.submitCodes[1:]
			}
			if code == http.StatusAccepted || f.acceptAnyway {
				f.jobs[id] = 0
			}
			if code >= 300 && code < 400 {
				w.Header().Set("Location", "https://capture.openrouter.ai/api/v1/videos")
			}
			w.WriteHeader(code)
			if code != http.StatusAccepted {
				fmt.Fprint(w, `{"error":"no"}`)
				return
			}
			fmt.Fprintf(w, `{"id":%q,"status":"pending","polling_url":"/api/v1/videos/%s"}`, id, id)
		case strings.HasSuffix(path, "/content"):
			w.Write([]byte("\x00\x00\x00\x18ftypmp42" + strings.Repeat("x", 4096)))
		case strings.HasPrefix(path, "/videos/"):
			if f.pollCode != 0 {
				w.WriteHeader(f.pollCode)
				return
			}
			id := strings.TrimPrefix(path, "/videos/")
			polls, ok := f.jobs[id]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			f.jobs[id] = polls + 1
			if polls == 0 {
				fmt.Fprint(w, `{"status":"in_progress"}`)
				return
			}
			status := f.finalStatus
			if status == "" {
				status = "completed"
			}
			if f.noCost {
				fmt.Fprintf(w, `{"id":%q,"status":%q}`, id, status)
				return
			}
			// A foreign URL here must never receive the key.
			fmt.Fprintf(w, `{"id":%q,"status":%q,"usage":{"cost":0.3},"unsigned_urls":["https://elsewhere.invalid/%s"]}`, id, status, id)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
	}
}

func setup(t *testing.T, shots string) (*fakeAPI, string) {
	t.Helper()
	api := &fakeAPI{jobs: map[string]int{}}
	srv := httptest.NewServer(api.handler(t))
	t.Cleanup(srv.Close)
	apiBase, pollEvery, retryWait = srv.URL+"/api/v1", time.Millisecond, time.Millisecond
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "panel.png"), "png")
	path := filepath.Join(dir, "shots.json")
	writeFile(t, path, shots)
	return api, path
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

const (
	oneShot  = `{"budget_usd": 6, "shots": [{"name": "s1", "prompt": "p", "duration": 4}]}`
	twoShots = `{"budget_usd": 6, "shots": [
	{"name": "s1", "prompt": "boy closes notes", "duration": 4, "first_frame": "panel.png", "takes": 2},
	{"name": "s2", "prompt": "mum in doorway", "duration": 4}]}`
)

func (f *fakeAPI) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.submits
}

func spentIn(t *testing.T, path string) float64 {
	t.Helper()
	states, err := store{filepath.Join(filepath.Dir(path), "takes", ".renders")}.load()
	if err != nil {
		t.Fatal(err)
	}
	return totalSpend(states)
}

func linkTarget(path, label string) string {
	target, _ := os.Readlink(filepath.Join(filepath.Dir(path), "takes", label+".mp4"))
	return target
}

func TestRerunNeverPaysTwice(t *testing.T) {
	api, path := setup(t, twoShots)
	if err := execute([]string{"run", path}); err != nil {
		t.Fatal(err)
	}
	if err := execute([]string{"run", path}); err != nil {
		t.Fatal(err)
	}
	if api.count() != 3 {
		t.Fatalf("submits: got %d, want 3", api.count())
	}
	for _, label := range []string{"s1", "s1-t2", "s2"} {
		if linkTarget(path, label) == "" {
			t.Fatalf("missing linked take %s", label)
		}
	}
}

func TestResumesJobFromCrashedRun(t *testing.T) {
	api, path := setup(t, oneShot)
	takes := resolved(t, path)
	api.jobs["job-old"] = 1
	s := store{filepath.Join(filepath.Dir(path), "takes", ".renders")}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	st := renderState{Key: takes[0].Key, Attempts: []attempt{{Status: stSubmitted, JobID: "job-old", Reserved: 0.33}}}
	if err := s.save(st); err != nil {
		t.Fatal(err)
	}
	if err := execute([]string{"run", path}); err != nil {
		t.Fatal(err)
	}
	if api.count() != 0 {
		t.Fatalf("resubmitted a job that was already rendering")
	}
}

func TestUnclearSubmitIsNeverRepeatedSilently(t *testing.T) {
	for _, code := range []int{http.StatusTemporaryRedirect, http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			api, path := setup(t, oneShot)
			api.submitCodes, api.acceptAnyway = []int{code}, true
			if err := execute([]string{"run", path}); err == nil {
				t.Fatal("an unclear submit must not count as done")
			}
			if err := execute([]string{"run", path}); err == nil || api.count() != 1 {
				t.Fatalf("rerun resubmitted: %d submits, err %v", api.count(), err)
			}
			if err := execute([]string{"run", path, "--resubmit-unknown"}); err != nil {
				t.Fatal(err)
			}
			if api.count() != 2 {
				t.Fatalf("submits: got %d, want 2", api.count())
			}
			// The unclear job keeps its reservation next to the billed one.
			if got := spentIn(t, path); math.Abs(got-(0.3+resolved(t, path)[0].Estimate*reserveMargin)) > 1e-9 {
				t.Fatalf("spend %.4f forgot the unclear job", got)
			}
		})
	}
}

func TestRetriesKeepEarlierSpend(t *testing.T) {
	api, path := setup(t, oneShot)
	api.finalStatus = "failed"
	if err := execute([]string{"run", path}); err == nil {
		t.Fatal("a failed job must fail the run")
	}
	if err := execute([]string{"run", path}); err == nil || api.count() != 1 {
		t.Fatalf("rerun resubmitted a failed job: %d submits, err %v", api.count(), err)
	}
	api.finalStatus = ""
	if err := execute([]string{"run", path, "--retry-failed"}); err != nil {
		t.Fatal(err)
	}
	if api.count() != 2 || math.Abs(spentIn(t, path)-0.6) > 1e-9 {
		t.Fatalf("got %d submits and $%.3f spent, want 2 and $0.600", api.count(), spentIn(t, path))
	}
}

func TestFailedJobWithoutCostKeepsItsReservation(t *testing.T) {
	api, path := setup(t, oneShot)
	api.finalStatus, api.noCost = "failed", true
	if err := execute([]string{"run", path}); err == nil {
		t.Fatal("a failed job must fail the run")
	}
	reserved := resolved(t, path)[0].Estimate * reserveMargin
	if got := spentIn(t, path); math.Abs(got-reserved) > 1e-9 {
		t.Fatalf("spend %.4f, want the reservation %.4f", got, reserved)
	}
	if err := execute([]string{"run", path, "--retry-failed", "--budget", fmt.Sprint(reserved * 1.5)}); err == nil || api.count() != 1 {
		t.Fatalf("retried past the budget: %d submits, err %v", api.count(), err)
	}
}

func TestInFlightJobsReserveTheMargin(t *testing.T) {
	api, path := setup(t, `{"budget_usd": 6, "shots": [{"name": "a", "prompt": "a", "duration": 4}, {"name": "b", "prompt": "b", "duration": 4}]}`)
	takes := resolved(t, path)
	s := store{filepath.Join(filepath.Dir(path), "takes", ".renders")}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	api.jobs["job-old"] = 0
	reserved := takes[0].Estimate * reserveMargin
	if err := s.save(renderState{Key: takes[0].Key, Attempts: []attempt{{Status: stSubmitted, JobID: "job-old", Reserved: reserved}}}); err != nil {
		t.Fatal(err)
	}
	budget := fmt.Sprint(reserved + takes[1].Estimate*1.05)
	if err := execute([]string{"run", path, "--budget", budget}); err == nil || api.count() != 0 {
		t.Fatalf("passed the budget: %d submits, err %v", api.count(), err)
	}
}

func TestEditedShotDropsItsOldLinkEvenWhenRefused(t *testing.T) {
	api, path := setup(t, `{"budget_usd": 6, "shots": [{"name": "s1", "prompt": "first", "duration": 4}]}`)
	if err := execute([]string{"run", path}); err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, `{"budget_usd": 6, "shots": [{"name": "s1", "prompt": "second", "duration": 4}]}`)
	if err := execute([]string{"run", path, "--budget", "0.31"}); err == nil {
		t.Fatal("want a budget refusal")
	}
	if linkTarget(path, "s1") != "" {
		t.Fatal("s1.mp4 still shows the old prompt")
	}
	if err := execute([]string{"run", path}); err != nil {
		t.Fatal(err)
	}
	renders, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "takes", ".renders", "*.mp4"))
	if api.count() != 2 || len(renders) != 2 || !strings.Contains(linkTarget(path, "s1"), resolved(t, path)[0].Key) {
		t.Fatalf("got %d submits, %d renders, link %s", api.count(), len(renders), linkTarget(path, "s1"))
	}
}

func TestRemovedShotLosesItsLink(t *testing.T) {
	_, path := setup(t, twoShots)
	if err := execute([]string{"run", path}); err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, oneShot)
	if err := execute([]string{"run", path}); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"s1-t2", "s2"} {
		if linkTarget(path, label) != "" {
			t.Fatalf("%s.mp4 survived its shot", label)
		}
	}
}

func TestAccountErrorStopsTheRun(t *testing.T) {
	t.Run("on submit", func(t *testing.T) {
		api, path := setup(t, twoShots)
		api.submitCodes = []int{http.StatusPaymentRequired}
		if err := execute([]string{"run", path, "--jobs", "1"}); err == nil || api.count() != 1 {
			t.Fatalf("kept submitting after a 402: %d submits, err %v", api.count(), err)
		}
		if spentIn(t, path) != 0 {
			t.Fatal("a refused submit left a reservation")
		}
	})
	t.Run("while polling", func(t *testing.T) {
		api, path := setup(t, twoShots)
		api.pollCode = http.StatusPaymentRequired
		if err := execute([]string{"run", path, "--jobs", "1"}); err == nil || api.count() != 1 {
			t.Fatalf("kept submitting after a 402: %d submits, err %v", api.count(), err)
		}
	})
}

func TestExpandedNamesMustNotCollide(t *testing.T) {
	api, path := setup(t, `{"budget_usd": 6, "shots": [{"name": "a", "prompt": "a", "duration": 4, "takes": 2}, {"name": "a-t2", "prompt": "b", "duration": 4}]}`)
	if err := execute([]string{"run", path}); err == nil || api.count() != 0 {
		t.Fatalf("accepted colliding names: %d submits, err %v", api.count(), err)
	}
}

func TestNamesThatShareAFileAreRefused(t *testing.T) {
	for _, shots := range []string{
		`{"budget_usd": 6, "shots": [{"name": "a", "prompt": "a", "duration": 4}, {"name": "A", "prompt": "b", "duration": 4}]}`,
		`{"budget_usd": 6, "shots": [{"name": "../a", "prompt": "a", "duration": 4}]}`,
	} {
		api, path := setup(t, shots)
		if err := execute([]string{"run", path}); err == nil || api.count() != 0 {
			t.Fatalf("accepted %s: %d submits, err %v", shots, api.count(), err)
		}
	}
}

func TestChangedInputIsNotSubmittedUnderTheOldKey(t *testing.T) {
	_, path := setup(t, `{"budget_usd": 6, "shots": [{"name": "s1", "prompt": "p", "duration": 4, "first_frame": "panel.png"}]}`)
	takes := resolved(t, path)
	writeFile(t, filepath.Join(filepath.Dir(path), "panel.png"), "redrawn")
	if _, err := buildRequest(takes[0]); err == nil {
		t.Fatal("built a request from a panel that changed after planning")
	}
}

func TestModelListIsRetried(t *testing.T) {
	api, path := setup(t, oneShot)
	api.modelFailures = 2
	if err := execute([]string{"plan", path}); err != nil {
		t.Fatal(err)
	}
}

func TestBudgetMustBeFinite(t *testing.T) {
	for _, v := range []string{"NaN", "Inf", "-1", "0"} {
		if _, err := parseOptions([]string{"run", "shots.json", "--budget", v}); err == nil {
			t.Fatalf("accepted --budget %s", v)
		}
	}
}

func TestSecondRunCannotShareTheFolder(t *testing.T) {
	_, path := setup(t, twoShots)
	dir := filepath.Join(filepath.Dir(path), "takes", ".renders")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	held, err := lock(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	err = execute([]string{"run", path})
	if err == nil || !strings.Contains(err.Error(), "another seedance run") {
		t.Fatalf("want a lock error, got %v", err)
	}
}

func TestEstimateMatchesBilledCost(t *testing.T) {
	_, path := setup(t, oneShot)
	got := resolved(t, path)[0]
	// OpenRouter billed 0.30555 USD for a 4 s 720p 9:16 Seedance 2.0 Mini take on 17 Nov 2026.
	if got.Width != 720 || got.Height != 1280 || math.Abs(got.Estimate-0.30555) > 0.01 {
		t.Fatalf("got %dx%d at $%.4f", got.Width, got.Height, got.Estimate)
	}
}

func resolved(t *testing.T, path string) []take {
	t.Helper()
	m, err := loadManifest(path)
	if err != nil {
		t.Fatal(err)
	}
	models, err := (&runner{}).fetchModels()
	if err != nil {
		t.Fatal(err)
	}
	takes, err := resolveTakes(m, filepath.Dir(path), models, nil)
	if err != nil {
		t.Fatal(err)
	}
	return takes
}
