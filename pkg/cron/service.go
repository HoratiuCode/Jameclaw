package cron

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/adhocore/gronx"

	"github.com/HoratiuCode/jameclaw/pkg/fileutil"
)

type CronSchedule struct {
	Kind    string `json:"kind"`
	AtMS    *int64 `json:"atMs,omitempty"`
	EveryMS *int64 `json:"everyMs,omitempty"`
	Expr    string `json:"expr,omitempty"`
	TZ      string `json:"tz,omitempty"`
}

type CronPayload struct {
	Kind             string `json:"kind"`
	Message          string `json:"message"`
	Command          string `json:"command,omitempty"`
	RunAgent         bool   `json:"run_agent,omitempty"`
	AgentID          string `json:"agent_id,omitempty"`
	Deliver          bool   `json:"deliver"`
	DeliveryApproved bool   `json:"delivery_approved,omitempty"`
	Channel          string `json:"channel,omitempty"`
	To               string `json:"to,omitempty"`
}

// AutomationPolicy constrains a job so recurring work remains predictable and
// respectful of the user's time and API budget.
type AutomationPolicy struct {
	RetryAttempts     int    `json:"retry_attempts,omitempty"`
	RetryDelaySeconds int    `json:"retry_delay_seconds,omitempty"`
	QuietHoursStart   string `json:"quiet_hours_start,omitempty"` // HH:MM
	QuietHoursEnd     string `json:"quiet_hours_end,omitempty"`   // HH:MM
	MaxRunsPerDay     int    `json:"max_runs_per_day,omitempty"`
}

type CronJobState struct {
	NextRunAtMS         *int64          `json:"nextRunAtMs,omitempty"`
	LastRunAtMS         *int64          `json:"lastRunAtMs,omitempty"`
	RunningAtMS         *int64          `json:"runningAtMs,omitempty"`
	RunClaimExpiresAtMS *int64          `json:"runClaimExpiresAtMs,omitempty"`
	LastStatus          string          `json:"lastStatus,omitempty"`
	LastError           string          `json:"lastError,omitempty"`
	LastOutputPath      string          `json:"lastOutputPath,omitempty"`
	LastDurationMS      int64           `json:"lastDurationMs,omitempty"`
	RetryCount          int             `json:"retryCount,omitempty"`
	RunsToday           int             `json:"runsToday,omitempty"`
	RunsDate            string          `json:"runsDate,omitempty"`
	Runs                []AutomationRun `json:"runs,omitempty"`
}

type AutomationRun struct {
	StartedAtMS int64  `json:"startedAtMs"`
	DurationMS  int64  `json:"durationMs"`
	Status      string `json:"status"`
	Error       string `json:"error,omitempty"`
	OutputPath  string `json:"outputPath,omitempty"`
}

type CronJob struct {
	ID             string           `json:"id"`
	Name           string           `json:"name"`
	Enabled        bool             `json:"enabled"`
	Schedule       CronSchedule     `json:"schedule"`
	Payload        CronPayload      `json:"payload"`
	Policy         AutomationPolicy `json:"policy,omitempty"`
	State          CronJobState     `json:"state"`
	CreatedAtMS    int64            `json:"createdAtMs"`
	UpdatedAtMS    int64            `json:"updatedAtMs"`
	DeleteAfterRun bool             `json:"deleteAfterRun"`
}

type CronStore struct {
	Version   int              `json:"version"`
	Jobs      []CronJob        `json:"jobs"`
	EventKeys map[string]int64 `json:"eventKeys,omitempty"`
}

type JobHandler func(job *CronJob) (string, error)

const (
	storeVersion        = 2
	defaultParallelJobs = 4
	runClaimTTL         = 30 * time.Minute
	// JobTimeout bounds a single run. It is shorter than runClaimTTL so a hung
	// run fails cleanly instead of being recovered and started a second time.
	JobTimeout = 25 * time.Minute
	// maxSleep caps how long the loop sleeps between checks. The desktop app
	// writes jobs.json from another process, and Go timers on macOS do not
	// advance while the Mac is asleep, so long sleeps would miss both.
	maxSleep                  = 30 * time.Second
	eventKeyMaxAge            = 7 * 24 * time.Hour
	tickerHeartbeatFilename   = "ticker_heartbeat"
	tickerLastSuccessFilename = "ticker_last_success"
)

