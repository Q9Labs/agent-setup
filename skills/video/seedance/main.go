// Seedance renders a shot list on OpenRouter's video API. Each take is paid for once:
// a rerun skips finished takes, resumes jobs that are still rendering, never repeats a
// submit that may have reached the server, and refuses to start a run that could pass
// the budget. One run at a time holds the output folder.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	defaultModel = "bytedance/seedance-2.0-mini"
	framesPerSec = 24
	// Billed cost ran 1 to 6 percent over the token estimate in real runs, so every job
	// that may still bill reserves this multiple of its estimate.
	reserveMargin = 1.1
)

var (
	apiBase   = envOr("SEEDANCE_API_BASE", "https://openrouter.ai/api/v1")
	uploadURL = envOr("SEEDANCE_UPLOAD_URL", "https://tmpfiles.org/api/v1/upload")
	pollEvery = 15 * time.Second
	retryWait = 2 * time.Second
	// Redirects are never followed for us: a replayed POST could bill twice and a
	// followed redirect could carry the key to another host.
	client      = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	errHelp     = errors.New("help")
	errStopping = errors.New("not submitted: an earlier answer said the key is invalid, out of credit or at its limit")
)

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func usage() string {
	return `Usage: seedance plan|run SHOTS.json [options]

  plan                  show each take's state and what run would spend; changes nothing
  run                   render every take that is not finished, then link takes/<shot>.mp4

  --out DIR             take folder (default: takes/ next to SHOTS.json)
  --only a,b            render only these shots; the others keep their state
  --jobs N              takes rendering at once (default: 4)
  --budget USD          override budget_usd from SHOTS.json
  --timeout MIN         stop waiting on jobs after MIN minutes; a rerun resumes them (default: 30)
  --retry-failed        submit takes whose last job failed again
  --resubmit-unknown    submit takes whose last submit got no clear answer; the first job
                        may also bill, so check OpenRouter's activity page first

SHOTS.json:
  {
    "model": "bytedance/seedance-2.0-mini", "resolution": "720p", "aspect_ratio": "9:16",
    "audio": false, "seed": 2026, "budget_usd": 6,
    "shots": [
      {"name": "s1", "prompt_file": "prompts/s1.txt", "duration": 4,
       "first_frame": "panels/01.png", "refs": ["cast/adam.png", "voices/adam.wav"], "takes": 2}
    ]
  }

A shot may override model, resolution, aspect_ratio, audio and seed. Paths are relative to
SHOTS.json. Take 1 links to takes/<shot>.mp4 and take N to takes/<shot>-tN.mp4; a link
exists only while it shows the current version of its shot. Editing a shot or one of its
files makes a new render and keeps the old one in takes/.renders/. Every submit is kept in
takes/.renders/<key>.json, and the budget counts all of them, including old versions.
Local audio refs are uploaded to tmpfiles.org just before submit, because the API takes
audio only as an HTTPS URL. The last line of a run starts with FINISHED.
`
}

type settings struct {
	Model       string `json:"model,omitempty"`
	Resolution  string `json:"resolution,omitempty"`
	AspectRatio string `json:"aspect_ratio,omitempty"`
	Audio       *bool  `json:"audio,omitempty"`
	Seed        *int   `json:"seed,omitempty"`
}

type shot struct {
	settings
	Name       string   `json:"name"`
	Prompt     string   `json:"prompt"`
	PromptFile string   `json:"prompt_file"`
	Duration   int      `json:"duration"`
	FirstFrame string   `json:"first_frame"`
	LastFrame  string   `json:"last_frame"`
	Refs       []string `json:"refs"`
	Takes      int      `json:"takes"`
}

type manifest struct {
	settings
	BudgetUSD float64 `json:"budget_usd"`
	Shots     []shot  `json:"shots"`
}

// input is a local file or HTTPS URL with the content hash that the take's key was made from.
type input struct {
	Path, Sum string
}

// take is one render request with every input resolved; its key names the render on disk.
type take struct {
	Label, Model, Resolution, AspectRatio, Prompt string
	Audio, Selected                               bool
	Seed, Duration, Width, Height                 int
	First, Last                                   input
	Refs                                          []input
	Key                                           string
	Estimate                                      float64
}

type videoModel struct {
	ID                    string            `json:"id"`
	SupportedResolutions  []string          `json:"supported_resolutions"`
	SupportedAspectRatios []string          `json:"supported_aspect_ratios"`
	SupportedSizes        []string          `json:"supported_sizes"`
	SupportedDurations    []int             `json:"supported_durations"`
	SupportedFrameImages  []string          `json:"supported_frame_images"`
	PricingSkus           map[string]string `json:"pricing_skus"`
}

type mediaURL struct {
	URL string `json:"url"`
}

