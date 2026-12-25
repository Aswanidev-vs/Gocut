package app

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"Gocut/internal/cache"
	"Gocut/internal/ffmpeg"
	"Gocut/internal/ffmpeg/filters"
	"Gocut/internal/fonts"
	"Gocut/internal/media"
	"Gocut/internal/project"
	"Gocut/internal/render"
	"Gocut/internal/tracking"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// Version is set at build time via -ldflags "-X 'Gocut/internal/app.Version=x.y.z'"
var Version = "dev"

// audioExtracting tracks in-progress audio extractions to avoid duplicate ffmpeg runs.
var audioExtracting sync.Map

// App is the root application object bound to Wails frontend.
type App struct {
	ctx             context.Context
	app             *application.App
	Notifier        *notifications.NotificationService
	executor        *ffmpeg.Executor
	importer        *media.Importer
	projectMgr      *project.Manager
	store           *project.Store
	renderQueue     *render.Queue
	thumbCache      *cache.ThumbnailCache
	frameCache      *cache.FrameCache
	fontScanner     *fonts.Scanner
	autosave        *project.AutoSaver
	currentProject  *project.Project
	ffmpegPath      string
	ffprobePath     string
	prefetchMu      sync.Mutex
	prefetchAsset   string
	prefetchTime    float64
	mediaServerPort int
}

func NewApp() *App {
	return &App{Notifier: notifications.New()}
}

func (a *App) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	a.ctx = ctx
	a.app = application.Get()
	a.ffmpegPath = findFFmpeg()
	a.ffprobePath = findFFprobe()
	a.executor = ffmpeg.NewExecutor(a.ffmpegPath, a.ffprobePath)
	a.importer = media.NewImporter(a.executor)

	storePath := appDataDir("gocut.db")
	store, err := project.NewStore(storePath)
	if err != nil {
		store, _ = project.NewStore(":memory:")
	}
	a.store = store
	a.projectMgr = project.NewManager(a.store)

	a.renderQueue = render.NewQueue(ctx, a.ffmpegPath, a.emit)

	thumbDir := appDataDir("thumbnails")
	thumbCache, err := cache.NewThumbnailCache(thumbDir, 500*1024*1024)
	if err != nil {
		// Home dir may be read-only; fall back to the OS temp dir so
		// preview caching still works instead of silently getting a nil cache.
		log.Printf("[warn] thumbnail cache dir unavailable (%v); using temp dir", err)
		thumbCache, err = cache.NewThumbnailCache(filepath.Join(os.TempDir(), "gocut-thumbnails"), 500*1024*1024)
	}
	if thumbCache == nil {
		// Extremely unlikely (temp dir creation failed); use an in-memory
		// cache so callers can never hit a nil receiver.
		thumbCache, _ = cache.NewThumbnailCache("", 500*1024*1024)
	}
	a.thumbCache = thumbCache

	a.frameCache = cache.NewFrameCache(120, 30*time.Second)
	a.fontScanner = fonts.NewScanner()
	a.autosave = project.NewAutoSaver(a.projectMgr, 60)
	a.autosave.SetProjectSupplier(func() *project.Project { return a.currentProject })
	a.autosave.Start(ctx)
	a.startMediaServer()
	return nil
}

func (a *App) emit(event string, data interface{}) {
	if a.app != nil {
		a.app.Event.Emit(event, data)
	}
}

// --- Project ---

func (a *App) NewProject(settings project.ProjectSettings) (*project.Project, error) {
	p, err := a.projectMgr.NewProject(settings)
	if err != nil {
		return nil, err
	}
	a.currentProject = p
	return p, nil
}

func (a *App) SaveProject(p project.Project) error {
	if a.currentProject != nil && a.currentProject.FilePath != "" && a.currentProject.FilePath != p.FilePath {
		if fileExists(a.currentProject.FilePath) {
			_ = os.Rename(a.currentProject.FilePath, p.FilePath)
		}
	}
	a.currentProject = &p
	return a.projectMgr.SaveProject(p)
}