type CronService struct {
	storePath         string
	cronDir           string
	outputDir         string
	lockPath          string
	heartbeatPath     string
	lastSuccessPath   string
	store             *CronStore
	onJob             JobHandler
	mu                sync.RWMutex
	running           bool
	stopChan          chan struct{}
	wakeChan          chan struct{}
	gronx             *gronx.Gronx
	parallelSem       chan struct{}
	parallelWaitGroup sync.WaitGroup
	// loopWait tracks the scheduler goroutine so Stop returns only after it
	// has finished writing the store and heartbeat files.
	loopWait sync.WaitGroup
	// Size and mtime of jobs.json when this process last read or wrote it,
	// used to pick up changes written by another process.
	storeModTime time.Time
	storeSize    int64
}

func NewCronService(storePath string, onJob JobHandler) *CronService {
	cronDir := filepath.Dir(storePath)
	cs := &CronService{
		storePath:       storePath,
		cronDir:         cronDir,
		outputDir:       filepath.Join(cronDir, "output"),
		lockPath:        filepath.Join(cronDir, ".jobs.lock"),
		heartbeatPath:   filepath.Join(cronDir, tickerHeartbeatFilename),
		lastSuccessPath: filepath.Join(cronDir, tickerLastSuccessFilename),
		onJob:           onJob,
		gronx:           gronx.New(),
		wakeChan:        make(chan struct{}),
		parallelSem:     make(chan struct{}, defaultParallelJobs),
		store:           &CronStore{Version: storeVersion, Jobs: []CronJob{}},
	}
	// Initialize and load store on creation
	cs.loadStore()
	return cs
}

func (cs *CronService) Start() error {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	if cs.running {
		return nil
	}

	if err := cs.loadStore(); err != nil {
		return fmt.Errorf("failed to load store: %w", err)
	}

	cs.recoverStaleRunningJobs(time.Now().UnixMilli())
	cs.recomputeNextRuns()
	if err := cs.saveStoreUnsafe(); err != nil {
		return fmt.Errorf("failed to save store: %w", err)
	}

	cs.stopChan = make(chan struct{})
	if cs.wakeChan == nil {
		cs.wakeChan = make(chan struct{})
	}
	cs.running = true
	stop := cs.stopChan
	cs.loopWait.Add(1)
	go func() {
		defer cs.loopWait.Done()
		cs.runLoop(stop)
	}()

	return nil
}

func (cs *CronService) Stop() {
	cs.mu.Lock()

	if !cs.running {
		cs.mu.Unlock()
		return
	}

	cs.running = false
	if cs.stopChan != nil {
		close(cs.stopChan)
		cs.stopChan = nil
	}
	cs.mu.Unlock()
	cs.parallelWaitGroup.Wait()
	cs.loopWait.Wait()
}

func (cs *CronService) runLoop(stopChan chan struct{}) {
	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		<-timer.C
	}
	defer timer.Stop()

	for {
		cs.writeHeartbeat(cs.heartbeatPath)
		// every loop, recalculate the next wake time
		cs.mu.RLock()
		nextWake := cs.getNextWakeMS()
		cs.mu.RUnlock()

		var delay time.Duration
		now := time.Now().UnixMilli()

		if nextWake == nil {
			// No scheduled jobs; still wake periodically to see jobs added
			// by the desktop app.
			delay = maxSleep
		} else {
			diff := *nextWake - now
			if diff <= 0 {
				delay = 0
			} else {
				delay = time.Duration(diff) * time.Millisecond
			}
		}
		delay = min(delay, maxSleep)

		timer.Reset(delay)

		select {
		case <-stopChan:
			return
		case <-cs.wakeChan: // wake on new job or update
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			continue
		case <-timer.C:
			cs.checkJobs()
			cs.writeHeartbeat(cs.lastSuccessPath)
		}
	}
}