type mediaInput struct {
	Type      string    `json:"type"`
	ImageURL  *mediaURL `json:"image_url,omitempty"`
	AudioURL  *mediaURL `json:"audio_url,omitempty"`
	VideoURL  *mediaURL `json:"video_url,omitempty"`
	FrameType string    `json:"frame_type,omitempty"`
}

type videoRequest struct {
	Model           string       `json:"model"`
	Prompt          string       `json:"prompt"`
	Duration        int          `json:"duration"`
	Resolution      string       `json:"resolution"`
	AspectRatio     string       `json:"aspect_ratio"`
	GenerateAudio   bool         `json:"generate_audio"`
	Seed            int          `json:"seed"`
	FrameImages     []mediaInput `json:"frame_images,omitempty"`
	InputReferences []mediaInput `json:"input_references,omitempty"`
}

type videoJob struct {
	ID     string          `json:"id"`
	Status string          `json:"status"`
	Error  json.RawMessage `json:"error"`
	Usage  struct {
		Cost *float64 `json:"cost"`
	} `json:"usage"`
}

// Attempt states. "submitting" is written durably before the POST and stays when the
// server gave no clear answer, so that job may exist and bill.
const (
	stSubmitting = "submitting"
	stSubmitted  = "submitted"
	stCompleted  = "completed"
	stFailed     = "failed"
)

type attempt struct {
	Status   string   `json:"status"`
	JobID    string   `json:"job_id,omitempty"`
	Reserved float64  `json:"reserved"`
	Cost     *float64 `json:"cost,omitempty"`
	Error    string   `json:"error,omitempty"`
	Updated  string   `json:"updated"`
}

// charge is what an attempt cost, or what it may still cost while the bill is unknown,
// which includes a failed job that reported no cost.
func (a attempt) charge() float64 {
	if a.Cost != nil {
		return *a.Cost
	}
	return a.Reserved
}

// renderState keeps every submit for one key, so retries never hide earlier spend.
type renderState struct {
	Key        string    `json:"key"`
	Label      string    `json:"label"`
	Model      string    `json:"model"`
	Resolution string    `json:"resolution"`
	Duration   int       `json:"duration"`
	Seed       int       `json:"seed"`
	Prompt     string    `json:"prompt"`
	Attempts   []attempt `json:"attempts"`
}

func (s renderState) last() *attempt {
	if len(s.Attempts) == 0 {
		return &attempt{}
	}
	return &s.Attempts[len(s.Attempts)-1]
}

func (s renderState) spend() float64 {
	total := 0.0
	for _, a := range s.Attempts {
		total += a.charge()
	}
	return total
}

type options struct {
	command, shotsPath, outDir   string
	only                         []string
	jobs                         int
	budget                       float64
	timeout                      time.Duration
	retryFailed, resubmitUnknown bool
}

func validUSD(v float64) bool { return v > 0 && !math.IsInf(v, 0) && !math.IsNaN(v) }

func parseOptions(args []string) (options, error) {
	o := options{jobs: 4, timeout: 30 * time.Minute}
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-h", "--help":
			return o, errHelp
		case "--retry-failed":
			o.retryFailed = true
			continue
		case "--resubmit-unknown":
			o.resubmitUnknown = true
			continue
		case "--out", "--only", "--jobs", "--budget", "--timeout":
		default:
			if strings.HasPrefix(arg, "-") {
				return o, fmt.Errorf("unknown option %s", arg)
			}
			positional = append(positional, arg)
			continue
		}
		if i+1 >= len(args) {
			return o, fmt.Errorf("%s needs a value", arg)
		}
		i++
		v := args[i]
		var err error
		switch arg {
		case "--out":
			o.outDir = v
		case "--only":
			o.only = strings.Split(v, ",")
		case "--jobs":
			if o.jobs, err = strconv.Atoi(v); err != nil || o.jobs < 1 {
				return o, errors.New("--jobs must be a positive whole number")
			}
		case "--budget":
			if o.budget, err = strconv.ParseFloat(v, 64); err != nil || !validUSD(o.budget) {
				return o, errors.New("--budget must be a positive number of USD")
			}
		case "--timeout":
			minutes, err := strconv.Atoi(v)
			if err != nil || minutes < 1 {
				return o, errors.New("--timeout must be a positive number of minutes")
			}
			o.timeout = time.Duration(minutes) * time.Minute
		}
	}
	if len(positional) != 2 || (positional[0] != "plan" && positional[0] != "run") {
		return o, errHelp
	}
	o.command, o.shotsPath = positional[0], positional[1]
	if o.outDir == "" {
		o.outDir = filepath.Join(filepath.Dir(o.shotsPath), "takes")
	}
	return o, nil
}

