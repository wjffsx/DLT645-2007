package sync

import (
	"context"
	"fmt"
	"sync"
	"time"

	dlt645 "github.com/wjffsx/DLT645-2007"
	"github.com/wjffsx/DLT645-2007/demand"
	"github.com/wjffsx/DLT645-2007/event"
	"github.com/wjffsx/DLT645-2007/freeze"
	"github.com/wjffsx/DLT645-2007/profile"
	"github.com/wjffsx/DLT645-2007/timesync"
)

// Config holds history sync configuration
type Config struct {
	LoadProfileDays     int           `yaml:"load_profile_days"`
	DailyFreezeDays     int           `yaml:"daily_freeze_days"`
	MonthlyFreezeMonths int           `yaml:"monthly_freeze_months"`
	BatchSize           int           `yaml:"batch_size"`
	SyncInterval        time.Duration `yaml:"sync_interval"`
	TimeSyncThreshold   time.Duration `yaml:"time_sync_threshold"`
	AutoSyncOnStart     bool          `yaml:"auto_sync_on_start"`
}

// DefaultConfig returns default sync configuration
func DefaultConfig() Config {
	return Config{
		LoadProfileDays:     36,
		DailyFreezeDays:     90,
		MonthlyFreezeMonths: 12,
		BatchSize:           100,
		SyncInterval:        30 * time.Minute,
		TimeSyncThreshold:   5 * time.Minute,
		AutoSyncOnStart:     false,
	}
}

// Progress represents sync progress
type Progress struct {
	TaskType   TaskType
	State      State
	Total      int
	Completed  int
	Failed     int
	Percentage float64
	Elapsed    time.Duration
}

// ValidationReport represents data validation results
type ValidationReport struct {
	TotalRecords   int
	MissingRecords int
	InvalidRecords int
	QualityScore   float64
}

// Service provides history data synchronization
type Service struct {
	client     *dlt645.Client
	address    string
	store      CheckpointStore
	config     Config
	mu         sync.Mutex
	cancel     context.CancelFunc
	progressCh chan Progress
	progress   map[TaskType]*Progress
	startTime  map[TaskType]time.Time
}

// NewService creates a new history sync service
func NewService(client *dlt645.Client, address string, store CheckpointStore, config Config) *Service {
	return &Service{
		client:     client,
		address:    address,
		store:      store,
		config:     config,
		progressCh: make(chan Progress, 64),
		progress:   make(map[TaskType]*Progress),
		startTime:  make(map[TaskType]time.Time),
	}
}

type checkpointPolicy func(ctx context.Context, taskType TaskType) (*Checkpoint, error)

func (s *Service) runTasks(ctx context.Context, getCP checkpointPolicy) error {
	ctx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.cancel = nil
		s.mu.Unlock()
	}()

	tasks := []TaskType{
		TaskIdentity,
		TaskLoadProfile,
		TaskDailyFreeze,
		TaskMonthlyFreeze,
		TaskDemand,
		TaskEvents,
	}

	taskFuncs := map[TaskType]func(context.Context) error{
		TaskIdentity:      s.SyncIdentity,
		TaskLoadProfile:   s.SyncLoadProfile,
		TaskDailyFreeze:   s.SyncDailyFreeze,
		TaskMonthlyFreeze: s.SyncMonthlyFreeze,
		TaskDemand:        s.SyncDemand,
		TaskEvents:        s.SyncEvents,
	}

	for _, taskType := range tasks {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		s.initProgress(taskType)

		cp, err := getCP(ctx, taskType)
		if err != nil {
			return fmt.Errorf("get checkpoint for %s: %w", taskType, err)
		}

		if cp != nil && cp.State == StateComplete {
			s.updateProgress(taskType, StateComplete, 100, "")
			continue
		}

		if cp == nil {
			cp = &Checkpoint{
				MeterAddress: s.address,
				TaskType:     taskType,
				State:        StateRunning,
				UpdatedAt:    time.Now(),
			}
		} else {
			cp.State = StateRunning
			cp.UpdatedAt = time.Now()
		}

		if err := s.store.Save(ctx, cp); err != nil {
			s.updateProgress(taskType, StateError, 0, fmt.Sprintf("save checkpoint failed: %v", err))
			continue
		}

		s.updateProgress(taskType, StateRunning, 0, "")

		fn := taskFuncs[taskType]
		if err := fn(ctx); err != nil {
			cp.State = StateError
			cp.ErrorMsg = err.Error()
			cp.UpdatedAt = time.Now()
			if saveErr := s.store.Save(ctx, cp); saveErr != nil {
				s.updateProgress(taskType, StateError, 0, fmt.Sprintf("task failed: %v, save checkpoint also failed: %v", err, saveErr))
			} else {
				s.updateProgress(taskType, StateError, 0, err.Error())
			}
			continue
		}

		cp.State = StateComplete
		cp.UpdatedAt = time.Now()
		if err := s.store.Save(ctx, cp); err != nil {
			s.updateProgress(taskType, StateError, 0, fmt.Sprintf("save checkpoint failed: %v", err))
			continue
		}
		s.updateProgress(taskType, StateComplete, 100, "")
	}

	return nil
}