func (cs *CronService) checkJobs() {
	cs.mu.Lock()

	if !cs.running {
		cs.mu.Unlock()
		return
	}

	cs.syncFromDiskUnsafe()
	now := time.Now().UnixMilli()
	var dueJobIDs []string
	changed := cs.recoverStaleRunningJobs(now)

	// Collect jobs that are due (we need to copy them to execute outside lock)
	for i := range cs.store.Jobs {
		job := &cs.store.Jobs[i]
		if job.Enabled && job.State.RunningAtMS == nil && job.State.NextRunAtMS != nil && *job.State.NextRunAtMS <= now {
			changed = true
			if !cs.admitRun(job, now) {
				continue
			}
			dueJobIDs = append(dueJobIDs, job.ID)
		}
	}
	if !changed {
		cs.mu.Unlock()
		return
	}

	// Reset next run for due jobs before unlocking to avoid duplicate execution.
	dueMap := make(map[string]bool, len(dueJobIDs))
	for _, jobID := range dueJobIDs {
		dueMap[jobID] = true
	}
	for i := range cs.store.Jobs {
		if dueMap[cs.store.Jobs[i].ID] {
			cs.store.Jobs[i].State.NextRunAtMS = nil
			cs.store.Jobs[i].State.RunningAtMS = cronInt64Ptr(now)
			cs.store.Jobs[i].State.RunClaimExpiresAtMS = cronInt64Ptr(now + runClaimTTL.Milliseconds())
		}
	}

	if err := cs.saveStoreUnsafe(); err != nil {
		log.Printf("[cron] failed to save store: %v", err)
	}

	cs.mu.Unlock()

	// Execute jobs outside lock.
	for _, jobID := range dueJobIDs {
		cs.parallelWaitGroup.Add(1)
		go func(id string) {
			defer cs.parallelWaitGroup.Done()
			cs.parallelSem <- struct{}{}
			defer func() { <-cs.parallelSem }()
			cs.executeJobByID(id)
		}(jobID)
	}
}

func (cs *CronService) executeJobByID(jobID string) {
	startTime := time.Now().UnixMilli()

	cs.mu.RLock()
	var callbackJob *CronJob
	for i := range cs.store.Jobs {
		job := &cs.store.Jobs[i]
		if job.ID == jobID {
			jobCopy := *job
			callbackJob = &jobCopy
			break
		}
	}
	cs.mu.RUnlock()

	if callbackJob == nil {
		log.Printf("[cron] job %s not found, skipping", jobID)
		return
	}

	// Log job execution start
	log.Printf("[cron] ▶ executing job '%s' (id: %s, schedule: %s, channel: %s)",
		callbackJob.Name, jobID, callbackJob.Schedule.Kind, callbackJob.Payload.Channel)

	var err error
	var output string
	if cs.onJob != nil {
		output, err = cs.onJob(callbackJob)
	}

	execDuration := time.Now().UnixMilli() - startTime

	// Now acquire lock to update state
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.syncFromDiskUnsafe()

	var job *CronJob
	for i := range cs.store.Jobs {
		if cs.store.Jobs[i].ID == jobID {
			job = &cs.store.Jobs[i]
			break
		}
	}
	if job == nil {
		log.Printf("[cron] job %s disappeared before state update", jobID)
		return
	}

	job.State.LastRunAtMS = &startTime
	job.State.RunningAtMS = nil
	job.State.RunClaimExpiresAtMS = nil
	job.State.LastDurationMS = execDuration
	job.UpdatedAtMS = time.Now().UnixMilli()

	if err != nil {
		job.State.LastStatus = "error"
		job.State.LastError = err.Error()
		log.Printf("[cron] ✗ job '%s' failed after %dms: %v", job.Name, execDuration, err)
	} else {
		job.State.LastStatus = "ok"
		job.State.LastError = ""
		job.State.RetryCount = 0
	}
	if outputPath, outputErr := cs.saveJobOutput(callbackJob, output, err, startTime, execDuration); outputErr != nil {
		log.Printf("[cron] failed to save output for job '%s': %v", job.Name, outputErr)
	} else {
		job.State.LastOutputPath = outputPath
	}
	job.State.Runs = append(job.State.Runs, AutomationRun{StartedAtMS: startTime, DurationMS: execDuration, Status: job.State.LastStatus, Error: job.State.LastError, OutputPath: job.State.LastOutputPath})
	if len(job.State.Runs) > 20 {
		job.State.Runs = append([]AutomationRun(nil), job.State.Runs[len(job.State.Runs)-20:]...)
	}

	// Retry failures before returning to the regular schedule. This makes
	// transient provider/network errors recover without creating duplicate jobs.
	var nextRunStr string
	if err != nil && job.State.RetryCount < job.Policy.RetryAttempts {
		job.State.RetryCount++
		delay := retryDelay(job.Policy, job.State.RetryCount)
		next := time.Now().Add(delay).UnixMilli()
		job.State.NextRunAtMS = &next
		nextRunStr = "retry in " + delay.String()
		job.State.LastStatus = "retrying"
	} else {
		// Reset so the next scheduled run gets a fresh set of retries, even
		// when this run used them all up.
		job.State.RetryCount = 0
		if job.Schedule.Kind == "at" {
			if job.DeleteAfterRun {
				cs.removeJobUnsafe(job.ID)
				nextRunStr = "(deleted)"
			} else {
				job.Enabled = false
				job.State.NextRunAtMS = nil
				nextRunStr = "(disabled)"
			}
		} else {
			nextRun := cs.computeNextRun(&job.Schedule, time.Now().UnixMilli())
			job.State.NextRunAtMS = nextRun
			if nextRun != nil {
				nextRunStr = time.UnixMilli(*nextRun).Format("2006-01-02 15:04:05")
			} else {
				nextRunStr = "(none)"
			}
		}
	}

	if err == nil {
		log.Printf("[cron] ✓ job '%s' completed in %dms, next run: %s", job.Name, execDuration, nextRunStr)
	}

	if err := cs.saveStoreUnsafe(); err != nil {
		log.Printf("[cron] failed to save store: %v", err)
	}
}