func loadManifest(path string) (manifest, error) {
	var m manifest
	data, err := os.ReadFile(path)
	if err != nil {
		return m, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return m, fmt.Errorf("%s: %w", path, err)
	}
	if len(m.Shots) == 0 {
		return m, fmt.Errorf("%s has no shots", path)
	}
	return m, nil
}

func shortSide(resolution string) (int, error) {
	switch strings.ToLower(resolution) {
	case "4k", "2160p":
		return 2160, nil
	case "2k", "1440p":
		return 1440, nil
	}
	n, err := strconv.Atoi(strings.TrimSuffix(strings.ToLower(resolution), "p"))
	if err != nil {
		return 0, fmt.Errorf("unknown resolution %q", resolution)
	}
	return n, nil
}

func frameSize(m videoModel, resolution, aspect string) (int, int, error) {
	side, err := shortSide(resolution)
	if err != nil {
		return 0, 0, err
	}
	a, b, ok := strings.Cut(aspect, ":")
	num, errA := strconv.ParseFloat(a, 64)
	den, errB := strconv.ParseFloat(b, 64)
	if !ok || errA != nil || errB != nil || den == 0 {
		return 0, 0, fmt.Errorf("unknown aspect ratio %q", aspect)
	}
	for _, size := range m.SupportedSizes {
		ws, hs, _ := strings.Cut(size, "x")
		w, _ := strconv.Atoi(ws)
		h, _ := strconv.Atoi(hs)
		if w > 0 && h > 0 && min(w, h) == side && math.Abs(float64(w)/float64(h)-num/den) < 0.02 {
			return w, h, nil
		}
	}
	return 0, 0, fmt.Errorf("%s has no %s size at %s; sizes: %s", m.ID, resolution, aspect, strings.Join(m.SupportedSizes, " "))
}

func tokenPrice(m videoModel, resolution string, audio, videoInput bool) (float64, error) {
	tier := ""
	switch strings.ToLower(resolution) {
	case "1080p":
		tier = "_1080p"
	case "4k", "2160p":
		tier = "_4k"
	}
	var names []string
	if videoInput {
		names = append(names, "video_tokens"+tier+"_with_video_input", "video_tokens_with_video_input")
	}
	if !audio {
		names = append(names, "video_tokens"+tier+"_without_audio")
	}
	names = append(names, "video_tokens"+tier, "video_tokens")
	for _, name := range names {
		if v, ok := m.PricingSkus[name]; ok {
			return strconv.ParseFloat(v, 64)
		}
	}
	return 0, fmt.Errorf("%s lists no video_tokens price", m.ID)
}

var (
	imageExts = []string{".png", ".jpg", ".jpeg", ".webp"}
	audioExts = []string{".wav", ".mp3", ".m4a", ".aac", ".ogg", ".flac"}
	videoExts = []string{".mp4", ".mov", ".webm"}
)

func isURL(ref string) bool { return strings.HasPrefix(ref, "https://") }

func mediaKind(ref string) string {
	path := ref
	if u, err := url.Parse(ref); err == nil && isURL(ref) {
		path = u.Path
	}
	ext := strings.ToLower(filepath.Ext(path))
	switch {
	case slices.Contains(imageExts, ext):
		return "image"
	case slices.Contains(audioExts, ext):
		return "audio"
	case slices.Contains(videoExts, ext):
		return "video"
	}
	return ""
}

func hashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func localInput(base, ref string) (input, error) {
	if isURL(ref) {
		return input{ref, ref}, nil
	}
	path := filepath.Join(base, ref)
	data, err := os.ReadFile(path)
	if err != nil {
		return input{}, err
	}
	return input{path, hashBytes(data)}, nil
}

// readInput returns the bytes the key was made from, or fails when the file changed since.
func readInput(in input) ([]byte, error) {
	data, err := os.ReadFile(in.Path)
	if err != nil {
		return nil, err
	}
	if hashBytes(data) != in.Sum {
		return nil, fmt.Errorf("%s changed after this run planned it; rerun so the new file gets its own render", in.Path)
	}
	return data, nil
}