func (s *Service) FullSync(ctx context.Context) error {
	return s.runTasks(ctx, func(ctx context.Context, taskType TaskType) (*Checkpoint, error) {
		return nil, nil
	})
}

func (s *Service) ResumeSync(ctx context.Context) error {
	return s.runTasks(ctx, func(ctx context.Context, taskType TaskType) (*Checkpoint, error) {
		return s.store.Load(ctx, s.address, string(taskType))
	})
}

// SyncIdentity syncs meter identity information
func (s *Service) SyncIdentity(ctx context.Context) error {
	diCodes := []struct {
		di   string
		name string
	}{
		{"04000401", "通信地址"},
		{"04000402", "电表表号"},
		{"04000601", "CT变比"},
		{"04000602", "PT变比"},
	}

	for i, item := range diCodes {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		_, err := s.client.ReadData(ctx, s.address, item.di)
		if err != nil {
			return fmt.Errorf("read %s (%s): %w", item.name, item.di, err)
		}

		pct := float64(i+1) / float64(len(diCodes)) * 100
		s.updateProgress(TaskIdentity, StateRunning, pct, "")

		cp, err := s.store.Load(ctx, s.address, string(TaskIdentity))
		if err != nil || cp == nil {
			cp = &Checkpoint{
				MeterAddress: s.address,
				TaskType:     TaskIdentity,
			}
		}
		cp.State = StateRunning
		cp.LastSeq = i + 1
		cp.RecordsRead = i + 1
		cp.UpdatedAt = time.Now()
		if err := s.store.Save(ctx, cp); err != nil {
			return fmt.Errorf("save checkpoint failed: %w", err)
		}
	}

	return nil
}

// SyncLoadProfile syncs load profile data
func (s *Service) SyncLoadProfile(ctx context.Context) error {
	days := s.config.LoadProfileDays
	if days <= 0 {
		days = 36
	}

	end := time.Now()
	start := end.AddDate(0, 0, -days)

	reader := profile.NewReader(s.client, s.address, &profile.Scheme3)

	_, err := reader.ReadRange(ctx, start, end)
	if err != nil {
		return fmt.Errorf("read load profile: %w", err)
	}

	return nil
}

// SyncDailyFreeze syncs daily freeze data
func (s *Service) SyncDailyFreeze(ctx context.Context) error {
	days := s.config.DailyFreezeDays
	if days <= 0 {
		days = 90
	}

	end := time.Now()
	start := end.AddDate(0, 0, -days)

	reader := freeze.NewReader(s.client, s.address)

	_, err := reader.ReadDailyFreezeRange(ctx, start, end)
	if err != nil {
		return fmt.Errorf("read daily freeze: %w", err)
	}

	return nil
}