func (cs *CronService) computeNextRun(schedule *CronSchedule, nowMS int64) *int64 {
	switch schedule.Kind {
	case "at":
		if schedule.AtMS != nil && *schedule.AtMS > nowMS {
			return schedule.AtMS
		}
		return nil
	case "every":
		if schedule.EveryMS == nil || *schedule.EveryMS <= 0 {
			return nil
		}
		next := nowMS + *schedule.EveryMS
		return &next
	case "cron":
		if schedule.Expr == "" {
			return nil
		}

		// Use gronx to calculate next run time
		now := time.UnixMilli(nowMS)
		if schedule.TZ != "" {
			location, err := time.LoadLocation(schedule.TZ)
			if err != nil {
				log.Printf("[cron] invalid timezone %q: %v", schedule.TZ, err)
				return nil
			}
			now = now.In(location)
		}
		nextTime, err := gronx.NextTickAfter(schedule.Expr, now, false)
		if err != nil {
			log.Printf("[cron] failed to compute next run for expr '%s': %v", schedule.Expr, err)
			return nil
		}

		nextMS := nextTime.UnixMilli()
		return &nextMS
	case "event":
		// Event jobs run only when TriggerEvent is called.
		return nil
	default:
		log.Printf("[cron] unknown schedule kind '%s'", schedule.Kind)
		return nil
	}
}

// TriggerEvent runs matching event-driven automations immediately. Events are
// named strings (for example "github.ci_failed" or "invoice.received") and
// are safe to call from webhook/channel integrations.
func (cs *CronService) TriggerEvent(event string) int {
	return cs.TriggerEventOnce(event, "")
}

// TriggerEventOnce deduplicates a connector event key before scheduling jobs.
// Callers should use the upstream event ID as the key when one exists.
func (cs *CronService) TriggerEventOnce(event, key string) int {
	event = strings.TrimSpace(event)
	if event == "" {
		return 0
	}
	cs.mu.Lock()
	cs.syncFromDiskUnsafe()
	if key = strings.TrimSpace(key); key != "" {
		if cs.store.EventKeys == nil {
			cs.store.EventKeys = map[string]int64{}
		}
		cutoff := time.Now().Add(-eventKeyMaxAge).UnixMilli()
		for k, seenAt := range cs.store.EventKeys {
			if seenAt < cutoff {
				delete(cs.store.EventKeys, k)
			}
		}
		if _, exists := cs.store.EventKeys[event+":"+key]; exists {
			cs.mu.Unlock()
			return 0
		}
		cs.store.EventKeys[event+":"+key] = time.Now().UnixMilli()
	}
	now := time.Now().UnixMilli()
	count := 0
	for i := range cs.store.Jobs {
		job := &cs.store.Jobs[i]
		if job.Enabled && job.Schedule.Kind == "event" && job.Schedule.Expr == event && job.State.RunningAtMS == nil {
			if !cs.admitRun(job, now) {
				continue
			}
			job.State.NextRunAtMS = cronInt64Ptr(now)
			count++
		}
	}
	if count > 0 {
		_ = cs.saveStoreUnsafe()
		cs.notify()
	}
	cs.mu.Unlock()
	return count
}