func validName(name string) bool {
	if name == "" || strings.HasPrefix(name, ".") {
		return false
	}
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func firstSet[T any](values ...*T) *T {
	for _, v := range values {
		if v != nil {
			return v
		}
	}
	return nil
}

// resolveTakes turns the manifest into takes and checks each against the model's limits,
// so a bad shot fails before anything is submitted.
func resolveTakes(m manifest, base string, models map[string]videoModel, only []string) ([]take, error) {
	var takes []take
	names := map[string]bool{}
	labels := map[string]string{}
	for _, s := range m.Shots {
		if !validName(s.Name) {
			return nil, fmt.Errorf("shot name %q must use only letters, digits, dot, dash and underscore", s.Name)
		}
		names[s.Name] = true
		fail := func(format string, args ...any) error {
			return fmt.Errorf("shot %s: %s", s.Name, fmt.Sprintf(format, args...))
		}
		model := firstNonEmpty(s.Model, m.Model, defaultModel)
		info, ok := models[model]
		if !ok {
			return nil, fail("model %s is not in OpenRouter's video model list", model)
		}
		resolution := firstNonEmpty(s.Resolution, m.Resolution, "720p")
		aspect := firstNonEmpty(s.AspectRatio, m.AspectRatio, "9:16")
		audio := false
		if v := firstSet(s.Audio, m.Audio); v != nil {
			audio = *v
		}
		seed := 1
		if v := firstSet(s.Seed, m.Seed); v != nil {
			seed = *v
		}
		if !slices.Contains(info.SupportedResolutions, resolution) {
			return nil, fail("%s supports resolutions %v, not %s", model, info.SupportedResolutions, resolution)
		}
		if !slices.Contains(info.SupportedAspectRatios, aspect) {
			return nil, fail("%s supports aspect ratios %v, not %s", model, info.SupportedAspectRatios, aspect)
		}
		if s.Duration <= 0 || !slices.Contains(info.SupportedDurations, s.Duration) {
			return nil, fail("%s supports durations %v, not %d", model, info.SupportedDurations, s.Duration)
		}
		w, h, err := frameSize(info, resolution, aspect)
		if err != nil {
			return nil, fail("%v", err)
		}
		prompt := s.Prompt
		if s.PromptFile != "" {
			if prompt != "" {
				return nil, fail("set prompt or prompt_file, not both")
			}
			data, err := os.ReadFile(filepath.Join(base, s.PromptFile))
			if err != nil {
				return nil, fail("%v", err)
			}
			prompt = string(data)
		}
		prompt = strings.TrimSpace(prompt)
		if prompt == "" {
			return nil, fail("needs a prompt or prompt_file")
		}
		frame := func(path, frameType string) (input, error) {
			if path == "" {
				return input{}, nil
			}
			if !slices.Contains(info.SupportedFrameImages, frameType) {
				return input{}, fmt.Errorf("%s does not take a %s", model, frameType)
			}
			if isURL(path) || mediaKind(path) != "image" {
				return input{}, fmt.Errorf("%s must be a local image", path)
			}
			return localInput(base, path)
		}
		first, err := frame(s.FirstFrame, "first_frame")
		if err != nil {
			return nil, fail("%v", err)
		}
		last, err := frame(s.LastFrame, "last_frame")
		if err != nil {
			return nil, fail("%v", err)
		}
		var refs []input
		var refSums []string
		videoInput := false
		for _, ref := range s.Refs {
			kind := mediaKind(ref)
			if kind == "" {
				return nil, fail("ref %s is not an image, audio or video file", ref)
			}
			videoInput = videoInput || kind == "video"
			in, err := localInput(base, ref)
			if err != nil {
				return nil, fail("%v", err)
			}
			refs, refSums = append(refs, in), append(refSums, in.Sum)
		}
		price, err := tokenPrice(info, resolution, audio, videoInput)
		if err != nil {
			return nil, fail("%v", err)
		}
		estimate := float64(w*h*framesPerSec*s.Duration) / 1024 * price
		for i := 1; i <= max(s.Takes, 1); i++ {
			t := take{
				Label: s.Name, Model: model, Resolution: resolution, AspectRatio: aspect, Prompt: prompt,
				Audio: audio, Seed: seed + i - 1, Duration: s.Duration, Width: w, Height: h,
				First: first, Last: last, Refs: refs, Estimate: estimate,
				Selected: len(only) == 0 || slices.Contains(only, s.Name),
			}
			if i > 1 {
				t.Label = fmt.Sprintf("%s-t%d", s.Name, i)
			}
			// macOS file names ignore case, so a and A would share one link.
			if other, taken := labels[strings.ToLower(t.Label)]; taken {
				return nil, fmt.Errorf("shots %s and %s both make %s.mp4; rename one", other, s.Name, t.Label)
			}
			labels[strings.ToLower(t.Label)] = s.Name
			identity, err := json.Marshal([]any{model, resolution, aspect, audio, t.Seed, s.Duration, prompt, first.Sum, last.Sum, refSums})
			if err != nil {
				return nil, err
			}
			t.Key = hashBytes(identity)[:20]
			takes = append(takes, t)
		}
	}
	for _, name := range only {
		if !names[name] {
			return nil, fmt.Errorf("--only names unknown shot %s", name)
		}
	}
	return takes, nil
}

type store struct{ dir string }

func (s store) statePath(key string) string { return filepath.Join(s.dir, key+".json") }
func (s store) videoPath(key string) string { return filepath.Join(s.dir, key+".mp4") }

func (s store) hasVideo(key string) bool {
	_, err := os.Stat(s.videoPath(key))
	return err == nil
}

func (s store) load() (map[string]renderState, error) {
	states := map[string]renderState{}
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, os.ErrNotExist) {
		return states, nil
	}
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.dir, e.Name()))
		if err != nil {
			return nil, err
		}
		var st renderState
		if err := json.Unmarshal(data, &st); err != nil {
			return nil, fmt.Errorf("%s: %w", e.Name(), err)
		}
		states[st.Key] = st
	}
	return states, nil
}