func (a *App) LoadProject(path string) (*project.Project, error) {
	p, err := a.projectMgr.LoadProject(path)
	if err != nil {
		return nil, err
	}
	a.currentProject = p
	return p, nil
}

func (a *App) GetRecentProjects() ([]project.RecentProject, error) {
	if a.projectMgr == nil {
		return []project.RecentProject{}, nil
	}
	return a.projectMgr.GetRecentProjects(10)
}

func (a *App) DeleteProject(id string) error {
	if a.projectMgr == nil {
		return nil
	}
	return a.projectMgr.DeleteProject(id)
}

func (a *App) ClearRecentProjects() error {
	if a.projectMgr == nil {
		return nil
	}
	return a.projectMgr.ClearRecent()
}

func (a *App) ExportProjectFile(p project.Project) (string, error) {
	return a.projectMgr.ExportProjectFile(p)
}

// --- Media ---

func (a *App) ImportMedia(paths []string) ([]project.Asset, error) {
	assets, err := a.importer.ImportMedia(a.ctx, paths)
	if err != nil {
		return nil, err
	}
	if a.currentProject != nil && len(assets) > 0 {
		a.currentProject.Assets = append(a.currentProject.Assets, assets...)
	}
	return assets, nil
}

func (a *App) ExtractThumbnail(assetID string, timeMs int) (string, error) {
	asset := a.findAsset(assetID)
	if asset == nil {
		return "", fmt.Errorf("asset not found: %s", assetID)
	}

	thumbDir, err := ensureAppDataSubdir("thumbnails")
	if err != nil {
		return "", err
	}
	outPath := filepath.Join(thumbDir, assetID+".png")

	// For still images there is no seek; just decode the first frame.
	if asset.Type == project.AssetImage {
		if err := a.executor.ExtractImageThumbnail(a.ctx, asset.Path, outPath); err != nil {
			return "", err
		}
	} else {
		if err := a.executor.ExtractThumbnail(a.ctx, asset.Path, float64(timeMs)/1000.0, outPath); err != nil {
			return "", err
		}
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		return "", err
	}

	_ = a.thumbCache.Put(assetID+".png", data)

	go func() {
		a.emit("asset:thumbnailReady", project.AssetThumbnailEvent{
			AssetID: assetID,
			Data:    base64.StdEncoding.EncodeToString(data),
		})
	}()

	return base64.StdEncoding.EncodeToString(data), nil
}

func (a *App) ExtractWaveform(assetID string) ([]float32, error) {
	asset := a.findAsset(assetID)
	if asset == nil {
		return nil, fmt.Errorf("asset not found: %s", assetID)
	}

	wf, err := a.executor.ExtractWaveform(a.ctx, asset.Path, 500)
	if err != nil {
		return nil, err
	}

	go func() {
		a.emit("asset:waveformReady", project.AssetWaveformEvent{
			AssetID: assetID,
			Data:    wf,
		})
	}()

	return wf, nil
}

func (a *App) GetMediaInfo(path string) (*project.MediaInfo, error) {
	return a.executor.Probe(a.ctx, path)
}

func (a *App) GenerateThumbnailStrip(assetID string, count int) ([]string, error) {
	asset := a.findAsset(assetID)
	if asset == nil {
		return nil, fmt.Errorf("asset not found: %s", assetID)
	}
	return ffmpeg.GenerateThumbnailStrip(a.ctx, a.executor, asset.Path, count)
}

// --- Render ---

func (a *App) StartRender(p project.Project, settings project.RenderSettings) (string, error) {
	job := &render.Job{
		ID:         "",
		Project:    p,
		Settings:   settings,
		OutputPath: settings.OutputPath,
		Status:     "queued",
	}
	jobID := a.renderQueue.Enqueue(job)
	return jobID, nil
}