func retryDelay(policy AutomationPolicy, retryCount int) time.Duration {
	seconds := policy.RetryDelaySeconds
	if seconds <= 0 {
		seconds = 60
	}
	if retryCount > 1 {
		seconds *= 1 << min(retryCount-1, 6)
	}
	return time.Duration(seconds) * time.Second
}

func (cs *CronService) admitRun(job *CronJob, nowMS int64) bool {
	location := time.Local
	if job.Schedule.TZ != "" {
		if loaded, err := time.LoadLocation(job.Schedule.TZ); err == nil {
			location = loaded
		}
	}
	now := time.UnixMilli(nowMS).In(location)
	date := now.Format("2006-01-02")
	if job.State.RunsDate != date {
		job.State.RunsDate, job.State.RunsToday = date, 0
	}
	if job.Policy.MaxRunsPerDay > 0 && job.State.RunsToday >= job.Policy.MaxRunsPerDay {
		job.State.LastStatus, job.State.LastError = "budget_limited", "daily run budget reached"
		job.State.NextRunAtMS = cs.computeNextRun(&job.Schedule, nowMS)
		return false
	}
	if quietUntil, quiet := quietHoursEnd(now, job.Policy); quiet {
		untilMS := quietUntil.UnixMilli()
		job.State.LastStatus, job.State.LastError, job.State.NextRunAtMS = "quiet_hours", "deferred until quiet hours end", &untilMS
		return false
	}
	job.State.RunsToday++
	return true
}

func quietHoursEnd(now time.Time, policy AutomationPolicy) (time.Time, bool) {
	start, okStart := parseClock(policy.QuietHoursStart)
	end, okEnd := parseClock(policy.QuietHoursEnd)
	if !okStart || !okEnd || start == end {
		return time.Time{}, false
	}
	minute := now.Hour()*60 + now.Minute()
	inQuiet := start < end && minute >= start && minute < end || start > end && (minute >= start || minute < end)
	if !inQuiet {
		return time.Time{}, false
	}
	day := now
	if start > end && minute >= start {
		day = day.AddDate(0, 0, 1)
	}
	return time.Date(day.Year(), day.Month(), day.Day(), end/60, end%60, 0, 0, now.Location()), true
}

func parseClock(value string) (int, bool) {
	parsed, err := time.Parse("15:04", strings.TrimSpace(value))
	if err != nil {
		return 0, false
	}
	return parsed.Hour()*60 + parsed.Minute(), true
}

// wake up the loop to re-evaluate next wake time immediately (e.g. after add/update/remove jobs)
func (cs *CronService) notify() {
	select {
	case cs.wakeChan <- struct{}{}:
	default:
		// if the channel is full, it means the loop will wake up soon anyway, so we can skip sending
	}
}

// recomputeNextRuns fills in next run times at startup. A saved next run is
// kept, so restarting the gateway does not push "every" jobs back, and a run
// missed while JameClaw was closed or the Mac was asleep runs once on startup.
func (cs *CronService) recomputeNextRuns() {
	now := time.Now().UnixMilli()
	for i := range cs.store.Jobs {
		job := &cs.store.Jobs[i]
		if !job.Enabled || job.State.RunningAtMS != nil || job.State.NextRunAtMS != nil {
			continue
		}
		if job.Schedule.Kind == "at" && job.Schedule.AtMS != nil && *job.Schedule.AtMS <= now && job.State.LastRunAtMS == nil {
			job.State.NextRunAtMS = cronInt64Ptr(now)
			continue
		}
		job.State.NextRunAtMS = cs.computeNextRun(&job.Schedule, now)
	}
}