func (s store) save(st renderState) error {
	st.last().Updated = time.Now().UTC().Format(time.RFC3339)
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return durableWrite(s.statePath(st.Key), data)
}

// durableWrite replaces path so that a crash, even of the machine, leaves the old or new file.
func durableWrite(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

// lock holds the folder for this process; the kernel drops the lock if the process dies.
func lock(dir string) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		holder, _ := os.ReadFile(f.Name())
		f.Close()
		return nil, fmt.Errorf("another seedance run holds %s (%s); wait for it or stop it", dir, strings.TrimSpace(string(holder)))
	}
	if err := f.Truncate(0); err == nil {
		fmt.Fprintf(f, "pid %d since %s\n", os.Getpid(), time.Now().Format(time.TimeOnly))
	}
	return f, nil
}

type action int

const (
	actDone action = iota
	actDownload
	actResume
	actSubmit
	actSkipFailed
	actSkipUnknown
	actNotSelected
)

func (a action) String() string {
	return [...]string{"done", "download", "resume", "to submit", "failed", "unknown", "skipped"}[a]
}

func classify(t take, st renderState, s store, o options) action {
	a := actSubmit
	switch st.last().Status {
	case "":
	case stCompleted:
		a = actDownload
		if s.hasVideo(t.Key) {
			return actDone
		}
	case stSubmitted:
		a = actResume
	case stFailed:
		if !o.retryFailed {
			a = actSkipFailed
		}
	default:
		if !o.resubmitUnknown {
			a = actSkipUnknown
		}
	}
	if !t.Selected {
		return actNotSelected
	}
	return a
}

// syncLinks makes takes/<label>.mp4 point at the current render of each finished take and
// removes every other link into .renders, so a link never shows an old version of a shot.
func syncLinks(outDir string, takes []take, s store) error {
	want := map[string]string{}
	for _, t := range takes {
		if s.hasVideo(t.Key) {
			want[t.Label+".mp4"] = filepath.Join(".renders", t.Key+".mp4")
		}
	}
	entries, err := os.ReadDir(outDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Type()&os.ModeSymlink == 0 {
			continue
		}
		link := filepath.Join(outDir, e.Name())
		target, err := os.Readlink(link)
		if err != nil || !strings.HasPrefix(target, ".renders"+string(filepath.Separator)) {
			continue
		}
		if want[e.Name()] == target {
			delete(want, e.Name())
			continue
		}
		if err := os.Remove(link); err != nil {
			return err
		}
	}
	for name, target := range want {
		link := filepath.Join(outDir, name)
		tmp := link + ".tmp"
		os.Remove(tmp)
		if err := os.Symlink(target, tmp); err != nil {
			return err
		}
		if err := os.Rename(tmp, link); err != nil {
			return err
		}
	}
	return nil
}

type apiError struct {
	status int
	body   string
}

func (e apiError) Error() string { return fmt.Sprintf("HTTP %d: %s", e.status, e.body) }

type runner struct {
	store   store
	key     string
	timeout time.Duration
	stop    atomic.Bool
	logMu   sync.Mutex
}

func (r *runner) log(format string, args ...any) {
	r.logMu.Lock()
	defer r.logMu.Unlock()
	fmt.Printf("%s  %s\n", time.Now().Format(time.TimeOnly), fmt.Sprintf(format, args...))
}

// call sends one request to an OpenRouter path. Only OpenRouter paths get the key.
func (r *runner) call(ctx context.Context, method, path string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, apiBase+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if r.key != "" {
		req.Header.Set("Authorization", "Bearer "+r.key)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if s := resp.StatusCode; s == 401 || s == 402 || s == 403 {
		r.stop.Store(true)
	}
	if method == http.MethodGet && resp.StatusCode >= 300 && resp.StatusCode < 400 && resp.Header.Get("Location") != "" {
		return fetchPlain(ctx, req.URL, resp.Header.Get("Location"))
	}
	data, err := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, apiError{resp.StatusCode, strings.TrimSpace(string(data[:min(len(data), 600)]))}
	}
	if err != nil {
		return nil, err
	}
	return data, nil
}

