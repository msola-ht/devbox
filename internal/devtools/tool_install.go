package devtools

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// ToolInstallStatus is the current phase or outcome of a tool installation.
type ToolInstallStatus string

// ToolInstallAction identifies the operation performed by an installation task.
type ToolInstallAction string

const (
	installAction          ToolInstallAction = "install"
	updateAction           ToolInstallAction = "update"
	uninstallAction        ToolInstallAction = "uninstall"
	replaceAction          ToolInstallAction = "replace"
	switchNodeAction       ToolInstallAction = "switch_node"
	restoreNodeAction      ToolInstallAction = "restore_node"
	restoreVenvAction      ToolInstallAction = "restore_venv"
	deleteVenvBackupAction ToolInstallAction = "delete_venv_backup"
)

const (
	installRunning          ToolInstallStatus = "running"
	installCanceling        ToolInstallStatus = "canceling"
	installSucceeded        ToolInstallStatus = "succeeded"
	installFailed           ToolInstallStatus = "failed"
	installCanceled         ToolInstallStatus = "canceled"
	installMissingHomebrew  ToolInstallStatus = "missing_homebrew"
	installMissingInstaller ToolInstallStatus = "missing_installer"
	installNotDetected      ToolInstallStatus = "not_detected"
)

// ToolInstallTask reports the latest app-owned installation and its recent output.
type ToolInstallTask struct {
	ID              int               `json:"id"`
	Action          ToolInstallAction `json:"action"`
	Channel         InstallChannel    `json:"channel,omitempty"`
	Status          ToolInstallStatus `json:"status"`
	Message         string            `json:"message"`
	Output          string            `json:"output"`
	DownloadPercent *int              `json:"downloadPercent"`
	Cancelable      bool              `json:"cancelable"`
}

// ProxyRuntime provides outbound proxy configuration for tool installers.
type ProxyRuntime interface {
	CommandEnvironment(ctx context.Context) ([]string, error)
	DownloadClient(ctx context.Context) (*http.Client, error)
	ResolveProxy(ctx context.Context) (mode, scheme, proxyURL string, err error)
}

type toolInstallation struct {
	mu               sync.Mutex
	ctx              context.Context
	proxy            ProxyRuntime
	latest           map[installTarget]*toolInstallJob
	activeInstallers map[string]bool
	nativeJobs       map[*toolInstallJob]struct{}
	quitting         bool
}

type installTarget struct {
	tool    InstallTool
	project string
}

type toolInstallJob struct {
	task          ToolInstallTask
	cancel        context.CancelFunc
	done          chan struct{}
	commitDone    chan struct{}
	output        installOutput
	cancelClosed  bool
	cancelMessage string
}

type installWork func(context.Context, *toolInstallJob) (ToolInstallStatus, string)

// ToolEntriesChange identifies the tool and scope whose cached entries changed.
// An empty project identifies the global scope.
type ToolEntriesChange struct {
	Tool    InstallTool `json:"tool"`
	Project string      `json:"project"`
}

// NewService creates the tool service and returns its synchronous shutdown hook.
func NewService(proxy ProxyRuntime, onToolEntriesChanged func(ToolEntriesChange)) (*Service, func()) {
	ctx, cancel := context.WithCancel(context.Background())
	service := &Service{onToolEntriesChanged: onToolEntriesChanged, installation: toolInstallation{
		ctx: ctx, proxy: proxy,
		latest:           make(map[installTarget]*toolInstallJob),
		activeInstallers: make(map[string]bool),
		nativeJobs:       make(map[*toolInstallJob]struct{}),
	}}
	return service, func() {
		i := &service.installation
		i.mu.Lock()
		i.quitting = true
		cancel()
		var pending []<-chan struct{}
		for target, job := range i.latest {
			// Scoped preparation can be blocked in a filesystem call. Once canceled,
			// it cannot cross the commit boundary, so quit may leave temporary files.
			// A forced end-session can also bypass the native installer guard.
			if _, native := i.nativeJobs[job]; native {
				continue
			}
			if target.project == "" {
				pending = append(pending, job.done)
			} else if job.cancelClosed {
				pending = append(pending, job.commitDone)
			}
		}
		i.mu.Unlock()
		for _, done := range pending {
			<-done
		}
	}
}

// CanCloseWindow reports whether closing a window is safe without locking app quit state.
func CanCloseWindow(s *Service) bool {
	i := &s.installation
	i.mu.Lock()
	defer i.mu.Unlock()
	return len(i.nativeJobs) == 0
}

// PrepareQuit permits closing the app once native installers have exited.
func PrepareQuit(s *Service) bool {
	i := &s.installation
	i.mu.Lock()
	defer i.mu.Unlock()
	if len(i.nativeJobs) > 0 {
		return false
	}
	i.quitting = true
	return true
}

// ResumeAfterCanceledQuit reopens installation submission if the app stays open.
func ResumeAfterCanceledQuit(s *Service) {
	i := &s.installation
	i.mu.Lock()
	defer i.mu.Unlock()
	i.quitting = false
}