func (a *App) GetRenderProgress(jobID string) (*project.RenderProgress, error) {
	job := a.renderQueue.Get(jobID)
	if job == nil {
		return nil, fmt.Errorf("job not found: %s", jobID)
	}
	return &project.RenderProgress{
		JobID:   job.ID,
		Percent: job.Progress,
		Status:  job.Status,
		Error:   errToString(job.Error),
	}, nil
}

func (a *App) CancelRender(jobID string) error {
	return a.renderQueue.Cancel(jobID)
}

func (a *App) GetRenderQueue() ([]project.RenderProgress, error) {
	jobs := a.renderQueue.List()
	var out []project.RenderProgress
	for _, j := range jobs {
		out = append(out, project.RenderProgress{
			JobID:   j.ID,
			Percent: j.Progress,
			Status:  j.Status,
		})
	}
	return out, nil
}

func (a *App) OpenOutputFolder(path string) error {
	if path == "" {
		return nil
	}
	folder := filepath.Dir(path)
	return openFolder(folder)
}

// --- Preview ---

// resolveVisualAsset returns the asset that should be rendered at the
// given timeline time, and a "source time" within that asset.
// For stills the source time is forced to 0 so that ffmpeg's image2
// demuxer always succeeds.
func (a *App) resolveVisualAsset(p project.Project, t float64) (*project.Asset, float64) {
	if asset, src := a.assetAtTime(p, t); asset != nil {
		return asset, src
	}
	return nil, 0
}

func (a *App) GetPreviewFrame(p project.Project, timeSeconds float64, width int, height int) (string, error) {
	if width <= 0 {
		width = p.Resolution.Width
	}
	if width <= 0 {
		width = 1920
	}
	if height <= 0 {
		height = p.Resolution.Height
	}
	if height <= 0 {
		height = 1080
	}

	layers := visualLayersAtTime(p, timeSeconds)
	if len(layers) == 0 {
		return "", fmt.Errorf("no visual clip at time %.2fs", timeSeconds)
	}

	cacheKey := previewCacheKey(layers, width, height, timeSeconds)
	if cached, ok := a.thumbCache.Get(cacheKey); ok {
		return base64.StdEncoding.EncodeToString(cached), nil
	}

	args, err := buildPreviewArgs(p, layers, width, height, timeSeconds)
	if err != nil {
		return "", err
	}
	data, err := a.executor.RunOut(a.ctx, args...)
	if err != nil {
		return "", fmt.Errorf("preview render failed: %w", err)
	}

	_ = a.thumbCache.Put(cacheKey, data)

	return base64.StdEncoding.EncodeToString(data), nil
}

// previewLayer is a single visual clip active at the preview time.
type previewLayer struct {
	clip       project.Clip
	asset      project.Asset
	sourceTime float64
}

// visualLayersAtTime returns the visual clips active at time t, ordered from
// bottom to top. This matches the render queue's overlay order: earlier tracks
// are composited first and therefore sit underneath later tracks.
func visualLayersAtTime(p project.Project, t float64) []previewLayer {
	var layers []previewLayer
	for ti := range p.Timeline.Tracks {
		tr := &p.Timeline.Tracks[ti]
		if tr.Type != project.TrackVideo && tr.Type != project.TrackImage && tr.Type != project.TrackPIP {
			continue
		}
		for ci := range tr.Clips {
			c := tr.Clips[ci]
			if t < c.StartTime || t >= c.StartTime+c.Duration {
				continue
			}
			var asset project.Asset
			found := false
			for ai := range p.Assets {
				if p.Assets[ai].ID == c.AssetID {
					asset = p.Assets[ai]
					found = true
					break
				}
			}
			if !found {
				continue
			}
			sourceTime := 0.0
			if asset.Type != project.AssetImage {
				sourceTime = c.TrimStart + (t - c.StartTime)
			}
			layers = append(layers, previewLayer{clip: c, asset: asset, sourceTime: sourceTime})
			// One clip per track can be active at a given time, so stop
			// scanning this track once we have its contribution.
			break
		}
	}
	return layers
}