// fetchPlain follows one GET redirect, such as content moved to signed storage, without the key.
func fetchPlain(ctx context.Context, from *url.URL, location string) ([]byte, error) {
	target, err := from.Parse(location)
	if err != nil || target.Scheme != "https" && target.Host != from.Host {
		return nil, fmt.Errorf("refusing redirect to %q", location)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, apiError{resp.StatusCode, strings.TrimSpace(string(data[:min(len(data), 600)]))}
	}
	return data, err
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// retrying repeats a read-only call through network errors, rate limits and server errors.
func (r *runner) retrying(ctx context.Context, path string) ([]byte, error) {
	for attempt := 0; ; attempt++ {
		data, err := r.call(ctx, http.MethodGet, path, nil)
		if err == nil {
			return data, nil
		}
		var ae apiError
		if errors.As(err, &ae) && ae.status != 429 && ae.status < 500 || attempt == 7 || ctx.Err() != nil {
			return nil, err
		}
		if sleep(ctx, retryWait<<min(attempt, 5)) != nil {
			return nil, err
		}
	}
}

func (r *runner) fetchModels() (map[string]videoModel, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	data, err := r.retrying(ctx, "/videos/models")
	if err != nil {
		return nil, fmt.Errorf("list video models: %w", err)
	}
	var body struct {
		Data []videoModel `json:"data"`
	}
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, fmt.Errorf("list video models: %w", err)
	}
	models := map[string]videoModel{}
	for _, m := range body.Data {
		models[m.ID] = m
	}
	return models, nil
}

func dataURI(path string, data []byte) string {
	kind := mime.TypeByExtension(strings.ToLower(filepath.Ext(path)))
	if kind == "" {
		kind = "application/octet-stream"
	}
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(data)
}