func (cs *CronService) recoverStaleRunningJobs(now int64) bool {
	recovered := false
	for i := range cs.store.Jobs {
		job := &cs.store.Jobs[i]
		if job.State.RunningAtMS == nil {
			continue
		}
		if job.State.RunClaimExpiresAtMS != nil && *job.State.RunClaimExpiresAtMS > now {
			continue
		}
		recovered = true
		job.State.RunningAtMS = nil
		job.State.RunClaimExpiresAtMS = nil
		job.State.LastStatus = "stale_recovered"
		job.State.LastError = "previous run claim expired before completion"
		if job.Enabled {
			if job.Schedule.Kind == "at" {
				job.State.NextRunAtMS = job.Schedule.AtMS
			} else {
				job.State.NextRunAtMS = cs.computeNextRun(&job.Schedule, now)
			}
		}
	}
	return recovered
}

func (cs *CronService) getNextWakeMS() *int64 {
	var nextWake *int64
	for _, job := range cs.store.Jobs {
		if job.Enabled && job.State.NextRunAtMS != nil {
			if nextWake == nil || *job.State.NextRunAtMS < *nextWake {
				nextWake = job.State.NextRunAtMS
			}
		}
	}
	return nextWake
}

func (cs *CronService) Load() error {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	return cs.loadStore()
}

func (cs *CronService) SetOnJob(handler JobHandler) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.onJob = handler
}

func (cs *CronService) loadStore() error {
	store := &CronStore{
		Version: storeVersion,
		Jobs:    []CronJob{},
	}

	err := withCronFileLock(cs.lockPath, func() error {
		data, err := os.ReadFile(cs.storePath)
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}

		if err := json.Unmarshal(data, store); err != nil {
			return err
		}
		if store.Version == 0 {
			store.Version = 1
		}
		if store.Jobs == nil {
			store.Jobs = []CronJob{}
		}
		return nil
	})
	if err != nil {
		return err
	}
	cs.store = store
	cs.recordStoreStat()
	return nil
}

func (cs *CronService) recordStoreStat() {
	if info, err := os.Stat(cs.storePath); err == nil {
		cs.storeModTime, cs.storeSize = info.ModTime(), info.Size()
	} else {
		cs.storeModTime, cs.storeSize = time.Time{}, 0
	}
}

// syncFromDiskUnsafe reloads jobs.json when another process (the desktop app
// or CLI) changed it, so this process does not overwrite those changes with
// its stale in-memory copy. Callers must hold cs.mu.
func (cs *CronService) syncFromDiskUnsafe() {
	info, err := os.Stat(cs.storePath)
	if err != nil || (info.ModTime().Equal(cs.storeModTime) && info.Size() == cs.storeSize) {
		return
	}
	if err := cs.loadStore(); err != nil {
		log.Printf("[cron] failed to reload store changed on disk: %v", err)
	}
}

func (cs *CronService) saveStoreUnsafe() error {
	cs.store.Version = storeVersion
	data, err := json.MarshalIndent(cs.store, "", "  ")
	if err != nil {
		return err
	}

	// Use unified atomic write utility with explicit sync for flash storage reliability.
	err = withCronFileLock(cs.lockPath, func() error {
		return fileutil.WriteFileAtomic(cs.storePath, data, 0o600)
	})
	if err == nil {
		cs.recordStoreStat()
	}
	return err
}

func (cs *CronService) AddJob(
	name string,
	schedule CronSchedule,
	message string,
	deliver bool,
	deliveryApproved bool,
	channel, to string,
) (*CronJob, error) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.syncFromDiskUnsafe()

	now := time.Now().UnixMilli()

	// One-time tasks (at) should be deleted after execution
	deleteAfterRun := (schedule.Kind == "at")

	job := CronJob{
		ID:       generateID(),
		Name:     name,
		Enabled:  true,
		Schedule: schedule,
		Payload: CronPayload{
			Kind:             "agent_turn",
			Message:          message,
			Deliver:          deliver,
			DeliveryApproved: deliveryApproved,
			Channel:          channel,
			To:               to,
		},
		State: CronJobState{
			NextRunAtMS: cs.computeNextRun(&schedule, now),
		},
		CreatedAtMS:    now,
		UpdatedAtMS:    now,
		DeleteAfterRun: deleteAfterRun,
	}

	cs.store.Jobs = append(cs.store.Jobs, job)
	if err := cs.saveStoreUnsafe(); err != nil {
		return nil, err
	}

	cs.notify()

	return &job, nil
}