// buildPreviewArgs assembles a single-frame ffmpeg command that applies each
// visual clip's filter chain (color grade incl. chroma key, transform,
// opacity) and overlays the layers over a black base — the same graph the
// export renderer uses, so the preview reflects chroma key removal.
func buildPreviewArgs(p project.Project, layers []previewLayer, w, h int, t float64) ([]string, error) {
	rate := p.FPS
	if rate <= 0 {
		rate = 30
	}

	var args []string
	// Base canvas: opaque black. Chroma-keyed transparency composites over it.
	args = append(args, "-f", "lavfi", "-i",
		fmt.Sprintf("color=c=black:s=%dx%d:r=%.0f:d=0.2", w, h, rate))

	var parts []string
	lastV := "[0:v]"
	for i, ly := range layers {
		inIdx := i + 1
		if ly.asset.Type == project.AssetImage {
			args = append(args, "-loop", "1")
		}
		if ly.sourceTime > 0 {
			args = append(args, "-ss", strconv.FormatFloat(ly.sourceTime, 'f', 3, 64))
		}
		args = append(args, "-i", ly.asset.Path)

		var cf []string
		cf = append(cf, "format=yuva420p")
		if crop := ffmpeg.BuildSourceCropFilter(ly.clip, ly.asset.Width, ly.asset.Height); crop != "" {
			cf = append(cf, crop)
		}
		cf = append(cf, fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease", w, h))
		cf = append(cf, fmt.Sprintf("pad=%d:%d:(ow-iw)/2:(oh-ih)/2", w, h))
		cf = append(cf, "setsar=1")
		if cchain := filters.BuildColorFilterChain(ly.clip.Color); cchain != "" {
			cf = append(cf, cchain)
		}
		if tf := ffmpeg.BuildTransformFiltersWithoutCrop(ly.clip); tf != "" {
			cf = append(cf, tf)
		}
		if of := ffmpeg.BuildOpacityFilter(ly.clip); of != "" {
			cf = append(cf, of)
		}
		cf = append(cf, "setpts=PTS-STARTPTS")

		vLabel := fmt.Sprintf("[v%d]", inIdx)
		parts = append(parts, fmt.Sprintf("[%d:v]%s%s", inIdx, strings.Join(cf, ","), vLabel))

		xExpr := fmt.Sprintf("(W-w)/2+%g", ly.clip.Transform.X)
		yExpr := fmt.Sprintf("(H-h)/2+%g", ly.clip.Transform.Y)
		ovLabel := fmt.Sprintf("[ov%d]", i)
		parts = append(parts,
			fmt.Sprintf("%s%soverlay=x='%s':y='%s':eof_action=pass%s", lastV, vLabel, xExpr, yExpr, ovLabel))
		lastV = ovLabel
	}

	args = append(args, "-filter_complex", strings.Join(parts, ";"))
	args = append(args, "-map", lastV, "-frames:v", "1", "-f", "image2pipe", "-vcodec", "mjpeg", "-")
	return args, nil
}

// previewCacheKey encodes the compositing inputs so that editing a clip's
// color/transform/opacity (which the frontend re-fetches via invalidatePreview)
// yields a fresh frame instead of a stale cached one.
func previewCacheKey(layers []previewLayer, w, h int, t float64) string {
	hsh := sha256.New()
	fmt.Fprintf(hsh, "preview|%dx%d|%.3f|", w, h, t)
	for _, ly := range layers {
		fmt.Fprintf(hsh, "%s|%.3f|%v|%v|%g|%g|%v|",
			ly.asset.ID, ly.sourceTime, ly.clip.Color, ly.clip.Transform,
			ly.clip.Opacity, ly.clip.Speed, ly.clip.Reversed)
	}
	return fmt.Sprintf("preview/%x", hsh.Sum(nil))
}

func (a *App) PreloadFrames(p project.Project, startTime float64, count int) error {
	for i := 0; i < count; i++ {
		t := startTime + float64(i)*(1.0/30.0)
		asset, sourceTime := a.resolveVisualAsset(p, t)
		if asset == nil {
			continue
		}
		// Skip preloading for stills: there is only one frame and
		// GetPreviewFrame will have already cached it.
		if asset.Type == project.AssetImage {
			continue
		}
		cacheKey := fmt.Sprintf("preview/%s/%.3f.jpg", asset.ID, sourceTime)
		if _, ok := a.thumbCache.Get(cacheKey); ok {
			continue
		}
		go func(inputPath string, st float64, key string) {
			_ = a.executor.ExtractThumbnail(a.ctx, inputPath, st, filepath.Join(appDataDir("preview"), key))
		}(asset.Path, sourceTime, cacheKey)
	}
	return nil
}

func (a *App) ClearPreviewCache() error {
	a.frameCache.Clear()
	_ = a.thumbCache.Clear(nil)
	return nil
}

func (a *App) assetAtTime(p project.Project, t float64) (*project.Asset, float64) {
	// Priority list of visual tracks to check first
	visualTypes := []project.TrackType{project.TrackVideo, project.TrackImage, project.TrackPIP}
	for _, trackType := range visualTypes {
		for i := range p.Timeline.Tracks {
			track := &p.Timeline.Tracks[i]
			if track.Type != trackType {
				continue
			}
			for j := range track.Clips {
				c := &track.Clips[j]
				if t >= c.StartTime && t < c.StartTime+c.Duration {
					for k := range p.Assets {
						if p.Assets[k].ID == c.AssetID {
							asset := &p.Assets[k]
							// Still images have no timeline; always seek to 0 so
							// ffmpeg's image2 demuxer can produce a frame.
							if asset.Type == project.AssetImage {
								return asset, 0
							}
							src := c.TrimStart + (t - c.StartTime)
							return asset, src
						}
					}
				}
			}
		}
	}

	// Fallback to first video asset ONLY if timeline has no visual clips at all
	hasAnyVisualClip := false
	for i := range p.Timeline.Tracks {
		track := &p.Timeline.Tracks[i]
		if track.Type == project.TrackVideo || track.Type == project.TrackImage || track.Type == project.TrackPIP {
			if len(track.Clips) > 0 {
				hasAnyVisualClip = true
				break
			}
		}
	}
	if !hasAnyVisualClip {
		for i := range p.Assets {
			if p.Assets[i].Type == project.AssetVideo {
				if p.Assets[i].Duration > 0 && t >= p.Assets[i].Duration {
					t = p.Assets[i].Duration - 0.001
				}
				return &p.Assets[i], t
			}
		}
	}
	return nil, 0
}

// --- Utility ---

func (a *App) CheckFFmpegInstalled() (string, error) {
	if a.ffmpegPath == "" {
		go func() {
			a.emit("ffmpeg:notFound", nil)
		}()
		return "", fmt.Errorf("ffmpeg not found")
	}
	if a.ffprobePath == "" {
		return "", fmt.Errorf("ffprobe not found")
	}
	cmd := exec.Command(a.ffmpegPath, "-version")
	ffmpeg.PrepareCmd(cmd)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	lines := strings.Split(string(out), "\n")
	if len(lines) > 0 {
		return lines[0], nil
	}
	return "ffmpeg", nil
}

func (a *App) OpenDirectoryPicker() (string, error) {
	selection, err := a.app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                "Select Save Folder",
		CanChooseDirectories: true,
	}).PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	return selection, nil
}