// hostAudio uploads audio for about an hour, because the API takes audio only by HTTPS URL.
func hostAudio(path string, data []byte) (string, error) {
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	part, err := form.CreateFormFile("file", filepath.Base(path))
	if err != nil {
		return "", err
	}
	if _, err := part.Write(data); err != nil {
		return "", err
	}
	if err := form.Close(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", form.FormDataContentType())
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("host %s: %w", path, err)
	}
	defer resp.Body.Close()
	var body struct {
		Data struct {
			URL string `json:"url"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.Data.URL == "" {
		return "", fmt.Errorf("host %s: HTTP %d with no URL", path, resp.StatusCode)
	}
	u, err := url.Parse(body.Data.URL)
	if err != nil {
		return "", err
	}
	u.Scheme = "https"
	if u.Host == "tmpfiles.org" && !strings.HasPrefix(u.Path, "/dl/") {
		u.Path = "/dl" + u.Path
	}
	return u.String(), nil
}

func buildRequest(t take) ([]byte, error) {
	req := videoRequest{
		Model: t.Model, Prompt: t.Prompt, Duration: t.Duration, Resolution: t.Resolution,
		AspectRatio: t.AspectRatio, GenerateAudio: t.Audio, Seed: t.Seed,
	}
	for _, frame := range []struct {
		in   input
		kind string
	}{{t.First, "first_frame"}, {t.Last, "last_frame"}} {
		if frame.in.Path == "" {
			continue
		}
		data, err := readInput(frame.in)
		if err != nil {
			return nil, err
		}
		req.FrameImages = append(req.FrameImages, mediaInput{Type: "image_url", ImageURL: &mediaURL{dataURI(frame.in.Path, data)}, FrameType: frame.kind})
	}
	for _, ref := range t.Refs {
		kind := mediaKind(ref.Path)
		link := ref.Path
		if !isURL(ref.Path) {
			data, err := readInput(ref)
			if err != nil {
				return nil, err
			}
			link = dataURI(ref.Path, data)
			if kind == "audio" {
				if link, err = hostAudio(ref.Path, data); err != nil {
					return nil, err
				}
			}
		}
		in := mediaInput{Type: kind + "_url"}
		switch kind {
		case "image":
			in.ImageURL = &mediaURL{link}
		case "audio":
			in.AudioURL = &mediaURL{link}
		case "video":
			in.VideoURL = &mediaURL{link}
		}
		req.InputReferences = append(req.InputReferences, in)
	}
	return json.Marshal(req)
}

func (r *runner) submit(t take, st renderState) (renderState, error) {
	if r.stop.Load() {
		return st, errStopping
	}
	body, err := buildRequest(t)
	if err != nil {
		return st, err
	}
	st.Key, st.Label, st.Model, st.Resolution, st.Duration, st.Seed, st.Prompt = t.Key, t.Label, t.Model, t.Resolution, t.Duration, t.Seed, t.Prompt
	st.Attempts = append(slices.Clone(st.Attempts), attempt{Status: stSubmitting, Reserved: t.Estimate * reserveMargin})
	if err := r.store.save(st); err != nil {
		return st, err
	}
	withdraw := func(cause error) (renderState, error) {
		st.Attempts = st.Attempts[:len(st.Attempts)-1]
		if len(st.Attempts) == 0 {
			return st, errors.Join(cause, os.Remove(r.store.statePath(st.Key)))
		}
		return st, errors.Join(cause, r.store.save(st))
	}
	// A 4xx answer proves the server made no job, so only 429 is retried and only a 4xx
	// withdraws the attempt. Anything else may have made a job that bills.
	var data []byte
	for try := 0; ; try++ {
		if r.stop.Load() {
			return withdraw(errStopping)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		data, err = r.call(ctx, http.MethodPost, "/videos", body)
		cancel()
		var ae apiError
		if err == nil || !errors.As(err, &ae) || ae.status != 429 || try == 5 {
			break
		}
		time.Sleep(retryWait << min(try, 5))
	}
	if err != nil {
		var ae apiError
		if errors.As(err, &ae) && ae.status >= 400 && ae.status < 500 {
			return withdraw(fmt.Errorf("submit refused, nothing billed: %w", err))
		}
		st.last().Error = err.Error()
		return st, errors.Join(fmt.Errorf("submit got no clear answer, so the job may exist and bill; check OpenRouter's activity page, then rerun with --resubmit-unknown: %w", err), r.store.save(st))
	}
	var job videoJob
	if err := json.Unmarshal(data, &job); err != nil || job.ID == "" || strings.ContainsAny(job.ID, "/?#") {
		st.last().Error = "answer without a usable job id: " + string(data[:min(len(data), 300)])
		return st, errors.Join(errors.New("submit accepted without a usable job id, so the job may bill; check OpenRouter's activity page"), r.store.save(st))
	}
	st.last().Status, st.last().JobID = stSubmitted, job.ID
	r.log("%s submitted %s (~$%.3f)", t.Label, job.ID, t.Estimate)
	return st, r.store.save(st)
}

func (r *runner) wait(st renderState) (renderState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()
	a := st.last()
	for {
		data, err := r.retrying(ctx, "/videos/"+a.JobID)
		if ctx.Err() != nil {
			return st, fmt.Errorf("job %s still rendering after %s; rerun to keep waiting", a.JobID, r.timeout)
		}
		if err != nil {
			return st, fmt.Errorf("poll %s: %w", a.JobID, err)
		}
		var job videoJob
		if err := json.Unmarshal(data, &job); err != nil {
			return st, fmt.Errorf("poll %s: %w", a.JobID, err)
		}
		switch job.Status {
		case "completed":
			a.Status, a.Cost = stCompleted, job.Usage.Cost
			return st, r.store.save(st)
		case "failed", "cancelled", "expired":
			a.Status, a.Cost, a.Error = stFailed, job.Usage.Cost, strings.TrimSpace(job.Status+" "+string(job.Error))
			return st, r.store.save(st)
		}
		if sleep(ctx, pollEvery) != nil {
			return st, fmt.Errorf("job %s still %s after %s; rerun to keep waiting", a.JobID, job.Status, r.timeout)
		}
	}
}

func (r *runner) download(st renderState) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	id := st.last().JobID
	data, err := r.retrying(ctx, "/videos/"+id+"/content")
	if err != nil {
		return fmt.Errorf("download %s: %w", id, err)
	}
	if len(data) < 1024 || !bytes.Contains(data[:min(len(data), 64)], []byte("ftyp")) {
		return fmt.Errorf("download %s: got %d bytes that are not an MP4", id, len(data))
	}
	return durableWrite(r.store.videoPath(st.Key), data)
}

func (r *runner) render(t take, act action, st renderState) (renderState, error) {
	var err error
	if act == actSubmit {
		if st, err = r.submit(t, st); err != nil {
			return st, err
		}
	}
	if act == actSubmit || act == actResume {
		if st, err = r.wait(st); err != nil || st.last().Status == stFailed {
			return st, err
		}
	}
	return st, r.download(st)
}

func main() {
	if err := execute(os.Args[1:]); err != nil {
		if errors.Is(err, errHelp) {
			fmt.Print(usage())
			return
		}
		fmt.Fprintln(os.Stderr, "seedance:", err)
		os.Exit(1)
	}
}

func totalSpend(states map[string]renderState) float64 {
	total := 0.0
	for _, st := range states {
		total += st.spend()
	}
	return total
}

func execute(args []string) error {
	o, err := parseOptions(args)
	if err != nil {
		return err
	}
	if o.command == "run" {
		if err := ensureKey(); err != nil {
			return err
		}
	}
	m, err := loadManifest(o.shotsPath)
	if err != nil {
		return err
	}
	budget := m.BudgetUSD
	if o.budget != 0 {
		budget = o.budget
	}
	if !validUSD(budget) {
		return errors.New("set a positive budget_usd in the shots file or pass --budget")
	}
	r := &runner{store: store{filepath.Join(o.outDir, ".renders")}, key: os.Getenv("OPENROUTER_API_KEY"), timeout: o.timeout}
	models, err := r.fetchModels()
	if err != nil {
		return err
	}
	takes, err := resolveTakes(m, filepath.Dir(o.shotsPath), models, o.only)
	if err != nil {
		return err
	}
	s := r.store
	if o.command == "run" {
		if err := os.MkdirAll(s.dir, 0o755); err != nil {
			return err
		}
		held, err := lock(s.dir)
		if err != nil {
			return err
		}
		defer held.Close()
	}
	states, err := s.load()
	if err != nil {
		return err
	}
	if o.command == "run" {
		if err := syncLinks(o.outDir, takes, s); err != nil {
			return err
		}
	}

	spent := totalSpend(states)
	acts := make([]action, len(takes))
	planned := map[string]bool{}
	newCost := 0.0
	fmt.Printf("%-14s %-6s %-5s %-4s %-10s %s\n", "take", "res", "ratio", "sec", "state", "cost")
	for i, t := range takes {
		st := states[t.Key]
		acts[i] = classify(t, st, s, o)
		cost := fmt.Sprintf("$%.3f", st.spend())
		if acts[i] == actSubmit && !planned[t.Key] {
			planned[t.Key] = true
			newCost += t.Estimate
			cost = fmt.Sprintf("~$%.3f new", t.Estimate)
			if st.spend() > 0 {
				cost += fmt.Sprintf(", after $%.3f on earlier jobs", st.spend())
			}
		}
		fmt.Printf("%-14s %-6s %-5s %-4d %-10s %s\n", t.Label, t.Resolution, t.AspectRatio, t.Duration, acts[i], cost)
	}
	reserve := newCost * reserveMargin
	fmt.Printf("spent or reserved $%.3f, new ~$%.3f (reserves $%.3f), budget $%.2f\n", spent, newCost, reserve, budget)
	if spent+reserve > budget {
		return fmt.Errorf("the run could pass the budget: $%.3f spent or reserved + $%.3f for new jobs > $%.2f; raise budget_usd or narrow with --only", spent, reserve, budget)
	}
	if o.command == "plan" {
		return nil
	}

	type result struct {
		t   take
		st  renderState
		err error
	}
	work := make(chan int)
	results := make(chan result)
	var wg sync.WaitGroup
	for range o.jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range work {
				st, err := r.render(takes[i], acts[i], states[takes[i].Key])
				results <- result{takes[i], st, err}
			}
		}()
	}
	go func() {
		started := map[string]bool{}
		for i, t := range takes {
			switch acts[i] {
			case actDownload, actResume, actSubmit:
				if !started[t.Key] {
					started[t.Key] = true
					work <- i
				}
			}
		}
		close(work)
		wg.Wait()
		close(results)
	}()
	var problems []string
	for res := range results {
		switch {
		case res.err != nil:
			problems = append(problems, fmt.Sprintf("%s: %v", res.t.Label, res.err))
			r.log("%s error: %v", res.t.Label, res.err)
		case res.st.last().Status == stFailed:
			problems = append(problems, fmt.Sprintf("%s: job %s", res.t.Label, res.st.last().Error))
			r.log("%s failed: %s", res.t.Label, res.st.last().Error)
		default:
			r.log("%s done ($%.3f)", res.t.Label, res.st.last().charge())
		}
	}

	if err := syncLinks(o.outDir, takes, s); err != nil {
		return err
	}
	after, err := s.load()
	if err != nil {
		return err
	}
	done, notDone := 0, 0
	for i, t := range takes {
		switch {
		case !t.Selected:
		case s.hasVideo(t.Key):
			done++
		default:
			notDone++
			if acts[i] == actSkipFailed || acts[i] == actSkipUnknown {
				problems = append(problems, fmt.Sprintf("%s: skipped, last job %s (see --retry-failed, --resubmit-unknown)", t.Label, acts[i]))
			}
		}
	}
	for _, p := range problems {
		fmt.Println("  " + p)
	}
	fmt.Printf("FINISHED done=%d not_done=%d spent=$%.3f budget=$%.2f\n", done, notDone, totalSpend(after), budget)
	if notDone > 0 {
		return fmt.Errorf("%d takes not done", notDone)
	}
	return nil
}

func ensureKey() error {
	if os.Getenv("OPENROUTER_API_KEY") == "" {
		return errors.New("set OPENROUTER_API_KEY")
	}
	return nil
}