func (cs *CronService) UpdateJob(job *CronJob) error {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.syncFromDiskUnsafe()

	for i := range cs.store.Jobs {
		if cs.store.Jobs[i].ID == job.ID {
			cs.store.Jobs[i] = *job
			cs.store.Jobs[i].UpdatedAtMS = time.Now().UnixMilli()

			cs.notify()

			return cs.saveStoreUnsafe()
		}
	}
	return fmt.Errorf("job not found")
}

func (cs *CronService) RemoveJob(jobID string) bool {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.syncFromDiskUnsafe()

	return cs.removeJobUnsafe(jobID)
}

func (cs *CronService) removeJobUnsafe(jobID string) bool {
	before := len(cs.store.Jobs)
	var jobs []CronJob
	for _, job := range cs.store.Jobs {
		if job.ID != jobID {
			jobs = append(jobs, job)
		}
	}
	cs.store.Jobs = jobs
	removed := len(cs.store.Jobs) < before

	if removed {
		if err := cs.saveStoreUnsafe(); err != nil {
			log.Printf("[cron] failed to save store after remove: %v", err)
		}
	}

	cs.notify()

	return removed
}

func (cs *CronService) EnableJob(jobID string, enabled bool) *CronJob {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.syncFromDiskUnsafe()

	for i := range cs.store.Jobs {
		job := &cs.store.Jobs[i]
		if job.ID == jobID {
			job.Enabled = enabled
			job.UpdatedAtMS = time.Now().UnixMilli()

			if enabled {
				job.State.NextRunAtMS = cs.computeNextRun(&job.Schedule, time.Now().UnixMilli())
			} else {
				job.State.NextRunAtMS = nil
			}

			if err := cs.saveStoreUnsafe(); err != nil {
				log.Printf("[cron] failed to save store after enable: %v", err)
			}

			cs.notify()

			return job
		}
	}

	return nil
}

func (cs *CronService) ListJobs(includeDisabled bool) []CronJob {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.syncFromDiskUnsafe()

	if includeDisabled {
		return append([]CronJob(nil), cs.store.Jobs...)
	}

	var enabled []CronJob
	for _, job := range cs.store.Jobs {
		if job.Enabled {
			enabled = append(enabled, job)
		}
	}

	return enabled
}

// RunNow queues an enabled job for immediate execution using the service's
// configured handler. The caller can read the job state to follow completion.
func (cs *CronService) RunNow(jobID string) error {
	cs.mu.Lock()
	cs.syncFromDiskUnsafe()

	var job *CronJob
	for i := range cs.store.Jobs {
		if cs.store.Jobs[i].ID == jobID {
			job = &cs.store.Jobs[i]
			break
		}
	}
	if job == nil {
		cs.mu.Unlock()
		return fmt.Errorf("job not found")
	}
	if !job.Enabled {
		cs.mu.Unlock()
		return fmt.Errorf("job is disabled")
	}
	if job.State.RunningAtMS != nil {
		cs.mu.Unlock()
		return fmt.Errorf("job is already running")
	}
	if cs.onJob == nil {
		cs.mu.Unlock()
		return fmt.Errorf("job execution is unavailable")
	}

	now := time.Now().UnixMilli()
	job.State.NextRunAtMS = nil
	job.State.RunningAtMS = cronInt64Ptr(now)
	job.State.RunClaimExpiresAtMS = cronInt64Ptr(now + runClaimTTL.Milliseconds())
	if err := cs.saveStoreUnsafe(); err != nil {
		cs.mu.Unlock()
		return err
	}
	cs.mu.Unlock()

	cs.parallelWaitGroup.Add(1)
	go func() {
		defer cs.parallelWaitGroup.Done()
		cs.parallelSem <- struct{}{}
		defer func() { <-cs.parallelSem }()
		cs.executeJobByID(jobID)
	}()

	return nil
}