func (install *toolInstallation) start(ctx context.Context, target installTarget, action ToolInstallAction, channel InstallChannel, initialMessage, cancelMessage string, work installWork) (ToolInstallTask, error) {
	install.mu.Lock()
	defer install.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return ToolInstallTask{}, err
	}
	if err := install.ctx.Err(); err != nil {
		return ToolInstallTask{}, err
	}
	if install.quitting {
		return ToolInstallTask{}, context.Canceled
	}

	id := 1
	if latest := install.latest[target]; latest != nil {
		switch latest.task.Status {
		case installRunning, installCanceling:
			return latest.snapshot(), nil
		}
		id = latest.task.ID + 1
	}
	if initialMessage == "" {
		initialMessage = fmt.Sprintf("正在检查 %s 安装位置…", target.tool)
	}
	if cancelMessage == "" {
		cancelMessage = fmt.Sprintf("已取消 %s 操作。", target.tool)
	}
	taskCtx, cancel := context.WithCancel(install.ctx)
	task := ToolInstallTask{ID: id, Action: action, Channel: channel, Status: installRunning, Message: initialMessage}
	job := &toolInstallJob{task: task, cancel: cancel, done: make(chan struct{}), cancelMessage: cancelMessage}
	if target.project != "" {
		job.commitDone = make(chan struct{})
	}
	install.latest[target] = job
	go install.run(taskCtx, job, work)
	return job.snapshot(), nil
}

func (install *toolInstallation) get(target installTarget) *ToolInstallTask {
	install.mu.Lock()
	defer install.mu.Unlock()
	job := install.latest[target]
	if job == nil {
		return nil
	}
	snapshot := job.snapshot()
	return &snapshot
}

func (install *toolInstallation) cancel(target installTarget, id int) *ToolInstallTask {
	install.mu.Lock()
	defer install.mu.Unlock()
	job := install.latest[target]
	if job == nil {
		return nil
	}
	if job.task.ID == id && job.cancelable() {
		job.task.Status = installCanceling
		job.task.Message = "正在取消操作…"
		if target.project != "" {
			job.task.Message = "正在取消操作，等待当前文件操作结束…"
		}
		job.task.DownloadPercent = nil
		job.cancel()
	}
	snapshot := job.snapshot()
	return &snapshot
}

func (j *toolInstallJob) snapshot() ToolInstallTask {
	task := j.task
	task.Output = j.output.text()
	task.Cancelable = j.cancelable()
	return task
}

func (j *toolInstallJob) cancelable() bool {
	return j.task.Status == installRunning && !j.cancelClosed
}

func (i *toolInstallation) run(ctx context.Context, job *toolInstallJob, work installWork) {
	defer close(job.done)
	defer job.cancel()
	status, message := work(ctx, job)
	i.mu.Lock()
	defer i.mu.Unlock()
	if ctx.Err() != nil && !job.cancelClosed {
		status, message = installCanceled, job.cancelMessage
	}
	job.task.Status = status
	job.task.Message = message
	if status != installSucceeded {
		job.task.DownloadPercent = nil
	}
}

func (i *toolInstallation) claimInstaller(key string) bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.activeInstallers[key] {
		return false
	}
	i.activeInstallers[key] = true
	return true
}

func (i *toolInstallation) releaseInstaller(key string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.activeInstallers, key)
}

func (i *toolInstallation) closeCancellation(ctx context.Context, job *toolInstallJob, message string) bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	if ctx.Err() != nil || i.quitting {
		return false
	}
	job.cancelClosed = true
	job.task.Message = message
	return true
}

func (i *toolInstallation) beginNativeInstall(ctx context.Context, job *toolInstallJob, message string) bool {
	i.mu.Lock()
	defer i.mu.Unlock()
	if ctx.Err() != nil || i.quitting {
		return false
	}
	job.cancelClosed = true
	job.task.Message = message
	i.nativeJobs[job] = struct{}{}
	return true
}

func (i *toolInstallation) endNativeInstall(job *toolInstallJob) {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.nativeJobs, job)
}

func (i *toolInstallation) updateMessage(job *toolInstallJob, message string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if job.task.Status == installRunning {
		job.task.Message = message
	}
}

// A nil percentage ends measured download progress without ending the task.
func (i *toolInstallation) updateProgress(job *toolInstallJob, message string, percent *int) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if job.task.Status != installRunning {
		return
	}
	if previous := job.task.DownloadPercent; percent != nil && previous != nil && *percent < *previous {
		return
	}
	job.task.DownloadPercent = percent
	job.task.Message = message
}

// Keep the most recent output available while the command is running.
type installOutput struct {
	mu   sync.Mutex
	tail []byte
}

func (o *installOutput) Write(p []byte) (int, error) {
	const limit = 16 * 1024
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(p) >= limit {
		o.tail = append(o.tail[:0], p[len(p)-limit:]...)
	} else {
		if excess := len(o.tail) + len(p) - limit; excess > 0 {
			o.tail = o.tail[:copy(o.tail, o.tail[excess:])]
		}
		o.tail = append(o.tail, p...)
	}
	return len(p), nil
}

func (o *installOutput) text() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return strings.TrimSpace(strings.ToValidUTF8(string(o.tail), "�"))
}