func (a *App) OpenFilePicker(filters []project.FileFilter) ([]string, error) {
	selection, err := a.app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title: "Select files",
	}).PromptForMultipleSelection()
	if err != nil {
		return nil, err
	}
	// Apply filters by extension not supported by prompt; keep raw selection.
	_ = filters
	return selection, nil
}

func (a *App) SaveFilePicker(defaultName string, filters []project.FileFilter) (string, error) {
	selection, err := a.app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
		Title:           "Save Export File",
		Filename:           defaultName,
	}).PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	_ = filters
	return selection, nil
}

func (a *App) GetAppVersion() string {
	return Version
}

func (a *App) OpenProjectPath(path string) (*project.Project, error) {
	return a.LoadProject(path)
}

// Notify shows a native OS notification.
func (a *App) Notify(title, body string) {
	if a.Notifier == nil {
		return
	}
	a.Notifier.SendNotification(notifications.NotificationOptions{
		ID:    "gocut-" + title,
		Title: title,
		Body:  body,
	})
}

// CheckForUpdates checks GitHub Releases and installs if available.
func (a *App) CheckForUpdates() (string, error) {
	if a.app == nil {
		return "", fmt.Errorf("app not ready")
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	if err := a.app.Updater.CheckAndInstall(ctx); err != nil {
		return "", err
	}
	return "Update check started", nil
}

// GetSystemFonts returns font files discovered on the host so the text
// inspector can offer a real font picker. Each entry's Path is a valid
// fontfile argument for FFmpeg's drawtext filter.
func (a *App) GetSystemFonts() []project.FontInfo {
	if a.fontScanner == nil {
		return []project.FontInfo{}
	}
	scanned := a.fontScanner.Scan()
	out := make([]project.FontInfo, 0, len(scanned))
	for _, f := range scanned {
		out = append(out, project.FontInfo{
			Family: f.Family,
			Path:   f.Path,
			Style:  f.Style,
		})
	}
	return out
}

func (a *App) Minimise() {
	if a.app != nil {
		if w := a.app.Window.Current(); w != nil {
			w.Minimise()
		}
	}
}

func (a *App) Maximise() {
	if a.app != nil {
		if w := a.app.Window.Current(); w != nil {
			w.Maximise()
		}
	}
}

func (a *App) Close() {
	if a.app != nil {
		a.app.Quit()
	}
}

// --- Private helpers ---

func (a *App) findAsset(id string) *project.Asset {
	if a.currentProject == nil {
		return nil
	}
	for i := range a.currentProject.Assets {
		if a.currentProject.Assets[i].ID == id {
			return &a.currentProject.Assets[i]
		}
	}
	return nil
}

func errToString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func openFolder(path string) error {
	var cmd *exec.Cmd
	switch {
	case fileExistsOnPath("xdg-open"):
		cmd = exec.Command("xdg-open", path)
	case fileExistsOnPath("explorer.exe"):
		cmd = exec.Command("explorer.exe", path)
	default:
		return fmt.Errorf("no file opener found")
	}
	return cmd.Start()
}

// fileExistsOnPath checks if an *executable* exists in $PATH (for ffmpeg, etc.)
func fileExistsOnPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// fileExists checks if a *file path* exists on disk.
func fileExists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

func joinPatterns(exts []string) string {
	out := ""
	for i, e := range exts {
		if i > 0 {
			out += ";"
		}
		lower := strings.ToLower(e)
		upper := strings.ToUpper(e)
		out += "*." + lower + ";*." + upper
	}
	return out
}

func appDataDir(name string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	dir := filepath.Join(home, ".gocut")
	_ = os.MkdirAll(dir, 0755)
	return filepath.Join(dir, name)
}

func ensureAppDataSubdir(name string) (string, error) {
	path := appDataDir(name)
	if err := os.MkdirAll(path, 0755); err != nil {
		return "", err
	}
	return path, nil
}

// --- Media file server ---

func (a *App) startMediaServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/media", func(w http.ResponseWriter, r *http.Request) {
		assetPath := filepath.Clean(r.URL.Query().Get("path"))
		if assetPath == "" || assetPath == "." {
			http.Error(w, "missing path", http.StatusBadRequest)
			return
		}
		// Security: only serve files that exist as assets in the current project.
		if !a.isKnownAssetPath(assetPath) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Range")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Range, Content-Length, Accept-Ranges")
		f, err := os.Open(assetPath)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer f.Close()
		stat, err := f.Stat()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.ServeContent(w, r, filepath.Base(assetPath), stat.ModTime(), f)
	})

	mux.HandleFunc("/audio", func(w http.ResponseWriter, r *http.Request) {
		assetPath := filepath.Clean(r.URL.Query().Get("path"))
		if assetPath == "" || assetPath == "." {
			http.Error(w, "missing path", http.StatusBadRequest)
			return
		}
		if !a.isKnownAssetPath(assetPath) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		cacheDir, _ := ensureAppDataSubdir("audio_cache")
		pathBytes := []byte(assetPath)
		// SHA-256 (rather than MD5) is used here purely as a stable
		// cache-key derivation; it is not a security primitive, but
		// using a modern hash also keeps static-analysis tooling happy.
		hash := fmt.Sprintf("%x", sha256.Sum256(pathBytes))
		cachedPath := filepath.Join(cacheDir, hash+".mp3")

		if _, statErr := os.Stat(cachedPath); os.IsNotExist(statErr) {
			doneCh := make(chan struct{})
			actual, loaded := audioExtracting.LoadOrStore(cachedPath, doneCh)
			if loaded {
				select {
				case <-actual.(chan struct{}):
				case <-r.Context().Done():
					http.Error(w, "cancelled", http.StatusRequestTimeout)
					return
				}
			} else {
				defer func() {
					audioExtracting.Delete(cachedPath)
					close(doneCh)
				}()
				if a.ffmpegPath == "" {
					http.Error(w, "ffmpeg not found", http.StatusInternalServerError)
					return
				}
				cmd := exec.CommandContext(r.Context(), a.ffmpegPath,
					"-y", "-i", assetPath,
					"-vn",
					"-c:a", "libmp3lame", "-q:a", "4",
					"-ar", "44100",
					cachedPath,
				)
				ffmpeg.PrepareCmd(cmd)
				if err := cmd.Run(); err != nil {
					_ = os.Remove(cachedPath)
					http.Error(w, "audio extraction failed: "+err.Error(), http.StatusInternalServerError)
					return
				}
			}
		}

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Range")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Range, Content-Length, Accept-Ranges")
		f, err := os.Open(cachedPath)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer f.Close()
		stat, _ := f.Stat()
		http.ServeContent(w, r, filepath.Base(cachedPath), stat.ModTime(), f)
	})

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return
	}
	a.mediaServerPort = listener.Addr().(*net.TCPAddr).Port

	server := &http.Server{
		Handler:  mux,
		ErrorLog: log.New(io.Discard, "", 0),
	}
	go server.Serve(listener)
}