func (cs *CronService) Status() map[string]any {
	cs.mu.RLock()
	defer cs.mu.RUnlock()

	var enabledCount int
	var runningCount int
	for _, job := range cs.store.Jobs {
		if job.Enabled {
			enabledCount++
		}
		if job.State.RunningAtMS != nil {
			runningCount++
		}
	}

	return map[string]any{
		"enabled":              cs.running,
		"jobs":                 len(cs.store.Jobs),
		"enabledJobs":          enabledCount,
		"runningJobs":          runningCount,
		"nextWakeAtMS":         cs.getNextWakeMS(),
		"cronDir":              cs.cronDir,
		"outputDir":            cs.outputDir,
		"heartbeatPath":        cs.heartbeatPath,
		"lastSuccessPath":      cs.lastSuccessPath,
		"lastHeartbeatModTime": fileModUnixMS(cs.heartbeatPath),
		"lastSuccessfulTickMS": fileModUnixMS(cs.lastSuccessPath),
		"parallelWorkers":      cap(cs.parallelSem),
	}
}

func (cs *CronService) saveJobOutput(job *CronJob, output string, runErr error, startedAtMS, durationMS int64) (string, error) {
	if job == nil {
		return "", nil
	}
	jobID := sanitizePathComponent(job.ID)
	if jobID == "" {
		return "", fmt.Errorf("invalid job id %q", job.ID)
	}
	dir := filepath.Join(cs.outputDir, jobID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}

	status := "ok"
	errText := ""
	if runErr != nil {
		status = "error"
		errText = runErr.Error()
	}
	ts := time.UnixMilli(startedAtMS).Format("20060102-150405.000")
	path := filepath.Join(dir, ts+".md")
	var b strings.Builder
	b.WriteString("# Cron Job Output\n\n")
	b.WriteString(fmt.Sprintf("- Job: %s\n", job.Name))
	b.WriteString(fmt.Sprintf("- ID: %s\n", job.ID))
	b.WriteString(fmt.Sprintf("- Status: %s\n", status))
	b.WriteString(fmt.Sprintf("- Started: %s\n", time.UnixMilli(startedAtMS).Format(time.RFC3339)))
	b.WriteString(fmt.Sprintf("- Duration: %dms\n", durationMS))
	if errText != "" {
		b.WriteString(fmt.Sprintf("- Error: %s\n", errText))
	}
	b.WriteString("\n## Output\n\n")
	if strings.TrimSpace(output) == "" {
		b.WriteString("(empty)\n")
	} else {
		b.WriteString(output)
		if !strings.HasSuffix(output, "\n") {
			b.WriteString("\n")
		}
	}
	return path, fileutil.WriteFileAtomic(path, []byte(b.String()), 0o600)
}

func IsSilentResponse(text string) bool {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return false
	}
	normalized := strings.ToUpper(strings.Join(strings.Fields(trimmed), " "))
	switch normalized {
	case "[SILENT]", "SILENT", "NO_REPLY", "NO REPLY":
		return true
	}
	lines := strings.Split(trimmed, "\n")
	first := strings.ToUpper(strings.Join(strings.Fields(lines[0]), " "))
	last := strings.ToUpper(strings.Join(strings.Fields(lines[len(lines)-1]), " "))
	return first == "[SILENT]" || last == "[SILENT]" || strings.HasPrefix(strings.ToUpper(trimmed), "[SILENT]")
}

func sanitizePathComponent(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "." || value == ".." || strings.ContainsAny(value, `/\`) {
		return ""
	}
	if filepath.IsAbs(value) {
		return ""
	}
	return value
}

func (cs *CronService) writeHeartbeat(path string) {
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		log.Printf("[cron] failed to create heartbeat dir: %v", err)
		return
	}
	now := []byte(fmt.Sprintf("%d\n", time.Now().UnixMilli()))
	if err := fileutil.WriteFileAtomic(path, now, 0o600); err != nil {
		log.Printf("[cron] failed to write heartbeat: %v", err)
	}
}

func fileModUnixMS(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.ModTime().UnixMilli()
}

func cronInt64Ptr(v int64) *int64 {
	return &v
}

func generateID() string {
	// Use crypto/rand for better uniqueness under concurrent access
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		// Fallback to time-based if crypto/rand fails
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