// SyncMonthlyFreeze syncs monthly freeze data
func (s *Service) SyncMonthlyFreeze(ctx context.Context) error {
	months := s.config.MonthlyFreezeMonths
	if months <= 0 {
		months = 12
	}

	end := time.Now()
	start := end.AddDate(0, -months, 0)

	reader := freeze.NewReader(s.client, s.address)

	_, err := reader.ReadMonthlyFreezeRange(ctx, start, end)
	if err != nil {
		return fmt.Errorf("read monthly freeze: %w", err)
	}

	return nil
}

// SyncDemand syncs demand data
func (s *Service) SyncDemand(ctx context.Context) error {
	reader := demand.NewReader(s.client, s.address)

	_, err := reader.ReadAllCurrentDemand(ctx)
	if err != nil {
		return fmt.Errorf("read demand: %w", err)
	}

	return nil
}

// SyncEvents syncs event records
func (s *Service) SyncEvents(ctx context.Context) error {
	reader := event.NewReader(s.client, s.address)

	_, err := reader.ReadAllEventSummary(ctx)
	if err != nil {
		return fmt.Errorf("read events: %w", err)
	}

	return nil
}

// GetProgress returns current sync progress
func (s *Service) GetProgress() []Progress {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]Progress, 0, len(s.progress))
	for _, p := range s.progress {
		pCopy := *p
		if start, ok := s.startTime[p.TaskType]; ok && pCopy.State == StateRunning {
			pCopy.Elapsed = time.Since(start)
		}
		result = append(result, pCopy)
	}
	return result
}

// ValidateData validates synced data completeness
func (s *Service) ValidateData(ctx context.Context) (*ValidationReport, error) {
	report := &ValidationReport{}

	tasks := []TaskType{
		TaskIdentity,
		TaskLoadProfile,
		TaskDailyFreeze,
		TaskMonthlyFreeze,
		TaskDemand,
		TaskEvents,
	}

	for _, taskType := range tasks {
		cp, err := s.store.Load(ctx, s.address, string(taskType))
		if err != nil {
			return nil, fmt.Errorf("load checkpoint for %s: %w", taskType, err)
		}

		report.TotalRecords++
		if cp == nil {
			report.MissingRecords++
			continue
		}
		if cp.State == StateError {
			report.InvalidRecords++
		}
	}

	if report.TotalRecords > 0 {
		report.QualityScore = float64(report.TotalRecords-report.MissingRecords-report.InvalidRecords) / float64(report.TotalRecords) * 100
	}

	return report, nil
}

// Cancel cancels the current sync operation
func (s *Service) Cancel() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
}

// ProgressCh returns the progress channel
func (s *Service) ProgressCh() <-chan Progress {
	return s.progressCh
}

// SyncTime checks and optionally synchronizes meter time
func (s *Service) SyncTime(ctx context.Context) error {
	ts := timesync.NewService(s.client, s.config.TimeSyncThreshold)

	result, err := ts.CheckTimeOffset(ctx, s.address)
	if err != nil {
		return fmt.Errorf("check time offset: %w", err)
	}

	threshold := s.config.TimeSyncThreshold
	if threshold <= 0 {
		threshold = 5 * time.Minute
	}

	if result.Offset > threshold {
		if _, err := ts.SyncTime(ctx, s.address); err != nil {
			return fmt.Errorf("sync time: %w", err)
		}
	}

	return nil
}

func (s *Service) initProgress(taskType TaskType) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.progress[taskType] = &Progress{
		TaskType: taskType,
		State:    StatePending,
	}
	s.startTime[taskType] = time.Now()
}

func (s *Service) updateProgress(taskType TaskType, state State, percentage float64, errMsg string) {
	s.mu.Lock()
	p, ok := s.progress[taskType]
	if !ok {
		p = &Progress{TaskType: taskType}
		s.progress[taskType] = p
	}
	p.State = state
	p.Percentage = percentage
	if state == StateRunning && percentage > 0 {
		p.Completed = int(percentage)
	}
	if errMsg != "" {
		p.Failed++
	}
	if start, ok := s.startTime[taskType]; ok {
		p.Elapsed = time.Since(start)
	}
	s.mu.Unlock()

	select {
	case s.progressCh <- *p:
	default:
	}
}