func (a *App) isKnownAssetPath(path string) bool {
	if a.currentProject == nil {
		return false
	}
	for _, asset := range a.currentProject.Assets {
		if asset.Path == path {
			return true
		}
	}
	return false
}

func (a *App) GetMediaServerPort() int {
	return a.mediaServerPort
}

func findFFmpeg() string {
	for _, name := range []string{"ffmpeg", "ffmpeg.exe"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

func findFFprobe() string {
	for _, name := range []string{"ffprobe", "ffprobe.exe"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// ============ TRACKING METHODS ============

func (a *App) AnalyzeMotion(settings tracking.TrackingSettings) (*tracking.TrackingData, error) {
	if a.currentProject == nil {
		return nil, fmt.Errorf("no project loaded")
	}

	// Find the asset
	var assetPath string
	for _, asset := range a.currentProject.Assets {
		if asset.ID == settings.AssetID {
			assetPath = asset.Path
			break
		}
	}
	if assetPath == "" {
		return nil, fmt.Errorf("asset not found: %s", settings.AssetID)
	}

	analyzer := tracking.NewAnalyzer(a.ffmpegPath)
	result, err := analyzer.AnalyzeMotion(settings, assetPath, func(progress float64) {
		a.emit( "tracking:progress", map[string]interface{}{
			"assetId":  settings.AssetID,
			"progress": progress,
		})
	})
	if err != nil {
		return nil, err
	}

	a.emit( "tracking:complete", map[string]interface{}{
		"assetId":    settings.AssetID,
		"frameCount": result.FrameCount,
		"confidence": result.Confidence,
	})

	return result, nil
}

func (a *App) ApplyStabilization(assetID string, trackingData tracking.TrackingData, outputPath string) error {
	if a.currentProject == nil {
		return fmt.Errorf("no project loaded")
	}

	var assetPath string
	for _, asset := range a.currentProject.Assets {
		if asset.ID == assetID {
			assetPath = asset.Path
			break
		}
	}
	if assetPath == "" {
		return fmt.Errorf("asset not found: %s", assetID)
	}

	stabilizer := tracking.NewStabilizer(a.ffmpegPath)
	return stabilizer.ApplyStabilization(assetPath, &trackingData, outputPath, func(progress float64) {
		a.emit( "tracking:applyProgress", map[string]interface{}{
			"assetId":  assetID,
			"progress": progress,
		})
	})
}

// ============ LUT IMPORT ============

// LutImportResult is returned to the frontend after successfully importing
// and validating a .cube LUT file.
type LutImportResult struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	Size  int    `json:"size"`
}

// lutBaseDir resolves where imported LUTs are copied to. Preference order:
// 1. the project's custom save directory (if configured),
// 2. the directory containing the project file (.gocutproj),
// 3. the user config dir under Gocut (with a ~/.gocut fallback).
func (a *App) lutBaseDir() string {
	if a.currentProject != nil {
		if dir := strings.TrimSpace(a.currentProject.CustomSaveDirectory); dir != "" {
			return dir
		}
		if p := strings.TrimSpace(a.currentProject.FilePath); p != "" {
			if d := filepath.Dir(p); d != "" && d != "." {
				return d
			}
		}
	}
	if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
		return filepath.Join(cfg, "Gocut")
	}
	return appDataDir("")
}

// ImportLut validates a .cube 3D LUT and copies it next to the current
// project so the path stays durable across machines. It returns the
// absolute destination path plus the LUT title and grid size.
func (a *App) ImportLut(srcPath string) (*LutImportResult, error) {
	if strings.TrimSpace(srcPath) == "" {
		return nil, fmt.Errorf("no LUT file selected")
	}

	lut, err := ffmpeg.ParseCubeFile(srcPath)
	if err != nil {
		return nil, fmt.Errorf("invalid LUT file: %v", err)
	}

	info, err := os.Stat(srcPath)
	if err != nil {
		return nil, fmt.Errorf("cannot access LUT file: %v", err)
	}

	destDir := filepath.Join(a.lutBaseDir(), "luts")
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return nil, fmt.Errorf("cannot create LUT directory: %v", err)
	}

	base := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath)) + ".cube"
	dest := filepath.Join(destDir, base)

	// If a different file already occupies this name, keep both by suffixing.
	if existing, statErr := os.Stat(dest); statErr == nil && existing.Size() != info.Size() {
		for i := 2; ; i++ {
			candidate := filepath.Join(destDir, fmt.Sprintf("%s_%d.cube", strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath)), i))
			if fi, err := os.Stat(candidate); os.IsNotExist(err) || fi.Size() == info.Size() {
				dest = candidate
				break
			}
		}
	}

	src, err := os.Open(srcPath)
	if err != nil {
		return nil, fmt.Errorf("cannot open LUT file: %v", err)
	}
	defer src.Close()

	out, err := os.Create(dest)
	if err != nil {
		return nil, fmt.Errorf("cannot write LUT copy: %v", err)
	}
	if _, err := io.Copy(out, src); err != nil {
		out.Close()
		_ = os.Remove(dest)
		return nil, fmt.Errorf("failed to copy LUT file: %v", err)
	}
	if err := out.Close(); err != nil {
		return nil, fmt.Errorf("failed to finalize LUT copy: %v", err)
	}

	absDest, err := filepath.Abs(dest)
	if err != nil {
		absDest = dest
	}

	return &LutImportResult{
		Path:  absDest,
		Title: lut.Title,
		Size:  lut.Size,
	}, nil
}
